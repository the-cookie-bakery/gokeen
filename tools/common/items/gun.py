# Generates the raw zap pistol asset under assets/common/items/gun/gun.blend.
# Run with: blender -b --python tools/common/items/gun.py -- <repo-root>
import bpy
import json
import math
import os
import shutil
import struct
import sys
import tempfile
import zlib
from math import pi, sin, cos
from mathutils import Vector

import numpy as np

argv = sys.argv
args = argv[argv.index("--") + 1:] if "--" in argv else []
REPO_ROOT = os.path.abspath(args[0]) if args else os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
OUT_DIR = os.path.join(REPO_ROOT, "assets", "common", "items", "gun")
TMP = tempfile.mkdtemp(prefix="gokeen_gun_tex_")
TEXTURES = {}


def png_bytes(arr):
    h, w, _ = arr.shape
    raw = bytearray()
    for y in range(h):
        raw.append(0)
        raw.extend(arr[y].tobytes())

    def chunk(tag, data):
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xffffffff)

    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 6, 0, 0, 0)) +
            chunk(b"IDAT", zlib.compress(bytes(raw), 6)) + chunk(b"IEND", b""))


def fbm(size, seed, cells=4, octaves=4):
    rng = np.random.default_rng(seed)
    out = np.zeros((size, size), dtype=np.float64)
    amp, total = 1.0, 0.0
    c = cells
    for _ in range(octaves):
        grid = rng.random((c + 1, c + 1))
        x = np.linspace(0, c, size, endpoint=False)
        xi = np.floor(x).astype(int)
        xf = x - xi
        xf = xf * xf * (3 - 2 * xf)
        yi = np.minimum(xi, c - 1)
        g00 = grid[yi[:, None], yi[None, :]]
        g10 = grid[yi[:, None], np.minimum(xi + 1, c)[None, :]]
        g01 = grid[np.minimum(yi + 1, c)[:, None], yi[None, :]]
        g11 = grid[np.minimum(yi + 1, c)[:, None], np.minimum(xi + 1, c)[None, :]]
        n = (g00 * (1 - xf)[None, :] + g10 * xf[None, :]) * (1 - xf)[:, None] + (g01 * (1 - xf)[None, :] + g11 * xf[None, :]) * xf[:, None]
        out += n * amp
        total += amp
        amp *= 0.5
        c *= 2
    return out / total


def material(name, base, accent, seed, kind="flat", specular=(0.4, 0.4, 0.4), shininess=48.0):
    size = 128
    n = fbm(size, seed, 5, 4)
    base = np.array(base)
    accent = np.array(accent)
    rgb = base[None, None, :] * (0.88 + 0.18 * n[..., None]) + accent[None, None, :] * (0.12 * (fbm(size, seed + 55, 12, 2)[..., None] - 0.5))
    if kind == "metal":
        rgb = base[None, None, :] * (0.86 + 0.22 * n[..., None])
    rgb = np.clip(rgb, 0, 1)
    arr = np.empty((size, size, 4), dtype=np.uint8)
    arr[..., :3] = np.clip(rgb * 255 + 0.5, 0, 255).astype(np.uint8)
    arr[..., 3] = 255
    albedo = name + "_albedo"
    path = os.path.join(TMP, albedo + ".png")
    with open(path, "wb") as f:
        f.write(png_bytes(arr))
    img = bpy.data.images.load(path, check_existing=False)
    img.name = albedo
    img.pack()
    img.filepath_raw = "//textures/" + albedo + ".png"
    img.use_fake_user = True
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    nt = mat.node_tree
    for node in list(nt.nodes):
        nt.nodes.remove(node)
    out = nt.nodes.new("ShaderNodeOutputMaterial")
    bsdf = nt.nodes.new("ShaderNodeBsdfPrincipled")
    nt.links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    tex = nt.nodes.new("ShaderNodeTexImage")
    tex.image = img
    nt.links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])
    bsdf.inputs["Metallic"].default_value = 0.7 if kind == "metal" else 0.0
    mat.use_backface_culling = True
    linear = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in base]
    mat.diffuse_color = (linear[0], linear[1], linear[2], 1.0)
    TEXTURES[name] = {
        "albedo": albedo, "base_color": [1, 1, 1, 1], "specular": list(specular),
        "shininess": shininess, "emissive": [0, 0, 0], "alpha_mode": "opaque", "double_sided": False,
    }
    return mat


def apply_transform(obj):
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.transform_apply(location=True, rotation=True, scale=True)
    obj.select_set(False)


def use_mat(obj, mat):
    obj.data.materials.clear()
    obj.data.materials.append(mat)
    for p in obj.data.polygons:
        p.use_smooth = True


def add_sphere(obj_list, name, center, radii, mat, segments=24, rings=14):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=segments, ring_count=rings, radius=1.0)
    o = bpy.context.object
    o.name = name
    o.scale = radii
    o.location = center
    apply_transform(o)
    use_mat(o, mat)
    obj_list.append(o)


def add_cyl(obj_list, name, p1, p2, r1, r2, mat, vertices=24):
    p1, p2 = Vector(p1), Vector(p2)
    d = p2 - p1
    bpy.ops.mesh.primitive_cone_add(vertices=vertices, radius1=r1, radius2=r2, depth=d.length)
    o = bpy.context.object
    o.name = name
    o.rotation_mode = "QUATERNION"
    o.rotation_quaternion = Vector((0, 0, 1)).rotation_difference(d.normalized())
    o.location = (p1 + p2) * 0.5
    apply_transform(o)
    use_mat(o, mat)
    obj_list.append(o)


def add_capsule(obj_list, name, p1, p2, r1, r2, mat, segments=20):
    add_cyl(obj_list, name + "_shaft", p1, p2, r1, r2, mat, segments)
    add_sphere(obj_list, name + "_cap1", p1, (r1, r1, r1), mat, segments, segments // 2)
    add_sphere(obj_list, name + "_cap2", p2, (r2, r2, r2), mat, segments, segments // 2)


def add_torus(obj_list, name, center, major, minor, mat, rotation=(0, 0, 0)):
    bpy.ops.mesh.primitive_torus_add(major_radius=major, minor_radius=minor, major_segments=32, minor_segments=10)
    o = bpy.context.object
    o.name = name
    o.rotation_euler = rotation
    o.location = center
    apply_transform(o)
    use_mat(o, mat)
    obj_list.append(o)


def add_box(obj_list, name, center, size, mat, rotation=(0, 0, 0), bevel=0.008):
    bpy.ops.mesh.primitive_cube_add(size=1.0)
    o = bpy.context.object
    o.name = name
    o.scale = size
    o.rotation_euler = rotation
    o.location = center
    apply_transform(o)
    if bevel > 0:
        mod = o.modifiers.new("Bevel", "BEVEL")
        mod.width = bevel
        mod.segments = 3
        bpy.context.view_layer.objects.active = o
        bpy.ops.object.modifier_apply(modifier=mod.name)
    use_mat(o, mat)
    obj_list.append(o)


def add_lightning(obj_list, name, sign, mat):
    import bmesh
    outline = [(0.04, 0.18), (-0.14, 0.0), (-0.03, 0.0), (-0.09, -0.18), (0.14, 0.02), (0.03, 0.02), (0.09, 0.18)]
    n = len(outline)
    verts = []
    for sgn in (1.0, -1.0):
        for (y, zz) in outline:
            z = zz + 0.08
            inside = max(0.0, 1.0 - ((y - 0.05) / 0.36) ** 2 - ((z - 0.08) / 0.145) ** 2)
            base_x = sign * (0.135 * math.sqrt(inside) + 0.0025)
            verts.append((base_x + sign * sgn * 0.003, y, z))
    faces = [tuple(range(n)), tuple(reversed(range(n, 2 * n)))]
    for i in range(n):
        a, b = i, (i + 1) % n
        faces.append((a, b, b + n, a + n))
    mesh = bpy.data.meshes.new(name)
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    bm = bmesh.new()
    bm.from_mesh(mesh)
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    bmesh.ops.triangulate(bm, faces=bm.faces)
    bm.to_mesh(mesh)
    bm.free()
    o = bpy.data.objects.new(name, mesh)
    bpy.context.scene.collection.objects.link(o)
    uvl = mesh.uv_layers.new(name="uv0")
    for poly in mesh.polygons:
        for li in poly.loop_indices:
            co = mesh.vertices[mesh.loops[li].vertex_index].co
            uvl.data[li].uv = ((co.y + 0.3) / 0.55, (co.z + 0.2) / 0.5)
    use_mat(o, mat)
    obj_list.append(o)


def main():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    scene = bpy.context.scene
    scene.name = "gun"
    scene.unit_settings.system = "METRIC"
    scene.unit_settings.scale_length = 1.0
    scene.render.fps = 30
    scene.render.fps_base = 1.0
    export = bpy.data.collections.new("gun_export")
    scene.collection.children.link(export)
    source = bpy.data.collections.new("gun_source")
    scene.collection.children.link(source)
    root = bpy.data.objects.new("gun_root", None)
    export.objects.link(root)

    red = material("gun_red", (0.86, 0.08, 0.09), (0.54, 0.02, 0.03), 3101, "flat", (0.45, 0.45, 0.45), 64.0)
    yellow = material("gun_yellow", (0.98, 0.78, 0.08), (0.80, 0.45, 0.02), 3102, "flat", (0.35, 0.35, 0.35), 44.0)
    dark = material("gun_dark", (0.14, 0.15, 0.17), (0.06, 0.06, 0.07), 3103, "flat", (0.25, 0.25, 0.25), 24.0)
    silver = material("gun_silver", (0.68, 0.70, 0.74), (0.45, 0.47, 0.52), 3104, "metal", (0.8, 0.8, 0.85), 96.0)

    parts = []
    # Main red body and rear cowl.
    add_sphere(parts, "gun_body", (0.02, 0.05, 0.08), (0.135, 0.36, 0.145), red, 28, 18)
    add_sphere(parts, "gun_body_front", (0.02, 0.32, 0.08), (0.105, 0.18, 0.115), red, 24, 16)
    add_sphere(parts, "gun_body_back", (0.02, -0.22, 0.07), (0.115, 0.13, 0.13), red, 24, 16)
    # Top sight ridge.
    add_box(parts, "gun_rail", (0.02, 0.00, 0.225), (0.055, 0.26, 0.035), red, bevel=0.012)
    # Grip and trigger guard.
    add_capsule(parts, "gun_grip", (0.04, -0.34, -0.02), (0.04, -0.45, -0.32), 0.060, 0.055, red, 22)
    add_capsule(parts, "gun_grip_pad", (0.04, -0.405, -0.19), (0.04, -0.452, -0.31), 0.042, 0.040, dark, 16)
    add_capsule(parts, "gun_guard_a", (0.04, -0.19, -0.06), (0.04, -0.25, -0.19), 0.013, 0.013, dark, 12)
    add_capsule(parts, "gun_guard_b", (0.04, -0.25, -0.19), (0.04, -0.10, -0.22), 0.013, 0.013, dark, 12)
    add_capsule(parts, "gun_guard_c", (0.04, -0.10, -0.22), (0.04, 0.01, -0.12), 0.013, 0.013, dark, 12)
    add_capsule(parts, "gun_trigger", (0.04, -0.18, -0.10), (0.04, -0.21, -0.19), 0.012, 0.010, yellow, 10)
    # Barrel and emitter rings.
    add_cyl(parts, "gun_barrel", (0.02, 0.38, 0.08), (0.02, 0.68, 0.08), 0.055, 0.040, silver, 24)
    add_sphere(parts, "gun_muzzle", (0.02, 0.70, 0.08), (0.040, 0.035, 0.040), silver, 20, 12)
    for i, (y, r) in enumerate(((0.42, 0.115), (0.47, 0.098), (0.52, 0.108), (0.58, 0.080), (0.63, 0.090))):
        add_torus(parts, "gun_ring_%d" % i, (0.02, y, 0.08), r - 0.012, 0.012, silver, rotation=(pi / 2, 0, 0))
        add_cyl(parts, "gun_disc_%d" % i, (0.02, y - 0.010, 0.08), (0.02, y + 0.010, 0.08), r - 0.018, r - 0.018, dark if i % 2 == 0 else silver, 24)
    add_sphere(parts, "gun_tip_needle", (0.02, 0.78, 0.08), (0.015, 0.035, 0.015), silver, 14, 10)
    # Side yellow lightning bolts.
    add_lightning(parts, "gun_bolt_l", 1.0, yellow)
    add_lightning(parts, "gun_bolt_r", -1.0, yellow)
    # Rear hammer sight and small screw details.
    add_sphere(parts, "gun_hammer", (0.02, -0.36, 0.18), (0.035, 0.045, 0.035), dark, 16, 10)
    add_sphere(parts, "gun_screw", (0.02, -0.05, 0.235), (0.020, 0.020, 0.012), silver, 14, 8)

    bpy.ops.object.select_all(action="DESELECT")
    for o in parts:
        o.select_set(True)
    bpy.context.view_layer.objects.active = parts[0]
    bpy.ops.object.join()
    obj = bpy.context.object
    obj.name = "gun_mesh"
    obj.data.name = "gun_mesh"
    if len(obj.data.uv_layers) == 0:
        obj.data.uv_layers.new(name="uv0")
    else:
        obj.data.uv_layers[0].name = "uv0"
        while len(obj.data.uv_layers) > 1:
            obj.data.uv_layers.remove(obj.data.uv_layers[-1])
    obj.parent = root
    for c in list(obj.users_collection):
        c.objects.unlink(obj)
    export.objects.link(obj)
    obj.select_set(False)

    manifest = {
        "format_version": 1,
        "asset": "gun",
        "style": "shared",
        "category": "item",
        "group": "gun",
        "profile": "item",
        "blender": "5.3",
        "source": "generated by tools/common/items/gun.py",
        "mesh_id": "shared/mesh/item/gun",
        "mesh_name": "Zap Pistol",
        "materials": TEXTURES,
    }
    text = bpy.data.texts.new("gokeen.asset.json")
    text.write(json.dumps(manifest, indent=2, sort_keys=True))
    text.use_fake_user = True
    os.makedirs(OUT_DIR, exist_ok=True)
    path = os.path.join(OUT_DIR, "gun.blend")
    bpy.context.preferences.filepaths.save_version = 0
    bpy.ops.wm.save_as_mainfile(filepath=path, compress=True)
    print("saved", path)
    shutil.rmtree(TMP, ignore_errors=True)


main()
