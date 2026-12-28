"""Shared Blender mesh, material and export helpers for asset generators."""
import json
import math
import os
import shutil
import struct
import sys
import tempfile
import zlib
from math import cos, pi, sin, sqrt

import bpy
import bmesh
from mathutils import Matrix, Vector, Euler

import numpy as np

_ARGV = sys.argv
_ARGS = _ARGV[_ARGV.index("--") + 1:] if "--" in _ARGV else []
REPO_ROOT = os.path.abspath(_ARGS[0]) if _ARGS else os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
RAW_ROOT = os.path.join(REPO_ROOT, "assets")
TMP_TEXTURE_DIR = tempfile.mkdtemp(prefix="gokeen_asset_tex_")
TEXTURES = {}


def configure(repo_root, raw_root=None):
    global REPO_ROOT, RAW_ROOT
    REPO_ROOT = os.path.abspath(repo_root)
    RAW_ROOT = raw_root or os.path.join(REPO_ROOT, "assets")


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


def create_actions(asset, rig, clip_specs):
    """Create simple object-space actions for props; characters have their own rig baker."""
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
        for f in range(frames + 1):
            pose = fn(f / float(frames), f, frames)
            for pb in arm.pose.bones:
                pb.rotation_euler = (0, 0, 0)
                pb.location = (0, 0, 0)
                pb.scale = (1, 1, 1)
            for bone_name, tr in pose.items():
                pb = arm.pose.bones.get(bone_name)
                if pb is None:
                    continue
                axes = pb.bone.matrix_local.to_3x3()
                delta = tr["matrix"] if "matrix" in tr else Euler(tr.get("rot", (0, 0, 0))).to_matrix()
                pb.rotation_euler = (axes.transposed() @ delta @ axes).to_euler()
                pb.location = tr.get("loc", (0, 0, 0))
                if "scale" in tr:
                    pb.scale = (tr["scale"],) * 3
            for pb in arm.pose.bones:
                pb.keyframe_insert(data_path="rotation_euler", frame=f)
                pb.keyframe_insert(data_path="location", frame=f)
        action.use_fake_user = True
    arm.animation_data.action = None
    bpy.ops.object.mode_set(mode="OBJECT")
    arm.select_set(False)
