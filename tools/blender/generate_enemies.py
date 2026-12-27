# Generates the raw enemy .blend assets under ./assets/enemies.
# Run with: blender -b --python tools/blender/generate_enemies.py -- <repo-root>
import bpy
import bmesh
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
RAW_ROOT = os.path.join(REPO_ROOT, "assets", "enemies")

# ---------------------------------------------------------------------------
# Procedural packed textures
# ---------------------------------------------------------------------------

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


def smoothstep(t):
    return t * t * (3.0 - 2.0 * t)


def value_noise(size, cells, seed):
    rng = np.random.default_rng(seed)
    grid = rng.random((cells + 1, cells + 1))
    x = np.linspace(0, cells, size, endpoint=False)
    xi = np.floor(x).astype(int)
    xf = smoothstep(x - xi)
    g00 = grid[xi[:, None], xi[None, :]]
    # rows correspond to y; columns to x
    y = x
    yi = xi
    yf = xf
    g00 = grid[yi[:, None], xi[None, :]]
    g10 = grid[yi[:, None], np.minimum(xi + 1, cells)[None, :]]
    g01 = grid[np.minimum(yi + 1, cells)[:, None], xi[None, :]]
    g11 = grid[np.minimum(yi + 1, cells)[:, None], np.minimum(xi + 1, cells)[None, :]]
    fx = xf[None, :]
    fy = yf[:, None]
    return (g00 * (1 - fx) + g10 * fx) * (1 - fy) + (g01 * (1 - fx) + g11 * fx) * fy


def fbm(size, seed, base_cells=4, octaves=5, gain=0.5):
    out = np.zeros((size, size), dtype=np.float64)
    amp = 1.0
    total = 0.0
    cells = base_cells
    for i in range(octaves):
        out += value_noise(size, cells, seed + i * 131) * amp
        total += amp
        amp *= gain
        cells *= 2
    return out / total


def radial(size):
    c = np.linspace(-1, 1, size)
    x, y = np.meshgrid(c, c)
    return x, y, np.sqrt(x * x + y * y)


def texture_for(kind, size, seed):
    """Returns (albedo RGBA uint8, surface RGBA uint8)."""
    rng = np.random.default_rng(seed)
    n1 = fbm(size, seed, 3, 5)
    n2 = fbm(size, seed + 701, 7, 4)
    fine = fbm(size, seed + 1409, 32, 3)
    height = n1.copy()
    rough = np.full((size, size), 0.6, dtype=np.float64)
    metal = np.zeros((size, size), dtype=np.float64)
    rgb = np.zeros((size, size, 3), dtype=np.float64)

    if kind == "skin_green":
        base = np.array([0.18, 0.44, 0.09])
        dark = np.array([0.05, 0.17, 0.035])
        light = np.array([0.52, 0.72, 0.20])
        t = np.clip((n1 - 0.28) * 1.5, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        spots = np.clip((n2 - 0.60) * 5.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.55 * spots) + light * 0.55 * spots
        rgb *= (0.72 + 0.55 * fine)[..., None]
        rough = 0.38 + 0.20 * n2 + 0.10 * fine
        height = n1 * 0.8 + n2 * 0.45 + fine * 0.28 - spots[..., 0] * 0.35
    elif kind == "skin_olive":
        base = np.array([0.16, 0.31, 0.08])
        dark = np.array([0.04, 0.10, 0.025])
        light = np.array([0.36, 0.50, 0.14])
        t = np.clip((n1 - 0.30) * 1.6, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        warts = np.clip((n2 - 0.63) * 6.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.5 * warts) + light * 0.5 * warts
        rgb *= (0.66 + 0.56 * fine)[..., None]
        rough = 0.48 + 0.28 * n2 + 0.08 * fine
        height = n1 * 0.7 + n2 * 0.55 + fine * 0.38 - warts[..., 0] * 0.4
    elif kind == "skin_blue":
        base = np.array([0.095, 0.27, 0.55])
        dark = np.array([0.035, 0.10, 0.26])
        light = np.array([0.28, 0.52, 0.78])
        t = np.clip((n1 - 0.25) * 1.6, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        mott = np.clip((n2 - 0.58) * 4.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.35 * mott) + light * 0.35 * mott
        rgb *= (0.74 + 0.46 * fine)[..., None]
        rough = 0.34 + 0.20 * n2 + 0.08 * fine
        height = n1 * 0.7 + n2 * 0.3 + fine * 0.25
    elif kind in ("uniform_navy", "gear_teal"):
        if kind == "uniform_navy":
            base = np.array([0.035, 0.055, 0.13])
            light = np.array([0.11, 0.16, 0.31])
            rough_base, metal_v = 0.82, 0.03
        else:
            base = np.array([0.035, 0.27, 0.31])
            light = np.array([0.16, 0.55, 0.56])
            rough_base, metal_v = 0.38, 0.25
        weave = 0.5 + 0.5 * np.sin(np.linspace(0, 2 * pi * size / 6, size))[:, None] * np.sin(np.linspace(0, 2 * pi * size / 6, size))[None, :]
        rgb = base[None, None, :] * (0.72 + 0.45 * n1[..., None] + 0.18 * n2[..., None])
        rgb = rgb * (1 - 0.15 * weave[..., None]) + light * 0.20 * weave[..., None]
        rgb *= (0.86 + 0.18 * fine)[..., None]
        rough = rough_base - 0.08 * n1 + 0.04 * fine
        metal = np.full((size, size), metal_v) + 0.05 * n2
        height = n1 * 0.5 + n2 * 0.35 + weave * 0.35 + fine * 0.25
    elif kind == "weapon_metal":
        base = np.array([0.11, 0.125, 0.15])
        light = np.array([0.34, 0.37, 0.42])
        scratches = np.abs(fbm(size, seed + 55, 20, 2) - 0.5)
        rgb = base[None, None, :] * (0.7 + 0.5 * n1[..., None]) + light * 0.25 * (1 - scratches[..., None] * 3)
        rough = 0.27 + 0.17 * n2 + 0.30 * (1 - scratches) * 0.15
        metal = np.full((size, size), 0.82) + 0.1 * n1
        height = n1 * 0.25 + n2 * 0.15 + scratches * 0.3
    elif kind in ("eye_cream", "eye_yellow"):
        base = np.array([0.88, 0.86, 0.76]) if kind == "eye_cream" else np.array([0.90, 0.78, 0.26])
        veins = fbm(size, seed + 330, 5, 4)
        vein_mask = np.clip((veins - 0.58) * 5.0, 0, 1)
        red = np.array([0.55, 0.10, 0.06])
        rgb = base[None, None, :] * (0.88 + 0.18 * n2[..., None])
        rgb = rgb * (1 - 0.35 * vein_mask[..., None]) + red * 0.35 * vein_mask[..., None]
        rough = 0.12 + 0.08 * n2
        height = veins * 0.3 + fine * 0.1
    elif kind in ("iris_amber", "iris_red"):
        x, y, r = radial(size)
        ang = np.arctan2(y, x)
        fibers = 0.5 + 0.5 * np.sin(ang * 34 + 4 * np.sin(r * 9))
        if kind == "iris_amber":
            outer = np.array([0.95, 0.43, 0.05])
            inner = np.array([0.55, 0.72, 0.12])
        else:
            outer = np.array([0.82, 0.16, 0.04])
            inner = np.array([0.98, 0.55, 0.08])
        mix = np.clip(r, 0, 1)[..., None]
        rgb = inner * (1 - mix) + outer * mix
        rgb *= (0.72 + 0.4 * fibers)[..., None]
        pupil = np.clip((r - 0.23) * 18, 0, 1)[..., None]
        rgb = np.array([0.015, 0.012, 0.01]) * (1 - pupil) + rgb * pupil
        limbal = np.clip((r - 0.82) * 5, 0, 1)[..., None]
        rgb = rgb * (1 - 0.65 * limbal) + np.array([0.04, 0.03, 0.02]) * 0.65 * limbal
        rough = 0.16 + 0.06 * fibers
        height = 0.4 + 0.15 * fibers * pupil[..., 0] + 0.45 * pupil[..., 0]
    elif kind in ("mouth_maroon", "mouth_gum"):
        base = np.array([0.20, 0.025, 0.035]) if kind == "mouth_maroon" else np.array([0.42, 0.055, 0.075])
        rgb = base[None, None, :] * (0.65 + 0.65 * n1[..., None]) + np.array([0.15, 0.02, 0.03]) * n2[..., None]
        rgb *= (0.82 + 0.28 * fine)[..., None]
        rough = 0.22 + 0.16 * n2
        height = n1 * 0.5 + n2 * 0.5 + fine * 0.2
    elif kind == "yorp_green":
        # The original Yorp is bright, clean lime green with a smooth body.
        base = np.array([0.20, 0.72, 0.17])
        dark = np.array([0.12, 0.52, 0.10])
        light = np.array([0.40, 0.86, 0.24])
        t = np.clip((n1 - 0.35) * 1.3 + 0.5, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        rgb = rgb * (0.88 + 0.22 * n2[..., None]) + light * 0.08 * fine[..., None]
        rough = 0.36 + 0.12 * n2 + 0.05 * fine
        height = n1 * 0.25 + n2 * 0.10 + fine * 0.05
    elif kind == "garg_green":
        # The original Garg is a deep saturated green with a heavy smooth hide.
        base = np.array([0.055, 0.38, 0.065])
        dark = np.array([0.018, 0.19, 0.03])
        light = np.array([0.13, 0.56, 0.10])
        t = np.clip((n1 - 0.32) * 1.5 + 0.5, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        rgb = rgb * (0.86 + 0.24 * n2[..., None]) + light * 0.10 * fine[..., None]
        rough = 0.44 + 0.16 * n2 + 0.06 * fine
        height = n1 * 0.40 + n2 * 0.18 + fine * 0.08
    elif kind == "eye_white":
        base = np.array([0.95, 0.95, 0.93])
        veins = fbm(size, seed + 333, 5, 4)
        vein_mask = np.clip((veins - 0.66) * 5.0, 0, 1)
        red = np.array([0.62, 0.08, 0.06])
        rgb = base[None, None, :] * (0.92 + 0.10 * n2[..., None])
        rgb = rgb * (1 - 0.22 * vein_mask[..., None]) + red * 0.22 * vein_mask[..., None]
        rough = 0.10 + 0.06 * n2
        height = veins * 0.18 + fine * 0.05
    elif kind == "pupil_black":
        rgb = np.full((size, size, 3), 0.004) + n1[..., None] * 0.006
        rough = np.full((size, size), 0.08) + 0.04 * n2
        height = np.full((size, size), 0.5)
    elif kind == "mouth_black":
        rgb = np.full((size, size, 3), 0.012) + np.array([0.012, 0.004, 0.004]) * n1[..., None]
        rough = 0.30 + 0.12 * n2
        height = n1 * 0.25 + fine * 0.08
    elif kind == "mouth_inner":
        base = np.array([0.16, 0.018, 0.028])
        deep = np.array([0.055, 0.008, 0.012])
        t = np.clip((n1 - 0.25) * 1.7, 0, 1)[..., None]
        rgb = deep * (1 - t) + base * t
        rgb *= (0.82 + 0.28 * fine)[..., None]
        rough = 0.24 + 0.12 * n2
        height = n1 * 0.5 + n2 * 0.35 + fine * 0.2
    elif kind == "gums_pink":
        base = np.array([0.62, 0.10, 0.16])
        dark = np.array([0.34, 0.04, 0.08])
        t = np.clip((n1 - 0.25) * 1.5, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        rgb *= (0.82 + 0.26 * fine)[..., None]
        rough = 0.30 + 0.14 * n2
        height = n1 * 0.7 + n2 * 0.5 + fine * 0.25
    elif kind == "tongue_red":
        base = np.array([0.72, 0.16, 0.22])
        dark = np.array([0.40, 0.055, 0.10])
        t = np.clip((n1 - 0.25) * 1.45, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        pores = np.clip((n2 - 0.60) * 4.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.30 * pores) + np.array([0.25, 0.03, 0.06]) * 0.30 * pores
        rgb *= (0.84 + 0.25 * fine)[..., None]
        rough = 0.18 + 0.10 * n2
        height = n1 * 0.5 + n2 * 0.25 + fine * 0.25 - pores[..., 0] * 0.2
    elif kind == "teeth_ivory":
        base = np.array([0.86, 0.80, 0.62])
        dark = np.array([0.55, 0.46, 0.28])
        t = np.clip((n1 - 0.28) * 1.5, 0, 1)[..., None]
        rgb = dark * (1 - t) + base * t
        stain = np.clip((n2 - 0.56) * 4.0, 0, 1)[..., None]
        rgb = rgb * (1 - 0.28 * stain) + np.array([0.46, 0.27, 0.12]) * 0.28 * stain
        rgb *= (0.90 + 0.16 * fine)[..., None]
        rough = 0.22 + 0.14 * n2
        height = n1 * 0.35 + n2 * 0.2 + fine * 0.12
    else:
        rgb = np.full((size, size, 3), 0.5)
        height = n1

    # Slight edge darkening / pore breakup for believable large-scale variation.
    rgb = np.clip(rgb, 0, 1)
    albedo = np.empty((size, size, 4), dtype=np.uint8)
    albedo[..., :3] = np.clip(rgb * 255.0 + 0.5, 0, 255).astype(np.uint8)
    albedo[..., 3] = 255

    gy, gx = np.gradient(height)
    strength = 5.5 if kind in ("skin_green", "skin_olive", "skin_blue") else 3.2
    nx = -gx * strength
    ny = -gy * strength
    nz = np.ones_like(nx)
    ln = np.sqrt(nx * nx + ny * ny + nz * nz)
    nx /= ln
    ny /= ln
    nz /= ln
    surface = np.empty((size, size, 4), dtype=np.uint8)
    surface[..., 0] = np.clip((nx * 0.5 + 0.5) * 255.0 + 0.5, 0, 255).astype(np.uint8)
    surface[..., 1] = np.clip((ny * 0.5 + 0.5) * 255.0 + 0.5, 0, 255).astype(np.uint8)
    surface[..., 2] = np.clip(np.clip(rough, 0.05, 0.98) * 255.0 + 0.5, 0, 255).astype(np.uint8)
    surface[..., 3] = np.clip(np.clip(metal, 0.0, 1.0) * 255.0 + 0.5, 0, 255).astype(np.uint8)
    return albedo, surface


TEXTURES = {}
TMP_TEXTURE_DIR = tempfile.mkdtemp(prefix="gokeen_blend_tex_")


def make_material(name, kind, size=512, specular=(0.25, 0.25, 0.25), shininess=32.0,
                  emissive=(0.0, 0.0, 0.0), double_sided=False):
    albedo_name = name + "_albedo"
    surface_name = name + "_surface"
    albedo_arr, surface_arr = texture_for(kind, size, abs(hash(name)) % 100000)
    paths = {}
    for image_name, arr, colorspace in (
        (albedo_name, albedo_arr, "sRGB"),
        (surface_name, surface_arr, "Non-Color"),
    ):
        path = os.path.join(TMP_TEXTURE_DIR, image_name + ".png")
        with open(path, "wb") as f:
            f.write(png_bytes(arr))
        img = bpy.data.images.load(path, check_existing=False)
        img.name = image_name
        img.pack()
        img.colorspace_settings.name = colorspace
        img.filepath_raw = "//textures/" + image_name + ".png"
        img.use_fake_user = True
        paths[image_name] = img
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
    albedo_node = nt.nodes.new("ShaderNodeTexImage")
    albedo_node.name = albedo_name
    albedo_node.label = albedo_name
    albedo_node.image = paths[albedo_name]
    nt.links.new(albedo_node.outputs["Color"], bsdf.inputs["Base Color"])
    surface_node = nt.nodes.new("ShaderNodeTexImage")
    surface_node.name = surface_name
    surface_node.label = surface_name
    surface_node.image = paths[surface_name]
    sep = nt.nodes.new("ShaderNodeSeparateColor")
    sep.name = name + "_surface_split"
    nt.links.new(surface_node.outputs["Color"], sep.inputs["Color"])
    # Preview roughness only; the runtime reads the packed surface channels.
    nt.links.new(sep.outputs["Blue"], bsdf.inputs["Roughness"])
    bsdf.inputs["Metallic"].default_value = 0.0
    bsdf.inputs["Emission Color"].default_value = (emissive[0], emissive[1], emissive[2], 1.0)
    bsdf.inputs["Emission Strength"].default_value = 1.0 if any(emissive) else 0.0
    mat.use_backface_culling = not double_sided
    img = paths[albedo_name]
    meta = {
        "albedo": albedo_name,
        "surface": surface_name,
        "base_color": [1.0, 1.0, 1.0, 1.0],
        "specular": list(specular),
        "shininess": float(shininess),
        "emissive": list(emissive),
        "alpha_mode": "opaque",
        "double_sided": bool(double_sided),
    }
    TEXTURES[name] = meta
    return mat


# ---------------------------------------------------------------------------
# Blender helpers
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


def add_material(obj, mat):
    obj.data.materials.clear()
    obj.data.materials.append(mat)


def normalize_weights(weights):
    clean = {k: float(v) for k, v in weights.items() if v > 1e-6}
    if not clean:
        return {}
    # Keep at most four strongest influences and normalize.
    items = sorted(clean.items(), key=lambda kv: (-kv[1], kv[0]))[:4]
    total = sum(w for _, w in items)
    return {k: w / total for k, w in items}


def assign_weights(obj, weights):
    for v in obj.data.vertices:
        w = weights(v.co.copy()) if callable(weights) else weights
        w = normalize_weights(w)
        for group, weight in w.items():
            vg = obj.vertex_groups.get(group) or obj.vertex_groups.new(name=group)
            vg.add([v.index], weight, "REPLACE")


def smooth_shade(obj):
    for poly in obj.data.polygons:
        poly.use_smooth = True


def add_sphere(parts, temp_name, center, radii, mat, weights, segments=32, rings=20,
               rotation=(0, 0, 0), local_deform=None, subsurf=0, collection=None):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=segments, ring_count=rings, radius=1.0, location=(0, 0, 0))
    obj = bpy.context.object
    obj.name = temp_name
    if local_deform is not None:
        for v in obj.data.vertices:
            local_deform(v.co)
    obj.scale = radii
    obj.rotation_euler = rotation
    obj.location = center
    apply_transform(obj)
    if subsurf > 0:
        mod = obj.modifiers.new("Subsurf", "SUBSURF")
        mod.levels = subsurf
        mod.render_levels = subsurf
        bpy.context.view_layer.objects.active = obj
        bpy.ops.object.modifier_apply(modifier=mod.name)
    add_material(obj, mat)
    smooth_shade(obj)
    assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_cone(parts, temp_name, p1, p2, r1, r2, mat, weights, vertices=20, collection=None, smooth=True):
    p1 = Vector(p1)
    p2 = Vector(p2)
    d = p2 - p1
    length = d.length
    if length < 1e-6:
        return None
    bpy.ops.mesh.primitive_cone_add(vertices=vertices, radius1=r1, radius2=r2, depth=length, location=(0, 0, 0))
    obj = bpy.context.object
    obj.name = temp_name
    obj.rotation_mode = "QUATERNION"
    obj.rotation_quaternion = Vector((0, 0, 1)).rotation_difference(d.normalized())
    obj.location = (p1 + p2) * 0.5
    apply_transform(obj)
    add_material(obj, mat)
    if smooth:
        smooth_shade(obj)
    assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_box(parts, temp_name, center, size, mat, weights, rotation=(0, 0, 0), bevel=0.012, collection=None, smooth=False):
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
        bpy.context.view_layer.objects.active = obj
        bpy.ops.object.modifier_apply(modifier=mod.name)
    add_material(obj, mat)
    if smooth:
        smooth_shade(obj)
    assign_weights(obj, weights)
    if collection is not None:
        link_only(obj, collection)
    parts.append(obj)
    return obj


def add_polygon(parts, temp_name, vertices, faces, mat, weights, collection=None):
    """Flat/smooth patch with a simple planar UV map in 0..1."""
    mesh = bpy.data.meshes.new(temp_name)
    mesh.from_pydata(vertices, [], faces)
    mesh.update()
    obj = bpy.data.objects.new(temp_name, mesh)
    if collection is not None:
        collection.objects.link(obj)
    uv = mesh.uv_layers.new(name="UVMap")
    xs = [v[0] for v in vertices]
    zs = [v[2] for v in vertices]
    minx, maxx = min(xs), max(xs)
    minz, maxz = min(zs), max(zs)
    for poly in mesh.polygons:
        for li in poly.loop_indices:
            vi = mesh.loops[li].vertex_index
            uv.data[li].uv = ((vertices[vi][0] - minx) / max(1e-6, maxx - minx),
                               (vertices[vi][2] - minz) / max(1e-6, maxz - minz))
    add_material(obj, mat)
    smooth_shade(obj)
    assign_weights(obj, weights)
    parts.append(obj)
    return obj


def add_capsule(parts, temp_name, p1, p2, r1, r2, mat, weights, segments=20, collection=None, endcaps=True):
    add_cone(parts, temp_name + "_shaft", p1, p2, r1, r2, mat, weights, vertices=segments, collection=collection)
    if endcaps:
        add_sphere(parts, temp_name + "_cap1", p1, (r1, r1, r1), mat, weights,
                   segments=segments, rings=max(10, segments // 2), collection=collection)
        add_sphere(parts, temp_name + "_cap2", p2, (r2, r2, r2), mat, weights,
                   segments=segments, rings=max(10, segments // 2), collection=collection)


def join_part(objs, name, root, rig, collection):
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
    if len(obj.data.uv_layers) == 0:
        obj.data.uv_layers.new(name="uv0")
    else:
        obj.data.uv_layers[0].name = "uv0"
        # Joining should keep one UV map; extra maps would be uv1.
        while len(obj.data.uv_layers) > 1:
            obj.data.uv_layers.remove(obj.data.uv_layers[-1])
    # All primitives in a part share the same material, so the joined active
    # object already has exactly one material slot.
    obj.parent = root
    obj.matrix_parent_inverse = root.matrix_world.inverted()
    mod = obj.modifiers.new("Armature", "ARMATURE")
    mod.object = rig
    link_only(obj, collection)
    bpy.ops.object.select_all(action="DESELECT")
    return obj


def make_rig(asset, root, collection, bone_defs):
    arm = bpy.data.armatures.new(asset + "_rig")
    rig = bpy.data.objects.new(asset + "_rig", arm)
    collection.objects.link(rig)
    bpy.context.view_layer.objects.active = rig
    rig.select_set(True)
    bpy.ops.object.mode_set(mode="EDIT")
    eb = arm.edit_bones
    for name, head, tail, parent in bone_defs:
        b = eb.new(name)
        b.head = head
        b.tail = tail
        b.use_deform = True
        if parent:
            b.parent = eb[parent]
            b.use_connect = False
    bpy.ops.object.mode_set(mode="OBJECT")
    rig.select_set(False)
    rig.parent = root
    return rig


def add_manifest(asset, rig_manifest, clips, materials, style="shared"):
    data = {
        "format_version": 1,
        "asset": asset,
        "style": style,
        "category": "enemy",
        "group": asset,
        "blender": "5.3",
        "rig": rig_manifest,
        "clips": clips,
        "materials": materials,
    }
    text = bpy.data.texts.new("gokeen.asset.json")
    text.write(json.dumps(data, indent=2, sort_keys=True))
    text.use_fake_user = True


def create_actions(asset, rig, clip_specs):
    """clip_specs: dict clip -> (frame_count, loop, pose_fn(local_t, frame, N, bones)->dict bone->{'rot':(x,y,z),'loc':(x,y,z)})"""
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
            t = f / float(frames)
            pose = fn(t, f, frames) if fn else {}
            for pb in arm.pose.bones:
                pb.rotation_euler = (0, 0, 0)
                pb.location = (0, 0, 0)
            for bone_name, tr in pose.items():
                pb = arm.pose.bones.get(bone_name)
                if pb is None:
                    continue
                pb.rotation_euler = tr.get("rot", (0, 0, 0))
                pb.location = tr.get("loc", (0, 0, 0))
            for pb in arm.pose.bones:
                pb.keyframe_insert(data_path="rotation_euler", frame=f)
                pb.keyframe_insert(data_path="location", frame=f)
        action.use_fake_user = True
    arm.animation_data.action = None
    for pb in arm.pose.bones:
        pb.rotation_euler = (0, 0, 0)
        pb.location = (0, 0, 0)
        pb.scale = (1, 1, 1)
    bpy.ops.object.mode_set(mode="OBJECT")
    arm.select_set(False)


def save_blend(asset):
    out_dir = os.path.join(RAW_ROOT, asset)
    os.makedirs(out_dir, exist_ok=True)
    path = os.path.join(out_dir, asset + ".blend")
    bpy.ops.wm.save_as_mainfile(filepath=path, compress=True)
    print("saved", path, "objects:", len(bpy.data.objects), "tris:", sum(len(o.data.loop_triangles) for o in bpy.data.objects if o.type == "MESH"))
    return path


def wave(t, phase=0.0, cycles=1.0):
    return sin(2 * pi * cycles * t + phase)


# ---------------------------------------------------------------------------
# Yorp
# ---------------------------------------------------------------------------

def build_yorp():
    asset = "yorp"
    scene, export, source = reset_scene(asset)
    root = bpy.data.objects.new("yorp_root", None)
    export.objects.link(root)
    skin = make_material("yorp_skin", "yorp_green", 1024, (0.34, 0.42, 0.24), 58)
    eye = make_material("yorp_eye", "eye_white", 512, (0.42, 0.42, 0.42), 104)
    pupil = make_material("yorp_pupil", "pupil_black", 256, (0.25, 0.25, 0.25), 90)
    mouth = make_material("yorp_mouth", "mouth_inner", 512, (0.20, 0.20, 0.20), 40)
    tongue = make_material("yorp_tongue", "tongue_red", 512, (0.34, 0.34, 0.34), 60)
    teeth = make_material("yorp_teeth", "teeth_ivory", 512, (0.44, 0.44, 0.40), 72)

    bones = [
        ("root", (0, 0, 0), (0, 0, 0.14), None),
        ("pelvis", (0, 0, 0.30), (0, 0, 0.60), "root"),
        ("neck_01", (0, -0.005, 0.73), (0, -0.018, 0.93), "pelvis"),
        ("neck_02", (0, -0.018, 0.93), (0, -0.032, 1.10), "neck_01"),
        ("head", (0, -0.032, 1.10), (0, -0.038, 1.27), "neck_02"),
        ("eye", (0, -0.175, 1.215), (0, -0.34, 1.215), "head"),
        ("leg_l_01", (0.14, 0, 0.27), (0.17, -0.02, 0.16), "pelvis"),
        ("leg_l_02", (0.17, -0.02, 0.16), (0.18, -0.04, 0.065), "leg_l_01"),
        ("leg_l_03", (0.18, -0.04, 0.065), (0.18, -0.17, 0.045), "leg_l_02"),
        ("leg_r_01", (-0.14, 0, 0.27), (-0.17, -0.02, 0.16), "pelvis"),
        ("leg_r_02", (-0.17, -0.02, 0.16), (-0.18, -0.04, 0.065), "leg_r_01"),
        ("leg_r_03", (-0.18, -0.04, 0.065), (-0.18, -0.17, 0.045), "leg_r_02"),
    ]
    rig = make_rig(asset, root, export, bones)

    # Fuller, slightly squatter pear body with tapered shoulders, matching the
    # original Yorp proportions instead of a tall symmetric egg.
    def yorp_body(co):
        z = co.z
        top = max(z, 0.0)
        bottom = max(-z, 0.0)
        taper_x = 1.0 - 0.30 * (top ** 1.4) - 0.10 * (bottom ** 2)
        taper_y = 0.82 - 0.22 * (top ** 1.4) - 0.06 * (bottom ** 2)
        co.x *= max(0.56, taper_x)
        co.y *= max(0.60, taper_y)

    body_parts = []
    add_sphere(body_parts, "yorp_body_core", (0, 0, 0.45), (0.41, 0.35, 0.41), skin, {"pelvis": 1.0},
               segments=48, rings=26, local_deform=yorp_body, subsurf=1)
    join_part(body_parts, "yorp_body", root, rig, export)

    # Shorter, thicker neck that carries the curved eye-stem rig.
    def neck_weight(co):
        z = co.z
        if z <= 0.73:
            return {"pelvis": 1.0}
        if z < 0.90:
            t = (z - 0.73) / 0.17
            return {"pelvis": 1 - t, "neck_01": t}
        if z < 1.05:
            t = (z - 0.90) / 0.15
            return {"neck_01": 1 - t, "neck_02": t}
        if z < 1.16:
            t = (z - 1.05) / 0.11
            return {"neck_02": 1 - t, "head": t}
        return {"head": 1.0}

    neck_parts = []
    add_capsule(neck_parts, "yorp_neck", (0, -0.005, 0.73), (0, -0.038, 1.10), 0.095, 0.068, skin, neck_weight, segments=36)
    join_part(neck_parts, "yorp_neck", root, rig, export)

    # Larger green head ball with the dominant white eye and black pupil.
    head_parts = []
    add_sphere(head_parts, "yorp_head_ball", (0, -0.040, 1.200), (0.170, 0.175, 0.180), skin, {"head": 1.0}, segments=44, rings=24, subsurf=1)
    join_part(head_parts, "yorp_head", root, rig, export)

    eye_parts = []
    add_sphere(eye_parts, "yorp_eye_white", (0, -0.175, 1.215), (0.108, 0.074, 0.112), eye, {"eye": 1.0}, segments=40, rings=22)
    join_part(eye_parts, "yorp_eye", root, rig, export)

    pupil_parts = []
    add_sphere(pupil_parts, "yorp_pupil", (0, -0.241, 1.215), (0.050, 0.022, 0.054), pupil, {"eye": 1.0}, segments=30, rings=18)
    join_part(pupil_parts, "yorp_pupil", root, rig, export)

    # Wide black V-shaped mouth on the lower front of the body and the single
    # square white tooth from the original texture.
    mouth_parts = []
    add_polygon(
        mouth_parts, "yorp_mouth_patch",
        [(-0.255, -0.292, 0.505), (0.255, -0.292, 0.505), (0.0, -0.332, 0.275), (0.0, -0.368, 0.395)],
        [(0, 2, 3), (2, 1, 3), (0, 3, 1)],
        mouth, {"pelvis": 1.0}, collection=export,
    )
    join_part(mouth_parts, "yorp_mouth", root, rig, export)

    tongue_parts = []
    add_sphere(tongue_parts, "yorp_tongue_base", (0, -0.350, 0.362), (0.075, 0.018, 0.032), tongue, {"pelvis": 1.0}, segments=28, rings=14)
    add_sphere(tongue_parts, "yorp_tongue_tip", (0, -0.360, 0.350), (0.040, 0.012, 0.022), tongue, {"pelvis": 1.0}, segments=22, rings=12)
    join_part(tongue_parts, "yorp_tongue", root, rig, export)

    tooth_parts = []
    add_box(tooth_parts, "yorp_tooth", (0.0, -0.392, 0.335), (0.082, 0.028, 0.072), teeth, {"pelvis": 1.0}, bevel=0.012, collection=export)
    join_part(tooth_parts, "yorp_tooth", root, rig, export)

    # Simple little green feet with two soft toes, no claws.
    for side, sx in (("l", 1.0), ("r", -1.0)):
        foot_parts = []
        w = {"leg_%s_03" % side: 1.0}
        add_sphere(foot_parts, "yorp_foot_%s" % side, (0.18 * sx, -0.055, 0.088), (0.120, 0.150, 0.088), skin, w, segments=32, rings=18)
        add_sphere(foot_parts, "yorp_toe_%s_in" % side, (0.18 * sx - 0.045, -0.168, 0.062), (0.055, 0.072, 0.055), skin, w, segments=20, rings=12)
        add_sphere(foot_parts, "yorp_toe_%s_out" % side, (0.18 * sx + 0.045, -0.168, 0.062), (0.055, 0.072, 0.055), skin, w, segments=20, rings=12)
        join_part(foot_parts, "yorp_foot_" + side, root, rig, export)

    def yorp_pose(kind):
        def fn(t, f, n):
            p = {}
            if kind == "walk":
                s = wave(t)
                p["pelvis"] = {"loc": (0.035 * wave(t, pi / 2), 0, 0.015 * abs(s)), "rot": (0, 0, 0.06 * s)}
                p["leg_l_01"] = {"rot": (0.56 * s, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.56 * s, 0, 0)}
                p["leg_l_02"] = {"rot": (-0.25 * max(0, s), 0, 0)}
                p["leg_r_02"] = {"rot": (-0.25 * max(0, -s), 0, 0)}
                p["neck_01"] = {"rot": (0.08 * wave(t, -0.4), 0, 0.06 * wave(t, pi / 2))}
                p["neck_02"] = {"rot": (0.06 * wave(t, 0.5), 0, -0.08 * wave(t))}
                p["head"] = {"rot": (0.04 * wave(t, pi), 0, 0.05 * wave(t, 0.3))}
            elif kind == "alert":
                p["pelvis"] = {"loc": (0, 0, 0.045), "rot": (-0.06, 0, 0)}
                p["neck_01"] = {"rot": (-0.22 + 0.04 * wave(t, 0, 2), 0, 0.10 * wave(t))}
                p["neck_02"] = {"rot": (-0.12, 0, -0.14 * wave(t))}
                p["head"] = {"rot": (-0.08, 0, 0.10 * wave(t, 0.5))}
                p["eye"] = {"rot": (0.06 * wave(t, 0, 2), 0, 0.16 * wave(t))}
                p["leg_l_01"] = {"rot": (-0.18, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.18, 0, 0)}
            elif kind == "lunge":
                base = sin(pi * t)
                p["pelvis"] = {"loc": (0, 0.18 * base, 0.12 * base), "rot": (-0.28 * base, 0, 0)}
                p["neck_01"] = {"rot": (-0.38 * base, 0, 0)}
                p["neck_02"] = {"rot": (0.20 * base, 0, 0)}
                p["head"] = {"rot": (-0.14 * base, 0, 0)}
                p["leg_l_01"] = {"rot": (-0.55 * base, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.55 * base, 0, 0)}
            elif kind == "hurt":
                base = sin(pi * min(1.0, t * 1.6))
                p["pelvis"] = {"loc": (0, 0.09 * base, 0), "rot": (0.24 * base, 0, 0.16 * base)}
                p["neck_01"] = {"rot": (0.30 * base, 0, -0.24 * base)}
                p["neck_02"] = {"rot": (0.22 * base, 0, 0.22 * base)}
                p["head"] = {"rot": (0.18 * base, 0, 0.20 * base)}
            elif kind == "die":
                # Brief off-balance stagger; the runtime adds the gravity-driven
                # fall so it can vary direction, roll, and timing per hit.
                wobble = sin(2 * pi * 2.0 * t) * (1.0 - t)
                stagger = sin(pi * min(1.0, t * 1.3))
                p["pelvis"] = {"loc": (0.028 * wobble, 0.015 * stagger, -0.025 * stagger), "rot": (0.10 * stagger, 0, 0.18 * wobble)}
                p["leg_l_01"] = {"rot": (0.22 * stagger + 0.12 * wobble, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.18 * stagger - 0.12 * wobble, 0, 0)}
                p["neck_01"] = {"rot": (0.22 * stagger, 0, 0.28 * wobble)}
                p["neck_02"] = {"rot": (-0.18 * stagger, 0, 0.22 * wobble)}
                p["head"] = {"rot": (0.25 * stagger, 0, 0.18 * wobble)}
            else:
                speed = 1.0 if kind != "think2" else 2.0
                s = wave(t, 0, speed)
                p["pelvis"] = {"loc": (0, 0, 0.016 * s), "rot": (0.02 * s, 0, 0.035 * wave(t, pi / 2, 1.0))}
                p["neck_01"] = {"rot": (0.010 * wave(t, 0.2, speed), 0, 0.08 * s)}
                p["neck_02"] = {"rot": (0.008 * wave(t, 0.5, speed), 0, -0.10 * wave(t, pi / 4, speed))}
                p["head"] = {"rot": (0.015 * wave(t, pi, speed), 0, 0.06 * s)}
                p["eye"] = {"rot": (0.05 * wave(t, pi / 2, 2), 0, 0.12 * s)}
            return p
        return fn

    def conk(t, f, n):
        base = sin(pi * min(1.0, t * 1.5))
        return {
            "pelvis": {"loc": (0, 0.06 * base, -0.05 * base), "rot": (0.30 * base, 0, -0.2 * base)},
            "neck_01": {"rot": (0.55 * base, 0, 0.40 * base)},
            "neck_02": {"rot": (0.45 * base, 0, 0.0)},
            "head": {"rot": (0.35 * base, 0, 0.2 * base)},
        }

    clips = {
        "walk": (30, True, yorp_pose("walk")),
        "think": (30, True, yorp_pose("think")),
        "think2": (30, True, yorp_pose("think2")),
        "idle": (30, True, yorp_pose("idle")),
        "alert": (30, True, yorp_pose("alert")),
        "lunge": (24, False, yorp_pose("lunge")),
        "hurt": (18, False, yorp_pose("hurt")),
        "conk": (24, False, conk),
        "die": (15, False, yorp_pose("die")),
    }
    create_actions(asset, rig, clips)
    clip_manifest = {k: {"loop": bool(v[1])} for k, v in clips.items()}
    rig_manifest = {
        "body": "pelvis",
        "legs": [
            {"hip": "leg_l_01", "knee": "leg_l_02", "end": "leg_l_03", "side": 1},
            {"hip": "leg_r_01", "knee": "leg_r_02", "end": "leg_r_03", "side": -1},
        ],
        "eyes": [{"pivot": "eye", "gaze": "eye", "origin": [0.0, 1.215, 0.175], "side": 0}],
    }
    add_manifest(asset, rig_manifest, clip_manifest, TEXTURES)
    return save_blend(asset)


# ---------------------------------------------------------------------------
# Garg
# ---------------------------------------------------------------------------

def build_garg():
    asset = "garg"
    scene, export, source = reset_scene(asset)
    root = bpy.data.objects.new("garg_root", None)
    export.objects.link(root)
    # Garg and Yorp share the same bright green palette.
    skin = make_material("garg_skin", "yorp_green", 1024, (0.34, 0.42, 0.24), 58)
    eye = make_material("garg_eye", "eye_white", 512, (0.45, 0.45, 0.40), 96)
    iris = make_material("garg_iris", "iris_red", 512, (0.28, 0.28, 0.28), 80, (0.10, 0.015, 0.0))
    mouth = make_material("garg_mouth", "mouth_inner", 512, (0.22, 0.22, 0.22), 40)
    gums = make_material("garg_gums", "gums_pink", 512, (0.35, 0.35, 0.35), 48)
    tongue = make_material("garg_tongue", "tongue_red", 512, (0.34, 0.34, 0.34), 62)
    teeth = make_material("garg_teeth", "teeth_ivory", 512, (0.44, 0.44, 0.40), 76)

    bones = [
        ("root", (0, 0, 0), (0, 0, 0.20), None),
        ("pelvis", (0, 0, 0.56), (0, 0, 0.96), "root"),
        ("spine", (0, 0, 0.96), (0, -0.02, 1.34), "pelvis"),
        ("jaw", (0, -0.34, 0.78), (0, -0.54, 0.70), "spine"),
        ("tongue_01", (0, -0.40, 0.855), (0, -0.49, 0.855), "jaw"),
        ("tongue_02", (0, -0.49, 0.855), (0, -0.57, 0.865), "tongue_01"),
        ("eye_l_01", (-0.22, -0.06, 1.23), (-0.25, -0.10, 1.52), "spine"),
        ("eye_l_02", (-0.25, -0.10, 1.52), (-0.28, -0.12, 1.78), "eye_l_01"),
        ("eye_l_03", (-0.28, -0.16, 1.80), (-0.28, -0.32, 1.80), "eye_l_02"),
        ("eye_r_01", (0.23, -0.04, 1.23), (0.28, -0.08, 1.45), "spine"),
        ("eye_r_02", (0.28, -0.08, 1.45), (0.32, -0.10, 1.66), "eye_r_01"),
        ("eye_r_03", (0.32, -0.14, 1.68), (0.32, -0.30, 1.68), "eye_r_02"),
        ("leg_l_01", (0.28, 0, 0.46), (0.30, -0.02, 0.32), "pelvis"),
        ("leg_l_02", (0.30, -0.02, 0.32), (0.31, -0.05, 0.19), "leg_l_01"),
        ("leg_l_03", (0.31, -0.05, 0.19), (0.31, -0.34, 0.11), "leg_l_02"),
        ("leg_r_01", (-0.28, 0, 0.46), (-0.30, -0.02, 0.32), "pelvis"),
        ("leg_r_02", (-0.30, -0.02, 0.32), (-0.31, -0.05, 0.19), "leg_r_01"),
        ("leg_r_03", (-0.31, -0.05, 0.19), (-0.31, -0.34, 0.11), "leg_r_02"),
    ]
    rig = make_rig(asset, root, export, bones)

    # Large, heavy pear-shaped green body. The original Garg has no separate
    # brow, warts, or protruding jaw: the mouth is a huge grin across the body.
    def garg_body(co):
        z = co.z
        f = 0.72 + 0.28 * (1.0 - z * z)
        co.x *= f
        co.y *= 0.76 + 0.24 * (1.0 - z * z)

    def body_weight(co):
        z = co.z
        if z < 0.90:
            return {"pelvis": 1.0}
        if z < 1.22:
            t = (z - 0.90) / 0.32
            return {"pelvis": 1 - t, "spine": t}
        return {"spine": 1.0}

    body_parts = []
    add_sphere(body_parts, "garg_body_core", (0, 0.02, 0.82), (0.62, 0.50, 0.62), skin, body_weight,
               segments=60, rings=34, local_deform=garg_body, subsurf=1)
    join_part(body_parts, "garg_body", root, rig, export)

    # Thick eye stalks integrated into green hoods, matching the original
    # lopsided stalks and wide, simple eyes.
    def stalk_weight_factory(zs, names):
        def fn(co):
            z = co.z
            if z <= zs[0]:
                return {names[0]: 1.0}
            for i in range(len(zs) - 1):
                if z < zs[i + 1]:
                    t = (z - zs[i]) / (zs[i + 1] - zs[i])
                    return {names[i]: 1 - t, names[i + 1]: t}
            return {names[-1]: 1.0}
        return fn

    stalk_l = []
    wl = stalk_weight_factory([1.23, 1.52, 1.78, 1.93], ["spine", "eye_l_01", "eye_l_02", "eye_l_03"])
    add_capsule(stalk_l, "garg_stalk_l", (-0.22, -0.06, 1.21), (-0.28, -0.12, 1.78), 0.135, 0.105, skin, wl, segments=36, endcaps=False)
    add_sphere(stalk_l, "garg_hood_l", (-0.28, -0.135, 1.825), (0.155, 0.145, 0.145), skin, {"eye_l_03": 1.0}, segments=32, rings=18)
    join_part(stalk_l, "garg_stalk_l", root, rig, export)

    stalk_r = []
    wr = stalk_weight_factory([1.23, 1.45, 1.66, 1.80], ["spine", "eye_r_01", "eye_r_02", "eye_r_03"])
    add_capsule(stalk_r, "garg_stalk_r", (0.23, -0.04, 1.21), (0.32, -0.10, 1.66), 0.125, 0.095, skin, wr, segments=36, endcaps=False)
    add_sphere(stalk_r, "garg_hood_r", (0.32, -0.115, 1.705), (0.140, 0.130, 0.130), skin, {"eye_r_03": 1.0}, segments=32, rings=18)
    join_part(stalk_r, "garg_stalk_r", root, rig, export)

    eyes = []
    add_sphere(eyes, "garg_sclera_l", (-0.28, -0.225, 1.790), (0.108, 0.080, 0.110), eye, {"eye_l_03": 1.0}, segments=36, rings=20)
    add_sphere(eyes, "garg_iris_l", (-0.28, -0.296, 1.790), (0.045, 0.019, 0.047), iris, {"eye_l_03": 1.0}, segments=26, rings=14)
    add_sphere(eyes, "garg_sclera_r", (0.32, -0.195, 1.670), (0.098, 0.072, 0.100), eye, {"eye_r_03": 1.0}, segments=36, rings=20)
    add_sphere(eyes, "garg_iris_r", (0.32, -0.259, 1.670), (0.041, 0.017, 0.043), iris, {"eye_r_03": 1.0}, segments=26, rings=14)
    join_part(eyes, "garg_eyes", root, rig, export)

    # Huge open mouth with a wet cavity, pink gums, a two-segment tongue, and
    # individually rooted ivory teeth. The lower jaw, lower gum/teeth, and
    # tongue all follow the jaw/tongue bones so the runtime can open the maw.
    def mouth_front_y(x):
        t = max(0.0, 1.0 - (x / 0.475) ** 2)
        return -0.415 - 0.100 * math.sqrt(t)

    mouth_parts = []
    add_sphere(mouth_parts, "garg_mouth_cavity", (0, -0.405, 0.895), (0.455, 0.125, 0.268), mouth, {"spine": 1.0}, segments=44, rings=24)
    add_sphere(mouth_parts, "garg_throat", (0, -0.30, 0.875), (0.28, 0.10, 0.17), mouth, {"spine": 1.0}, segments=32, rings=18)
    join_part(mouth_parts, "garg_mouth", root, rig, export)

    gum_parts = []
    add_sphere(gum_parts, "garg_gum_upper", (0, -0.482, 1.035), (0.365, 0.075, 0.050), gums, {"spine": 1.0}, segments=40, rings=16)
    add_sphere(gum_parts, "garg_gum_upper_ridge", (0, -0.512, 1.010), (0.325, 0.048, 0.040), gums, {"spine": 1.0}, segments=36, rings=14)
    join_part(gum_parts, "garg_gums_upper", root, rig, export)

    lower_gum_parts = []
    add_sphere(lower_gum_parts, "garg_gum_lower", (0, -0.470, 0.760), (0.345, 0.072, 0.050), gums, {"jaw": 1.0}, segments=40, rings=16)
    add_sphere(lower_gum_parts, "garg_gum_lower_ridge", (0, -0.502, 0.785), (0.305, 0.045, 0.038), gums, {"jaw": 1.0}, segments=36, rings=14)
    join_part(lower_gum_parts, "garg_gums_lower", root, rig, export)

    tongue_parts = []

    def tongue_weight(co):
        y = co.y
        if y > -0.46:
            return {"tongue_01": 1.0}
        if y > -0.53:
            t = (-0.46 - y) / 0.07
            return {"tongue_01": 1 - t, "tongue_02": t}
        return {"tongue_02": 1.0}

    add_sphere(tongue_parts, "garg_tongue_base", (0, -0.438, 0.842), (0.205, 0.125, 0.068), tongue, tongue_weight, segments=36, rings=18)
    add_sphere(tongue_parts, "garg_tongue_mid", (0, -0.505, 0.850), (0.150, 0.105, 0.052), tongue, tongue_weight, segments=32, rings=16)
    add_sphere(tongue_parts, "garg_tongue_tip", (0, -0.565, 0.864), (0.105, 0.072, 0.038), tongue, tongue_weight, segments=28, rings=14)
    join_part(tongue_parts, "garg_tongue", root, rig, export)

    def add_tooth(parts, name, x, y, base_z, length, width, depth, upper, weights):
        direction = -1.0 if upper else 1.0
        tip_z = base_z + direction * length
        tilt = 0.010 * math.sin((x * 37.0) + (1.7 if upper else 4.1))
        tip = (x + tilt, y - 0.012, tip_z)
        add_cone(parts, name, (x, y, base_z), tip, width, width * 0.36, teeth, weights, vertices=18, collection=export)
        add_sphere(parts, name + "_tip", tip, (width * 0.38, width * 0.36, width * 0.38), teeth, weights, segments=14, rings=8)
        add_sphere(parts, name + "_root", (x, y, base_z - direction * 0.008), (width * 1.04, depth * 0.85, width * 0.72), teeth, weights, segments=16, rings=8)

    upper_teeth = []
    for i, x in enumerate([-0.315, -0.158, 0.0, 0.158, 0.315]):
        y = mouth_front_y(x) - 0.018
        length = 0.115 + 0.020 * (i % 2) + (0.018 if i in (0, 4) else 0.0)
        add_tooth(upper_teeth, "garg_upper_tooth_%d" % i, x, y, 1.025, length, 0.056 + 0.004 * (i % 3), 0.050, True, {"spine": 1.0})
    join_part(upper_teeth, "garg_teeth_upper", root, rig, export)

    lower_teeth = []
    for i, x in enumerate([-0.285, -0.142, 0.0, 0.142, 0.285]):
        y = mouth_front_y(x) - 0.018
        length = 0.098 + 0.016 * ((i + 1) % 2) + (0.022 if i in (0, 4) else 0.0)
        add_tooth(lower_teeth, "garg_lower_tooth_%d" % i, x, y, 0.770, length, 0.052 + 0.004 * ((i + 1) % 3), 0.047, False, {"jaw": 1.0})
    join_part(lower_teeth, "garg_teeth_lower", root, rig, export)

    # Short hidden legs and simple rounded green feet.
    for side, sx in (("l", 1.0), ("r", -1.0)):
        foot_parts = []
        w = {"leg_%s_03" % side: 1.0}

        def leg_w(co, side=side):
            z = co.z
            if z > 0.33:
                return {("leg_%s_01" % side): 1.0}
            if z > 0.23:
                t = (z - 0.23) / 0.10
                return {("leg_%s_02" % side): 1 - t, ("leg_%s_01" % side): t}
            return {("leg_%s_02" % side): 0.55, ("leg_%s_03" % side): 0.45}

        add_capsule(foot_parts, "garg_leg_" + side, (0.28 * sx, 0.0, 0.45), (0.31 * sx, -0.04, 0.19), 0.155, 0.140, skin, leg_w, segments=24)
        add_sphere(foot_parts, "garg_foot_%s" % side, (0.30 * sx, -0.13, 0.115), (0.190, 0.285, 0.115), skin, w, segments=34, rings=18)
        add_sphere(foot_parts, "garg_toe_%s_in" % side, (0.30 * sx - 0.075, -0.355, 0.086), (0.080, 0.110, 0.078), skin, w, segments=22, rings=12)
        add_sphere(foot_parts, "garg_toe_%s_out" % side, (0.30 * sx + 0.075, -0.355, 0.086), (0.080, 0.110, 0.078), skin, w, segments=22, rings=12)
        join_part(foot_parts, "garg_foot_" + side, root, rig, export)

    def garg_pose(kind):
        def fn(t, f, n):
            p = {}
            if kind in ("walk", "run"):
                s = wave(t)
                amp = 1.0 if kind == "walk" else 1.55
                p["pelvis"] = {"loc": (0.055 * wave(t, pi / 2), 0, 0.030 * abs(s)), "rot": (0.05 * amp * abs(s), 0, 0.09 * s)}
                p["spine"] = {"rot": (-0.04 * amp * s, 0, -0.075 * s)}
                p["leg_l_01"] = {"rot": (0.40 * amp * s, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.40 * amp * s, 0, 0)}
                p["leg_l_02"] = {"rot": (-0.20 * amp * max(0, s), 0, 0)}
                p["leg_r_02"] = {"rot": (-0.20 * amp * max(0, -s), 0, 0)}
                p["eye_l_01"] = {"rot": (0.08 * wave(t, -0.5), 0, 0.13 * wave(t, 0.4))}
                p["eye_l_02"] = {"rot": (0.08 * wave(t, 0.4), 0, -0.12 * wave(t))}
                p["eye_r_01"] = {"rot": (0.09 * wave(t, 1.2), 0, -0.12 * wave(t, 0.8))}
                p["eye_r_02"] = {"rot": (0.08 * wave(t, 2.1), 0, 0.12 * wave(t, 0.2))}
                p["jaw"] = {"rot": (0.025 * abs(s), 0, 0)}
            elif kind == "bite":
                wind = sin(pi * min(1.0, t / 0.55))
                snap = sin(pi * max(0.0, (t - 0.5) / 0.5))
                p["pelvis"] = {"loc": (0, 0.10 * snap, 0), "rot": (-0.14 * snap, 0, 0)}
                p["spine"] = {"rot": (-0.18 * snap, 0, 0)}
                p["jaw"] = {"rot": (0.22 * wind - 0.08 * snap, 0, 0)}
                p["eye_l_01"] = {"rot": (-0.16 * snap, 0, 0)}
                p["eye_r_01"] = {"rot": (-0.16 * snap, 0, 0)}
            elif kind == "hurt":
                base = sin(pi * min(1.0, t * 1.6))
                p["pelvis"] = {"loc": (0, 0.10 * base, 0), "rot": (0.22 * base, 0, 0.12 * base)}
                p["spine"] = {"rot": (0.24 * base, 0, -0.16 * base)}
                p["jaw"] = {"rot": (0.12 * base, 0, 0)}
                p["eye_l_01"] = {"rot": (0.28 * base, 0, -0.22 * base)}
                p["eye_r_01"] = {"rot": (0.28 * base, 0, 0.20 * base)}
            elif kind == "die":
                # Off-balance stagger; runtime rotates the root to the floor.
                wobble = sin(2 * pi * 2.0 * t) * (1.0 - t)
                stagger = sin(pi * min(1.0, t * 1.3))
                p["pelvis"] = {"loc": (0.04 * wobble, 0.02 * stagger, -0.03 * stagger), "rot": (0.10 * stagger, 0, 0.14 * wobble)}
                p["spine"] = {"rot": (0.12 * stagger, 0, 0.20 * wobble)}
                p["jaw"] = {"rot": (0.16 * stagger, 0, 0)}
                p["eye_l_01"] = {"rot": (0.25 * stagger, 0, 0.28 * wobble)}
                p["eye_r_01"] = {"rot": (-0.20 * stagger, 0, -0.24 * wobble)}
                p["leg_l_01"] = {"rot": (0.20 * stagger, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.16 * stagger, 0, 0)}
            elif kind == "dead":
                base = 0.018 * wave(t, 0, 2)
                p["pelvis"] = {"loc": (0, 0.05, -0.32), "rot": (1.10, 0, 0.22)}
                p["spine"] = {"rot": (0.30, 0, 0.16)}
                p["jaw"] = {"rot": (0.14 + base, 0, 0)}
                p["eye_l_01"] = {"rot": (0.55, 0, 0.30 + base * 3)}
                p["eye_r_01"] = {"rot": (-0.35, 0, -0.22)}
                p["leg_l_01"] = {"rot": (-0.40, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.40, 0, 0)}
            else:
                s = wave(t)
                s2 = wave(t, 0, 2)
                p["pelvis"] = {"loc": (0, 0, 0.016 * s), "rot": (0.02 * s, 0, 0.035 * wave(t, pi / 2, 1.0))}
                p["spine"] = {"rot": (0.025 * s2, 0, 0)}
                p["jaw"] = {"rot": (0.018 + 0.022 * max(0, s2), 0, 0)}
                p["eye_l_01"] = {"rot": (0.08 * wave(t, 0.2), 0, 0.12 * s)}
                p["eye_l_02"] = {"rot": (0.08 * wave(t, 1.0), 0, -0.10 * wave(t, 0.4))}
                p["eye_r_01"] = {"rot": (0.09 * wave(t, 2.0), 0, -0.13 * s)}
                p["eye_r_02"] = {"rot": (0.08 * wave(t, 1.4), 0, 0.10 * wave(t, 0.7))}
            return p
        return fn

    clips = {
        "think": (30, True, garg_pose("think")),
        "idle": (30, True, garg_pose("idle")),
        "walk": (30, True, garg_pose("walk")),
        "run": (24, True, garg_pose("run")),
        "bite": (30, False, garg_pose("bite")),
        "hurt": (20, False, garg_pose("hurt")),
        "die": (15, False, garg_pose("die")),
        "dead": (30, True, garg_pose("dead")),
    }
    create_actions(asset, rig, clips)
    clip_manifest = {k: {"loop": bool(v[1])} for k, v in clips.items()}
    rig_manifest = {
        "body": "pelvis",
        "jaw": "jaw",
        "legs": [
            {"hip": "leg_l_01", "knee": "leg_l_02", "end": "leg_l_03", "side": 1},
            {"hip": "leg_r_01", "knee": "leg_r_02", "end": "leg_r_03", "side": -1},
        ],
        "eyes": [
            {"pivot": "eye_l_01", "gaze": "eye_l_03", "origin": [-0.28, 1.79, 0.22], "side": -1},
            {"pivot": "eye_r_01", "gaze": "eye_r_03", "origin": [0.32, 1.67, 0.20], "side": 1},
        ],
    }
    add_manifest(asset, rig_manifest, clip_manifest, TEXTURES)
    return save_blend(asset)


# ---------------------------------------------------------------------------
# Vorticon grunt
# ---------------------------------------------------------------------------

def build_vorticon():
    asset = "vorticon"
    scene, export, source = reset_scene(asset)
    root = bpy.data.objects.new("vorticon_root", None)
    export.objects.link(root)
    skin = make_material("vorticon_skin", "skin_blue", 1024, (0.32, 0.34, 0.38), 56)
    uniform = make_material("vorticon_uniform", "uniform_navy", 1024, (0.18, 0.19, 0.22), 28)
    gear = make_material("vorticon_gear", "gear_teal", 512, (0.30, 0.30, 0.28), 54)
    weapon = make_material("vorticon_weapon", "weapon_metal", 512, (0.55, 0.55, 0.60), 96)
    eye = make_material("vorticon_eye", "eye_white", 256, (0.45, 0.45, 0.45), 90)
    iris = make_material("vorticon_iris", "iris_amber", 256, (0.30, 0.30, 0.30), 80, (0.08, 0.04, 0.0))
    mouth = make_material("vorticon_mouth", "mouth_inner", 256, (0.20, 0.20, 0.20), 40)
    tongue = make_material("vorticon_tongue", "tongue_red", 256, (0.34, 0.34, 0.34), 60)
    teeth = make_material("vorticon_teeth", "teeth_ivory", 256, (0.44, 0.44, 0.40), 70)

    bones = [
        ("root", (0, 0, 0), (0, 0, 0.18), None),
        ("pelvis", (0, 0, 0.92), (0, 0, 1.08), "root"),
        ("spine_01", (0, 0, 1.08), (0, 0, 1.30), "pelvis"),
        ("spine_02", (0, 0, 1.30), (0, 0, 1.53), "spine_01"),
        ("neck", (0, 0, 1.53), (0, 0, 1.64), "spine_02"),
        ("head", (0, 0, 1.64), (0, 0, 1.92), "neck"),
        ("jaw", (0, -0.06, 1.68), (0, -0.20, 1.62), "head"),
        ("upper_arm_l", (0.25, 0, 1.48), (0.42, -0.02, 1.25), "spine_02"),
        ("forearm_l", (0.42, -0.02, 1.25), (0.42, -0.16, 1.05), "upper_arm_l"),
        ("hand_l", (0.42, -0.16, 1.05), (0.42, -0.24, 0.98), "forearm_l"),
        ("upper_arm_r", (-0.25, 0, 1.48), (-0.42, -0.02, 1.25), "spine_02"),
        ("forearm_r", (-0.42, -0.02, 1.25), (-0.38, -0.22, 1.16), "upper_arm_r"),
        ("hand_r", (-0.38, -0.22, 1.16), (-0.36, -0.32, 1.12), "forearm_r"),
        ("weapon_r", (-0.36, -0.32, 1.12), (-0.36, -0.58, 1.12), "hand_r"),
        ("thigh_l", (0.15, 0, 0.92), (0.17, -0.02, 0.52), "pelvis"),
        ("calf_l", (0.17, -0.02, 0.52), (0.17, 0.0, 0.13), "thigh_l"),
        ("foot_l", (0.17, 0.0, 0.13), (0.17, -0.24, 0.07), "calf_l"),
        ("thigh_r", (-0.15, 0, 0.92), (-0.17, -0.02, 0.52), "pelvis"),
        ("calf_r", (-0.17, -0.02, 0.52), (-0.17, 0.0, 0.13), "thigh_r"),
        ("foot_r", (-0.17, 0.0, 0.13), (-0.17, -0.24, 0.07), "calf_r"),
    ]
    rig = make_rig(asset, root, export, bones)

    # Pelvis and legs.
    def leg_parts(side, sx):
        foot = []
        pelvis_w = {"pelvis": 1.0}
        add_sphere(foot, "vort_pelvis_" + side, (0.145 * sx, 0, 0.90), (0.20, 0.20, 0.18), uniform, pelvis_w, segments=28, rings=16)
        def thigh_w(co, side=side):
            t = max(0.0, min(1.0, (co.z - 0.48) / 0.45))
            return {("thigh_%s" % side): 1.0} if co.z < 0.9 else {"thigh_%s" % side: 0.55, "pelvis": 0.45}
        add_capsule(foot, "vort_thigh_" + side, (0.155 * sx, -0.01, 0.88), (0.17 * sx, -0.02, 0.53), 0.125, 0.095, uniform, thigh_w, segments=22)
        add_sphere(foot, "vort_knee_" + side, (0.17 * sx, -0.035, 0.52), (0.10, 0.105, 0.105), uniform, {"calf_%s" % side: 0.55, "thigh_%s" % side: 0.45}, segments=22, rings=12)
        add_capsule(foot, "vort_calf_" + side, (0.17 * sx, -0.02, 0.51), (0.17 * sx, 0.0, 0.19), 0.095, 0.070, uniform, {"calf_%s" % side: 1.0}, segments=22)
        # Teal high boot and sole.
        add_capsule(foot, "vort_boot_shaft_" + side, (0.17 * sx, 0.0, 0.28), (0.17 * sx, 0.0, 0.10), 0.092, 0.095, gear, {"calf_%s" % side: 0.35, "foot_%s" % side: 0.65}, segments=24)
        add_sphere(foot, "vort_boot_" + side, (0.17 * sx, -0.09, 0.090), (0.105, 0.21, 0.090), gear, {"foot_%s" % side: 1.0}, segments=28, rings=16)
        add_sphere(foot, "vort_boot_toe_" + side, (0.17 * sx, -0.255, 0.070), (0.10, 0.085, 0.062), gear, {"foot_%s" % side: 1.0}, segments=20, rings=12)
        join_part(foot, "vorticon_leg_" + side, root, rig, export)

    leg_parts("l", 1.0)
    leg_parts("r", -1.0)

    # Torso uniform, belt, collar.
    torso = []
    def torso_w(co):
        z = co.z
        if z < 1.02:
            return {"pelvis": 1.0}
        if z < 1.25:
            t = (z - 1.02) / 0.23
            return {"pelvis": 1 - t, "spine_01": t}
        if z < 1.47:
            t = (z - 1.25) / 0.22
            return {"spine_01": 1 - t, "spine_02": t}
        return {"spine_02": 1.0}
    add_sphere(torso, "vort_torso", (0, 0, 1.28), (0.33, 0.22, 0.34), uniform, torso_w, segments=40, rings=24, subsurf=1)
    add_sphere(torso, "vort_chest_plate", (0, -0.19, 1.38), (0.23, 0.075, 0.13), uniform, {"spine_02": 1.0}, segments=28, rings=16)
    add_sphere(torso, "vort_waist", (0, 0, 1.03), (0.235, 0.185, 0.10), uniform, {"pelvis": 1.0}, segments=28, rings=14)
    # Shoulder pads.
    add_sphere(torso, "vort_shoulder_l", (0.27, 0, 1.48), (0.13, 0.15, 0.11), uniform, {"spine_02": 1.0}, segments=24, rings=14)
    add_sphere(torso, "vort_shoulder_r", (-0.27, 0, 1.48), (0.13, 0.15, 0.11), uniform, {"spine_02": 1.0}, segments=24, rings=14)
    join_part(torso, "vorticon_torso", root, rig, export)

    gear_parts = []
    add_sphere(gear_parts, "vort_belt", (0, 0, 1.045), (0.255, 0.205, 0.045), gear, {"pelvis": 1.0}, segments=32, rings=12)
    add_sphere(gear_parts, "vort_buckle", (0, -0.205, 1.045), (0.065, 0.035, 0.055), weapon, {"pelvis": 1.0}, segments=20, rings=12)
    add_sphere(gear_parts, "vort_collar", (0, 0, 1.60), (0.155, 0.135, 0.045), uniform, {"neck": 0.5, "spine_02": 0.5}, segments=28, rings=12)
    # Belt pouches.
    add_sphere(gear_parts, "vort_pouch_l", (0.24, -0.06, 1.01), (0.065, 0.07, 0.075), gear, {"pelvis": 1.0}, segments=20, rings=12)
    add_sphere(gear_parts, "vort_pouch_r", (-0.24, -0.06, 1.01), (0.065, 0.07, 0.075), gear, {"pelvis": 1.0}, segments=20, rings=12)
    join_part(gear_parts, "vorticon_gear", root, rig, export)

    # Arms: uniform sleeves, blue hands, anatomical hands with fingers.
    def arm_parts(side, sx, holding=False):
        parts = []
        hip = (0.25 * sx, 0, 1.48)
        elbow = (0.42 * sx, -0.02, 1.25)
        wrist = (0.42 * sx, -0.16, 1.05) if side == "l" else (-0.38 * sx * -1 if False else -0.38, -0.22, 1.16)
        # Define explicit right arm geometry to match bone chain.
        if side == "r":
            elbow = (-0.42, -0.02, 1.25)
            wrist = (-0.38, -0.22, 1.16)
            hand_tip = (-0.36, -0.32, 1.12)
        else:
            elbow = (0.42, -0.02, 1.25)
            wrist = (0.42, -0.16, 1.05)
            hand_tip = (0.42, -0.24, 0.98)
        add_capsule(parts, "vort_upper_arm_" + side, hip, elbow, 0.115, 0.09, uniform, {"upper_arm_%s" % side: 1.0}, segments=22)
        add_sphere(parts, "vort_elbow_" + side, elbow, (0.09, 0.09, 0.09), uniform, {"upper_arm_%s" % side: 0.5, "forearm_%s" % side: 0.5}, segments=20, rings=12)
        add_capsule(parts, "vort_forearm_" + side, elbow, wrist, 0.088, 0.068, uniform, {"forearm_%s" % side: 1.0}, segments=22)
        add_sphere(parts, "vort_palm_" + side, hand_tip, (0.062, 0.075, 0.048) if side == "r" else (0.060, 0.050, 0.075), skin, {"hand_%s" % side: 1.0}, segments=22, rings=12)
        # Four fingers and thumb as small tapered capsules.
        if side == "r":
            for i in range(4):
                fx = hand_tip[0] - 0.045 + i * 0.03
                add_capsule(parts, "vort_finger_r%d" % i, (fx, hand_tip[1] - 0.035, hand_tip[2]), (fx, hand_tip[1] - 0.10, hand_tip[2] - 0.025), 0.018, 0.012, skin, {"hand_r": 1.0}, segments=12)
        else:
            for i in range(4):
                fy = hand_tip[1] - 0.025 + i * 0.018
                add_capsule(parts, "vort_finger_l%d" % i, (hand_tip[0] - 0.04 + i * 0.027, fy, hand_tip[2] - 0.03), (hand_tip[0] - 0.04 + i * 0.027, fy - 0.02, hand_tip[2] - 0.11), 0.018, 0.012, skin, {"hand_l": 1.0}, segments=12)
        add_capsule(parts, "vort_thumb_" + side, (hand_tip[0] + (0.055 if side == "l" else -0.055), hand_tip[1] - 0.01, hand_tip[2] + 0.01),
                    (hand_tip[0] + (0.085 if side == "l" else -0.085), hand_tip[1] - 0.05, hand_tip[2] - 0.01), 0.022, 0.015, skin, {"hand_%s" % side: 1.0}, segments=12)
        join_part(parts, "vorticon_arm_" + side, root, rig, export)

    arm_parts("l", 1.0)
    arm_parts("r", -1.0, True)

    # Sidearm in the right hand, rigid to weapon_r.
    wparts = []
    wpos = {"weapon_r": 1.0}
    # Stock / body and barrel point toward -Y (front).
    add_capsule(wparts, "vort_gun_body", (-0.36, -0.30, 1.15), (-0.36, -0.49, 1.15), 0.052, 0.045, weapon, wpos, segments=20)
    add_capsule(wparts, "vort_gun_barrel", (-0.36, -0.48, 1.15), (-0.36, -0.68, 1.15), 0.028, 0.022, weapon, wpos, segments=18)
    add_sphere(wparts, "vort_gun_grip", (-0.36, -0.29, 1.085), (0.034, 0.045, 0.075), gear, wpos, segments=18, rings=10, rotation=(0.22, 0, 0))
    add_sphere(wparts, "vort_gun_cell", (-0.36, -0.39, 1.195), (0.028, 0.065, 0.022), iris, wpos, segments=18, rings=10)
    join_part(wparts, "vorticon_weapon", root, rig, export)

    # Neck, head, face, elongated ears/crest.
    head_parts = []
    add_capsule(head_parts, "vort_neck", (0, 0, 1.53), (0, -0.005, 1.68), 0.09, 0.10, skin, {"neck": 0.6, "head": 0.4}, segments=20)
    add_sphere(head_parts, "vort_head", (0, -0.02, 1.79), (0.155, 0.175, 0.195), skin, {"head": 1.0}, segments=36, rings=20, subsurf=1)
    add_sphere(head_parts, "vort_brow", (0, -0.155, 1.84), (0.135, 0.065, 0.045), skin, {"head": 1.0}, segments=24, rings=12)
    add_sphere(head_parts, "vort_cheek_l", (0.11, -0.11, 1.73), (0.065, 0.08, 0.075), skin, {"head": 0.7, "jaw": 0.3}, segments=20, rings=12)
    add_sphere(head_parts, "vort_cheek_r", (-0.11, -0.11, 1.73), (0.065, 0.08, 0.075), skin, {"head": 0.7, "jaw": 0.3}, segments=20, rings=12)
    # Long swept-back pointed ears (distinct Vorticon silhouette).
    for side, sx in (("l", 1.0), ("r", -1.0)):
        add_cone(head_parts, "vort_ear_" + side, (0.12 * sx, 0.02, 1.83), (0.29 * sx, 0.12, 1.98), 0.065, 0.012, skin, {"head": 1.0}, vertices=18)
        add_sphere(head_parts, "vort_ear_base_" + side, (0.12 * sx, 0.02, 1.83), (0.065, 0.065, 0.065), skin, {"head": 1.0}, segments=18, rings=10)
    add_sphere(head_parts, "vort_nose", (0, -0.20, 1.76), (0.05, 0.055, 0.065), skin, {"head": 1.0}, segments=20, rings=12)
    join_part(head_parts, "vorticon_head", root, rig, export)

    # Lower jaw and lips.
    mouth_parts = []
    add_sphere(mouth_parts, "vort_mouth_inner", (0, -0.15, 1.70), (0.082, 0.070, 0.038), mouth, {"head": 0.6, "jaw": 0.4}, segments=24, rings=12)
    join_part(mouth_parts, "vorticon_mouth", root, rig, export)

    tongue_parts = []
    add_sphere(tongue_parts, "vort_tongue", (0, -0.180, 1.678), (0.056, 0.070, 0.024), tongue, {"jaw": 1.0}, segments=24, rings=12)
    join_part(tongue_parts, "vorticon_tongue", root, rig, export)

    jaw_parts = []
    add_sphere(jaw_parts, "vort_jaw", (0, -0.095, 1.665), (0.11, 0.125, 0.060), skin, {"jaw": 1.0}, segments=28, rings=14)
    add_sphere(jaw_parts, "vort_lip_lower", (0, -0.188, 1.658), (0.082, 0.034, 0.022), skin, {"jaw": 1.0}, segments=22, rings=10)
    add_sphere(jaw_parts, "vort_lip_upper", (0, -0.190, 1.725), (0.086, 0.030, 0.020), skin, {"head": 1.0}, segments=22, rings=10)
    for i in range(4):
        x = -0.048 + i * 0.032
        add_capsule(jaw_parts, "vort_tooth_upper_%d" % i, (x, -0.202, 1.724), (x, -0.208, 1.695), 0.014, 0.007, teeth, {"head": 1.0}, segments=12)
        add_capsule(jaw_parts, "vort_tooth_lower_%d" % i, (x + 0.012, -0.204, 1.660), (x + 0.012, -0.210, 1.686), 0.013, 0.007, teeth, {"jaw": 1.0}, segments=12)
    join_part(jaw_parts, "vorticon_jaw", root, rig, export)

    # Eyes: sclera, amber iris, dark pupil.
    eye_parts = []
    for side, sx in (("l", 1.0), ("r", -1.0)):
        add_sphere(eye_parts, "vort_sclera_" + side, (0.067 * sx, -0.17, 1.805), (0.042, 0.036, 0.036), eye, {"head": 1.0}, segments=22, rings=12)
        add_sphere(eye_parts, "vort_iris_" + side, (0.067 * sx, -0.201, 1.805), (0.024, 0.010, 0.024), iris, {"head": 1.0}, segments=18, rings=10)
        add_sphere(eye_parts, "vort_pupil_" + side, (0.067 * sx, -0.210, 1.805), (0.010, 0.006, 0.012), uniform, {"head": 1.0}, segments=14, rings=8)
    join_part(eye_parts, "vorticon_eyes", root, rig, export)

    def vort_pose(kind):
        def fn(t, f, n):
            p = {}
            if kind in ("walk", "run"):
                s = wave(t)
                amp = 1.0 if kind == "walk" else 1.5
                p["pelvis"] = {"loc": (0.025 * wave(t, pi / 2), 0, 0.03 * abs(s) * amp), "rot": (0.05 * amp * abs(s), 0, 0.08 * s)}
                p["spine_01"] = {"rot": (-0.04 * amp * s, 0, -0.06 * s)}
                p["spine_02"] = {"rot": (0.03 * s, 0, -0.05 * s)}
                p["head"] = {"rot": (0.04 * s, 0, 0.03 * s)}
                p["thigh_l"] = {"rot": (0.58 * amp * s, 0, 0)}
                p["thigh_r"] = {"rot": (-0.58 * amp * s, 0, 0)}
                p["calf_l"] = {"rot": (-0.42 * amp * max(0, -s), 0, 0)}
                p["calf_r"] = {"rot": (-0.42 * amp * max(0, s), 0, 0)}
                p["foot_l"] = {"rot": (0.20 * amp * s, 0, 0)}
                p["foot_r"] = {"rot": (-0.20 * amp * s, 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.42 * amp * s, 0, 0.08)}
                p["upper_arm_r"] = {"rot": (0.42 * amp * s, 0, -0.08)}
                p["forearm_l"] = {"rot": (-0.20, 0, 0)}
                p["forearm_r"] = {"rot": (-0.20, 0, 0)}
            elif kind == "aim":
                p["spine_01"] = {"rot": (-0.06, 0, 0.02 * wave(t))}
                p["spine_02"] = {"rot": (-0.05, 0, 0)}
                p["head"] = {"rot": (-0.04, 0, 0.03 * wave(t, 0.5))}
                p["upper_arm_r"] = {"rot": (-1.05, 0, 0.15)}
                p["forearm_r"] = {"rot": (-0.18, 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.85, 0, -0.22)}
                p["forearm_l"] = {"rot": (-0.30, 0, 0)}
                p["thigh_l"] = {"rot": (-0.16, 0, 0)}
                p["thigh_r"] = {"rot": (-0.16, 0, 0)}
            elif kind == "fire":
                kick = sin(pi * min(1.0, t * 1.5))
                p["pelvis"] = {"loc": (0, 0.055 * kick, 0), "rot": (0.06 * kick, 0, 0)}
                p["spine_02"] = {"rot": (-0.18 * kick, 0, 0)}
                p["head"] = {"rot": (-0.12 * kick, 0, 0)}
                p["upper_arm_r"] = {"rot": (-1.05 + 0.22 * kick, 0, 0.15)}
                p["forearm_r"] = {"rot": (-0.18 - 0.25 * kick, 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.85 + 0.10 * kick, 0, -0.22)}
                p["forearm_l"] = {"rot": (-0.30, 0, 0)}
                p["jaw"] = {"rot": (-0.15 * kick, 0, 0)}
            elif kind == "hurt":
                base = sin(pi * min(1.0, t * 1.5))
                p["pelvis"] = {"loc": (0, 0.10 * base, -0.02 * base), "rot": (0.16 * base, 0, 0.08 * base)}
                p["spine_01"] = {"rot": (0.24 * base, 0, -0.14 * base)}
                p["spine_02"] = {"rot": (0.22 * base, 0, -0.12 * base)}
                p["head"] = {"rot": (0.28 * base, 0, 0.18 * base)}
                p["upper_arm_l"] = {"rot": (0.35 * base, 0, 0.25 * base)}
                p["upper_arm_r"] = {"rot": (0.25 * base, 0, -0.20 * base)}
                p["jaw"] = {"rot": (-0.25 * base, 0, 0)}
            elif kind == "die":
                # Stagger and buckle before the runtime gravity fall.
                wobble = sin(2 * pi * 2.0 * t) * (1.0 - t)
                stagger = sin(pi * min(1.0, t * 1.3))
                p["pelvis"] = {"loc": (0.03 * wobble, 0.02 * stagger, -0.035 * stagger), "rot": (0.10 * stagger, 0, 0.12 * wobble)}
                p["spine_01"] = {"rot": (0.14 * stagger, 0, 0.16 * wobble)}
                p["spine_02"] = {"rot": (0.12 * stagger, 0, 0.12 * wobble)}
                p["head"] = {"rot": (0.22 * stagger, 0, 0.18 * wobble)}
                p["thigh_l"] = {"rot": (0.22 * stagger + 0.10 * wobble, 0, 0.08 * wobble)}
                p["thigh_r"] = {"rot": (-0.18 * stagger - 0.10 * wobble, 0, -0.08 * wobble)}
                p["calf_l"] = {"rot": (0.22 * stagger, 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.25 * stagger, 0, 0.28 * wobble)}
                p["upper_arm_r"] = {"rot": (-0.20 * stagger, 0, -0.24 * wobble)}
            else:  # idle
                s = wave(t)
                s2 = wave(t, 0, 2)
                p["pelvis"] = {"loc": (0, 0, 0.014 * s), "rot": (0.02 * s, 0, 0.03 * wave(t, pi / 2, 1.0))}
                p["spine_01"] = {"rot": (0.02 * s2, 0, 0)}
                p["spine_02"] = {"rot": (0.02 * s2, 0, 0)}
                p["head"] = {"rot": (0.03 * wave(t, 0.4), 0, 0.10 * wave(t, pi / 2, 1.0))}
                p["upper_arm_l"] = {"rot": (0.04 * s, 0, 0.02 * s2)}
                p["upper_arm_r"] = {"rot": (0.04 * s, 0, -0.02 * s2)}
                p["forearm_l"] = {"rot": (-0.08 + 0.04 * s, 0, 0)}
                p["forearm_r"] = {"rot": (-0.10 + 0.04 * s, 0, 0)}
            return p
        return fn

    clips = {
        "idle": (30, True, vort_pose("idle")),
        "walk": (30, True, vort_pose("walk")),
        "run": (24, True, vort_pose("run")),
        "aim": (30, True, vort_pose("aim")),
        "fire": (18, False, vort_pose("fire")),
        "hurt": (18, False, vort_pose("hurt")),
        "die": (18, False, vort_pose("die")),
    }
    create_actions(asset, rig, clips)
    clip_manifest = {k: {"loop": bool(v[1])} for k, v in clips.items()}
    rig_manifest = {
        "body": "pelvis",
        "head": "head",
        "jaw": "jaw",
        "weapon": "weapon_r",
        "legs": [
            {"hip": "thigh_l", "knee": "calf_l", "end": "foot_l", "foot": "foot_l", "side": 1},
            {"hip": "thigh_r", "knee": "calf_r", "end": "foot_r", "foot": "foot_r", "side": -1},
        ],
        "arms": [
            {"upper": "upper_arm_l", "lower": "forearm_l", "hand": "hand_l", "side": 1},
            {"upper": "upper_arm_r", "lower": "forearm_r", "hand": "hand_r", "side": -1},
        ],
        "eyes": [],
    }
    add_manifest(asset, rig_manifest, clip_manifest, TEXTURES)
    return save_blend(asset)


def main():
    os.makedirs(RAW_ROOT, exist_ok=True)
    build_yorp()
    build_garg()
    build_vorticon()
    shutil.rmtree(TMP_TEXTURE_DIR, ignore_errors=True)


main()
