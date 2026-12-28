# Builds modeled keycard items and keycard door frame/leaf .blend assets.
# Run via: blender -b --python tools/common/doors/build_keycard_blend.py -- <tex-dir> <repo-root> <card|door>
import bpy
import json
import math
import os
import sys
from mathutils import Vector

argv = sys.argv
args = argv[argv.index("--") + 1:] if "--" in argv else []
TEX_DIR = os.path.abspath(args[0])
REPO_ROOT = os.path.abspath(args[1]) if len(args) > 1 else os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
MODE = args[2] if len(args) > 2 else "card"

CARDS = [
    ("a", "A"), ("b", "B"), ("c", "C"), ("d", "D"),
    ("e", "E"), ("f", "F"), ("g", "G"), ("h", "H"),
]


def reset_scene(asset):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    try:
        bpy.context.preferences.filepaths.save_version = 0
    except Exception:
        pass
    scene = bpy.context.scene
    scene.name = asset
    scene.unit_settings.system = "METRIC"
    scene.unit_settings.scale_length = 1.0
    scene.render.fps = 30
    scene.render.fps_base = 1.0
    export = bpy.data.collections.new(asset + "_export")
    scene.collection.children.link(export)
    source = bpy.data.collections.new(asset + "_source")
    scene.collection.children.link(source)
    root = bpy.data.objects.new(asset + "_root", None)
    root.empty_display_type = "PLAIN_AXES"
    export.objects.link(root)
    return scene, export, source, root


def link_only(obj, collection):
    for c in list(obj.users_collection):
        c.objects.unlink(obj)
    collection.objects.link(obj)


def apply_transform(obj):
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.transform_apply(location=True, rotation=True, scale=True)
    obj.select_set(False)


def create_material(name, image_path, specular=(0.22, 0.22, 0.24), shininess=24.0,
                    emissive=(0.0, 0.0, 0.0), double_sided=False, unlit=False):
    image_name = name + "_albedo"
    img = bpy.data.images.load(image_path, check_existing=False)
    img.name = image_name
    img.colorspace_settings.name = "sRGB"
    img.pack()
    img.filepath_raw = "//textures/" + image_name + ".png"
    img.use_fake_user = True
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    nt = mat.node_tree
    for node in list(nt.nodes):
        nt.nodes.remove(node)
    out = nt.nodes.new("ShaderNodeOutputMaterial")
    out.name = name + "_output"
    bsdf = nt.nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.name = name + "_principled"
    nt.links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    tex = nt.nodes.new("ShaderNodeTexImage")
    tex.name = image_name
    tex.label = image_name
    tex.image = img
    nt.links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])
    bsdf.inputs["Emission Color"].default_value = (emissive[0], emissive[1], emissive[2], 1.0)
    bsdf.inputs["Emission Strength"].default_value = 1.0 if any(emissive) else 0.0
    mat.use_backface_culling = not double_sided
    meta = {
        "albedo": image_name,
        "base_color": [1.0, 1.0, 1.0, 1.0],
        "specular": list(specular),
        "shininess": float(shininess),
        "emissive": list(emissive),
        "alpha_mode": "opaque",
        "double_sided": bool(double_sided),
    }
    if unlit:
        meta["albedo_flags"] = 1 << 29
    return mat, meta


def material_setup(asset, specs):
    mats = {}
    metas = {}
    for key, (specular, shininess, emissive) in specs.items():
        name = asset + "_" + key
        path = os.path.join(TEX_DIR, asset, key + ".png")
        mat, meta = create_material(name, path, specular, shininess, emissive, False, True)
        mats[key] = mat
        metas[name] = meta
    return mats, metas


def ensure_uv(obj, layer_name="uv0"):
    if len(obj.data.uv_layers) == 0:
        obj.data.uv_layers.new(name=layer_name)
    else:
        obj.data.uv_layers[0].name = layer_name


def add_box(export, root, asset, part, center, size, mat, bevel=0.0, segments=2):
    bpy.ops.mesh.primitive_cube_add(size=1.0, location=center)
    obj = bpy.context.object
    obj.name = asset + "_" + part
    obj.data.name = asset + "_" + part + "_mesh"
    obj.scale = size
    apply_transform(obj)
    if bevel > 0.0:
        mod = obj.modifiers.new("Bevel", "BEVEL")
        mod.width = bevel
        mod.segments = segments
        mod.limit_method = "ANGLE"
        mod.angle_limit = math.radians(35.0)
        bpy.context.view_layer.objects.active = obj
        bpy.ops.object.modifier_apply(modifier=mod.name)
    obj.data.materials.clear()
    obj.data.materials.append(mat)
    ensure_uv(obj)
    link_only(obj, export)
    obj.parent = root
    return obj


def add_box_list(export, root, asset, part, boxes, mat):
    """Builds one mesh object containing many outward-wound boxes."""
    verts = []
    faces = []
    for (cx, cy, cz), (sx, sy, sz) in boxes:
        x0, x1 = cx - sx * 0.5, cx + sx * 0.5
        y0, y1 = cy - sy * 0.5, cy + sy * 0.5
        z0, z1 = cz - sz * 0.5, cz + sz * 0.5
        base = len(verts)
        verts.extend([
            (x0, y0, z0), (x1, y0, z0), (x1, y1, z0), (x0, y1, z0),
            (x0, y0, z1), (x1, y0, z1), (x1, y1, z1), (x0, y1, z1),
        ])
        for f in [(0, 3, 2, 1), (4, 5, 6, 7), (0, 4, 7, 3), (1, 2, 6, 5), (0, 1, 5, 4), (3, 7, 6, 2)]:
            faces.append(tuple(base + i for i in f))
    mesh = bpy.data.meshes.new(asset + "_" + part + "_mesh")
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    uv = mesh.uv_layers.new(name="uv0")
    for poly in mesh.polygons:
        uvs = [(0.0, 0.0), (1.0, 0.0), (1.0, 1.0), (0.0, 1.0)]
        for k, li in enumerate(poly.loop_indices):
            uv.data[li].uv = uvs[k % 4]
    mesh.materials.append(mat)
    obj = bpy.data.objects.new(asset + "_" + part, mesh)
    export.objects.link(obj)
    obj.parent = root
    return obj


def load_glyph_rows(asset):
    with open(os.path.join(TEX_DIR, asset, "glyph.json")) as f:
        return json.load(f)


def glyph_boxes(asset, center_x, center_y, max_h, max_w, y_offset, depth, flip_x=False):
    rows = load_glyph_rows(asset)
    row_count = len(rows)
    col_count = max(len(r) for r in rows) if rows else 1
    cell = min(max_h / max(1, row_count), max_w / max(1, col_count))
    boxes = []
    for ry, row in enumerate(rows):
        col = 0
        while col < len(row):
            if row[col] != "#":
                col += 1
                continue
            start = col
            while col < len(row) and row[col] == "#":
                col += 1
            run = col - start
            run_center = (start + run * 0.5) - col_count * 0.5
            if flip_x:
                cx = center_x + run_center * cell
            else:
                cx = center_x - run_center * cell
            cy = center_y + (row_count * 0.5 - (ry + 0.5)) * cell
            boxes.append(((cx, y_offset, cy), (run * cell, depth, cell)))
    return boxes


def save_blend(asset, subdir):
    out_dir = os.path.join(REPO_ROOT, "assets", "common", subdir, asset)
    os.makedirs(out_dir, exist_ok=True)
    out_path = os.path.join(out_dir, asset + ".blend")
    bpy.ops.wm.save_as_mainfile(filepath=out_path, check_existing=False)
    print("WROTE", out_path)


def build_card(card_id, letter):
    asset = "keycard_" + card_id
    scene, export, source, root = reset_scene(asset)
    specs = {
        "body": ((0.30, 0.30, 0.32), 36.0, (0, 0, 0)),
        "border": ((0.34, 0.34, 0.36), 36.0, (0, 0, 0)),
        "panel": ((0.38, 0.38, 0.40), 48.0, (0, 0, 0)),
        "symbol": ((0.34, 0.34, 0.36), 40.0, (0, 0, 0)),
        "stripe": ((0.24, 0.22, 0.20), 24.0, (0, 0, 0)),
        "chip": ((0.55, 0.48, 0.20), 64.0, (0, 0, 0)),
    }
    mats, metas = material_setup(asset, specs)
    # Rounded plastic card body.
    add_box(export, root, asset, "body", (0, 0, 0), (0.30, 0.008, 0.19), mats["body"], bevel=0.012, segments=3)
    # Modeled navy border, cream panel, and raised Standard Galactic symbol on both faces.
    for side in (-1, 1):
        y = side * 0.0043
        add_box(export, root, asset, "border_" + ("front" if side < 0 else "back"), (0, y, 0), (0.175, 0.0012, 0.162), mats["border"], bevel=0.004, segments=2)
        add_box(export, root, asset, "panel_" + ("front" if side < 0 else "back"), (0, side * 0.0049, 0), (0.161, 0.0010, 0.148), mats["panel"], bevel=0.003, segments=2)
    add_box_list(export, root, asset, "symbol_front", glyph_boxes(asset, 0.0, 0.0, 0.126, 0.145, -0.0055, 0.0018, False), mats["symbol"])
    add_box_list(export, root, asset, "symbol_back", glyph_boxes(asset, 0.0, -0.015, 0.095, 0.145, 0.0055, 0.0018, True), mats["symbol"])
    for side in (-1, 1):
        add_box(export, root, asset, "band_" + ("front" if side < 0 else "back"),
                (0.115, side * .004, -.015), (.025, .0016, .11), mats["border"], bevel=.0006)
    add_box(export, root, asset, "magstripe", (0, 0.0057, 0.060), (0.286, 0.0016, 0.030), mats["stripe"], bevel=0.001, segments=1)
    add_box(export, root, asset, "chip", (-0.102, -0.0057, 0.018), (0.034, 0.0018, 0.028), mats["chip"], bevel=0.003, segments=2)
    manifest = {
        "format_version": 1, "asset": asset, "style": "shared", "category": "item",
        "group": asset, "profile": "item", "blender": "5.3",
        "source": "generated modeled keycard asset",
        "metadata": {"keycard": card_id, "letter": letter, "asset_type": "keycard"},
        "mesh_id": "shared/mesh/item/" + asset, "mesh_name": "keycard " + letter,
        "materials": metas,
    }
    text = bpy.data.texts.new("gokeen.asset.json")
    text.write(json.dumps(manifest, indent=2, sort_keys=True))
    for obj in export.objects:
        if obj.type == "MESH":
            obj.scale = (3.2, 6, 3.2)
            apply_transform(obj)
    save_blend(asset, "items")


def build_door(card_id, letter):
    asset = "keycard_" + card_id
    scene, export, source, root = reset_scene(asset)
    specs = {
        "frame": ((0.34, 0.36, 0.40), 40.0, (0, 0, 0)),
    }
    mats, metas = material_setup(asset, specs)
    # Thick white door frame: 2.0m x 4.0m outside, opening inset to 1.72m x 3.72m.
    add_box(export, root, asset, "frame_left", (-0.925, 0, 2.0), (0.15, 0.34, 4.0), mats["frame"], bevel=0.014, segments=2)
    add_box(export, root, asset, "frame_right", (0.925, 0, 2.0), (0.15, 0.34, 4.0), mats["frame"], bevel=0.014, segments=2)
    add_box(export, root, asset, "frame_top", (0, 0, 3.93), (2.0, 0.34, 0.14), mats["frame"], bevel=0.014, segments=2)
    add_box(export, root, asset, "frame_bottom", (0, 0, 0.07), (2.0, 0.34, 0.14), mats["frame"], bevel=0.012, segments=2)
    add_box(export, root, asset, "hinge_top", (0.86, -0.03, 3.30), (0.10, 0.26, 0.12), mats["frame"], bevel=0.012, segments=2)
    add_box(export, root, asset, "hinge_bottom", (0.86, -0.03, 0.70), (0.10, 0.26, 0.12), mats["frame"], bevel=0.012, segments=2)
    manifest = {
        "format_version": 1, "asset": asset, "style": "shared", "category": "door",
        "group": asset, "profile": "prop", "blender": "5.3",
        "source": "generated modeled keycard door frame asset",
        "metadata": {"keycard": card_id, "letter": letter, "asset_type": "keycard_door_frame"},
        "mesh_id": "shared/mesh/door/" + asset, "mesh_name": "keycard door frame " + letter,
        "materials": metas,
    }
    text = bpy.data.texts.new("gokeen.asset.json")
    text.write(json.dumps(manifest, indent=2, sort_keys=True))
    save_blend(asset, "doors")


def build_door_leaf(card_id, letter):
    asset = "keycard_" + card_id + "_leaf"
    scene, export, source, root = reset_scene(asset)
    specs = {
        "slab": ((0.24, 0.24, 0.26), 24.0, (0, 0, 0)),
        "shade": ((0.26, 0.26, 0.28), 24.0, (0, 0, 0)),
        "stripe": ((0.34, 0.34, 0.36), 36.0, (0, 0, 0)),
        "symbol": ((0.34, 0.34, 0.36), 40.0, (0, 0, 0)),
        "reader": ((0.36, 0.38, 0.42), 52.0, (0, 0, 0)),
        "bezel": ((0.56, 0.58, 0.62), 64.0, (0, 0, 0)),
        "slot": ((0.12, 0.12, 0.14), 12.0, (0, 0, 0)),
        "trim": ((0.34, 0.34, 0.36), 48.0, (0, 0, 0)),
        "led": ((0.42, 0.42, 0.42), 64.0, (0.70, 0.30, 0.05)),
    }
    mats, metas = material_setup(asset, specs)
    W = 1.70
    cx = -W * 0.5
    add_box(export, root, asset, "slab", (cx, 0, 2.0), (W, 0.12, 3.72), mats["slab"], bevel=0.014, segments=2)
    for side in (-1, 1):
        y = side * 0.064
        add_box(export, root, asset, "shade_" + ("front" if side < 0 else "back"), (-0.095, y, 2.0), (0.18, 0.012, 3.64), mats["shade"], bevel=0.004, segments=1)
        add_box(export, root, asset, "stripe_upper_" + ("front" if side < 0 else "back"), (-0.925, y, 2.86), (1.47, 0.014, 0.21), mats["stripe"], bevel=0.004, segments=1)
        add_box(export, root, asset, "stripe_lower_" + ("front" if side < 0 else "back"), (-0.925, y, 1.14), (1.47, 0.014, 0.21), mats["stripe"], bevel=0.004, segments=1)
        glyph = glyph_boxes(asset, cx, 2.34, 0.56, 0.50, side * 0.071, 0.014, side > 0)
        add_box_list(export, root, asset, "glyph_" + ("front" if side < 0 else "back"), glyph, mats["symbol"])
    # Single keycard reader/slot assembly mounted on the door leaf itself (front).
    add_box(export, root, asset, "reader_housing", (-1.35, -0.105, 1.62), (0.20, 0.090, 0.34), mats["reader"], bevel=0.016, segments=3)
    add_box(export, root, asset, "reader_trim", (-1.35, -0.152, 1.48), (0.18, 0.014, 0.028), mats["trim"], bevel=0.004, segments=1)
    add_box(export, root, asset, "slot", (-1.35, -0.150, 1.65), (0.132, 0.010, 0.018), mats["slot"], bevel=0.0)
    add_box(export, root, asset, "bezel_top", (-1.35, -0.158, 1.670), (0.154, 0.022, 0.010), mats["bezel"], bevel=0.003, segments=1)
    add_box(export, root, asset, "bezel_bottom", (-1.35, -0.158, 1.630), (0.154, 0.022, 0.010), mats["bezel"], bevel=0.003, segments=1)
    add_box(export, root, asset, "bezel_left", (-1.430, -0.158, 1.65), (0.010, 0.022, 0.050), mats["bezel"], bevel=0.003, segments=1)
    add_box(export, root, asset, "bezel_right", (-1.270, -0.158, 1.65), (0.010, 0.022, 0.050), mats["bezel"], bevel=0.003, segments=1)
    add_box(export, root, asset, "reader_led", (-1.35, -0.152, 1.74), (0.14, 0.012, 0.016), mats["led"], bevel=0.004, segments=1)
    manifest = {
        "format_version": 1, "asset": asset, "style": "shared", "category": "door",
        "group": asset, "profile": "prop", "blender": "5.3",
        "source": "generated modeled keycard door leaf asset",
        "metadata": {"keycard": card_id, "letter": letter, "asset_type": "keycard_door_leaf"},
        "mesh_id": "shared/mesh/door/" + asset, "mesh_name": "keycard door leaf " + letter,
        "materials": metas,
    }
    text = bpy.data.texts.new("gokeen.asset.json")
    text.write(json.dumps(manifest, indent=2, sort_keys=True))
    save_blend(asset, "doors")


for card_id, letter in CARDS:
    if MODE == "card":
        build_card(card_id, letter)
    else:
        build_door(card_id, letter)
        build_door_leaf(card_id, letter)
