# Generates the canonical Keen .blend asset under ./assets/characters/keen.
# Run with: blender -b --python tools/blender/generate_keen.py -- <repo-root>
import bpy
import bmesh
import json
import math
import os
import runpy
import shutil
import struct
import sys
import tempfile
import zlib
from math import pi, sin, cos, sqrt
from mathutils import Euler, Matrix, Quaternion, Vector

import numpy as np

argv = sys.argv
args = argv[argv.index("--") + 1:] if "--" in argv else []
REPO_ROOT = os.path.abspath(args[0]) if args else os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
RAW_ROOT = os.path.join(REPO_ROOT, "assets", "characters", "keen")
TMP_TEXTURE_DIR = tempfile.mkdtemp(prefix="gokeen_keen_tex_")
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


def value_noise(size, cells, rng):
    grid = rng.random((cells + 1, cells + 1))
    x = np.linspace(0, cells, size, endpoint=False)
    xi = np.floor(x).astype(int)
    xf = x - xi
    xf = xf * xf * (3.0 - 2.0 * xf)
    yi = np.minimum(xi, cells - 1)
    g00 = grid[yi[:, None], yi[None, :]]
    g10 = grid[yi[:, None], np.minimum(xi + 1, cells)[None, :]]
    g01 = grid[np.minimum(yi + 1, cells)[:, None], yi[None, :]]
    g11 = grid[np.minimum(yi + 1, cells)[:, None], np.minimum(xi + 1, cells)[None, :]]
    fx = xf[None, :]
    fy = xf[:, None]
    return (g00 * (1 - fx) + g10 * fx) * (1 - fy) + (g01 * (1 - fx) + g11 * fx) * fy


def fbm(size, seed, base_cells=4, octaves=4):
    rng = np.random.default_rng(seed)
    out = np.zeros((size, size), dtype=np.float64)
    amp = 1.0
    total = 0.0
    cells = base_cells
    for _ in range(octaves):
        out += value_noise(size, cells, rng) * amp
        total += amp
        amp *= 0.5
        cells *= 2
    return out / total


def texture_arrays(kind, size, seed, base_rgb, accent_rgb):
    n1 = fbm(size, seed, 4, 4)
    n2 = fbm(size, seed + 977, 16, 3)
    base = np.array(base_rgb, dtype=np.float64)
    accent = np.array(accent_rgb, dtype=np.float64)
    rgb = np.zeros((size, size, 3), dtype=np.float64)
    if kind == "skin":
        rgb = base * (0.95 + 0.08 * n1[..., None]) + accent * (0.06 * (n2[..., None] - 0.5))
    elif kind == "hair":
        strand = 0.5 + 0.5 * np.sin(np.linspace(0, 2 * pi * 34, size))[None, :]
        mix = np.clip(0.55 * n1 + 0.45 * strand.T, 0, 1)[..., None]
        rgb = base * (1 - mix) + accent * mix
    elif kind == "cloth":
        weave = 0.5 + 0.5 * np.sin(np.linspace(0, 2 * pi * 22, size))[:, None] * 0.35
        mix = np.clip(0.65 * n1 + 0.25 * n2 + 0.10 * weave, 0, 1)[..., None]
        rgb = base * (0.86 + 0.16 * mix) + accent * (0.15 * mix)
    elif kind == "denim":
        twill = 0.5 + 0.5 * np.sin(np.linspace(0, 2 * pi * 38, size)[:, None] + np.linspace(0, 2 * pi * 3, size)[None, :])
        mix = np.clip(0.55 * n1 + 0.25 * n2 + 0.20 * twill, 0, 1)[..., None]
        rgb = base * (0.86 + 0.16 * mix) + accent * (0.14 * mix)
        fade = np.clip((fbm(size, seed + 333, 3, 3) - 0.52) * 1.8, 0, 1)[..., None]
        rgb = rgb * (1 - 0.14 * fade) + np.array([0.42, 0.50, 0.86]) * (0.14 * fade)
    elif kind == "leather":
        mix = np.clip(0.55 * n1 + 0.35 * n2, 0, 1)[..., None]
        rgb = base * (0.78 + 0.32 * mix) + accent * (0.10 * (n2[..., None] - 0.5))
        scuff = np.clip((fbm(size, seed + 77, 8, 2) - 0.68) * 3.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.18 * scuff) + np.array([0.86, 0.82, 0.76]) * (0.18 * scuff)
    elif kind == "helmet":
        mix = np.clip(0.65 * n1 + 0.25 * n2, 0, 1)[..., None]
        rgb = base * (0.88 + 0.18 * mix) + accent * (0.10 * (n2[..., None] - 0.5))
        scuff = np.clip((fbm(size, seed + 191, 10, 2) - 0.74) * 3.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.12 * scuff) + np.array([0.92, 0.88, 0.74]) * (0.12 * scuff)
    else:
        rgb = base[None, None, :] * (0.95 + 0.08 * n1[..., None])
    rgb = np.clip(rgb, 0, 1)
    albedo = np.empty((size, size, 4), dtype=np.uint8)
    albedo[..., :3] = np.clip(rgb * 255.0 + 0.5, 0, 255).astype(np.uint8)
    albedo[..., 3] = 255
    return albedo


def make_material(name, kind, size, base_rgb, accent_rgb, seed, specular=(0.25, 0.25, 0.25), shininess=32.0, emissive=(0, 0, 0)):
    albedo_name = name + "_albedo"
    arr = texture_arrays(kind, size, seed, base_rgb, accent_rgb)
    path = os.path.join(TMP_TEXTURE_DIR, albedo_name + ".png")
    with open(path, "wb") as f:
        f.write(png_bytes(arr))
    img = bpy.data.images.load(path, check_existing=False)
    img.name = albedo_name
    img.pack()
    img.colorspace_settings.name = "sRGB"
    img.filepath_raw = "//textures/" + albedo_name + ".png"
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
    tex.name = albedo_name
    tex.image = img
    nt.links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])
    bsdf.inputs["Metallic"].default_value = 0.0
    bsdf.inputs["Emission Color"].default_value = (emissive[0], emissive[1], emissive[2], 1.0)
    bsdf.inputs["Emission Strength"].default_value = 1.0 if any(emissive) else 0.0
    mat.use_backface_culling = True
    linear = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in base_rgb]
    mat.diffuse_color = (linear[0], linear[1], linear[2], 1.0)
    TEXTURES[name] = {
        "albedo": albedo_name,
        "base_color": [1.0, 1.0, 1.0, 1.0],
        "specular": list(specular),
        "shininess": float(shininess),
        "emissive": list(emissive),
        "alpha_mode": "opaque",
        "double_sided": False,
    }
    return mat


# ---------------------------------------------------------------------------
# Geometry helpers
# ---------------------------------------------------------------------------

def reset_scene(asset):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    TEXTURES.clear()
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
    return scene, export, source


def link_only(obj, collection):
    for c in list(obj.users_collection):
        c.objects.unlink(obj)
    collection.objects.link(obj)


def apply_transform(obj, location=True):
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.transform_apply(location=location, rotation=True, scale=True)
    obj.select_set(False)


def set_material(obj, mat):
    obj.data.materials.clear()
    obj.data.materials.append(mat)


def normalize_weights(weights):
    clean = {k: float(v) for k, v in weights.items() if v > 1e-6}
    if not clean:
        return {}
    items = sorted(clean.items(), key=lambda kv: (-kv[1], kv[0]))[:4]
    total = sum(w for _, w in items)
    return {k: w / total for k, w in items}


def assign_weights(obj, weights):
    for vg in list(obj.vertex_groups):
        obj.vertex_groups.remove(vg)
    for v in obj.data.vertices:
        w = weights(v.co.copy()) if callable(weights) else weights
        w = normalize_weights(w)
        if not w:
            raise RuntimeError("vertex without weights in " + obj.name)
        for group, weight in w.items():
            vg = obj.vertex_groups.get(group) or obj.vertex_groups.new(name=group)
            vg.add([v.index], weight, "REPLACE")


def smooth_shade(obj):
    for poly in obj.data.polygons:
        poly.use_smooth = True


def ensure_uv0(obj):
    mesh = obj.data
    if len(mesh.uv_layers) == 0:
        mesh.uv_layers.new(name="uv0")
    else:
        if mesh.uv_layers[0].name != "uv0":
            mesh.uv_layers[0].name = "uv0"
        while len(mesh.uv_layers) > 1:
            mesh.uv_layers.remove(mesh.uv_layers[-1])


def box_uv(obj):
    ensure_uv0(obj)
    mesh = obj.data
    if len(mesh.vertices) == 0:
        return
    xs = [v.co.x for v in mesh.vertices]
    ys = [v.co.y for v in mesh.vertices]
    zs = [v.co.z for v in mesh.vertices]
    minx, maxx = min(xs), max(xs)
    miny, maxy = min(ys), max(ys)
    minz, maxz = min(zs), max(zs)
    sx, sy, sz = max(1e-6, maxx - minx), max(1e-6, maxy - miny), max(1e-6, maxz - minz)
    uv = mesh.uv_layers[0]
    for poly in mesh.polygons:
        n = poly.normal
        ax, ay, az = abs(n.x), abs(n.y), abs(n.z)
        for li in poly.loop_indices:
            co = mesh.vertices[mesh.loops[li].vertex_index].co
            if az >= ax and az >= ay:
                u, v = (co.x - minx) / sx, (co.y - miny) / sy
            elif ax >= ay:
                u, v = (co.y - miny) / sy, (co.z - minz) / sz
            else:
                u, v = (co.x - minx) / sx, (co.z - minz) / sz
            uv.data[li].uv = (u, v)


def apply_modifier(obj, modifier):
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.ops.object.modifier_apply(modifier=modifier.name)
    obj.select_set(False)


def apply_solidify(obj, thickness):
    mod = obj.modifiers.new("Solidify", "SOLIDIFY")
    mod.thickness = thickness
    mod.offset = -1.0
    mod.use_rim = True
    apply_modifier(obj, mod)


def apply_subsurf(obj, levels=1):
    mod = obj.modifiers.new("Subdivision", "SUBSURF")
    mod.levels = levels
    mod.render_levels = levels
    apply_modifier(obj, mod)


def add_sphere(parts, temp_name, center, radii, mat, weights, segments=24, rings=14, rotation=(0, 0, 0), collection=None):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=segments, ring_count=rings, radius=1.0, location=(0, 0, 0))
    obj = bpy.context.object
    obj.name = temp_name
    obj.scale = radii
    obj.rotation_euler = rotation
    obj.location = center
    apply_transform(obj)
    set_material(obj, mat)
    smooth_shade(obj)
    ensure_uv0(obj)
    if weights is not None:
        assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_box(parts, temp_name, center, size, mat, weights, rotation=(0, 0, 0), bevel=0.008, collection=None, smooth=False):
    bpy.ops.mesh.primitive_cube_add(size=1.0, location=(0, 0, 0))
    obj = bpy.context.object
    obj.name = temp_name
    obj.scale = size
    obj.rotation_euler = rotation
    obj.location = center
    apply_transform(obj)
    if bevel > 0:
        mod = obj.modifiers.new("Bevel", "BEVEL")
        mod.width = bevel
        mod.segments = 3
        mod.limit_method = "ANGLE"
        apply_modifier(obj, mod)
    set_material(obj, mat)
    if smooth:
        smooth_shade(obj)
    ensure_uv0(obj)
    if weights is not None:
        assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_cone(parts, temp_name, p1, p2, r1, r2, mat, weights, vertices=20, collection=None, endcaps=True):
    p1 = Vector(p1)
    p2 = Vector(p2)
    d = p2 - p1
    length = d.length
    if length < 1e-6:
        return None
    bpy.ops.mesh.primitive_cone_add(vertices=vertices, radius1=r1, radius2=r2, depth=length,
                                    end_fill_type="NGON" if endcaps else "NOTHING", location=(0, 0, 0))
    obj = bpy.context.object
    obj.name = temp_name
    obj.rotation_mode = "QUATERNION"
    obj.rotation_quaternion = Vector((0, 0, 1)).rotation_difference(d.normalized())
    obj.location = (p1 + p2) * 0.5
    apply_transform(obj)
    set_material(obj, mat)
    smooth_shade(obj)
    ensure_uv0(obj)
    if weights is not None:
        assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_capsule(parts, temp_name, p1, p2, r1, r2, mat, weights, segments=18, collection=None, caps=True):
    add_cone(parts, temp_name + "_shaft", p1, p2, r1, r2, mat, weights, vertices=segments, collection=collection)
    if caps:
        add_sphere(parts, temp_name + "_cap1", p1, (r1, r1, r1), mat, weights, segments=segments, rings=max(8, segments // 2), collection=collection)
        add_sphere(parts, temp_name + "_cap2", p2, (r2, r2, r2), mat, weights, segments=segments, rings=max(8, segments // 2), collection=collection)


def add_rounded_slab(parts, temp_name, center, half_x, half_y, half_z, mat, weights, exponent=2.8, segments=40, collection=None):
    import math as _m
    levels = [(-1.0, 0.86), (-0.92, 0.96), (-0.55, 1.0), (0.55, 1.0), (0.92, 0.96), (1.0, 0.86)]
    verts = []
    for (zf, s) in levels:
        z = center[2] + half_z * zf
        for i in range(segments):
            ang = 2 * _m.pi * i / segments
            c, sn = _m.cos(ang), _m.sin(ang)
            px = _m.copysign(abs(c) ** (2.0 / exponent), c) * half_x * s
            py = _m.copysign(abs(sn) ** (2.0 / exponent), sn) * half_y * s
            verts.append((center[0] + px, center[1] + py, z))
    faces = []
    for r in range(len(levels) - 1):
        for i in range(segments):
            a = r * segments + i
            b = r * segments + (i + 1) % segments
            c = (r + 1) * segments + (i + 1) % segments
            d = (r + 1) * segments + i
            faces.append((a, b, c, d))
    faces.append(tuple(reversed(range(segments))))
    faces.append(tuple((len(levels) - 1) * segments + i for i in range(segments)))
    mesh = bpy.data.meshes.new(temp_name)
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    obj = bpy.data.objects.new(temp_name, mesh)
    (collection or bpy.context.scene.collection).objects.link(obj)
    uv = mesh.uv_layers.new(name="uv0")
    for poly in mesh.polygons:
        for li in poly.loop_indices:
            co = mesh.vertices[mesh.loops[li].vertex_index].co
            uv.data[li].uv = ((co.x - center[0]) / (2 * half_x) + 0.5, (co.y - center[1]) / (2 * half_y) + 0.5)
    set_material(obj, mat)
    smooth_shade(obj)
    if weights is not None:
        assign_weights(obj, weights)
    parts.append(obj)
    return obj


def add_torus(parts, temp_name, center, major_radius, minor_radius, mat, weights, rotation=(0, 0, 0), scale=(1, 1, 1), collection=None):
    bpy.ops.mesh.primitive_torus_add(major_radius=major_radius, minor_radius=minor_radius, major_segments=28,
                                     minor_segments=10, location=(0, 0, 0))
    obj = bpy.context.object
    obj.name = temp_name
    obj.scale = scale
    obj.rotation_euler = rotation
    obj.location = center
    apply_transform(obj)
    set_material(obj, mat)
    smooth_shade(obj)
    ensure_uv0(obj)
    if weights is not None:
        assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_loft(parts, temp_name, rings, mat, weights, segments=32, cap_bottom=False, cap_top=False,
             solidify=0.0, subsurf=0, collection=None, uv0=True):
    verts = []
    faces = []
    for (z, cx, cy, rx, ry) in rings:
        for i in range(segments):
            a = 2 * pi * i / segments
            verts.append((cx + rx * cos(a), cy + ry * sin(a), z))
    for r in range(len(rings) - 1):
        for i in range(segments):
            a = r * segments + i
            b = r * segments + (i + 1) % segments
            c = (r + 1) * segments + (i + 1) % segments
            d = (r + 1) * segments + i
            faces.append((a, b, c, d))
    if cap_bottom:
        faces.append(tuple(reversed(range(segments))))
    if cap_top:
        faces.append(tuple((len(rings) - 1) * segments + i for i in range(segments)))
    mesh = bpy.data.meshes.new(temp_name)
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    obj = bpy.data.objects.new(temp_name, mesh)
    (collection or bpy.context.scene.collection).objects.link(obj)
    if uv0:
        uv = mesh.uv_layers.new(name="uv0")
        for poly in mesh.polygons:
            for li in poly.loop_indices:
                vi = mesh.loops[li].vertex_index
                ring = min(len(rings) - 1, vi // segments)
                seg = vi % segments
                uv.data[li].uv = (seg / float(segments), ring / float(max(1, len(rings) - 1)))
    set_material(obj, mat)
    smooth_shade(obj)
    if subsurf > 0:
        apply_subsurf(obj, subsurf)
    if solidify > 0:
        apply_solidify(obj, solidify)
    if weights is not None:
        assign_weights(obj, weights)
    parts.append(obj)
    return obj


def add_tube_between(parts, temp_name, p1, p2, r1, r2, mat, weights, segments=20,
                     cap1=False, cap2=False, solidify=0.0, subsurf=0, collection=None):
    p1, p2 = Vector(p1), Vector(p2)
    axis = p2 - p1
    length = axis.length
    if length < 1e-6:
        return None
    yaxis = axis.normalized()
    helper = Vector((1, 0, 0)) if abs(yaxis.x) < 0.8 else Vector((0, 1, 0))
    xaxis = yaxis.cross(helper).normalized()
    zaxis = xaxis.cross(yaxis).normalized()
    rings = []
    steps = 6
    for k in range(steps + 1):
        t = k / float(steps)
        center = p1.lerp(p2, t)
        r = r1 * (1 - t) + r2 * t
        ring = []
        for i in range(segments):
            a = 2 * pi * i / segments
            ring.append(center + xaxis * (cos(a) * r) + zaxis * (sin(a) * r))
        rings.append(ring)
    verts = [v for ring in rings for v in ring]
    faces = []
    for r in range(len(rings) - 1):
        for i in range(segments):
            a = r * segments + i
            b = r * segments + (i + 1) % segments
            c = (r + 1) * segments + (i + 1) % segments
            d = (r + 1) * segments + i
            faces.append((a, b, c, d))
    if cap1:
        faces.append(tuple(reversed(range(segments))))
    if cap2:
        faces.append(tuple((len(rings) - 1) * segments + i for i in range(segments)))
    mesh = bpy.data.meshes.new(temp_name)
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    obj = bpy.data.objects.new(temp_name, mesh)
    (collection or bpy.context.scene.collection).objects.link(obj)
    uv = mesh.uv_layers.new(name="uv0")
    for poly in mesh.polygons:
        for li in poly.loop_indices:
            vi = mesh.loops[li].vertex_index
            ring = min(len(rings) - 1, vi // segments)
            seg = vi % segments
            uv.data[li].uv = (seg / float(segments), ring / float(max(1, len(rings) - 1)))
    set_material(obj, mat)
    smooth_shade(obj)
    if subsurf > 0:
        apply_subsurf(obj, subsurf)
    if solidify > 0:
        apply_solidify(obj, solidify)
    if weights is not None:
        assign_weights(obj, weights)
    parts.append(obj)
    return obj


def add_y_loft(parts, temp_name, sections, mat, weights, segments=28, collection=None):
    verts = []
    faces = []
    for (y, cx, cz, rx, rz) in sections:
        for i in range(segments):
            ang = 2 * pi * i / segments
            verts.append((cx + rx * cos(ang), y, cz + rz * sin(ang)))
    for r in range(len(sections) - 1):
        for i in range(segments):
            a = r * segments + i
            b = r * segments + (i + 1) % segments
            c = (r + 1) * segments + (i + 1) % segments
            d = (r + 1) * segments + i
            faces.append((a, d, c, b))
    faces.append(tuple(reversed(range(segments))))
    faces.append(tuple((len(sections) - 1) * segments + i for i in range(segments)))
    mesh = bpy.data.meshes.new(temp_name)
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    bm = bmesh.new()
    bm.from_mesh(mesh)
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    bm.to_mesh(mesh)
    bm.free()
    obj = bpy.data.objects.new(temp_name, mesh)
    (collection or bpy.context.scene.collection).objects.link(obj)
    uv = mesh.uv_layers.new(name="uv0")
    ys = [s[0] for s in sections]
    ymin, ymax = min(ys), max(ys)
    for poly in mesh.polygons:
        for li in poly.loop_indices:
            vi = mesh.loops[li].vertex_index
            sec = min(len(sections) - 1, vi // segments)
            seg = vi % segments
            uv.data[li].uv = (seg / float(segments), (sections[sec][0] - ymin) / max(1e-6, ymax - ymin))
    set_material(obj, mat)
    smooth_shade(obj)
    if weights is not None:
        assign_weights(obj, weights)
    parts.append(obj)
    return obj


def join_objects(objs, name, root, rig, collection):
    if not objs:
        raise RuntimeError("empty part " + name)
    bpy.ops.object.select_all(action="DESELECT")
    for o in objs:
        o.select_set(True)
    bpy.context.view_layer.objects.active = objs[0]
    if len(objs) > 1:
        bpy.ops.object.join()
    obj = bpy.context.object
    obj.name = name
    obj.data.name = name
    ensure_uv0(obj)
    obj.parent = root
    obj.matrix_parent_inverse = root.matrix_world.inverted()
    if rig is not None:
        mod = obj.modifiers.new("Armature", "ARMATURE")
        mod.object = rig
    link_only(obj, collection)
    obj.select_set(False)
    return obj


def remesh_join(objs, name, root, rig, collection, mat, weights, voxel, smooth_iters, ratio):
    bpy.ops.object.select_all(action="DESELECT")
    for o in objs:
        o.select_set(True)
    bpy.context.view_layer.objects.active = objs[0]
    bpy.ops.object.join()
    obj = bpy.context.object
    obj.name = name
    obj.data.name = name
    bpy.context.view_layer.objects.active = obj
    obj.data.remesh_voxel_size = voxel
    obj.data.remesh_voxel_adaptivity = 0.0
    bpy.ops.object.voxel_remesh()
    if smooth_iters > 0:
        mod = obj.modifiers.new("Smooth", "SMOOTH")
        mod.factor = 0.5
        mod.iterations = smooth_iters
        apply_modifier(obj, mod)
    if ratio < 1.0:
        mod = obj.modifiers.new("Decimate", "DECIMATE")
        mod.ratio = ratio
        apply_modifier(obj, mod)
    obj.data.materials.clear()
    obj.data.materials.append(mat)
    smooth_shade(obj)
    box_uv(obj)
    assign_weights(obj, weights)
    obj.parent = root
    obj.matrix_parent_inverse = root.matrix_world.inverted()
    if rig is not None:
        mod = obj.modifiers.new("Armature", "ARMATURE")
        mod.object = rig
    link_only(obj, collection)
    obj.select_set(False)
    return obj


def make_rig(asset, root, collection, bone_defs):
    arm = bpy.data.armatures.new(asset + "_rig")
    rig = bpy.data.objects.new(asset + "_rig", arm)
    collection.objects.link(rig)
    bpy.context.view_layer.objects.active = rig
    rig.select_set(True)
    bpy.ops.object.mode_set(mode="EDIT")
    eb = arm.edit_bones
    for name, head, tail, parent, deform in bone_defs:
        b = eb.new(name)
        b.head = head
        b.tail = tail
        b.use_deform = deform
        if parent:
            b.parent = eb[parent]
            b.use_connect = False
    for b in eb:
        if b.length > 1e-5:
            b.roll = 0.0
    bpy.ops.object.mode_set(mode="OBJECT")
    rig.select_set(False)
    rig.parent = root
    rig.matrix_parent_inverse = root.matrix_world.inverted()
    return rig


def add_manifest(asset, manifest):
    text = bpy.data.texts.new("gokeen.asset.json")
    text.write(json.dumps(manifest, indent=2, sort_keys=True))
    text.use_fake_user = True


def ground_dodge(arm, asset, frames):
    """Bake floor contact from the skinned shoes, shoulders and helmet."""
    scene = bpy.context.scene
    before = scene.frame_current
    meshes = [o for o in bpy.data.collections[asset + "_export"].objects if o.type == "MESH"]
    root = arm.pose.bones["ROOT"]
    up = root.bone.matrix_local.to_3x3().transposed() @ Vector((0, 0, 1))
    offsets = []
    for frame in range(frames + 1):
        scene.frame_set(frame)
        graph = bpy.context.evaluated_depsgraph_get()
        floor = 10
        for obj in meshes:
            verts = obj.evaluated_get(graph).data.vertices
            coords = np.empty(len(verts) * 3, dtype=np.float32)
            verts.foreach_get("co", coords)
            floor = min(floor, coords[2::3].min())
        offsets.append(-float(floor))
    for frame, lift in enumerate(offsets):
        root.location = up * lift
        root.keyframe_insert(data_path="location", frame=frame)
    scene.frame_set(before)


def create_actions(asset, rig, clip_specs, attention=True):
    sys.path.insert(0, os.path.dirname(__file__))
    import alert
    if attention:
        alert.preview(asset, rig)
    arm = rig
    bpy.context.view_layer.objects.active = arm
    arm.select_set(True)
    bpy.ops.object.mode_set(mode="POSE")
    for pb in arm.pose.bones:
        pb.rotation_mode = "XYZ"
    arm.animation_data_create()
    for clip_name, (frames, loop, fn) in clip_specs.items():
        arm.animation_data.action = None
        for pb in arm.pose.bones:
            pb.rotation_euler = (0, 0, 0)
            pb.location = (0, 0, 0)
            pb.scale = (1, 1, 1)
        action = bpy.data.actions.new(asset + "_" + clip_name)
        arm.animation_data.action = action
        if attention:
            alert.key(arm, clip_name, frames)
        previous = None
        for f in range(frames + 1):
            t = f / float(frames)
            pose = fn(t, f, frames)
            for pb in arm.pose.bones:
                pb.rotation_euler = (0, 0, 0)
                pb.location = (0, 0, 0)
                pb.scale = (0.01,) * 3 if pb.name in PROP_BONES else (1, 1, 1)
            for bone_name, tr in pose.items():
                pb = arm.pose.bones.get(bone_name)
                if pb is None:
                    continue
                # Model-space joint deltas must account for the final rig's bone roll.
                axes = pb.bone.matrix_local.to_3x3()
                delta = tr["matrix"] if "matrix" in tr else Euler(tr.get("rot", (0, 0, 0))).to_matrix()
                pb.rotation_euler = (axes.transposed() @ delta @ axes).to_euler()
                if clip_name.startswith("dodge_") and bone_name == "PelvisC":
                    if previous is not None:
                        pb.rotation_euler.make_compatible(previous)
                    previous = pb.rotation_euler.copy()
                pb.location = tr.get("loc", (0, 0, 0))
                if "scale" in tr:
                    pb.scale = (tr["scale"],) * 3
            for pb in arm.pose.bones:
                pb.keyframe_insert(data_path="rotation_euler", frame=f)
                pb.keyframe_insert(data_path="location", frame=f)
                if pb.name in PROP_BONES or (clip_name == "watch" and pb.name == "HandR"):
                    pb.keyframe_insert(data_path="scale", frame=f)
        if clip_name.startswith("dodge_"):
            ground_dodge(arm, asset, frames)
        action.use_fake_user = True
    arm.animation_data.action = None
    for pb in arm.pose.bones:
        pb.rotation_euler = (0, 0, 0)
        pb.location = (0, 0, 0)
        pb.scale = (0.01,) * 3 if pb.name in PROP_BONES else (1, 1, 1)
    bpy.ops.object.mode_set(mode="OBJECT")
    arm.select_set(False)


def save_blend(asset):
    bpy.context.preferences.filepaths.save_version = 0
    os.makedirs(RAW_ROOT, exist_ok=True)
    path = os.path.join(RAW_ROOT, asset + ".blend")
    bpy.ops.wm.save_as_mainfile(filepath=path, compress=True)
    tris = 0
    verts = 0
    for o in bpy.data.objects:
        if o.type == "MESH":
            o.data.calc_loop_triangles()
            tris += len(o.data.loop_triangles)
            verts += len(o.data.vertices)
    print("saved", path, "objects:", len(bpy.data.objects), "verts:", verts, "tris:", tris)
    return path


# ---------------------------------------------------------------------------
# Proportions / skeleton (Blender: X right, Y back, Z up; faces -Y)
# ~1.60m total height including helmet; feet rest on Z = 0.
# ---------------------------------------------------------------------------

SH_L = (0.165, 0.0, 1.285)
EL_L = (0.228, 0.0, 1.040)
WR_L = (0.252, 0.0, 0.800)
HA_L = (0.255, -0.005, 0.735)
HA_END_L = (0.255, -0.010, 0.665)

SH_R = (-0.165, 0.0, 1.285)
EL_R = (-0.228, 0.0, 1.040)
WR_R = (-0.252, 0.0, 0.800)
HA_R = (-0.255, -0.005, 0.735)
HA_END_R = (-0.255, -0.010, 0.665)

HIP_L = (0.085, 0.0, 0.875)
KNEE_L = (0.092, -0.012, 0.460)
ANK_L = (0.095, 0.0, 0.090)
BALL_L = (0.095, -0.055, 0.070)
TOE_L = (0.095, -0.165, 0.055)

HIP_R = (-0.085, 0.0, 0.875)
KNEE_R = (-0.092, -0.012, 0.460)
ANK_R = (-0.095, 0.0, 0.090)
BALL_R = (-0.095, -0.055, 0.070)
TOE_R = (-0.095, -0.165, 0.055)

BOOK_BONES = ("BookL", "BookR", "Page")
ROOT_PROPS = BOOK_BONES + ("Special",)
PROP_BONES = ROOT_PROPS + ("WatchHand",)
BONES = [
    ("ROOT", (0, 0, 0.0), (0, 0, 0.12), None, False),
    ("PelvisC", (0, 0, 0.89), (0, 0, 1.01), "ROOT", True),
    ("Spine", (0, 0, 1.01), (0, 0, 1.15), "PelvisC", True),
    ("ShoulderC", (0, 0, 1.15), (0, 0, 1.31), "Spine", True),
    ("Neck", (0, 0, 1.31), (0, 0, 1.38), "ShoulderC", True),
    ("Head", (0, 0, 1.38), (0, 0, 1.57), "Neck", True),
    ("EyeL", (.056, -.225, 1.194), (.056, -.25, 1.194), "Head", True),
    ("EyeR", (-.056, -.225, 1.194), (-.056, -.25, 1.194), "Head", True),
    ("ShoulderL", SH_L, EL_L, "ShoulderC", True),
    ("ElbowL", EL_L, WR_L, "ShoulderL", True),
    ("WristL", WR_L, HA_L, "ElbowL", True),
    ("HandL", HA_L, HA_END_L, "WristL", True),
    ("ShoulderR", SH_R, EL_R, "ShoulderC", True),
    ("ElbowR", EL_R, WR_R, "ShoulderR", True),
    ("WristR", WR_R, HA_R, "ElbowR", True),
    ("HandR", HA_R, HA_END_R, "WristR", True),
    ("WatchHand", WR_R, HA_R, "WristR", True),
    ("PelvisL", HIP_L, KNEE_L, "PelvisC", True),
    ("KneeL", KNEE_L, ANK_L, "PelvisL", True),
    ("AnkleL", ANK_L, BALL_L, "KneeL", True),
    ("FootL", BALL_L, TOE_L, "AnkleL", True),
    ("PelvisR", HIP_R, KNEE_R, "PelvisC", True),
    ("KneeR", KNEE_R, ANK_R, "PelvisR", True),
    ("AnkleR", ANK_R, BALL_R, "KneeR", True),
    ("FootR", BALL_R, TOE_R, "AnkleR", True),
    ("Holster", (-.17, 0, .54), (-.17, 0, .4), "PelvisC", True),
    *((name, (0, 0, .7), (0, 0, .8), "ROOT", True) for name in ROOT_PROPS),
]
BONE_BY_NAME = {name: (head, tail) for (name, head, tail, _p, _d) in BONES}


def seg_dist(p, a, b):
    p, a, b = Vector(p), Vector(a), Vector(b)
    ab = b - a
    denom = ab.length_squared
    if denom < 1e-10:
        return (p - a).length
    t = max(0.0, min(1.0, (p - a).dot(ab) / denom))
    return (p - (a + ab * t)).length


def bone_dist(p, name):
    h, t = BONE_BY_NAME[name]
    return seg_dist(p, h, t)


def chain_weights(p, names, power=4.0, floor=0.02):
    return {name: 1.0 / (max(floor, bone_dist(p, name)) ** power) for name in names}


def body_weights(p):
    x, y, z = float(p.x), float(p.y), float(p.z)
    ax = abs(x)
    side = "L" if x >= 0 else "R"
    if z > 1.30:
        if z > 1.37 or (z > 1.32 and y < -0.03):
            return {"Head": 1.0}
        if ax < 0.072 and abs(y) < 0.075:
            t = max(0.0, min(1.0, (z - 1.29) / 0.085))
            return {"Neck": 0.65 * t + 0.25, "ShoulderC": 0.35 * (1 - t), "Head": 0.6 * t}
    arm_names = ["Shoulder" + side, "Elbow" + side, "Wrist" + side, "Hand" + side]
    arm_d = min(bone_dist(p, n) for n in arm_names)
    if z < 0.95:
        if z > 0.55 and arm_d <= 0.062:
            return chain_weights(p, arm_names + ["ShoulderC", "Spine"], 4.0, 0.02)
        return pants_weights(p)
    if z > 0.55 and arm_d <= 0.062:
        return chain_weights(p, arm_names + ["ShoulderC", "Spine"], 4.0, 0.02)
    return chain_weights(p, ["PelvisC", "Spine", "ShoulderC"], 4.0, 0.04)


def torso_weights(p):
    return chain_weights(p, ["PelvisC", "Spine", "ShoulderC", "Neck"], 4.0, 0.045)


def sleeve_weights(side):
    suffix = side.upper()
    return lambda p: chain_weights(p, ["Shoulder" + suffix, "Elbow" + suffix, "ShoulderC"], 4.0, 0.03)


def shirt_weights(p):
    x, z = float(p.x), float(p.z)
    ax = abs(x)
    if z > 1.30 or ax <= 0.158:
        return torso_weights(p)
    suffix = "L" if x >= 0 else "R"
    arm_d = min(bone_dist(p, "Shoulder" + suffix), bone_dist(p, "Elbow" + suffix))
    if arm_d <= 0.068 and z > 1.06:
        return chain_weights(p, ["Shoulder" + suffix, "Elbow" + suffix, "ShoulderC"], 4.0, 0.03)
    return torso_weights(p)


def pants_weights(p):
    x, z = float(p.x), float(p.z)
    ax = abs(x)
    suffix = "L" if x >= 0 else "R"
    if z >= 0.94:
        return chain_weights(p, ["PelvisC", "Spine"], 4.0, 0.055)
    w = chain_weights(p, ["PelvisC", "Pelvis" + suffix, "Knee" + suffix, "Ankle" + suffix], 4.0, 0.028)
    if ax < 0.045 and z > 0.80:
        w["PelvisC"] = w.get("PelvisC", 0.0) + 3.0
    return w


def foot_weights(p):
    suffix = "L" if p.x >= 0 else "R"
    return chain_weights(p, ["Ankle" + suffix, "Foot" + suffix, "Knee" + suffix], 4.0, 0.025)


def hand_weights(side):
    suffix = side.upper()
    return lambda p: chain_weights(p, ["Wrist" + suffix, "Hand" + suffix, "Elbow" + suffix], 4.0, 0.018)


def head_weights(_p):
    return {"Head": 1.0}


# ---------------------------------------------------------------------------
# Body / head / hands / hair / face
# ---------------------------------------------------------------------------

def build_body(asset, export, source, rig, root, skin):
    parts = []
    def sph(name, center, radii, seg=24, rings=14):
        add_sphere(parts, asset + "_tmp_" + name, center, radii, skin, None, segments=seg, rings=rings)
    def cap(name, p1, p2, r1, r2, seg=18):
        add_capsule(parts, asset + "_tmp_" + name, p1, p2, r1, r2, skin, None, segments=seg)
    sph("chest", (0, 0, 1.185), (0.142, 0.086, 0.145), 28, 18)
    sph("ribs", (0, 0, 1.065), (0.118, 0.076, 0.115), 26, 16)
    sph("waist", (0, 0, 0.965), (0.102, 0.070, 0.095), 26, 16)
    sph("pelvis", (0, 0, 0.875), (0.126, 0.084, 0.105), 26, 16)
    cap("neck", (0, 0.0, 1.285), (0, -0.005, 1.40), 0.048, 0.043, 20)
    for side, sx, sh, el, wr in (("l", 1.0, SH_L, EL_L, WR_L), ("r", -1.0, SH_R, EL_R, WR_R)):
        # Anatomical arm: deltoid cap, tapering upper arm/elbow, brachioradialis
        # bulge in the forearm and a narrow oval wrist.
        arm_rings = [
            (0.798, wr[0], 0.0, 0.021, 0.027),
            (0.830, wr[0] - 0.002 * sx, 0.0, 0.023, 0.029),
            (0.900, wr[0] - 0.009 * sx, 0.0, 0.029, 0.034),
            (0.980, wr[0] - 0.018 * sx, 0.0, 0.035, 0.039),
            (1.040, el[0], -0.002, 0.031, 0.034),
            (1.100, el[0] * 0.68 + sh[0] * 0.32, 0.002, 0.032, 0.038),
            (1.180, el[0] * 0.34 + sh[0] * 0.66, 0.001, 0.034, 0.040),
            (1.250, sh[0] + 0.004 * sx, 0.0, 0.035, 0.040),
            (1.292, sh[0] - 0.004 * sx, 0.0, 0.031, 0.033),
        ]
        add_loft(parts, asset + "_tmp_arm_" + side, arm_rings, skin, None, segments=26,
                 cap_bottom=True, cap_top=True, uv0=False)
        sph("deltoid_" + side, (sh[0] - 0.010 * sx, 0.0, sh[2] - 0.034), (0.030, 0.038, 0.035), 20, 12)
    for side, hip, knee, ank in (("l", HIP_L, KNEE_L, ANK_L), ("r", HIP_R, KNEE_R, ANK_R)):
        cap("thigh_" + side, hip, knee, 0.059, 0.047, 20)
        sph("knee_" + side, knee, (0.050, 0.050, 0.052), 18, 10)
        cap("shin_" + side, knee, ank, 0.047, 0.033, 18)
        sph("ankle_" + side, ank, (0.034, 0.038, 0.038), 16, 10)
        x0 = ank[0]
        sph("foot_" + side, (x0, -0.040, 0.036), (0.043, 0.105, 0.032), 18, 10)
    return remesh_join(parts, asset + "_body", root, rig, export, skin, body_weights, 0.0058, 4, 0.50)


def build_head(asset, export, source, rig, root, skin):
    parts = []
    def sph(name, center, radii, seg=32, rings=20):
        add_sphere(parts, asset + "_tmp_" + name, center, radii, skin, None, segments=seg, rings=rings)
    sph("skull", (0, -0.005, 1.455), (0.122, 0.128, 0.140), 36, 24)
    sph("jaw", (0, -0.026, 1.365), (0.076, 0.082, 0.078), 30, 18)
    sph("cheek_l", (0.047, -0.064, 1.405), (0.040, 0.040, 0.036), 22, 14)
    sph("cheek_r", (-0.047, -0.064, 1.405), (0.040, 0.040, 0.036), 22, 14)
    sph("chin", (0, -0.070, 1.328), (0.036, 0.034, 0.028), 20, 12)
    sph("nose_bridge", (0, -0.121, 1.440), (0.013, 0.018, 0.038), 18, 12)
    sph("nose_tip", (0, -0.145, 1.418), (0.018, 0.022, 0.018), 20, 12)
    sph("nostril_l", (0.012, -0.142, 1.404), (0.008, 0.009, 0.007), 12, 8)
    sph("nostril_r", (-0.012, -0.142, 1.404), (0.008, 0.009, 0.007), 12, 8)
    for sx in (1.0, -1.0):
        sph("ear", (0.121 * sx, 0.002, 1.420), (0.018, 0.028, 0.045), 16, 12)
        sph("ear_lobe", (0.119 * sx, -0.004, 1.396), (0.014, 0.019, 0.019), 12, 8)
    sph("neck_top", (0, -0.004, 1.335), (0.054, 0.054, 0.070), 18, 12)
    return remesh_join(parts, asset + "_head", root, rig, export, skin, head_weights, 0.0040, 10, 0.50)


def build_face(asset, export, source, rig, root, mats):
    parts = []
    skin = mats["skin"]
    white = mats["eye_white"]
    iris = mats["iris"]
    pupil = mats["pupil"]
    hair = mats["hair"]
    mouth = mats["mouth"]
    for sx in (1.0, -1.0):
        cx = 0.049 * sx
        add_sphere(parts, asset + "_tmp_eye_white", (cx, -0.120, 1.452), (0.027, 0.018, 0.031), white, head_weights, segments=26, rings=16)
        add_sphere(parts, asset + "_tmp_iris", (cx - 0.002 * sx, -0.135, 1.450), (0.015, 0.008, 0.0175), iris, head_weights, segments=20, rings=12)
        add_sphere(parts, asset + "_tmp_pupil", (cx - 0.002 * sx, -0.141, 1.450), (0.0078, 0.0048, 0.0098), pupil, head_weights, segments=16, rings=10)
        add_sphere(parts, asset + "_tmp_glint", (cx - 0.009 * sx, -0.145, 1.458), (0.0032, 0.0022, 0.0038), white, head_weights, segments=10, rings=6)
        add_sphere(parts, asset + "_tmp_upper_lid", (cx, -0.119, 1.474), (0.030, 0.017, 0.010), skin, head_weights, segments=20, rings=12)
        add_sphere(parts, asset + "_tmp_lower_lid", (cx, -0.120, 1.434), (0.025, 0.012, 0.0052), skin, head_weights, segments=16, rings=8)
        add_capsule(parts, asset + "_tmp_lash", (cx - 0.024 * sx, -0.125, 1.477), (cx + 0.022 * sx, -0.125, 1.482),
                    0.0028, 0.0022, hair, head_weights, segments=8)
        add_capsule(parts, asset + "_tmp_brow", (cx - 0.024 * sx, -0.129, 1.494), (cx + 0.020 * sx, -0.129, 1.501),
                    0.0045, 0.0030, hair, head_weights, segments=10)
        for fx, fz in ((0.022, 1.404), (0.040, 1.392), (0.058, 1.406), (0.072, 1.390), (0.032, 1.378)):
            fy = -0.126 + abs(fx) * 0.23
            add_sphere(parts, asset + "_tmp_freckle", (fx * sx, fy, fz), (0.0027, 0.0019, 0.0027), hair, head_weights, segments=8, rings=6)
    add_sphere(parts, asset + "_tmp_mouth", (0, -0.124, 1.372), (0.018, 0.007, 0.0065), mouth, head_weights, segments=18, rings=10)
    add_capsule(parts, asset + "_tmp_smile_l", (-0.018, -0.123, 1.373), (-0.026, -0.119, 1.379), 0.0036, 0.0028, mouth, head_weights, segments=8)
    add_capsule(parts, asset + "_tmp_smile_r", (0.018, -0.123, 1.373), (0.026, -0.119, 1.379), 0.0036, 0.0028, mouth, head_weights, segments=8)
    add_sphere(parts, asset + "_tmp_lip_lower", (0, -0.127, 1.361), (0.022, 0.006, 0.006), skin, head_weights, segments=14, rings=8)
    return join_objects(parts, asset + "_face", root, rig, export)


def build_hair(asset, export, source, rig, root, hair):
    parts = []
    add_sphere(parts, asset + "_tmp_hair_cap", (0, 0.016, 1.495), (0.114, 0.122, 0.082), hair, head_weights, segments=28, rings=16)
    add_sphere(parts, asset + "_tmp_hair_back", (0, 0.070, 1.435), (0.104, 0.064, 0.102), hair, head_weights, segments=24, rings=14)
    for sx in (1.0, -1.0):
        add_sphere(parts, asset + "_tmp_hair_side", (0.104 * sx, 0.012, 1.432), (0.032, 0.082, 0.082), hair, head_weights, segments=18, rings=12)
        add_sphere(parts, asset + "_tmp_sideburn", (0.108 * sx, -0.052, 1.408), (0.015, 0.032, 0.048), hair, head_weights, segments=14, rings=10)
    # Smooth swept fringe under the helmet rim.
    add_sphere(parts, asset + "_tmp_fringe_base", (0, -0.118, 1.522), (0.105, 0.028, 0.019), hair, head_weights, segments=24, rings=14, rotation=(0.12, 0, 0))
    add_capsule(parts, asset + "_tmp_fringe_a", (0.064, -0.128, 1.520), (-0.012, -0.140, 1.510), 0.015, 0.010, hair, head_weights, segments=14)
    add_capsule(parts, asset + "_tmp_fringe_b", (-0.012, -0.140, 1.510), (-0.082, -0.128, 1.516), 0.010, 0.006, hair, head_weights, segments=12)
    add_capsule(parts, asset + "_tmp_fringe_c", (0.020, -0.134, 1.526), (0.092, -0.100, 1.516), 0.012, 0.006, hair, head_weights, segments=12)
    return remesh_join(parts, asset + "_hair", root, rig, export, hair, head_weights, 0.0045, 4, 0.45)


def build_hand(asset, export, source, rig, root, skin, nail_mat, side):
    parts = []
    nails = []
    sx = 1.0 if side == "l" else -1.0
    ha = HA_L if side == "l" else HA_R
    mat = skin
    def cap(name, p1, p2, r1, r2, segments=12):
        add_capsule(parts, asset + "_tmp_" + side + "_" + name, p1, p2, r1, r2, mat, None, segments=segments)
    def joint(name, center, radius):
        add_sphere(parts, asset + "_tmp_" + side + "_" + name, center, (radius, radius, radius), mat, None, segments=14, rings=10)
    def add_nail(name, center, radii):
        add_sphere(nails, asset + "_tmp_nail_" + side + "_" + name, center, radii, nail_mat, None, segments=14, rings=10)

    # Oval wrist and flattened palm matching the forearm cross-section.
    palm_rings = [
        (0.812, 0.250 * sx, 0.0, 0.020, 0.027),
        (0.790, 0.251 * sx, 0.0, 0.021, 0.028),
        (0.770, 0.253 * sx, -0.004, 0.022, 0.034),
        (0.748, 0.255 * sx, -0.005, 0.023, 0.039),
        (0.728, 0.255 * sx, -0.005, 0.021, 0.037),
        (0.712, 0.254 * sx, -0.005, 0.018, 0.032),
    ]
    add_loft(parts, asset + "_tmp_palm_" + side, palm_rings, mat, None, segments=24,
             cap_bottom=True, cap_top=True, uv0=False)
    if side == "l":
        # Left hand: palm faces the thigh (-X), fingers stack front-to-back
        # along Y and curl slightly toward the palm.
        base_y = [-0.031, -0.010, 0.011, 0.031]
        lengths = [(0.038, 0.026, 0.020), (0.042, 0.029, 0.022), (0.039, 0.027, 0.021), (0.031, 0.021, 0.018)]
        base_z = [0.717, 0.714, 0.717, 0.724]
        tip_y_delta = [-0.003, -0.001, 0.001, 0.003]
        for i in range(4):
            by = base_y[i]
            bz = base_z[i]
            l1, l2, l3 = lengths[i]
            spread = tip_y_delta[i]
            p0 = Vector((0.253, by, bz))
            p1 = Vector((0.248, by + spread * 0.35, bz - l1))
            p2 = Vector((0.243, by + spread * 0.70, bz - l1 - l2))
            p3 = Vector((0.240, by + spread, bz - l1 - l2 - l3))
            r0 = 0.0098 - i * 0.0005
            r1 = 0.0088 - i * 0.0004
            r2 = 0.0080 - i * 0.0004
            r3 = 0.0064 - i * 0.0003
            joint("knuckle_%d" % i, p0, r0 + 0.0010)
            cap("finger_%da" % i, p0, p1, r0, r1)
            joint("pip_%d" % i, p1, r1 + 0.0006)
            cap("finger_%db" % i, p1, p2, r1, r2)
            joint("dip_%d" % i, p2, r2 + 0.0004)
            cap("finger_%dc" % i, p2, p3, r2, r3)
            add_nail("finger_%d" % i, (0.2465, p2.y * 0.35 + p3.y * 0.65, p2.z * 0.35 + p3.z * 0.65),
                     (0.0022, 0.0052, 0.0070))
        # Thenar eminence and articulated thumb on the front of the palm.
        add_sphere(parts, asset + "_tmp_thenar_l", (0.249, -0.024, 0.760), (0.018, 0.022, 0.030), mat, None, segments=18, rings=12)
        tp0 = Vector((0.246, -0.035, 0.762))
        tp1 = Vector((0.240, -0.056, 0.738))
        tp2 = Vector((0.236, -0.070, 0.711))
        joint("thumb_cmc", tp0, 0.015)
        cap("thumb_a", tp0, tp1, 0.0135, 0.0115, 14)
        joint("thumb_mcp", tp1, 0.0118)
        cap("thumb_b", tp1, tp2, 0.0110, 0.0082, 12)
        add_nail("thumb", (0.245, -0.066, 0.720), (0.0024, 0.0056, 0.0080))
    else:
        # Right hand: palm faces inward (+X), fingers wrap the vertical pistol
        # grip and the thumb opposes them from the back side of the grip.
        grip_x, grip_y = ha[0] + 0.012, ha[1] - 0.028
        add_sphere(parts, asset + "_tmp_thenar_r", (ha[0] + 0.010, ha[1] + 0.008, ha[2] + 0.020),
                   (0.018, 0.021, 0.027), mat, None, segments=18, rings=12)
        z_offsets = [-0.029, -0.012, 0.005, 0.021]
        for i in range(4):
            z = ha[2] + z_offsets[i]
            r0 = 0.0098 - i * 0.0005
            r1 = 0.0092 - i * 0.0005
            r2 = 0.0084 - i * 0.0004
            r3 = 0.0068 - i * 0.0004
            if i == 3:
                # Index finger stays extended along the frame above the trigger guard.
                p0 = Vector((ha[0] + 0.006, ha[1] - 0.010, z))
                p1 = Vector((ha[0] + 0.012, ha[1] - 0.040, z + 0.018))
                p2 = Vector((ha[0] + 0.014, ha[1] - 0.072, z + 0.026))
                p3 = Vector((ha[0] + 0.012, ha[1] - 0.102, z + 0.024))
                joint("r_knuckle_%d" % i, p0, r0 + 0.001)
                cap("r_finger_%da" % i, p0, p1, r0, r1)
                joint("r_pip_%d" % i, p1, r1 + 0.0006)
                cap("r_finger_%db" % i, p1, p2, r1, r2)
                joint("r_dip_%d" % i, p2, r2 + 0.0004)
                cap("r_finger_%dc" % i, p2, p3, r2, r3)
                add_nail("r_index", (p3.x - 0.004, p3.y * 0.55 + p2.y * 0.45, p3.z + 0.0055),
                         (0.0022, 0.0050, 0.0070))
            else:
                p0 = Vector((ha[0] + 0.004, ha[1] - 0.010, z))
                p1 = Vector((grip_x + 0.021, grip_y - 0.012, z + 0.003))
                p2 = Vector((grip_x + 0.002, grip_y - 0.030, z + 0.006))
                p3 = Vector((grip_x - 0.017, grip_y - 0.020, z + 0.006))
                joint("r_knuckle_%d" % i, p0, r0 + 0.001)
                cap("r_finger_%da" % i, p0, p1, r0, r1)
                joint("r_pip_%d" % i, p1, r1 + 0.0006)
                cap("r_finger_%db" % i, p1, p2, r1, r2)
                joint("r_dip_%d" % i, p2, r2 + 0.0004)
                cap("r_finger_%dc" % i, p2, p3, r2, r3)
        # Strong-hand thumb lies forward along the frame instead of wrapping the backstrap.
        tp0 = Vector((ha[0] + 0.014, ha[1] + 0.000, ha[2] + 0.022))
        tp1 = Vector((ha[0] + 0.023, ha[1] - 0.028, ha[2] + 0.016))
        tp2 = Vector((ha[0] + 0.027, ha[1] - 0.058, ha[2] + 0.012))
        joint("r_thumb_cmc", tp0, 0.015)
        cap("r_thumb_a", tp0, tp1, 0.013, 0.0115, 14)
        joint("r_thumb_mcp", tp1, 0.0115)
        cap("r_thumb_b", tp1, tp2, 0.011, 0.0082, 12)
        add_nail("r_thumb", (tp1.x + 0.004, tp1.y * 0.4 + tp2.y * 0.6, tp1.z * 0.4 + tp2.z * 0.6 + 0.005),
                 (0.0024, 0.0050, 0.0074))
    obj = remesh_join(parts, asset + "_hand_" + side, root, rig, export, skin, hand_weights(side), 0.0021, 2, 0.72)
    for n in nails:
        assign_weights(n, hand_weights(side))
        link_only(n, export)
        n.parent = root
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    for n in nails:
        n.select_set(True)
    bpy.context.view_layer.objects.active = obj
    if nails:
        bpy.ops.object.join()
    obj = bpy.context.object
    obj.name = asset + "_hand_" + side
    obj.data.name = asset + "_hand_" + side
    ensure_uv0(obj)
    link_only(obj, export)
    obj.select_set(False)
    return obj



# ---------------------------------------------------------------------------
# Clothing, gear, shoes, helmet
# ---------------------------------------------------------------------------

def build_shirt(asset, export, source, rig, root, shirt):
    parts = []
    rings = [
        (0.958, 0.0, 0.0, 0.147, 0.102),
        (0.972, 0.0, 0.0, 0.151, 0.105),
        (1.000, 0.0, 0.0, 0.143, 0.099),
        (1.060, 0.0, 0.0, 0.138, 0.095),
        (1.120, 0.0, 0.0, 0.144, 0.098),
        (1.180, 0.0, 0.0, 0.166, 0.102),
        (1.235, 0.0, 0.0, 0.186, 0.104),
        (1.268, 0.0, 0.0, 0.196, 0.102),
        (1.298, 0.0, 0.0, 0.188, 0.096),
        (1.320, 0.0, 0.0, 0.150, 0.086),
        (1.336, 0.0, 0.0, 0.100, 0.070),
        (1.348, 0.0, 0.0, 0.060, 0.052),
    ]
    add_loft(parts, asset + "_tmp_shirt_torso", rings, shirt, None, segments=32,
             cap_bottom=True, cap_top=True, uv0=False)
    for side, sh, el in (("l", SH_L, EL_L), ("r", SH_R, EL_R)):
        inward = -1.0 if side == "l" else 1.0
        p_top = Vector(sh) + Vector((inward * 0.022, 0.0, -0.026))
        p_cuff = Vector(sh).lerp(Vector(el), 0.46)
        add_cone(parts, asset + "_tmp_shirt_sleeve_" + side, p_top, p_cuff, 0.059, 0.053, shirt, None, vertices=24, endcaps=True)
    return remesh_join(parts, asset + "_shirt", root, rig, export, shirt, shirt_weights, 0.0038, 12, 0.5)


def build_jeans(asset, export, source, rig, root, jeans):
    parts = []
    hips = [
        (0.790, 0.0, 0.0, 0.144, 0.100),
        (0.830, 0.0, 0.0, 0.157, 0.107),
        (0.885, 0.0, 0.0, 0.158, 0.107),
        (0.945, 0.0, 0.0, 0.151, 0.103),
        (0.995, 0.0, 0.0, 0.136, 0.096),
    ]
    add_loft(parts, asset + "_tmp_jeans_hips", hips, jeans, None, segments=30,
             cap_bottom=True, cap_top=True, uv0=False)
    for side, hip, knee, ank in (("l", HIP_L, KNEE_L, ANK_L), ("r", HIP_R, KNEE_R, ANK_R)):
        cx = hip[0]
        leg = [
            (0.100, ank[0], 0.0, 0.064, 0.070),
            (0.180, ank[0], 0.0, 0.059, 0.065),
            (0.320, cx * 1.07, 0.0, 0.063, 0.069),
            (0.470, knee[0], -0.010, 0.068, 0.076),
            (0.620, cx * 1.03, -0.003, 0.076, 0.084),
            (0.760, cx * 1.00, 0.0, 0.084, 0.092),
            (0.855, cx * 0.96, 0.0, 0.080, 0.088),
        ]
        add_loft(parts, asset + "_tmp_jeans_leg_" + side, leg, jeans, None, segments=24,
                 cap_bottom=True, cap_top=True, uv0=False)
    return remesh_join(parts, asset + "_jeans", root, rig, export, jeans, pants_weights, 0.0048, 5, 0.5)


def build_gear(asset, export, source, rig, root, dark, metal):
    parts = []
    # Belt around the waist.
    belt = [
        (0.918, 0.0, 0.0, 0.154, 0.108),
        (0.935, 0.0, 0.0, 0.160, 0.112),
        (0.952, 0.0, 0.0, 0.155, 0.108),
    ]
    gear_weights = lambda p: {"PelvisC": 0.65, "Spine": 0.35} if p.z > 0.94 else {"PelvisC": 0.5, "PelvisL" if p.x >= 0 else "PelvisR": 0.5}
    add_loft(parts, asset + "_tmp_belt", belt, dark, gear_weights, segments=32, subsurf=1, solidify=0.004)
    add_box(parts, asset + "_tmp_buckle", (0, -0.111, 0.939), (0.050, 0.022, 0.038), metal, gear_weights, bevel=0.006, smooth=False)
    add_box(parts, asset + "_tmp_buckle_center", (0, -0.124, 0.939), (0.024, 0.008, 0.020), dark, gear_weights, bevel=0.003)
    for sx in (1.0, -1.0):
        add_box(parts, asset + "_tmp_pouch", (0.116 * sx, -0.079, 0.938), (0.060, 0.048, 0.075), dark, gear_weights,
                rotation=(0, 0, 0.25 * sx), bevel=0.010)
        add_box(parts, asset + "_tmp_pouch_flap", (0.116 * sx, -0.103, 0.962), (0.060, 0.012, 0.026), dark, gear_weights,
                rotation=(0, 0, 0.25 * sx), bevel=0.004)
    # Holster on right thigh with strap.
    add_box(parts, asset + "_tmp_holster", (-0.145, -0.008, 0.735), (0.050, 0.072, 0.155), dark, pants_weights,
            rotation=(0.06, 0.0, 0.10), bevel=0.012)
    add_box(parts, asset + "_tmp_holster_top", (-0.142, -0.010, 0.805), (0.056, 0.078, 0.032), dark, pants_weights,
            rotation=(0.06, 0.0, 0.10), bevel=0.008)
    add_tube_between(parts, asset + "_tmp_holster_strap", (-0.042, -0.004, 0.800), (-0.145, -0.004, 0.790),
                     0.010, 0.010, dark, pants_weights, segments=10, subsurf=1)
    return join_objects(parts, asset + "_gear", root, rig, export)


def build_shoes(asset, export, source, rig, root, red, white):
    red_parts = []
    for side, x0 in (("l", 0.095), ("r", -0.095)):
        sections = [
            (-0.190, x0, 0.063, 0.048, 0.030),
            (-0.165, x0, 0.068, 0.058, 0.039),
            (-0.115, x0, 0.076, 0.064, 0.047),
            (-0.050, x0, 0.089, 0.064, 0.056),
            (0.010, x0, 0.106, 0.061, 0.067),
            (0.052, x0, 0.115, 0.058, 0.064),
            (0.082, x0, 0.110, 0.052, 0.057),
            (0.094, x0, 0.100, 0.044, 0.047),
        ]
        add_y_loft(red_parts, asset + "_tmp_shoe_upper_" + side, sections, red, None, segments=28)
        add_sphere(red_parts, asset + "_tmp_shoe_collar_" + side, (x0, 0.014, 0.130), (0.058, 0.066, 0.052), red, None, segments=22, rings=14)
        add_sphere(red_parts, asset + "_tmp_shoe_tongue_" + side, (x0, -0.032, 0.135), (0.038, 0.058, 0.020), red, None, segments=18, rings=12)
    red_obj = remesh_join(red_parts, asset + "_tmp_red_upper", root, rig, export, red, foot_weights, 0.0036, 3, 0.5)
    parts = [red_obj]
    for side, x0 in (("l", 0.095), ("r", -0.095)):
        add_rounded_slab(parts, asset + "_tmp_sole_" + side, (x0, -0.052, 0.023), 0.077, 0.156, 0.023, white, foot_weights, exponent=3.0, segments=44)
        toe_sections = [
            (-0.200, x0, 0.061, 0.052, 0.033),
            (-0.180, x0, 0.066, 0.064, 0.042),
            (-0.145, x0, 0.071, 0.069, 0.048),
            (-0.120, x0, 0.074, 0.067, 0.047),
        ]
        add_y_loft(parts, asset + "_tmp_toe_cap_" + side, toe_sections, white, foot_weights, segments=28)
        for i, (y, z) in enumerate(((-0.108, 0.126), (-0.078, 0.137), (-0.048, 0.145))):
            add_box(parts, asset + "_tmp_lace_%s%d" % (side, i), (x0, y, z), (0.066, 0.014, 0.008),
                    white, foot_weights, rotation=(0.28, 0, 0), bevel=0.003)
    bpy.ops.object.select_all(action="DESELECT")
    for o in parts:
        o.select_set(True)
    bpy.context.view_layer.objects.active = red_obj
    bpy.ops.object.join()
    obj = bpy.context.object
    obj.name = asset + "_shoes"
    obj.data.name = asset + "_shoes"
    ensure_uv0(obj)
    link_only(obj, export)
    obj.select_set(False)
    return obj


def build_helmet(asset, export, source, rig, root, yellow, white, green, dark):
    parts = []
    center = Vector((0.0, 0.004, 1.458))
    rx, ry, rz = 0.155, 0.172, 0.142
    segs, rings = 48, 30
    verts, faces = [], []
    grid = []
    for r in range(rings + 1):
        theta = pi * r / rings
        row = []
        for s in range(segs):
            phi = 2 * pi * s / segs
            nx = sin(theta) * cos(phi)
            ny = sin(theta) * sin(phi)
            nz = cos(theta)
            row.append((center + Vector((rx * nx, ry * ny, rz * nz)), (nx, ny, nz)))
        grid.append(row)
    for r in range(rings + 1):
        for s in range(segs):
            verts.append(tuple(grid[r][s][0]))
    for r in range(rings):
        for s in range(segs):
            sn = (s + 1) % segs
            ns = [(r, s), (r, sn), (r + 1, sn), (r + 1, s)]
            avg = [sum(grid[rr][ss][1][k] for rr, ss in ns) / 4.0 for k in range(3)]
            nx, ny, nz = avg
            keep = True
            if ny < -0.06 and nz < 0.46:
                ex = nx / 0.68
                ez = (nz + 0.20) / 0.84
                if ex * ex + ez * ez < 1.0:
                    keep = False
            if keep:
                faces.append(tuple(reversed([r * segs + s, r * segs + sn, (r + 1) * segs + sn, (r + 1) * segs + s])))
    mesh = bpy.data.meshes.new(asset + "_tmp_helmet_shell")
    mesh.from_pydata(verts, [], faces)
    mesh.update()
    obj = bpy.data.objects.new(asset + "_tmp_helmet_shell", mesh)
    bpy.context.scene.collection.objects.link(obj)
    uv = mesh.uv_layers.new(name="uv0")
    for poly in mesh.polygons:
        for li in poly.loop_indices:
            co = mesh.vertices[mesh.loops[li].vertex_index].co
            uv.data[li].uv = ((math.atan2(co.x - center.x, co.y - center.y) / (2 * pi) + 0.5) % 1.0, (co.z - 1.31) / 0.29)
    set_material(obj, yellow)
    smooth_shade(obj)
    apply_solidify(obj, 0.007)
    assign_weights(obj, head_weights)
    parts.append(obj)

    def shell_point(x0, phi, offset=0.0035):
        k = sqrt(max(1e-4, 1.0 - (x0 / rx) ** 2))
        p = Vector((x0, center.y + ry * k * sin(phi), center.z + rz * k * cos(phi)))
        n = Vector((x0 / (rx * rx), (p.y - center.y) / (ry * ry), (p.z - center.z) / (rz * rz)))
        if n.length > 1e-8:
            n.normalize()
            p = p + n * offset
        return p

    def add_stripe(xoff, width, mat, start=-1.10, end=1.48):
        sverts, sfaces = [], []
        nseg = 26
        for k in range(nseg + 1):
            phi = start + (end - start) * k / nseg
            a = shell_point(xoff - width * 0.5, phi)
            b = shell_point(xoff + width * 0.5, phi)
            sverts.extend([tuple(a), tuple(b)])
        for k in range(nseg):
            a = 2 * k
            sfaces.append((a, a + 1, a + 3, a + 2))
        sm = bpy.data.meshes.new(asset + "_tmp_stripe")
        sm.from_pydata(sverts, [], sfaces)
        sm.update()
        so = bpy.data.objects.new(asset + "_tmp_stripe", sm)
        bpy.context.scene.collection.objects.link(so)
        uv = sm.uv_layers.new(name="uv0")
        for poly in sm.polygons:
            for li in poly.loop_indices:
                co = sm.vertices[sm.loops[li].vertex_index].co
                uv.data[li].uv = (0.5 + co.x * 3.0, (co.y + 0.16) / 0.32)
        set_material(so, mat)
        smooth_shade(so)
        apply_solidify(so, 0.002)
        assign_weights(so, head_weights)
        parts.append(so)

    add_stripe(0.0, 0.068, white)
    add_stripe(-0.046, 0.018, green)
    add_stripe(0.046, 0.018, green)
    add_stripe(0.0, 0.008, green)
    for sx in (1.0, -1.0):
        add_sphere(parts, asset + "_tmp_ear_hole", (0.153 * sx, 0.008, 1.418), (0.004, 0.029, 0.037), dark, head_weights, segments=20, rings=14)
        add_torus(parts, asset + "_tmp_ear_rim", (0.154 * sx, 0.008, 1.418), 0.030, 0.006, yellow, head_weights,
                  rotation=(0, pi / 2, 0), scale=(1.0, 1.0, 1.25))
        add_sphere(parts, asset + "_tmp_bolt", (0.137 * sx, -0.080, 1.482), (0.011, 0.011, 0.011), white, head_weights, segments=12, rings=8)

    def add_star(center_pos, normal, size, mat):
        n = Vector(normal).normalized()
        helper = Vector((0, 0, 1)) if abs(n.z) < 0.8 else Vector((0, 1, 0))
        u = n.cross(helper).normalized()
        v = n.cross(u).normalized()
        c = Vector(center_pos)
        sverts = [tuple(c + n * 0.004)]
        for i in range(16):
            ang = 2 * pi * i / 16
            r = size if i % 2 == 0 else size * 0.36
            sverts.append(tuple(c + n * 0.004 + u * (cos(ang) * r) + v * (sin(ang) * r)))
        sfaces = [(0, 1 + i, 1 + (i + 1) % 16) for i in range(16)]
        sm = bpy.data.meshes.new(asset + "_tmp_star")
        sm.from_pydata(sverts, [], sfaces)
        sm.update()
        so = bpy.data.objects.new(asset + "_tmp_star", sm)
        bpy.context.scene.collection.objects.link(so)
        ensure_uv0(so)
        set_material(so, mat)
        assign_weights(so, head_weights)
        parts.append(so)

    add_star((0.150, -0.028, 1.484), (1.0, -0.05, 0.12), 0.034, dark)
    add_star((0.148, 0.020, 1.435), (1.0, 0.0, 0.0), 0.018, dark)
    add_star((-0.150, -0.010, 1.484), (-1.0, -0.04, 0.10), 0.027, dark)
    # Green football face guard / mouth protection attached to both sides of the shell.
    for sx in (1.0, -1.0):
        add_sphere(parts, asset + "_tmp_guard_anchor", (0.115 * sx, -0.012, 1.363), (0.016, 0.022, 0.024),
                   green, head_weights, segments=14, rings=10)
        add_capsule(parts, asset + "_tmp_guard_upper_strut", (0.113 * sx, -0.014, 1.367),
                    (0.066 * sx, -0.158, 1.368), 0.0068, 0.0062, green, head_weights, segments=10)
        add_capsule(parts, asset + "_tmp_guard_lower_strut", (0.112 * sx, -0.010, 1.348),
                    (0.056 * sx, -0.146, 1.318), 0.0062, 0.0058, green, head_weights, segments=10)
        add_capsule(parts, asset + "_tmp_guard_side_link", (0.064 * sx, -0.156, 1.366),
                    (0.055 * sx, -0.144, 1.318), 0.0055, 0.0055, green, head_weights, segments=10)
    add_capsule(parts, asset + "_tmp_guard_mouth_bar", (-0.066, -0.160, 1.368), (0.066, -0.160, 1.368),
                0.0065, 0.0065, green, head_weights, segments=10)
    add_capsule(parts, asset + "_tmp_guard_chin_bar", (-0.056, -0.148, 1.318), (0.056, -0.148, 1.318),
                0.0060, 0.0060, green, head_weights, segments=10)
    return join_objects(parts, asset + "_helmet", root, rig, export)


def build_watch(asset, export, source, rig, root, dark, metal, screen):
    parts = []
    band_w = {"ElbowL": 1.0}
    cx, z = WR_L[0], WR_L[2] + 0.018
    add_torus(parts, asset + "_tmp_watch_band", (cx, 0.0, z), 0.031, 0.006, dark, band_w, rotation=(0, 0, 0), scale=(1.0, 1.05, 0.8))
    add_box(parts, asset + "_tmp_watch_body", (cx + 0.034, 0.0, z + 0.006), (0.030, 0.032, 0.050), dark, band_w, bevel=0.006)
    add_box(parts, asset + "_tmp_watch_screen", (cx + 0.050, 0.0, z + 0.014), (0.004, 0.020, 0.024), screen, band_w, bevel=0.002)
    add_box(parts, asset + "_tmp_watch_button", (cx + 0.034, 0.0, z + 0.034), (0.016, 0.016, 0.006), metal, band_w, bevel=0.002)
    add_capsule(parts, asset + "_tmp_watch_antenna", (cx + 0.032, 0.014, z + 0.034),
                (cx + 0.030, 0.020, z + 0.060), 0.0035, 0.0025, metal, band_w, segments=8)
    return join_objects(parts, asset + "_watch", root, rig, export)


# ---------------------------------------------------------------------------
# Clips
# ---------------------------------------------------------------------------


def wave(t, phase=0.0, cycles=1.0):
    return sin(2 * pi * cycles * t + phase)


def keen_pose(kind, rig=None):
    def fn(t, f, frames):
        p = {}
        if kind == "alert":
            pop = sin(pi * t) ** .5
            p["Head"] = {"rot": (-.19 * pop, 0, .13 * wave(t))}
            p["Spine"] = {"rot": (-.09 * pop, 0, 0)}
            p["ShoulderL"] = {"rot": (-.35 * pop, -.42 * pop, 0)}
            p["ElbowL"] = {"rot": (-.65 * pop, 0, 0)}
        elif kind in ("walk", "run"):
            cycles = 2 if kind == "run" else 1
            stride = 1.22 if kind == "run" else 1.0
            s = wave(t, 0, cycles)
            c = wave(t, pi / 2, cycles)
            p["PelvisC"] = {
                "loc": (0, 0, 0.012 * stride * abs(c)),
                "rot": (0.02, 0.02 * s, 0),
            }
            p["Spine"] = {"rot": (0.03, 0, 0.02 * s)}
            p["ShoulderC"] = {"rot": (0.02, 0, 0.04 * s)}
            p["ShoulderL"] = {"rot": (0.46 * stride * s, 0, 0)}
            p["ElbowL"] = {"rot": (-0.25 * max(0.0, s), 0, 0)}
            p["ShoulderR"] = {"rot": (-0.22 * stride * s, 0, 0)}
            p["ElbowR"] = {"rot": (-0.10, 0, 0)}
            p["PelvisL"] = {"rot": (-0.48 * stride * s, 0, 0)}
            p["PelvisR"] = {"rot": (0.48 * stride * s, 0, 0)}
            p["KneeL"] = {"rot": (0.28 * max(0.0, -s), 0, 0)}
            p["KneeR"] = {"rot": (0.28 * max(0.0, s), 0, 0)}
            p["Head"] = {"rot": (-0.025 * s, 0, 0)}
        elif kind == "idle":
            s = wave(t)
            p["PelvisC"] = {"loc": (0, 0, 0.004 * s), "rot": (0.01 * s, 0, 0)}
            p["Spine"] = {"rot": (-0.008 * s, 0, 0.008 * s)}
            p["ShoulderL"] = {"rot": (0.035 * s, 0, 0)}
            p["ShoulderR"] = {"rot": (-0.035 * s, 0, 0)}
            p["Head"] = {"rot": (0.015 * wave(t, pi / 2), 0, 0.018 * s)}
        elif kind == "land":
            # Absorb impact in the first two frames, then unfold on planted feet.
            phase = min(t / .25, (1 - t) / .75)
            tuck = phase * phase * (3 - 2 * phase)
            p["PelvisC"] = {"loc": (0, -0.049 * tuck * tuck, 0), "rot": (0.10 * tuck, 0, 0)}
            for side in ("L", "R"):
                p["Pelvis" + side] = {"rot": (-0.50 * tuck, 0, 0)}
                p["Knee" + side] = {"rot": (0.80 * tuck, 0, 0)}
                p["Ankle" + side] = {"rot": (-0.40 * tuck, 0, 0)}
            p["Spine"] = {"rot": (0.08 * tuck, 0, 0)}
            p["ShoulderL"] = {"rot": (-0.38 * tuck, 0, 0)}
            p["ElbowL"] = {"rot": (-0.25 * tuck, 0, 0)}
            p["ShoulderR"] = {"rot": (-0.28 * tuck, 0, -0.14 * tuck)}
            p["Head"] = {"rot": (-0.06 * tuck, 0, 0)}
        elif kind in ("aim", "attack", "hurt"):
            kick = sin(pi * min(1.0, t * 2.0)) if kind == "attack" else 0
            breath = 0.012 * wave(t) if kind == "aim" else 0
            p["Spine"] = {"rot": (0.06 + breath - 0.06 * kick, 0, 0)}
            p["ShoulderR"] = {"rot": (-1.25 - 0.12 * kick, 0, 0)}
            p["ElbowR"] = {"rot": (-0.39 - 0.14 * kick, 0, 0)}
            p["HandR"] = {"rot": (0.14 * kick, 0, 0)}
            p["Head"] = {"rot": (-0.06 - breath + 0.05 * kick, 0, 0)}
            if kind == "hurt":
                # Snap into guard, hold through impact, then return to aim.
                ramp = min(1, t / .29, (1 - t) / .5)
                guard = ramp * ramp * (3 - 2 * ramp)
                spine = .06 - .33 * guard
                twist = .48 * guard
                p["Spine"] = {"rot": (spine, 0, 0)}
                p["ShoulderC"] = {"rot": (0, 0, twist)}
                p["Head"] = {"rot": (-.06 + .39 * guard, 0, -.60 * guard)}
                p["ShoulderL"] = {"rot": (-.34 * guard, 0, .20 * guard)}
                p["ElbowL"] = {"rot": (-.38 * guard, 0, 0)}
                # Solve the raised guard from the wrist target so the
                # forearm holds about 80 degrees above horizontal.
                if rig is not None:
                    bones = rig.data.bones
                    chest = Euler((.06 - .33, 0, 0)).to_matrix() @ Matrix.Rotation(.48, 3, "Z")
                    pivot = bones["Spine"].head_local
                    shoulder = pivot + chest @ (bones["ShoulderR"].head_local - pivot)
                    target = Vector((-.07, -.20, 1.06))
                    ray = target - shoulder
                    a, b = bones["ShoulderR"], bones["ElbowR"]
                    distance = max(abs(a.length - b.length) + .0001, min(ray.length, a.length + b.length - .0001))
                    axis = ray.normalized()
                    along = (a.length ** 2 - b.length ** 2 + distance ** 2) / (2 * distance)
                    pole = Vector((.4, -1, 0))
                    normal = (pole - axis * pole.dot(axis)).normalized()
                    joint = axis * along + normal * sqrt(max(0, a.length ** 2 - along ** 2))
                    q1 = (a.tail_local - a.head_local).rotation_difference(joint)
                    q2 = (b.tail_local - b.head_local).rotation_difference(axis * distance - joint)
                    upper_goal = chest.transposed() @ q1.to_matrix()
                    lower_goal = q1.inverted() @ q2
                    upper = Euler((-1.25, 0, 0)).to_matrix().to_quaternion().slerp(upper_goal.to_quaternion(), guard).to_matrix()
                    lower = Euler((-.39, 0, 0)).to_matrix().to_quaternion().slerp(lower_goal, guard).to_matrix()
                    p["ShoulderR"] = {"matrix": upper}
                    p["ElbowR"] = {"matrix": lower}
                # Roll the pistol outboard to clear the helmet brim.
                p["WristR"] = {"rot": (0, 0, -1.38 * guard)}
        elif kind == "jump":
            # Physics supplies the arc. Bend in the forward plane and
            # extend both legs before contact, with the free arm in front.
            tuck = sin(pi * t) ** 2
            p["PelvisC"] = {"rot": (0.08 * tuck, 0, 0)}
            for side in ("L", "R"):
                p["Pelvis" + side] = {"rot": (-0.69 * tuck, 0, 0)}
                p["Knee" + side] = {"rot": (1.38 * tuck, 0, 0)}
                p["Ankle" + side] = {"rot": (-0.77 * tuck, 0, 0)}
            p["ShoulderL"] = {"rot": (-0.47 * tuck, 0, 0)}
            p["ElbowL"] = {"rot": (-0.48 * tuck, 0, 0)}
            p["ShoulderR"] = {"rot": (-0.18 * tuck, 0, 0)}
            p["Head"] = {"rot": (-0.08 * tuck, 0, 0)}
        elif kind in ("die", "dead"):
            fall = t * t if kind == "die" else 1.0
            p["ROOT"] = {
                "loc": (0, 0.235 * fall, 0),
                "rot": (-pi / 2 * fall, 0, 0),
            }
            p["Spine"] = {"rot": (0.04 * fall, 0, 0)}
            p["ShoulderL"] = {"rot": (0.25 * fall, -0.42 * fall, 0)}
            p["ShoulderR"] = {"rot": (0.24 * fall, 0.50 * fall, 0)}
            p["PelvisL"] = {"rot": (-0.16 * fall, 0, 0)}
            p["PelvisR"] = {"rot": (-0.22 * fall, 0, 0)}
            p["KneeL"] = {"rot": (0.38 * fall, 0, 0)}
            p["KneeR"] = {"rot": (0.22 * fall, 0, 0)}
            p["Head"] = {"rot": (0.30 * fall, 0, 0.22 * fall)}
        return p

    return fn


# ---------------------------------------------------------------------------
# Assembly
# ---------------------------------------------------------------------------


def make_palette(asset):
    palette = {
        "skin": (
            ("skin", 256, (0.975, 0.800, 0.690), (0.92, 0.68, 0.56)),
            (0.22, 0.22, 0.22),
            32.0,
        ),
        "hair": (
            ("hair", 256, (0.58, 0.28, 0.09), (0.82, 0.46, 0.16)),
            (0.12, 0.12, 0.12),
            20.0,
        ),
        "shirt": (
            ("cloth", 256, (0.82, 0.10, 0.60), (0.96, 0.26, 0.72)),
            (0.18, 0.18, 0.18),
            24.0,
        ),
        "jeans": (
            ("denim", 256, (0.24, 0.30, 0.68), (0.14, 0.16, 0.46)),
            (0.16, 0.16, 0.18),
            20.0,
        ),
        "shoe_red": (
            ("leather", 256, (0.82, 0.08, 0.08), (0.56, 0.03, 0.04)),
            (0.35, 0.35, 0.35),
            52.0,
        ),
        "shoe_white": (
            ("flat", 128, (0.92, 0.90, 0.82), (0.78, 0.75, 0.68)),
            (0.28, 0.28, 0.28),
            36.0,
        ),
        "helmet_yellow": (
            ("helmet", 256, (0.98, 0.78, 0.03), (0.74, 0.48, 0.01)),
            (0.42, 0.42, 0.38),
            84.0,
        ),
        "helmet_white": (
            ("helmet", 128, (0.94, 0.94, 0.89), (0.80, 0.80, 0.74)),
            (0.4, 0.4, 0.38),
            70.0,
        ),
        "helmet_green": (
            ("cloth", 128, (0.05, 0.62, 0.14), (0.02, 0.40, 0.09)),
            (0.28, 0.28, 0.28),
            50.0,
        ),
        "eye_white": (
            ("flat", 64, (0.97, 0.97, 0.95), (0.85, 0.85, 0.85)),
            (0.55, 0.55, 0.55),
            92.0,
        ),
        "iris": (
            ("flat", 64, (0.16, 0.42, 0.86), (0.08, 0.22, 0.56)),
            (0.5, 0.5, 0.5),
            85.0,
        ),
        "pupil": (
            ("flat", 64, (0.015, 0.015, 0.025), (0.01, 0.01, 0.01)),
            (0.4, 0.4, 0.4),
            70.0,
        ),
        "mouth": (
            ("flat", 64, (0.42, 0.12, 0.14), (0.30, 0.08, 0.10)),
            (0.2, 0.2, 0.2),
            30.0,
        ),
        "gear_dark": (
            ("leather", 128, (0.18, 0.18, 0.20), (0.10, 0.10, 0.12)),
            (0.32, 0.32, 0.32),
            42.0,
        ),
        "gear_metal": (
            ("flat", 64, (0.62, 0.64, 0.68), (0.42, 0.44, 0.48)),
            (0.7, 0.7, 0.72),
            90.0,
        ),
    }
    mats = {}
    for i, (key, (spec, specular, shininess)) in enumerate(palette.items()):
        kind, size, base_rgb, accent_rgb = spec
        # Preserve the remaining texture seeds after retiring the separate nail mesh.
        seed = 2000 + (i if i == 0 else i + 1) * 101
        mats[key] = make_material(
            asset + "_" + key,
            kind,
            size,
            base_rgb,
            accent_rgb,
            seed,
            specular,
            shininess,
        )
    return mats


def prop_pose(rig, state):
    """Solve arms and legs against the reading and riding props."""
    bones = rig.data.bones

    def ease(t):
        x = max(0, min(1, t))
        return x * x * (3 - 2 * x)

    def pose(t, frame, frames):
        reading = state == "think"
        u = 1 if reading else t if state == "sit" else 1 - t
        sit = ease((u - .08) / .64)
        draw = ease((u - .53) / .32)
        opening = ease((u - .72) / .28)
        breath = sin(4 * pi * t) if reading else 0
        scan = sin(6 * pi * t) if reading else 0
        turn = ease((t - .70) / .17) if reading and t < .95 else 0
        p = {}
        drop = .451 * sit
        p["PelvisC"] = {"loc": (0, -drop, 0)}
        p["Holster"] = {"rot": (1.51 * sit, 0, 0), "loc": (0, -.109 * sit, 0)}
        lean = .06 + .20 * sin(pi * sit) + .008 * breath
        p["Spine"] = {"rot": (lean, 0, 0)}
        p["Head"] = {"rot": (.28 * sit - .06 + .02 * breath, 0, .085 * scan)}

        def bend(upper, lower, start, end, pole, parent, weight=1, twist=0):
            # Two-link solve in model axes. The pole steers knees forward
            # and elbows down, with fixed bone lengths throughout the fold.
            a, b = bones[upper], bones[lower]
            ray = end - start
            distance = max(abs(a.length - b.length) + .0001, min(ray.length, a.length + b.length - .0001))
            axis = ray.normalized()
            along = (a.length ** 2 - b.length ** 2 + distance ** 2) / (2 * distance)
            normal = (pole - axis * pole.dot(axis)).normalized()
            joint = axis * along + normal * sqrt(max(0, a.length ** 2 - along ** 2))
            q1 = (a.tail_local - a.head_local).rotation_difference(joint)
            lower_dir = axis * distance - joint
            q2 = (b.tail_local - b.head_local).rotation_difference(lower_dir)
            if twist != 0:
                q2 = Quaternion(lower_dir.normalized(), twist) @ q2
            p[upper] = {"matrix": Quaternion().slerp(parent.inverted() @ q1, weight).to_matrix()}
            p[lower] = {"matrix": Quaternion().slerp(q1.inverted() @ q2, weight).to_matrix()}
            return q2

        if state == "watch":
            lift = .009 * sin(4*pi*t)
            tap = max(0, -cos(2*pi*t)) ** 12
            p = {"Head": {"rot": (.45 + 2*lift + .05*tap, 0, .12 + .04*sin(2*pi*t))},
                 "HandR": {"scale": .001}, "WatchHand": {"scale": 1}}
            for side, sign in (("L", 1), ("R", -1)):
                p["Eye"+side] = {"rot": (.53+.05*tap, 0, -.26*sign)}
                shoulder = bones["Shoulder"+side].head_local
                wrist = Vector((.025, -.265, .795+lift) if sign > 0 else
                               (-.075, -.285, .905+lift-.015*tap))
                arm = bend("Shoulder"+side, "Elbow"+side, shoulder, wrist,
                           Vector((sign, .2, -1)), Quaternion(),
                           twist=1.10 if sign > 0 else 0)
                if sign > 0:
                    # Let the watch hand hang below the forearm instead of
                    # curling stock-still over the screen.
                    drop = Vector((-.60, .15, -.78)).normalized()
                    hand = Vector((0, 0, -1)).rotation_difference(drop)
                    p["WristL"] = {"matrix": (arm.inverted() @ hand).to_matrix()}
                else:
                    aim = Vector((.095, -.240, .875+lift))
                    hand = Vector((0, 0, -1)).rotation_difference((aim - wrist).normalized())
                    p["WristR"] = {"matrix": (arm.inverted() @ hand).to_matrix()}
            return p

        if state.startswith("special"):
            # The tip remains at the origin. Compress the spring and bend
            # the knees around the shaft without adding root motion.
            squash = sin(pi*t) if state == "special_land" else cos(pi*t)**2
            stretch = .105 if state == "special_jump" else .065
            lift = .15 - stretch*squash
            p = {"PelvisC": {"loc": (0, lift, 0)},
                 "Special": {"loc": (0, -.21, .24), "scale": 1},
                 "Head": {"rot": (-.11*squash, 0, 0)}}
            for side, sign in (("L", 1), ("R", -1)):
                offset = Vector((0, 0, lift))
                hip = bones["Pelvis" + side].head_local + offset
                ankle = Vector((.158*sign, -.105, bones["Ankle"+side].head_local.z+.26))
                leg = bend("Pelvis"+side, "Knee"+side, hip, ankle,
                           Vector((sign*.65, -1, 0)), Quaternion())
                p["Ankle"+side] = {"matrix": leg.inverted().to_matrix()}
                shoulder = bones["Shoulder"+side].head_local + offset
                wrist = Vector((.184*sign, -.16, .89))
                arm = bend("Shoulder"+side, "Elbow"+side, shoulder, wrist,
                           Vector((sign*.65, .25, -1)), Quaternion())
                hand = Quaternion((1, 0, 0), -pi/2)
                p["Wrist"+side] = {"matrix": (arm.inverted() @ hand).to_matrix()}
            return p

        for side, sign in (("L", 1), ("R", -1)):
            hip = bones["Pelvis" + side].head_local - Vector((0, 0, drop))
            foot = bones["Ankle" + side].head_local
            # Slide both heels forward as the hips lower. Keep the soles
            # level and the knees slightly bent above the seated hips.
            target = Vector((.15 * sign, -.381, foot.z))
            ankle = foot.lerp(target, sit)
            leg = bend("Pelvis" + side, "Knee" + side, hip, ankle,
                       Vector((sign * .12, -1, sit)), Quaternion())
            shoe = Quaternion((0, 0, 1), sign * .10 * sit)
            p["Ankle" + side] = {"matrix": (leg.inverted() @ shoe).to_matrix()}

            chest = Quaternion((1, 0, 0), lean)
            spine = bones["Spine"].head_local
            shoulder = spine + chest @ (bones["Shoulder" + side].head_local - spine)
            shoulder.z -= drop
            reach = ease((u - .23) / .47)
            # Sweep around the raised knees before reaching into the lap.
            width = .116 + .11 * opening + .19 * sin(pi * reach)
            wrist = Vector((sign * width, -.26, .431 + .006 * breath))
            arm = bend("Shoulder" + side, "Elbow" + side, shoulder, wrist,
                       Vector((sign * .48, .1, -1)), chest, reach)
            hand = Quaternion((1, 0, 0), -1.79)
            p["Wrist" + side] = {"matrix": Quaternion().slerp(arm.inverted() @ hand, reach).to_matrix()}

        # A closed book emerges from the lap and opens toward the reader.
        # The turning leaf is hidden inside the page block as the loop resets.
        angle = 1.48 - 1.18 * opening
        for name, yaw in (("BookL", angle), ("BookR", -angle),
                          ("Page", angle + (pi - 2 * angle) * turn)):
            scale = .01 + .99 * draw
            if name == "Page":
                fade = min(ease((t - .66) / .05), ease((.92 - t) / .05))
                scale = .01 + (scale - .01) * fade if reading else .01
            p[name] = {
                "matrix": Matrix.Rotation(-.23, 3, "X") @ Matrix.Rotation(yaw, 3, "Z"),
                "loc": (0, -.209 * draw + .006 * breath, .421 * draw),
                "scale": scale,
            }
        return p

    return pose


def dodge_pose(axis, sign):
    """Tuck around a moving pivot; the session supplies horizontal travel."""
    def pose(t, frame, frames):
        tuck = min(1, 4*t, 4*(1-t))
        tuck = tuck*tuck*(3-2*tuck)
        angle = sign * 2*pi * (t - sin(2*pi*t)/(2*pi))
        turn = Matrix.Rotation(angle, 3, axis)
        pivot = Vector((0, -.125, .17)) * tuck
        offset = pivot - turn @ pivot
        p = {
            "PelvisC": {"matrix": turn, "loc": (offset.x, offset.z, -offset.y)},
            "Spine": {"rot": (.48*tuck, 0, 0)},
            "ShoulderC": {"rot": (.30*tuck, 0, .13*sign*tuck)},
            "Head": {"rot": (.38*tuck, 0, -.16*sign*tuck)},
        }
        for side, s in (("L", 1), ("R", -1)):
            p["Pelvis"+side] = {"rot": ((-1.42+.12*s*sign)*tuck, -.13*s*tuck, 0)}
            p["Knee"+side] = {"rot": (2.18*tuck, 0, 0)}
            p["Ankle"+side] = {"rot": (-.58*tuck, 0, 0)}
            p["Shoulder"+side] = {"rot": (-1.12*tuck, .15*s*tuck, -.18*s*tuck)}
            p["Elbow"+side] = {"rot": (-1.68*tuck, .25*s*tuck, 0)}
        return p
    return pose


def build_keen(asset):
    scene, export, source = reset_scene(asset)
    make_palette(asset)
    root = bpy.data.objects.new(asset + "_root", None)
    export.objects.link(root)
    root.empty_display_size = 0.15
    rig = make_rig(asset, root, export, list(BONES))
    print("building", asset)

    clips = {
        "idle": (48, True, keen_pose("idle")),
        "sit": (36, False, prop_pose(rig, "sit")),
        "alert": (18, False, keen_pose("alert")),
        "think": (150, True, prop_pose(rig, "think")),
        "watch": (120, True, prop_pose(rig, "watch")),
        "stand": (18, False, prop_pose(rig, "stand")),
        "special": (22, True, prop_pose(rig, "special")),
        "special_jump": (38, False, prop_pose(rig, "special_jump")),
        "special_land": (8, False, prop_pose(rig, "special_land")),
        # Bake one contact sample per 120 Hz gameplay tick. The gallery
        # plays these at the native 30 fps for slow-motion inspection.
        "dodge_forward": (48, False, dodge_pose("X", 1)),
        "dodge_backward": (48, False, dodge_pose("X", -1)),
        "dodge_left": (48, False, dodge_pose("Y", 1)),
        "dodge_right": (48, False, dodge_pose("Y", -1)),
        "walk": (20, True, keen_pose("walk")),
        "run": (16, True, keen_pose("run")),
        "aim": (36, True, keen_pose("aim")),
        "attack": (12, False, keen_pose("attack")),
        "jump": (22, False, keen_pose("jump")),
        "land": (8, False, keen_pose("land")),
        "hurt": (14, False, keen_pose("hurt", rig)),
        "die": (30, False, keen_pose("die")),
        "dead": (24, True, keen_pose("dead")),
    }
    clip_manifest = {
        name: {"loop": loop, "id": "shared/clip/character/keen_" + name, "name": name}
        for name, (_, loop, _) in clips.items()
    }
    manifest = {
        "format_version": 1,
        "asset": asset,
        "style": "shared",
        "category": "character",
        "group": "keen",
        "profile": "character",
        "blender": "5.3",
        "source": "generated by tools/blender/generate_keen.py",
        "metadata": {
            "character": "keen",
            "height_m": "1.60",
            "palette_reference": "commanderkeen",
            "generator": "tools/blender/generate_keen.py",
        },
        "mesh_id": "shared/mesh/character/keen_skinned",
        "mesh_name": "Keen",
        "skeleton_id": "shared/skeleton/character/keen",
        "rig": {
            "body": "PelvisC",
            "head": "Head",
            "legs": [
                {"hip": "PelvisL", "knee": "KneeL", "end": "AnkleL", "foot": "FootL", "side": 1},
                {"hip": "PelvisR", "knee": "KneeR", "end": "AnkleR", "foot": "FootR", "side": -1},
            ],
            "arms": [
                {"upper": "ShoulderL", "lower": "ElbowL", "hand": "HandL", "side": 1},
                {"upper": "ShoulderR", "lower": "ElbowR", "hand": "HandR", "side": -1},
            ],
        },
        "clips": clip_manifest,
        "materials": TEXTURES,
    }
    # Share the pickup's geometry but bind it at riding scale, like the book.
    sys.modules["generate_keen"] = sys.modules[__name__]
    sys.path.insert(0, os.path.dirname(__file__))
    import generate_items
    model = generate_items.Model(asset + "_pogo")
    generate_items.pogostick(model)
    prop = join_objects(model.parts, asset + "_pogo", root, rig, export)
    prop.data.transform(Matrix.Translation((0, 0, .7)))
    assign_weights(prop, {"Special": 1})
    add_manifest(asset, manifest)
    runpy.run_path(os.path.join(os.path.dirname(__file__), "keen_model.py"))
    create_actions(asset, rig, clips)
    return save_blend(asset)


def main():
    build_keen("keen_skinned")
    shutil.rmtree(TMP_TEXTURE_DIR, ignore_errors=True)


if __name__ == "__main__":
    main()
