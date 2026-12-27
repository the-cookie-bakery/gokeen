# Runs inside Blender in background mode. It only extracts facts from the
# .blend file and writes a temporary capture JSON plus packed texture bytes.
# All validation and runtime pack compilation happens in Go.
import bpy
import json
import math
import os
import sys

argv = sys.argv
if "--" not in argv:
    raise SystemExit("usage: blender -b file.blend --python extract.py -- out.json outdir")
args = argv[argv.index("--") + 1:]
if len(args) != 2:
    raise SystemExit("expected out.json and outdir")
out_json, out_dir = args
os.makedirs(out_dir, exist_ok=True)


def mat_row_major(m):
    return [float(m[r][c]) for r in range(4) for c in range(4)]


def vec_engine(v):
    # Blender (X right, Y back, Z up) -> engine/glTF (X right, Y up, Z front).
    return [float(v.x), float(v.z), float(-v.y)]


def rounded(values, digits=5):
    return tuple(round(float(v), digits) for v in values)


blend_path = bpy.data.filepath
file_asset = os.path.splitext(os.path.basename(blend_path))[0]
manifest_found = False
manifest_raw = ""
manifest = {}
for text in bpy.data.texts:
    if text.name == "gokeen.asset.json":
        manifest_found = True
        manifest_raw = text.as_string()
        try:
            manifest = json.loads(manifest_raw)
        except Exception:
            manifest = {}
        break

asset = str(manifest.get("asset") or file_asset)
export_collection_name = asset + "_export"
armature_name = asset + "_rig"
scene = bpy.context.scene
export_collection = bpy.data.collections.get(export_collection_name)

all_objects = sorted(bpy.context.scene.objects, key=lambda o: o.name)
collection_names = sorted(c.name for c in bpy.data.collections)
text_names = sorted(t.name for t in bpy.data.texts)

export_objects = []
if export_collection is not None:
    export_objects = sorted(export_collection.all_objects, key=lambda o: o.name)


def collect_object_audit(obj):
    return {
        "name": obj.name,
        "type": obj.type,
        "parent": obj.parent.name if obj.parent else "",
        "location": [float(v) for v in obj.location],
        "rotation": [float(v) for v in obj.rotation_euler],
        "scale": [float(v) for v in obj.scale],
        "modifiers": sorted(m.type for m in obj.modifiers) if hasattr(obj, "modifiers") else [],
        "constraints": len(obj.constraints) if hasattr(obj, "constraints") else 0,
        "has_shape_keys": bool(obj.type == "MESH" and obj.data.shape_keys is not None),
        "material_slots": [s.material.name if s.material else "" for s in obj.material_slots] if obj.type == "MESH" else [],
        "vertex_groups": sorted(g.name for g in obj.vertex_groups) if hasattr(obj, "vertex_groups") else [],
        "uv_layers": [uv.name for uv in obj.data.uv_layers] if obj.type == "MESH" else [],
        "collections": sorted(c.name for c in obj.users_collection),
    }


def _declared_action_names(manifest_doc, asset_name):
    clips = manifest_doc.get("clips") if isinstance(manifest_doc, dict) else None
    if not isinstance(clips, dict):
        return []
    out = []
    for key, value in clips.items():
        if isinstance(value, dict) and value.get("action"):
            out.append(str(value["action"]))
        else:
            out.append(asset_name + "_" + str(key))
    return out


audit = {
    "scene_names": sorted(s.name for s in bpy.data.scenes),
    "active_scene": scene.name if scene else "",
    "blend_file_path": blend_path,
    "linked_libraries": sorted(lib.filepath for lib in bpy.data.libraries),
    "unit_system": scene.unit_settings.system if scene else "",
    "unit_scale": float(scene.unit_settings.scale_length) if scene else 0.0,
    "fps": float(scene.render.fps / scene.render.fps_base) if scene else 0.0,
    "collection_names": collection_names,
    "export_collection": export_collection_name,
    "export_collection_found": export_collection is not None,
    "export_objects": [collect_object_audit(o) for o in export_objects],
    "all_object_names": sorted(o.name for o in all_objects),
    "action_names": sorted(a.name for a in bpy.data.actions),
    "material_names": sorted(m.name for m in bpy.data.materials),
    "image_names": sorted(i.name for i in bpy.data.images),
    "text_names": text_names,
    "animation_clip_names": sorted(set([a.name for a in bpy.data.actions if a.name.startswith(asset + "_")] + _declared_action_names(manifest, asset))),
}

# Material node inventory.
materials = {}
for mat in bpy.data.materials:
    rec = {"images": [], "node_types": [], "has_principled": False}
    if mat.use_nodes and mat.node_tree:
        node_types = set()
        images = []
        for node in mat.node_tree.nodes:
            node_types.add(node.type)
            if node.type == "BSDF_PRINCIPLED":
                rec["has_principled"] = True
            if node.type == "TEX_IMAGE" and node.image:
                images.append(node.image.name)
        rec["node_types"] = sorted(node_types)
        rec["images"] = sorted(set(images))
    materials[mat.name] = rec

# Images. Only packed images can be exported by the linter.
images = {}
tex_dir = os.path.join(out_dir, "textures")
os.makedirs(tex_dir, exist_ok=True)
for idx, img in enumerate(sorted(bpy.data.images, key=lambda i: i.name)):
    if img.name in ("Render Result", "Viewer Node"):
        continue
    rec = {
        "packed": img.packed_file is not None,
        "width": int(img.size[0]) if len(img.size) > 0 else 0,
        "height": int(img.size[1]) if len(img.size) > 1 else 0,
        "file": "",
        "file_format": img.file_format,
        "colorspace": img.colorspace_settings.name,
        "size": 0,
        "source": img.source,
    }
    if img.packed_file is not None:
        data = bytes(img.packed_file.data)
        # The generator packs PNG files; keep the original bytes.
        filename = "textures/%04d_%s.png" % (idx, img.name)
        with open(os.path.join(out_dir, filename), "wb") as f:
            f.write(data)
        rec["file"] = filename
        rec["size"] = len(data)
    images[img.name] = rec

# Meshes from the export collection.
meshes = []
for obj in export_objects:
    if obj.type != "MESH":
        continue
    mesh = obj.data
    mesh.calc_loop_triangles()
    world = obj.matrix_world
    rot = world.to_3x3()
    try:
        normal_rot = rot.inverted().transposed()
    except Exception:
        normal_rot = rot
    uv_layers = list(mesh.uv_layers)
    uv0_layer = mesh.uv_layers.get("uv0") or (uv_layers[0] if uv_layers else None)
    uv1_layer = mesh.uv_layers.get("uv1")
    group_names = {g.index: g.name for g in obj.vertex_groups}
    vertex_groups = []
    for v in mesh.vertices:
        groups = []
        for g in v.groups:
            name = group_names.get(g.group, "")
            if name and g.weight > 1e-6:
                groups.append({"name": name, "weight": float(g.weight)})
        groups.sort(key=lambda g: (-g["weight"], g["name"]))
        vertex_groups.append(groups[:4])

    # Split a mesh object into one capture section per used material. This
    # keeps multi-material parts authored naturally while the runtime pack
    # still receives one submesh per material.
    by_material = {}
    corner_normals = mesh.corner_normals if hasattr(mesh, "corner_normals") else None
    for tri in mesh.loop_triangles:
        poly = mesh.polygons[tri.polygon_index]
        slot_index = poly.material_index
        mat_name = ""
        if 0 <= slot_index < len(obj.material_slots) and obj.material_slots[slot_index].material:
            mat_name = obj.material_slots[slot_index].material.name
        group = by_material.setdefault(slot_index, {"material": mat_name, "vertices": [], "indices": [], "dedup": {}})
        for k in range(3):
            vi = tri.vertices[k]
            li = tri.loops[k]
            co = world @ mesh.vertices[vi].co
            pos = vec_engine(co)
            if corner_normals is not None:
                n = corner_normals[li].vector
            else:
                n = mesh.loops[li].normal
            nw = normal_rot @ n
            if nw.length > 1e-9:
                nw.normalize()
            normal = vec_engine(nw)
            uv0 = [0.0, 0.0]
            uv1 = [0.0, 0.0]
            if uv0_layer is not None:
                uv = uv0_layer.data[li].uv
                uv0 = [float(uv.x), float(uv.y)]
            if uv1_layer is not None:
                uv = uv1_layer.data[li].uv
                uv1 = [float(uv.x), float(uv.y)]
            key = (vi, rounded(pos), rounded(normal), rounded(uv0), rounded(uv1))
            idx = group["dedup"].get(key)
            if idx is None:
                idx = len(group["vertices"])
                group["dedup"][key] = idx
                group["vertices"].append({
                    "position": pos,
                    "normal": normal,
                    "uv0": uv0,
                    "uv1": uv1,
                    "color": [255, 255, 255, 255],
                    "groups": vertex_groups[vi] if vi < len(vertex_groups) else [],
                })
            group["indices"].append(idx)
    for group in by_material.values():
        meshes.append({"object": obj.name, "material": group["material"], "vertices": group["vertices"], "indices": group["indices"]})

# Armature rest data.
armature = None
arm_obj = export_collection.objects.get(armature_name) if export_collection is not None else None
if arm_obj is None:
    arm_obj = bpy.data.objects.get(armature_name)
if arm_obj is not None and arm_obj.type == "ARMATURE":
    ordered = []

    def visit(bone):
        ordered.append(bone)
        for child in sorted(bone.children, key=lambda b: b.name):
            visit(child)

    for root_bone in sorted(arm_obj.data.bones, key=lambda b: b.name):
        if root_bone.parent is None:
            visit(root_bone)
    bones = []
    for b in ordered:
        bones.append({
            "name": b.name,
            "parent": b.parent.name if b.parent else "",
            "deform": bool(b.use_deform),
            "matrix": mat_row_major(b.matrix_local),
        })
    armature = {"object": arm_obj.name, "bones": bones}

# Actions and sampled pose matrices. Every action prefixed with <asset>_ is
# sampled; the linter checks that these exactly match the declared clips.
clips = []
if arm_obj is not None and arm_obj.type == "ARMATURE" and armature is not None:
    ad = arm_obj.animation_data_create()
    previous_action = ad.action
    try:
        ad.use_nla = False
    except Exception:
        pass
    fps = float(scene.render.fps / scene.render.fps_base)
    if manifest_found and isinstance(manifest.get("clips"), dict):
        wanted = set(_declared_action_names(manifest, asset))
        actions = sorted(
            [a for a in bpy.data.actions if a.name in wanted],
            key=lambda a: a.name,
        )
    else:
        actions = sorted(
            [a for a in bpy.data.actions if a.name.startswith(asset + "_")],
            key=lambda a: a.name,
        )
    for act in actions:
        ad.action = act
        # Blender 4.4+ uses action slots. Pick the first slot for the armature.
        try:
            if hasattr(ad, "action_slot") and len(act.slots) > 0:
                ad.action_slot = act.slots[0]
        except Exception:
            pass
        start, end = act.frame_range
        f0 = int(math.floor(start))
        f1 = int(math.ceil(end))
        frames = []
        for frame in range(f0, f1 + 1):
            scene.frame_set(frame)
            bpy.context.view_layer.update()
            matrices = []
            for b in armature["bones"]:
                pb = arm_obj.pose.bones.get(b["name"])
                matrices.append(mat_row_major(pb.matrix) if pb else [1.0, 0.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0, 1.0])
            frames.append({"frame": float(frame), "matrices": matrices})
        clips.append({
            "action": act.name,
            "fps": fps,
            "start": float(f0),
            "end": float(f1),
            "frames": frames,
        })
    ad.action = previous_action

capture = {
    "blender_version": bpy.app.version_string,
    "asset": asset,
    "manifest_raw": manifest_raw,
    "manifest_found": manifest_found,
    "audit": audit,
    "meshes": meshes,
    "armature": armature,
    "clips": clips,
    "materials": materials,
    "images": images,
}
with open(out_json, "w", encoding="utf-8") as f:
    json.dump(capture, f, separators=(",", ":"), sort_keys=True)
