# Generates the raw enemy .blend assets under ./assets/common/enemies.
# Run with: blender -b --python tools/common/enemies/generate.py -- <repo-root>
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
from mathutils import Vector, Euler

import numpy as np

TOOLS_DIR = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
if TOOLS_DIR not in sys.path:
    sys.path.insert(0, TOOLS_DIR)

argv = sys.argv
args = argv[argv.index("--") + 1:] if "--" in argv else []
REPO_ROOT = os.path.abspath(args[0]) if args else os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
RAW_ROOT = os.path.join(REPO_ROOT, "assets", "common", "enemies")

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
                  emissive=(0.0, 0.0, 0.0), double_sided=False, tint=None):
    albedo_name = name + "_albedo"
    surface_name = name + "_surface"
    albedo_arr, surface_arr = texture_for(kind, size, zlib.crc32(name.encode()) % 100000)
    if tint:
        rgb = albedo_arr[:, :, :3].astype(float)
        value = rgb.mean(axis=2, keepdims=True)
        grain = np.clip(1 + 0.48 * (value / max(value.mean(), 1) - 1), 0.65, 1.3)
        albedo_arr[:, :, :3] = np.clip(grain * np.array(tint), 0, 255)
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
    from common.support import alert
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
        alert.key(arm, clip_name, frames)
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
    bpy.context.preferences.filepaths.save_version = 0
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
    skin = make_material("yorp_skin", "yorp_green", 1024, (0.34, 0.42, 0.24), 58, tint=(108, 222, 52))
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

    # Sweep the stalk forward from the shoulders into the eye socket.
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
    verts, faces = [], []
    for i in range(17):
        t = i/16
        r = .076+.095*(1-t)**3
        y = -.038*t + .045*sin(pi*t)
        for j in range(32):
            theta = j*pi/16
            verts.append((r*math.cos(theta), y+r*sin(theta), .73+.39*t))
            if i:
                a, b = (i-1)*32+j, (i-1)*32+(j+1)%32
                faces.append((a,b,b+32,a+32))
    add_polygon(neck_parts, "yorp_neck", verts, faces, skin, neck_weight, export)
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
    for x, z, r in [(-.017, 1.238, .014), (.018, 1.201, .006)]:
        add_sphere(pupil_parts, "catchlight", (x, -.26, z), (r, .005, r), eye, {"eye": 1}, 14, 8)
    join_part(pupil_parts, "yorp_pupil", root, rig, export)

    # Project the grin onto the same tapered cross sections as the belly.
    mouth_parts = []
    verts, faces = [], []
    for i in range(33):
        u = i/16-1
        for j in range(9):
            z = .485+.052*u*u-(.178*(1-u*u)+.009)*(1-j/8)
            cross = Vector((1, 1, (z-.45)/.41))
            yorp_body(cross)
            x = .27*u
            y = -.35*cross.y*math.sqrt(1-cross.z**2-(x/(.41*cross.x))**2)
            k = len(verts)
            if i and j:
                faces.append((k-10, k-1, k, k-9))
            verts.append((x, y-.006, z))
    add_polygon(mouth_parts, "yorp_smile", verts, faces, mouth, {"pelvis": 1}, export)
    join_part(mouth_parts, "yorp_mouth", root, rig, export)

    tongue_parts = []
    add_sphere(tongue_parts, "yorp_tongue", (0, -.281, .35), (.085, .019, .032), tongue, {"pelvis": 1}, 28, 14)
    join_part(tongue_parts, "yorp_tongue", root, rig, export)

    tooth_parts = []
    add_box(tooth_parts, "yorp_tooth", (.056, -.29, .458), (.076, .032, .075), teeth, {"pelvis": 1}, bevel=.012, collection=export)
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
            if kind in ("walk", "run"):
                cycles = 2 if kind == "run" else 1
                stride = 1.25 if kind == "run" else 1.0
                s = wave(t, 0, cycles)
                p["pelvis"] = {"loc": (0.035 * stride * wave(t, pi / 2, cycles), 0, 0.015 * stride * abs(s)), "rot": (0, 0, 0.06 * stride * s)}
                p["leg_l_01"] = {"rot": (0.56 * stride * s, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.56 * stride * s, 0, 0)}
                p["leg_l_02"] = {"rot": (-0.25 * max(0, s), 0, 0)}
                p["leg_r_02"] = {"rot": (-0.25 * max(0, -s), 0, 0)}
                p["neck_01"] = {"rot": (0.08 * wave(t, -0.4, cycles), 0, 0.06 * wave(t, pi / 2, cycles))}
                p["neck_02"] = {"rot": (0.06 * wave(t, 0.5, cycles), 0, -0.08 * wave(t, 0, cycles))}
                p["head"] = {"rot": (0.04 * wave(t, pi, cycles), 0, 0.05 * wave(t, 0.3, cycles))}
            elif kind in ("jump", "land"):
                # Local Y on the upright pelvis is vertical; physics moves the root.
                jumping = kind == "jump"
                tuck = sin(pi * t) if jumping else 0
                squash = sin(pi * min(1, t * 5)) if jumping else sin(pi * t)
                bend = 0.8 * tuck + 0.6 * squash
                p["pelvis"] = {"loc": (0, 0.05 * tuck - 0.025 * squash, 0)}
                for side in ("l", "r"):
                    p[f"leg_{side}_01"] = {"rot": (-bend, 0, 0)}
                    p[f"leg_{side}_02"] = {"rot": (1.7 * bend, 0, 0)}
                    p[f"leg_{side}_03"] = {"rot": (-0.7 * bend, 0, 0)}
                p["neck_01"] = {"rot": (0.34 * squash - 0.22 * tuck, 0, 0)}
                p["neck_02"] = {"rot": (-0.18 * squash + 0.14 * tuck, 0, 0)}
                p["head"] = {"rot": (-0.16 * squash + 0.08 * tuck, 0, 0)}
            elif kind == "dead":
                p["root"] = {"loc": (0, 0.285, 0), "rot": (-pi / 2, 0, 0)}
                p["neck_01"] = {"rot": (0.12, 0, 0)}
                p["head"] = {"rot": (0.18, 0, 0.28)}
                p["leg_l_01"] = {"rot": (-0.42, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.22, 0, 0)}
            elif kind == "alert":
                p["pelvis"] = {"loc": (0, 0, 0.045), "rot": (-0.06, 0, 0)}
                p["neck_01"] = {
                    "rot": (-0.22 + 0.04 * wave(t, 0, 2), 0, 0.10 * wave(t))
                }
                p["neck_02"] = {"rot": (-0.12, 0, -0.14 * wave(t))}
                p["head"] = {"rot": (-0.08, 0, 0.10 * wave(t, 0.5))}
                p["eye"] = {"rot": (0.06 * wave(t, 0, 2), 0, 0.16 * wave(t))}
                p["leg_l_01"] = {"rot": (-0.18, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.18, 0, 0)}
            elif kind == "attack":
                base = sin(pi * t)
                p["pelvis"] = {
                    "loc": (0, 0.18 * base, 0.12 * base),
                    "rot": (-0.28 * base, 0, 0),
                }
                p["neck_01"] = {"rot": (-0.38 * base, 0, 0)}
                p["neck_02"] = {"rot": (0.20 * base, 0, 0)}
                p["head"] = {"rot": (-0.14 * base, 0, 0)}
                p["leg_l_01"] = {"rot": (-0.55 * base, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.55 * base, 0, 0)}
            elif kind == "hurt":
                base = sin(pi * min(1.0, t * 1.6))
                p["pelvis"] = {
                    "loc": (0, 0.09 * base, 0),
                    "rot": (0.24 * base, 0, 0.16 * base),
                }
                p["neck_01"] = {"rot": (0.30 * base, 0, -0.24 * base)}
                p["neck_02"] = {"rot": (0.22 * base, 0, 0.22 * base)}
                p["head"] = {"rot": (0.18 * base, 0, 0.20 * base)}
            elif kind == "die":
                # Brief off-balance stagger; the runtime adds the gravity-driven
                # fall so it can vary direction, roll, and timing per hit.
                wobble = sin(2 * pi * 2.0 * t) * (1.0 - t)
                stagger = sin(pi * min(1.0, t * 1.3))
                p["pelvis"] = {
                    "loc": (0.028 * wobble, 0.015 * stagger, -0.025 * stagger),
                    "rot": (0.10 * stagger, 0, 0.18 * wobble),
                }
                p["leg_l_01"] = {"rot": (0.22 * stagger + 0.12 * wobble, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.18 * stagger - 0.12 * wobble, 0, 0)}
                p["neck_01"] = {"rot": (0.22 * stagger, 0, 0.28 * wobble)}
                p["neck_02"] = {"rot": (-0.18 * stagger, 0, 0.22 * wobble)}
                p["head"] = {"rot": (0.25 * stagger, 0, 0.18 * wobble)}
            else:
                s = wave(t)
                p["pelvis"] = {
                    "loc": (0, 0, 0.016 * s),
                    "rot": (0.02 * s, 0, 0.035 * wave(t, pi / 2)),
                }
                p["neck_01"] = {"rot": (0.010 * wave(t, 0.2), 0, 0.08 * s)}
                p["neck_02"] = {
                    "rot": (
                        0.008 * wave(t, 0.5),
                        0,
                        -0.10 * wave(t, pi / 4),
                    )
                }
                p["head"] = {"rot": (0.015 * wave(t, pi), 0, 0.06 * s)}
                p["eye"] = {"rot": (0.05 * wave(t, pi / 2, 2), 0, 0.12 * s)}
            return p

        return fn

    clips = {
        "walk": (30, True, yorp_pose("walk")),
        "run": (24, True, yorp_pose("run")),
        "jump": (24, False, yorp_pose("jump")),
        "land": (11, False, yorp_pose("land")),
        "dead": (24, True, yorp_pose("dead")),
        "think": (30, True, yorp_pose("think")),
        "idle": (30, True, yorp_pose("idle")),
        "alert": (18, False, yorp_pose("alert")),
        "attack": (24, False, yorp_pose("attack")),
        "hurt": (18, False, yorp_pose("hurt")),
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
        "eyes": [
            {"pivot": "eye", "gaze": "eye", "origin": [0.0, 1.215, 0.175], "side": 0}
        ],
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
    # references/artstyle/enemies/garg.png: broad green diamond, white grin.
    skin = make_material(
        "garg_skin", "garg_green", 1024, (0.34, 0.42, 0.24), 58, tint=(56, 187, 69)
    )
    pupil = make_material("garg_pupil", "pupil_black", 128)
    eye = make_material("garg_eye", "eye_white", 512, (0.45, 0.45, 0.40), 96)
    iris = make_material(
        "garg_iris", "iris_red", 512, (0.28, 0.28, 0.28), 80, (0.10, 0.0, 0.0),
        tint=(185, 12, 12)
    )
    mouth = make_material("garg_mouth", "mouth_inner", 512, (0.22, 0.22, 0.22), 40)
    tongue = make_material("garg_tongue", "tongue_red", 512, (0.34, 0.34, 0.34), 62)
    teeth = make_material("garg_teeth", "teeth_ivory", 512, (0.44, 0.44, 0.40), 76,
                          (0.12, 0.12, 0.12), tint=(255, 254, 250))

    # Equal-sized eyes: apparent size differences come from depth and perspective.
    radius = 0.195
    stalks = [
        (side, (sign * 0.29, -0.05, 1.05), (sign * 0.32, -0.09, 1.40),
         (sign * 0.36, -0.14, 1.75))
        for side, sign in (("l", -1), ("r", 1))
    ]
    bones = [
        ("root", (0, 0, 0), (0, 0, 0.20), None),
        ("pelvis", (0, 0, 0.56), (0, 0, 0.96), "root"),
        ("spine", (0, 0, 0.96), (0, -0.02, 1.34), "pelvis"),
        ("jaw", (0, -0.25, 0.72), (0, -0.54, 0.46), "spine"),
        ("tongue_01", (0, -0.40, 0.51), (0, -0.49, 0.51), "jaw"),
        ("tongue_02", (0, -0.49, 0.51), (0, -0.57, 0.52), "tongue_01"),
        ("leg_l_01", (0.28, 0, 0.46), (0.30, -0.02, 0.32), "pelvis"),
        ("leg_l_02", (0.30, -0.02, 0.32), (0.31, -0.05, 0.19), "leg_l_01"),
        ("leg_l_03", (0.31, -0.05, 0.19), (0.31, -0.34, 0.11), "leg_l_02"),
        ("leg_r_01", (-0.28, 0, 0.46), (-0.30, -0.02, 0.32), "pelvis"),
        ("leg_r_02", (-0.30, -0.02, 0.32), (-0.31, -0.05, 0.19), "leg_r_01"),
        ("leg_r_03", (-0.31, -0.05, 0.19), (-0.31, -0.34, 0.11), "leg_r_02"),
    ]
    for side, base, joint, tip in stalks:
        stem = "eye_" + side
        x, y, z = tip
        bones.extend([
            (stem + "_01", base, joint, "spine"),
            (stem + "_02", joint, tip, stem + "_01"),
            (stem + "_03", tip, (x, y - radius, z), stem + "_02"),
        ])
    rig = make_rig(asset, root, export, bones)

    def garg_body(co):
        z = co.z
        co.x *= 1 - 0.32 * abs(z) ** 1.4
        co.y *= 1 - 0.15 * z * z

    def body_weight(co):
        z = co.z
        if z < 0.90:
            return {"pelvis": 1.0}
        if z < 1.22:
            t = (z - 0.90) / 0.32
            return {"pelvis": 1 - t, "spine": t}
        return {"spine": 1.0}

    body_parts = []
    add_sphere(
        body_parts,
        "garg_body_core",
        (0, 0.02, 0.735),
        (0.858, 0.515, 0.555),
        skin,
        body_weight,
        segments=60,
        rings=34,
        local_deform=garg_body,
    )
    join_part(body_parts, "garg_body", root, rig, export)

    # Blend the stalks across the two spring joints and into the eye hoods.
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

    eyes = []
    for side, base, joint, tip in stalks:
        x, y, z = tip
        stem = "eye_" + side
        weights = stalk_weight_factory(
            [base[2], joint[2], z], ["spine", stem + "_01", stem + "_02"]
        )
        stalk = []
        width = radius * 0.55
        add_capsule(stalk, "stem", base, joint, width * 1.3, width, skin, weights, 24)
        add_cone(stalk, "tip", joint, tip, width, width * 0.85, skin, weights, 24)
        w = {stem + "_03": 1}
        add_sphere(stalk, "hood", tip, (radius * 1.06, radius, radius * 1.1), skin, w)
        join_part(stalk, "garg_stalk_" + side, root, rig, export)
        y -= radius * 0.42
        add_sphere(eyes, "white", (x, y, z), (radius * 0.95, radius * 0.84, radius), eye, w)
        y -= radius * 0.8
        add_sphere(eyes, "iris", (x, y, z), (0.081, 0.028, 0.085), iris, w, 24, 14)
        y -= 0.025
        add_sphere(eyes, "pupil", (x, y, z), (0.024, 0.009, 0.032), pupil, w, 18, 10)
        add_sphere(
            eyes,
            "glint",
            (x - 0.012, y - 0.008, z + 0.015),
            (0.01, 0.004, 0.01),
            eye,
            w,
            12,
            8,
        )
    join_part(eyes, "garg_eyes", root, rig, export)

    # Wrap the entire grin around the body. The cavity and green lip share
    # a continuous jaw-weight gradient so the corners stretch during bites.
    def mouth_weight(co):
        lower = min(1, max(0, (0.84 - co.z) / 0.23))
        return {"jaw": lower, "spine": 1 - lower}

    def maw(co):
        co.x *= 1 - 0.35 * abs(co.z) ** 1.4
        co.y += 1.65 * co.x ** 2

    mouth_parts = []
    add_sphere(mouth_parts, "cavity", (0, -0.46, 0.735), (0.771, 0.126, 0.396),
               mouth, mouth_weight, 64, 32, local_deform=maw)
    join_part(mouth_parts, "garg_mouth", root, rig, export)

    lip = []
    vertices, faces = [], []
    for i in range(80):
        a = 2 * pi * i / 80
        x = cos(a) * (1 - 0.35 * abs(sin(a)) ** 1.4)
        for j in range(12):
            b = 2 * pi * j / 12
            vertices.append((x * (0.763 + 0.077 * cos(b)),
                             -0.48 + 0.209 * x * x - 0.094 * sin(b),
                             0.735 + sin(a) * (0.398 + 0.073 * cos(b))))
            k, l = i * 12, (i + 1) % 80 * 12
            nxt = (j + 1) % 12
            faces.append((k + j, l + j, l + nxt, k + nxt))
    add_polygon(lip, "lip", vertices, faces, skin, mouth_weight, export)
    join_part(lip, "garg_lip", root, rig, export)

    tongue_parts = []

    def tongue_weight(co):
        y = co.y
        if y > -0.46:
            return {"tongue_01": 1.0}
        if y > -0.53:
            t = (-0.46 - y) / 0.07
            return {"tongue_01": 1 - t, "tongue_02": t}
        return {"tongue_02": 1.0}

    add_sphere(
        tongue_parts,
        "garg_tongue_base",
        (0, -0.438, 0.486),
        (0.205, 0.125, 0.068),
        tongue,
        tongue_weight,
        segments=36,
        rings=18,
    )
    add_sphere(
        tongue_parts,
        "garg_tongue_mid",
        (0, -0.475, 0.498),
        (0.150, 0.105, 0.052),
        tongue,
        tongue_weight,
        segments=32,
        rings=16,
    )
    add_sphere(
        tongue_parts,
        "garg_tongue_tip",
        (0, -0.520, 0.506),
        (0.105, 0.072, 0.038),
        tongue,
        tongue_weight,
        segments=28,
        rings=14,
    )
    join_part(tongue_parts, "garg_tongue", root, rig, export)

    def incisor(co):
        for axis in range(3):
            co[axis] = math.copysign(abs(co[axis]) ** 0.43, co[axis])

    for row, bone, sign in (("upper", "spine", 1), ("lower", "jaw", -1)):
        parts = []
        for i in range(-2, 3):
            x = i * 0.206
            height = 0.126 - 0.016 * abs(i)
            center = (x, -0.548 + 0.48 * x * x, 0.735 + sign * (0.084 + height))
            add_sphere(parts, "incisor", center, (0.094, 0.055, height),
                       teeth, {bone: 1}, 24, 14, rotation=(0, 0, x), local_deform=incisor)
        join_part(parts, "garg_teeth_" + row, root, rig, export)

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

        add_capsule(
            foot_parts,
            "garg_leg_" + side,
            (0.28 * sx, 0.0, 0.45),
            (0.31 * sx, -0.04, 0.19),
            0.186,
            0.144,
            skin,
            leg_w,
            segments=24,
        )
        add_sphere(
            foot_parts,
            "garg_calf_" + side,
            (0.294 * sx, 0.028, 0.34),
            (0.183, 0.19, 0.207),
            skin,
            leg_w,
            22,
            14,
        )
        add_sphere(
            foot_parts,
            "garg_foot_%s" % side,
            (0.41 * sx, -0.13, 0.115),
            (0.244, 0.305, 0.115),
            skin,
            w,
            segments=34,
            rings=18,
        )
        add_sphere(
            foot_parts,
            "garg_toe_%s_in" % side,
            (0.41 * sx - 0.09, -0.355, 0.086),
            (0.080, 0.110, 0.078),
            skin,
            w,
            segments=22,
            rings=12,
        )
        add_sphere(
            foot_parts,
            "garg_toe_%s_out" % side,
            (0.41 * sx + 0.09, -0.355, 0.086),
            (0.080, 0.110, 0.078),
            skin,
            w,
            segments=22,
            rings=12,
        )
        join_part(foot_parts, "garg_foot_" + side, root, rig, export)

    def garg_pose(kind):
        def fn(t, f, n):
            p = {}
            if kind in ("walk", "run"):
                s = wave(t)
                amp = 1.0 if kind == "walk" else 1.55
                p["pelvis"] = {
                    "loc": (0.055 * wave(t, pi / 2), 0, 0.030 * abs(s)),
                    "rot": (0.05 * amp * abs(s), 0, 0.09 * s),
                }
                p["spine"] = {"rot": (-0.04 * amp * s, 0, -0.075 * s)}
                p["leg_l_01"] = {"rot": (0.40 * amp * s, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.40 * amp * s, 0, 0)}
                p["leg_l_02"] = {"rot": (-0.20 * amp * max(0, s), 0, 0)}
                p["leg_r_02"] = {"rot": (-0.20 * amp * max(0, -s), 0, 0)}
                p["jaw"] = {"rot": (0.025 * abs(s), 0, 0)}
                if kind == "run":
                    p["spine"] = {"rot": (0.23 + 0.06 * abs(s), 0, -0.09 * s)}
                    p["jaw"] = {"rot": (0.2 + 0.06 * abs(s), 0, 0)}
            elif kind in ("jump", "land"):
                lift = sin(pi * t)
                airborne = kind == "jump"
                bend = (0.98 if airborne else 0.59) * lift
                p["pelvis"] = {"loc": (0, 0.04 * lift if airborne else -0.045 * lift ** 2, 0)}
                p["spine"] = {"rot": ((-0.09 if airborne else 0.18) * lift, 0, 0)}
                for side in ("l", "r"):
                    p[f"leg_{side}_01"] = {"rot": (-bend, 0, 0)}
                    p[f"leg_{side}_02"] = {"rot": (2 * bend, 0, 0)}
                    p[f"leg_{side}_03"] = {"rot": (-bend, 0, 0)}
                    p[f"eye_{side}_01"] = {"rot": ((-0.24 if airborne else 0.28) * lift, 0, 0)}
                p["jaw"] = {"rot": (0.14 * lift, 0, 0)}
            elif kind == "think":
                scan = wave(t)
                p["spine"] = {"rot": (0.025 * wave(t, 0, 2), 0.035 * scan, 0)}
                p["eye_l_03"] = {"rot": (0, 0, 0.37 * wave(t, 0.4))}
                p["eye_r_03"] = {"rot": (0, 0, 0.37 * scan)}
            elif kind == "aim":
                # Brace for a charge, keeping both eyes trained straight ahead.
                pulse = 0.025 * wave(t, 0, 2)
                # Counter-rotate the lean in model space to keep both pupils level.
                for bone, pitch in (("spine", 0.14 + pulse), ("eye_l_01", 0.28),
                                    ("eye_r_01", 0.28), ("eye_l_03", -0.42 - pulse),
                                    ("eye_r_03", -0.42 - pulse)):
                    axes = rig.data.bones[bone].matrix_local.to_3x3()
                    delta = Euler((pitch, 0, 0)).to_matrix()
                    p[bone] = {"rot": (axes.transposed() @ delta @ axes).to_euler()}
                p["jaw"] = {"rot": (0.10 + pulse, 0, 0)}
            elif kind == "alert":
                p["spine"] = {"rot": (0.12, 0, 0.04 * wave(t))}
                p["eye_l_01"] = {"rot": (0.19, 0, 0.09 * wave(t))}
                p["eye_r_01"] = {"rot": (0.15, 0, -0.07 * wave(t))}
                p["jaw"] = {"rot": (0.14 + 0.04 * wave(t), 0, 0)}
            elif kind == "attack":
                wind = sin(pi * min(1.0, t / 0.55))
                snap = sin(pi * max(0.0, (t - 0.5) / 0.5))
                p["pelvis"] = {"loc": (0, 0, 0.07 * snap), "rot": (0.06 * snap, 0, 0)}
                p["spine"] = {"rot": (0.12 * snap, 0, 0)}
                p["jaw"] = {"rot": (0.36 * wind - 0.08 * snap, 0, 0)}
                p["eye_l_01"] = {"rot": (-0.16 * snap, 0, 0)}
                p["eye_r_01"] = {"rot": (-0.16 * snap, 0, 0)}
            elif kind == "hurt":
                base = sin(pi * min(1.0, t * 1.6))
                p["pelvis"] = {
                    "loc": (0, 0.10 * base, 0),
                    "rot": (0.22 * base, 0, 0.12 * base),
                }
                p["spine"] = {"rot": (0.24 * base, 0, -0.16 * base)}
                p["jaw"] = {"rot": (0.12 * base, 0, 0)}
                p["eye_l_01"] = {"rot": (0.28 * base, 0, -0.22 * base)}
                p["eye_r_01"] = {"rot": (0.28 * base, 0, 0.20 * base)}
            elif kind == "die":
                # Off-balance stagger; runtime rotates the root to the floor.
                wobble = sin(2 * pi * 2.0 * t) * (1.0 - t)
                stagger = sin(pi * min(1.0, t * 1.3))
                p["pelvis"] = {
                    "loc": (0.04 * wobble, 0.02 * stagger, -0.03 * stagger),
                    "rot": (0.10 * stagger, 0, 0.14 * wobble),
                }
                p["spine"] = {"rot": (0.12 * stagger, 0, 0.20 * wobble)}
                p["jaw"] = {"rot": (0.16 * stagger, 0, 0)}
                p["eye_l_01"] = {"rot": (0.25 * stagger, 0, 0.28 * wobble)}
                p["eye_r_01"] = {"rot": (-0.20 * stagger, 0, -0.24 * wobble)}
                p["leg_l_01"] = {"rot": (0.20 * stagger, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.16 * stagger, 0, 0)}
            elif kind == "dead":
                base = 0.018 * wave(t, 0, 2)
                p["root"] = {"loc": (0, 0.535, 0), "rot": (-pi / 2, 0, 0)}
                p["jaw"] = {"rot": (0.14 + base, 0, 0)}
                p["eye_l_01"] = {"rot": (0.55, 0, 0.30 + base * 3)}
                p["eye_r_01"] = {"rot": (-0.35, 0, -0.22)}
                p["leg_l_01"] = {"rot": (-0.40, 0, 0)}
                p["leg_r_01"] = {"rot": (-0.40, 0, 0)}
            else:
                s = wave(t)
                s2 = wave(t, 0, 2)
                p["pelvis"] = {
                    "loc": (0, 0, 0.016 * s),
                    "rot": (0.02 * s, 0, 0.035 * wave(t, pi / 2, 1.0)),
                }
                p["spine"] = {"rot": (0.025 * s2, 0, 0)}
                p["jaw"] = {"rot": (0.018 + 0.022 * max(0, s2), 0, 0)}
            if kind not in ("die", "dead"):
                # Sweep each stem on a small ellipse, out of phase. Counter
                # the bend at the eyeball when braced for a straight charge.
                for side, phase in (("l", 0), ("r", 2.1)):
                    motion = Euler((0.14 * wave(t, phase + pi / 2),
                                    0.18 * wave(t, phase), 0)).to_matrix()
                    bone = f"eye_{side}_02"
                    axes = rig.data.bones[bone].matrix_local.to_3x3()
                    p[bone] = {"rot": (axes.transposed() @ motion @ axes).to_euler()}
                    if kind == "aim":
                        bone = f"eye_{side}_03"
                        axes = rig.data.bones[bone].matrix_local.to_3x3()
                        counter = axes.transposed() @ motion.transposed() @ axes
                        p[bone]["rot"] = (counter @ Euler(p[bone]["rot"]).to_matrix()).to_euler()
            return p

        return fn

    clips = {
        "think": (60, True, garg_pose("think")),
        "aim": (24, True, garg_pose("aim")),
        "jump": (24, False, garg_pose("jump")),
        "land": (12, False, garg_pose("land")),
        "idle": (30, True, garg_pose("idle")),
        "walk": (30, True, garg_pose("walk")),
        "run": (24, True, garg_pose("run")),
        "attack": (30, False, garg_pose("attack")),
        "alert": (18, False, garg_pose("alert")),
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
            {
                "pivot": f"eye_{side}_01",
                "gaze": f"eye_{side}_03",
                "origin": [x, z, -y + radius * 0.42],
                "side": -1 if side == "l" else 1,
            }
            for side, _, _, (x, y, z) in stalks
        ],
    }
    add_manifest(asset, rig_manifest, clip_manifest, TEXTURES)
    return save_blend(asset)


# ---------------------------------------------------------------------------
# Vorticon family
# ---------------------------------------------------------------------------


def build_vorticon(role):
    asset = "vorticon_" + role
    armed = role == "grunt"
    ninja = role == "ninja"
    mother = role == "woman"
    guard = role == "guard"
    elder = role == "elder"
    scene, export, source = reset_scene(asset)
    root = bpy.data.objects.new(asset + "_root", None)
    export.objects.link(root)
    colors = {
        "guard": ((48, 62, 187), (32, 161, 181), (122, 214, 248)),
        "grunt": ((244, 179, 30), (23, 102, 122), (204, 54, 35)),
        "ninja": ((35, 34, 53), (62, 62, 86), (185, 26, 47)),
        "woman": ((64, 150, 73), (44, 85, 74), (250, 169, 41)),
        "elder": ((58, 38, 94), (24, 20, 36), (218, 168, 64)),
    }
    cloth, leather, trim = colors[role]

    def material(key, color, kind="uniform_navy", size=128):
        return make_material(asset + "_" + key, kind, size, tint=color)

    skin = material(
        "skin", (142, 210, 249) if elder else (39, 151, 167) if not mother else (28, 158, 143), "skin_blue", 512
    )
    uniform = material("uniform", cloth, size=512)
    gear = material("gear", leather, "gear_teal", 256)
    accent = material("trim", trim)
    muzzle = material("muzzle", (186, 226, 255) if elder else (129, 210, 206), "skin_blue", 256)
    dark = material("dark", (19, 22, 38))
    metal = material("metal", (151, 166, 184), "weapon_metal")
    eye = material("eye", (255, 249, 218), "eye_white")
    iris = material("iris", (254, 145, 22), "iris_amber")
    mouth = material("mouth", (68, 15, 41), "mouth_inner")
    tongue = material("tongue", (228, 70, 91), "tongue_red")
    teeth = material("teeth", (247, 232, 197), "teeth_ivory")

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
    if not armed:
        bones = [b for b in bones if b[0] not in ("forearm_r", "hand_r", "weapon_r")]
        bones.extend(
            [
                (
                    "forearm_r",
                    (-0.42, -0.02, 1.25),
                    (-0.42, -0.16, 1.05),
                    "upper_arm_r",
                ),
                ("hand_r", (-0.42, -0.16, 1.05), (-0.42, -0.24, 0.98), "forearm_r"),
            ]
        )
    for side, sign in (("l", 1), ("r", -1)):
        bones.append(
            (
                "eye_" + side,
                (0.092 * sign, -0.227, 1.855),
                (0.092 * sign, -0.29, 1.855),
                "head",
            )
        )
    if elder:
        bones.extend([
            ("knuckles_r", (-.435, -.295, 1.01), (-.435, -.362, 1.01), "hand_r"),
            ("fingers_r", (-.435, -.362, 1.01), (-.435, -.45, 1.01), "knuckles_r"),
            ("staff", (-.44, -.29, 0), (-.44, -.29, 1), "root"),
            ("beard", (0, -.30, 1.60), (0, -.36, 1.04), "head"),
            ("robe", (0, .1, 1.06), (0, .1, .34), "pelvis"),
        ])
    rig = make_rig(asset, root, export, bones)

    parts = []

    def finish(name):
        join_part(parts, asset + "_" + name, root, rig, export)
        parts.clear()

    def weights(bone):
        return {bone: 1.0} if isinstance(bone, str) else bone

    def oval(bone, mat, center, radii, tilt=0, n=16):
        add_sphere(
            parts,
            "oval",
            center,
            radii,
            mat,
            weights(bone),
            segments=n,
            rings=n // 2,
            rotation=(0, tilt, 0),
        )

    def block(bone, mat, center, size, bevel=0.009, tilt=0):
        add_box(
            parts,
            "panel",
            center,
            size,
            mat,
            weights(bone),
            rotation=(0, tilt, 0),
            bevel=bevel,
        )

    def sweep(bone, mat, rows, n=16):
        """Elliptical cross sections, with one continuous cylindrical UV strip."""
        verts, faces = [], []
        for i, (x, y, z, rx, ry) in enumerate(rows):
            for j in range(n):
                angle = 2 * pi * j / n
                verts.append((x + rx * cos(angle), y + ry * sin(angle), z))
                if i:
                    a = (i - 1) * n + j
                    b = (i - 1) * n + (j + 1) % n
                    faces.append((a, b, b + n, a + n))
        faces.extend(
            [tuple(reversed(range(n))), tuple(range(len(verts) - n, len(verts)))]
        )
        if rows[-1][2] < rows[0][2]:
            faces = [tuple(reversed(face)) for face in faces]
        obj = add_polygon(parts, "loft", verts, faces, mat, weights(bone), export)
        mesh = obj.data
        for poly in list(mesh.polygons)[:-2]:
            for li in poly.loop_indices:
                row, col = divmod(mesh.loops[li].vertex_index, n)
                if col == 0 and poly.index % n == n - 1:
                    col = n
                mesh.uv_layers[0].data[li].uv = (col / n, row / (len(rows) - 1))

    def segment(bone, mat, a, b, r, tip):
        add_cone(parts, "segment", a, b, r, tip, mat, weights(bone), vertices=14)

    def torso_weights(v):
        if v.z < 1.1:
            return {"pelvis": 1}
        t = min(1, (v.z - 1.1) / 0.2)
        if t < 1:
            return {"pelvis": 1 - t, "spine_01": t}
        t = min(1, (v.z - 1.3) / 0.16)
        return {"spine_01": 1 - t, "spine_02": t}

    width = 0.357 if guard else 0.273 if ninja else 0.31
    waist = 0.285 if mother else 0.21 if ninja else 0.244
    sweep(
        torso_weights,
        uniform,
        [
            (0, 0, z, x, y)
            for z, x, y in [
                (0.79, 0.228, 0.148),
                (0.86, 0.285, 0.195),
                (0.97, waist + 0.03, 0.192),
                (1.07, waist, 0.17),
                (1.18, waist + 0.012, 0.19),
                (1.36, width, 0.22),
                (1.47, width, 0.203),
                (1.55, 0.243, 0.16),
                (1.59, 0.15, 0.12),
            ]
        ],
        32,
    )
    if mother:
        sweep(
            "pelvis",
            uniform,
            [
                (0, 0, 0.674, 0.382, 0.25),
                (0, 0, 0.76, 0.36, 0.24),
                (0, 0, 1.02, 0.293, 0.189),
            ],
            32,
        )
        sweep(
            "pelvis",
            accent,
            [(0, 0, 0.67, 0.385, 0.253), (0, 0, 0.702, 0.38, 0.252)],
            32,
        )
    sweep(
        "pelvis",
        dark,
        [(0, 0, 1, waist + 0.035, 0.202), (0, 0, 1.095, waist + 0.024, 0.193)],
        32,
    )
    block("pelvis", metal, (0, -0.2, 1.05), (0.134, 0.045, 0.1))
    block("pelvis", accent, (0, -0.227, 1.05), (0.075, 0.018, 0.055))
    for s in (-1, 1):
        block("pelvis", gear, (0.193 * s, -0.134, 1.02), (0.098, 0.103, 0.14), 0.016)
        block("pelvis", dark, (0.193 * s, -0.185, 1.045), (0.102, 0.017, 0.05))
        oval("pelvis", metal, (0.193 * s, -0.196, 1.04), (0.012, 0.007, 0.012), n=10)
        block(
            "spine_02",
            accent,
            (0.076 * s, -0.218, 1.395),
            (0.191, 0.026, 0.043),
            0.008,
            -0.47 * s,
        )
    oval("spine_02", dark, (0, -0.221, 1.37), (0.053, 0.023, 0.06))
    oval("spine_02", accent, (0, -0.241, 1.37), (0.031, 0.012, 0.036))
    oval("neck", skin, (0, 0, 1.624), (0.127, 0.12, 0.13))
    oval("neck", accent if ninja else gear, (0, 0, 1.574), (0.212, 0.173, 0.061))
    if ninja:
        for s in (-1, 1):
            sweep(
                "neck",
                accent,
                [
                    (0, 0.153, 1.56, 0.055, 0.028),
                    (0.126 * s, 0.26, 1.43, 0.068, 0.024),
                    (0.199 * s, 0.36, 1.26 + 0.04 * s, 0.016, 0.009),
                ],
            )
    finish("uniform")

    for side, s in (("l", 1), ("r", -1)):
        thigh, calf, foot = ("thigh_" + side, "calf_" + side, "foot_" + side)
        x = 0.17 * s
        sweep(
            thigh,
            uniform,
            [
                (x, -0.02, 0.49, 0.097, 0.101),
                (x, 0, 0.65, 0.125, 0.139),
                (x, 0, 0.79, 0.142, 0.154),
                (0.146 * s, 0, 0.94, 0.133, 0.14),
            ],
        )
        oval({thigh: 0.5, calf: 0.5}, uniform, (x, -0.02, 0.526), (0.105, 0.112, 0.107))
        sweep(
            calf,
            uniform,
            [
                (x, 0, 0.17, 0.078, 0.08),
                (x, 0.013, 0.36, 0.108, 0.117),
                (x, -0.015, 0.52, 0.093, 0.096),
            ],
        )
        sweep(
            calf,
            gear,
            [
                (x, 0, 0.11, 0.097, 0.105),
                (x, 0, 0.24, 0.10, 0.112),
                (x, 0, 0.38, 0.122, 0.138),
            ],
        )
        sweep(calf, dark, [(x, 0, 0.355, 0.125, 0.141), (x, 0, 0.397, 0.126, 0.141)])
        if guard or ninja:
            oval(calf, gear, (x, -0.108, 0.516), (0.092, 0.053, 0.097))
            block(calf, accent, (x, -0.162, 0.519), (0.103, 0.012, 0.022))
        sweep(
            foot,
            dark,
            [(x, -0.096, 0, 0.132, 0.232), (x, -0.096, 0.046, 0.14, 0.24)],
            24,
        )
        sweep(
            foot,
            gear,
            [
                (x, -0.096, 0.044, 0.138, 0.238),
                (x, -0.101, 0.093, 0.136, 0.226),
                (x, -0.066, 0.147, 0.112, 0.18),
                (x, 0, 0.194, 0.092, 0.101),
            ],
            24,
        )
        for i in (-1, 0, 1):
            segment(
                foot,
                teeth,
                (x + 0.066 * i, -0.263, 0.091),
                (x + 0.078 * i, -0.37 + 0.032 * abs(i), 0.048),
                0.035,
                0.004,
            )
        finish("leg_" + side)

        upper, lower, hand = "upper_arm_" + side, "forearm_" + side, "hand_" + side
        holding = armed and s < 0
        elbow = (0.42 * s, -0.02, 1.25)
        wrist = (-0.38, -0.22, 1.16) if holding else (0.42 * s, -0.16, 1.05)
        radius = 0.152 if guard else 0.112 if ninja else 0.13
        oval(
            upper,
            gear if guard else uniform,
            (0.291 * s, 0, 1.461),
            (radius, radius, radius),
        )
        segment(upper, uniform, (0.28 * s, 0, 1.48), elbow, radius * 0.92, 0.082)
        oval({upper: 0.5, lower: 0.5}, uniform, elbow, (0.092, 0.094, 0.096))
        segment(lower, skin if mother else gear, elbow, wrist, 0.102, 0.067)
        cuff = Vector(wrist).lerp(Vector(elbow), 0.23)
        segment(lower, dark, cuff, wrist, 0.083, 0.08)
        segment(lower, accent, cuff, cuff.lerp(Vector(wrist), 0.27), 0.086, 0.085)
        oval(hand, skin, wrist, (0.071, 0.07, 0.069))
        if holding:
            oval(hand, skin, (-0.394, -0.281, 1.14), (0.067, 0.082, 0.082))
            for i in range(4):
                z = 1.19 - 0.035 * i
                oval(hand, skin, (-0.368, -0.35, z), (0.065, 0.027, 0.019), n=12)
                segment(
                    hand,
                    teeth,
                    (-0.321, -0.35, z),
                    (-0.299, -0.326, z - 0.019),
                    0.015,
                    0.002,
                )
            oval(hand, skin, (-0.32, -0.278, 1.157), (0.029, 0.066, 0.028))
        elif elder:
            # Flat open palms: thin in Z in the resting pose so raising the arm
            # forward turns the palm face toward the focused target.
            oval(hand, skin, (0.435 * s, -0.225, 1.012), (0.086, 0.108, 0.03), n=18)
            for i in range(4):
                fx = (0.432 + 0.039 * (i - 1.5)) * s
                if hand == "hand_r":
                    oval("knuckles_r", skin, (fx, -.328, 1.01), (.022, .055, .022), n=12)
                    oval("fingers_r", skin, (fx, -.401, 1.01), (.020, .059, .019), n=12)
                else:
                    oval(hand, skin, (fx, -0.357, 1.006), (0.019, 0.112, 0.017), n=12)
            oval(hand, skin, (0.355 * s, -0.286, 0.996), (0.036, 0.072, 0.024), -0.32 * s, n=14)
        else:
            oval(hand, skin, (0.435 * s, -0.202, 0.995), (0.102, 0.079, 0.102))
            for i in range(4):
                dx = i - 1.5
                fx = (0.44 + 0.043 * dx) * s
                z = 0.91 + 0.022 * abs(dx)
                oval(hand, skin, (fx, -0.246, z + 0.026), (0.025, 0.04, 0.059), n=12)
                length = 0.179 if ninja else 0.13 if guard else 0.103
                sweep(
                    hand,
                    teeth,
                    [
                        (fx, -0.264, z, 0.023, 0.025),
                        (fx + 0.006 * dx * s, -0.303, z - 0.037, 0.021, 0.023),
                        (fx + 0.009 * dx * s, -0.32, z - length * 0.7, 0.014, 0.016),
                        (fx, -0.297, z - length, 0.002, 0.002),
                    ],
                    10,
                )
            oval(hand, skin, (0.352 * s, -0.236, 0.995), (0.04, 0.056, 0.04))
            segment(
                hand,
                teeth,
                (0.34 * s, -0.27, 1),
                (0.31 * s, -0.315, 0.944),
                0.024,
                0.002,
            )
        finish("arm_" + side)
    if armed:
        gun = "weapon_r"
        block(gun, dark, (-0.36, -0.303, 1.136), (0.067, 0.078, 0.202))
        block(gun, accent, (-0.36, -0.389, 1.238), (0.131, 0.277, 0.126), 0.027)
        segment(
            gun, metal, (-0.36, -0.495, 1.238), (-0.36, -0.696, 1.238), 0.039, 0.021
        )
        for i in range(3):
            y = -0.532 - 0.047 * i
            segment(
                gun,
                dark,
                (-0.36, y, 1.238),
                (-0.36, y - 0.018, 1.238),
                0.066 - 0.01 * i,
                0.066 - 0.01 * i,
            )
        oval(gun, iris, (-0.36, -0.691, 1.238), (0.028, 0.03, 0.028))
        block(gun, dark, (-0.36, -0.344, 1.307), (0.031, 0.079, 0.025))
        finish("weapon")

    # Broad canine forehead, swept ears with inset pinnae, cheek ruffs and
    # a two-lobed muzzle. Lower teeth and tongue follow the jaw, not the skull.
    head = "head"
    oval(head, skin, (0, -0.034, 1.806), (0.224, 0.216, 0.225), n=28)
    for s in (-1, 1):
        tip = 0.385 if mother else 0.328 if guard else 0.302
        sweep(
            head,
            skin,
            [
                (0.132 * s, 0, 1.84, 0.09, 0.084),
                (0.193 * s, 0.01, 1.97, 0.102, 0.069),
                (0.26 * s, 0.044, 2.062, 0.06, 0.041),
                (tip * s, 0.092, 2.145, 0.005, 0.006),
            ],
        )
        sweep(
            head,
            dark,
            [
                (0.172 * s, -0.062, 1.921, 0.042, 0.014),
                (0.201 * s, -0.052, 1.97, 0.07, 0.016),
                (0.26 * s, 0.007, 2.05, 0.035, 0.011),
                ((tip - 0.022) * s, 0.064, 2.123, 0.003, 0.003),
            ],
        )
        oval(head, skin, (0.154 * s, -0.106, 1.757), (0.098, 0.104, 0.107))
        for i in range(2):
            segment(
                head,
                skin,
                (0.163 * s, -0.103, 1.80 - 0.065 * i),
                ((0.302 - 0.035 * i) * s, -0.053, 1.745 - 0.108 * i),
                0.077,
                0.003,
            )
        oval(head, dark, (0.092 * s, -0.211, 1.858), (0.078, 0.043, 0.074), -0.27 * s)
        oval(
            head, eye, (0.092 * s, -0.227, 1.855), (0.067, 0.044, 0.065), -0.27 * s, 20
        )
        gaze = "eye_l" if s > 0 else "eye_r"
        oval(gaze, iris, (0.082 * s, -0.267, 1.85), (0.034, 0.012, 0.042))
        oval(gaze, dark, (0.082 * s, -0.278, 1.85), (0.017, 0.009, 0.032))
        oval(gaze, eye, (0.082 * s - 0.008, -0.286, 1.867), (0.008, 0.005, 0.01), n=10)
        if not elder:
            oval(head, dark, (0.095 * s, -0.24, 1.908), (0.108, 0.041, 0.028), -0.32 * s)
        oval(head, muzzle, (0.063 * s, -0.276, 1.751), (0.085, 0.116, 0.07), n=20)
        for i in range(3):
            oval(
                head,
                gear,
                ((0.057 + 0.02 * i) * s, -0.39 + 0.007 * i, 1.746 + 0.01 * (i % 2)),
                (0.005, 0.005, 0.005),
                n=8,
            )
    oval(head, dark, (0, -0.38, 1.806), (0.072, 0.048, 0.042), n=22)
    oval(head, metal, (0, -0.416, 1.822), (0.029, 0.009, 0.009), n=12)
    oval({"head": 0.55, "jaw": 0.45}, mouth, (0, -0.212, 1.69), (0.131, 0.129, 0.085))
    oval("jaw", mouth, (0, -0.207, 1.66), (0.123, 0.127, 0.05))
    oval("jaw", muzzle, (0, -0.22, 1.633), (0.131, 0.145, 0.045), n=22)
    oval("jaw", tongue, (0, -0.302, 1.661), (0.083, 0.067, 0.019))
    for s in (-1, 1):
        segment(
            head,
            teeth,
            (0.096 * s, -0.351, 1.724),
            (0.087 * s, -0.373, 1.642),
            0.027,
            0.002,
        )
        segment(
            "jaw",
            teeth,
            (0.119 * s, -0.295, 1.64),
            (0.127 * s, -0.317, 1.7),
            0.017,
            0.002,
        )
    if ninja:
        oval(head, dark, (0, -0.031, 1.977), (0.208, 0.201, 0.057))
        block(head, accent, (0, -0.234, 1.977), (0.074, 0.018, 0.051))
    if mother:
        for s in (-1, 1):
            oval(head, accent, (0.227 * s, -0.112, 1.674), (0.024, 0.024, 0.043))
        for i in range(-2, 3):
            oval(head, dark, (0.056 * i, -0.073, 2.012), (0.061, 0.128, 0.06), 0.23 * i)
    if elder:
        hat = material("hat", (38, 25, 68), "uniform_navy", 256)
        beard = material("silver", (231, 240, 253))
        for side in (-1, 1):
            # Swept moustache and crow's feet.
            sweep(head, beard, [(.046*side, -.373, 1.725, .054, .031),
                                (.108*side, -.36, 1.695, .074, .043),
                                (.184*side, -.303, 1.61, .004, .005)], 12)
            for i in range(2):
                segment(head, gear, (.147*side, -.205, 1.82-.018*i),
                        (.189*side, -.17, 1.825-.028*i), .007, .001)
        # Swept white brows and a long three-lobed beard frame the muzzle.
        for s in (-1, 1):
            oval(head, beard, (0.098 * s, -0.272, 1.921), (0.112, 0.036, 0.036), 0.12 * s)
        oval({"head": 0.7, "jaw": 0.3}, beard, (0, -0.292, 1.635), (0.166, 0.112, 0.125), n=22)
        sweep(
            "beard",
            beard,
            [
                (0, -0.30, 1.60, 0.155, 0.10),
                (0, -0.31, 1.46, 0.128, 0.082),
                (0, -0.37, 1.22, 0.075, 0.052),
                (0, -0.39, .96, 0.012, 0.012),
            ],
            n=18,
        )
        for s in (-1, 1):
            sweep(
                "beard",
                beard,
                [
                    (0.085 * s, -0.30, 1.58, 0.072, 0.055),
                    (0.115 * s, -0.32, 1.44, 0.055, 0.042),
                    (0.085 * s, -0.39, 1.105, 0.012, 0.012),
                ],
                n=14,
            )
        # Layer cooler, tapered locks over the beard rather than one smooth cone.
        frost = material("frost", (190, 211, 240))
        for i in range(-2, 3):
            x = i * .048
            sweep("beard", frost if i % 2 else beard, [
                (x, -.377, 1.62, .036, .028), (x*.93, -.398, 1.49, .032, .027),
                (x*.87+.012, -.421, 1.30, .024, .023),
                (x*.55, -.429, 1.005 + abs(i)*.089, .003, .005)], 10)
        # Broad wizard brim, tall bent crown, and a gold rune band.
        oval(head, hat, (0, -0.005, 1.992), (0.435, 0.49, 0.052), n=28)
        sweep(
            head,
            hat,
            [
                (0, 0.0, 2.01, 0.245, 0.235),
                (0, 0.015, 2.17, 0.185, 0.178),
                (0.025, 0.055, 2.34, 0.115, 0.108),
                (0.075, 0.115, 2.47, 0.058, 0.052),
                (0.13, 0.185, 2.53, 0.009, 0.009),
            ],
            n=20,
        )
        oval(head, accent, (0, 0.002, 2.045), (0.254, 0.244, 0.036), n=24)
        for i in range(5):
            angle = -0.7 + i * 0.35
            oval(head, gear, (sin(angle) * 0.252, -cos(angle) * 0.242, 2.045), (0.022, 0.012, 0.022), n=10)
    finish("head")
    if elder:
        # A heavy dark cloak wraps the shoulders and falls behind the legs.
        mantle = "spine_02"
        oval(mantle, accent, (0, 0.035, 1.515), (0.415, 0.255, 0.115), n=24)
        oval(mantle, gear, (0, -0.085, 1.485), (0.185, 0.045, 0.255), n=18)
        sweep("robe", uniform, [(0, .02, 1.12, .253, .212), (0, .05, .86, .32, .24),
                               (0, .075, .38, .407, .298), (0, .08, .31, .428, .314)], 32)
        sweep("robe", accent, [(0, .08, .355, .423, .312), (0, .08, .324, .436, .318)], 32)
        sweep(mantle, hat, [(0, .125, 1.57, .284, .108), (0, .14, 1.44, .413, .155),
                            (0, .25, .95, .35, .117), (0, .32, .52, .382, .108)], 24)
        oval("spine_02", accent, (0.205, -0.242, 1.395), (0.052, 0.022, 0.052), n=14)
        oval("spine_02", accent, (-0.205, -0.242, 1.395), (0.052, 0.022, 0.052), n=14)
        finish("cloak")
        wood = material("walnut", (119, 68, 43))
        jewel = make_material(asset + "_crystal", "gear_teal", 128,
                              emissive=(.08, .72, .94), tint=(68, 226, 250))
        sweep("staff", wood, [(-.44, -.29, z, r, r) for z, r in
                             [(0, .023), (.65, .031), (.90, .036), (1.21, .033), (1.28, .056)]])
        for z, r in [(.038, .034), (.91, .043), (1.13, .044), (1.27, .066)]:
            segment("staff", accent, (-.44, -.29, z-.026), (-.44, -.29, z+.026), r, r)
        for sign in (-1, 1):
            sweep("staff", wood, [(-.44+sign*x, -.29, z, r, r) for x, z, r in
                                  [(0, 1.25, .042), (.085, 1.35, .031), (.079, 1.45, .006)]], 10)
        sweep("staff", jewel, [(-.44, -.29, z, r, r) for z, r in
                              [(1.29, .01), (1.39, .077), (1.52, .003)]], 6)
        finish("staff")

    def vort_pose(kind):
        def fn(t, f, n):
            p = {}
            if kind in ("walk", "run"):
                s = wave(t)
                amp = (.48 if kind == "walk" else .78) if elder else (1.0 if kind == "walk" else 1.5)
                p["pelvis"] = {
                    "loc": (0.025 * wave(t, pi / 2), 0, 0.03 * abs(s) * amp),
                    "rot": (0.05 * amp * abs(s), 0, 0.08 * s),
                }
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
            elif kind in ("jump", "land"):
                tuck = sin(pi * t) if kind == "jump" else sin(pi * t) * (1 - t) * 1.6
                p["pelvis"] = {"loc": (0, -0.145 * tuck if kind == "land" else 0, 0)}
                p["spine_01"] = {"rot": (0.24 * tuck, 0, 0)}
                for side, sign in (("l", 1), ("r", -1)):
                    bend = 0.61 if kind == "land" else 1.07 + sign * 0.24
                    p["thigh_" + side] = {"rot": (-bend * tuck, -0.13 * sign * tuck, 0)}
                    p["calf_" + side] = {"rot": (1.22 * tuck, 0, 0)}
                    p["foot_" + side] = {
                        "rot": ((bend - 1.22) * tuck, 0.13 * sign * tuck, 0)
                    }
                    p["upper_arm_" + side] = {
                        "rot": (-0.75 * tuck, -0.52 * sign * tuck, 0)
                    }
            elif kind == "think":
                # Check both flanks, then cock the head while the ears settle.
                scan = wave(t)
                p["head"] = {"rot": (0.08 * wave(t, 0, 2), 0.14 * scan, 0.42 * scan)}
                p["spine_02"] = {"rot": (0.04, 0, 0.12 * scan)}
                p["jaw"] = {"rot": (0.04 + 0.03 * wave(t, 0, 2), 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.25, -0.16, -0.18)}
                p["forearm_l"] = {"rot": (-0.68 + 0.08 * scan, 0, -0.36)}
                p["upper_arm_r"] = {"rot": (0.08 * scan, 0.12, 0)}
            elif kind == "alert":
                pop = sin(pi*t) ** .5
                p["head"] = {"rot": (-.21*pop, 0, .07*wave(t))}
                p["jaw"] = {"rot": (.23*pop, 0, 0)}
                p["spine_02"] = {"rot": (-.12*pop, 0, 0)}
                for side, sign in (("l", 1), ("r", -1)):
                    p["upper_arm_"+side] = {"rot": (-.31*pop, -.4*sign*pop, 0)}
            elif kind in ("aim", "attack") and elder:
                # Both flat palms reach forward, facing the focused target.
                breath = 0.035 * wave(t)
                p["spine_01"] = {"rot": (0.025 + breath * 0.25, 0, 0)}
                p["spine_02"] = {"rot": (0.07 + breath * 0.4, 0, 0)}
                p["head"] = {"rot": (-0.11 - breath * 0.3, 0, 0)}
                p["jaw"] = {"rot": (0.09 + breath * 0.4, 0, 0)}
                for side, sign in (("l", 1), ("r", -1)):
                    p["upper_arm_" + side] = {
                        "rot": (-1.38 - 0.025 * wave(t, sign * 0.35), -0.09 * sign, -0.05 * sign)
                    }
                    p["forearm_" + side] = {"rot": (-0.06 + 0.025 * breath, 0, -0.035 * sign)}
                    p["hand_" + side] = {"rot": (0.03 * wave(t, sign * 0.4), 0, 0.02 * sign)}
            elif kind == "aim" and not armed:
                # Mother lines up a spit; melee roles track with claws raised.
                breath = 0.025 * wave(t)
                p["spine_02"] = {"rot": (0.12 + breath, 0, 0 if mother else -0.16)}
                p["head"] = {"rot": (-0.19 - breath, 0, 0 if mother else 0.16)}
                p["jaw"] = {"rot": (0.22 + breath if mother else 0.08, 0, 0)}
                for side, sign in (("l", 1), ("r", -1)):
                    reach = 0.22 if mother else 0.95 + 0.25 * sign
                    p["upper_arm_" + side] = {"rot": (-reach, -0.26 * sign, 0)}
                    p["forearm_" + side] = {"rot": (-0.46 - breath, 0, -0.16 * sign)}
            elif kind == "attack" and not mother and not armed:
                swing = sin(pi * t)
                p["spine_02"] = {"rot": (0.18 * swing, 0, -0.44 * sin(2 * pi * t))}
                p["upper_arm_r"] = {"rot": (-1.65 * swing, 0, -0.74 * sin(2 * pi * t))}
                p["forearm_r"] = {"rot": (0.29 * swing, 0, 0.36 * swing)}
                p["jaw"] = {"rot": (0.23 * swing, 0, 0)}
            elif kind == "attack" and mother:
                puff = sin(pi * t)
                p["head"] = {"rot": (-0.26 * sin(2 * pi * t), 0, 0)}
                p["jaw"] = {"rot": (0.36 * puff, 0, 0)}
                p["spine_02"] = {"rot": (0.18 * puff, 0, 0)}
            elif kind in ("aim", "attack"):
                kick = sin(pi * min(1, t * 2)) if kind == "attack" else 0
                p["spine_02"] = {"rot": (-0.06 * kick, 0, 0.02 * wave(t))}
                p["head"] = {"rot": (0.04 * kick, 0, -0.02 * wave(t))}
                p["upper_arm_r"] = {"rot": (-1.06 + 0.16 * kick, 0, 0.17)}
                p["forearm_r"] = {"rot": (0.74 - 0.24 * kick, 0, 0)}
                p["hand_r"] = {"rot": (0.32, 0, -0.17)}
                p["upper_arm_l"] = {"rot": (-0.22, -0.12, 0)}
            elif kind == "hurt":
                base = sin(pi * min(1.0, t * 1.5))
                p["pelvis"] = {
                    "loc": (0, 0.10 * base, -0.02 * base),
                    "rot": (0.16 * base, 0, 0.08 * base),
                }
                p["spine_01"] = {"rot": (0.24 * base, 0, -0.14 * base)}
                p["spine_02"] = {"rot": (0.22 * base, 0, -0.12 * base)}
                p["head"] = {"rot": (0.28 * base, 0, 0.18 * base)}
                p["upper_arm_l"] = {"rot": (0.35 * base, 0, 0.25 * base)}
                p["upper_arm_r"] = {"rot": (0.25 * base, 0, -0.20 * base)}
                p["jaw"] = {"rot": (-0.25 * base, 0, 0)}
            elif kind == "dead":
                # Back-mounted gear changes the resting height.
                height = 0.369 if ninja else 0.253 if mother else 0.22
                p["root"] = {"loc": (0, height, 0), "rot": (-pi / 2, 0, 0)}
                p["head"] = {"rot": (0.15, 0, 0.28)}
                p["jaw"] = {"rot": (-0.28, 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.08, 0.45, 0)}
                p["upper_arm_r"] = {"rot": (-0.12, -0.6, 0)}
                p["thigh_l"] = {"rot": (-0.21, 0, 0)}
                p["calf_l"] = {"rot": (0.36, 0, 0)}
            elif kind == "die":
                # Stagger and buckle before the runtime gravity fall.
                wobble = sin(2 * pi * 2.0 * t) * (1.0 - t)
                stagger = sin(pi * min(1.0, t * 1.3))
                p["pelvis"] = {
                    "loc": (0.03 * wobble, 0.02 * stagger, -0.035 * stagger),
                    "rot": (0.10 * stagger, 0, 0.12 * wobble),
                }
                p["spine_01"] = {"rot": (0.14 * stagger, 0, 0.16 * wobble)}
                p["spine_02"] = {"rot": (0.12 * stagger, 0, 0.12 * wobble)}
                p["head"] = {"rot": (0.22 * stagger, 0, 0.18 * wobble)}
                p["thigh_l"] = {
                    "rot": (0.22 * stagger + 0.10 * wobble, 0, 0.08 * wobble)
                }
                p["thigh_r"] = {
                    "rot": (-0.18 * stagger - 0.10 * wobble, 0, -0.08 * wobble)
                }
                p["calf_l"] = {"rot": (0.22 * stagger, 0, 0)}
                p["upper_arm_l"] = {"rot": (-0.25 * stagger, 0, 0.28 * wobble)}
                p["upper_arm_r"] = {"rot": (-0.20 * stagger, 0, -0.24 * wobble)}
            else:  # idle
                s = wave(t)
                s2 = wave(t, 0, 2)
                p["pelvis"] = {
                    "loc": (0, 0, 0.014 * s),
                    "rot": (0.02 * s, 0, 0.03 * wave(t, pi / 2, 1.0)),
                }
                p["spine_01"] = {"rot": (0.02 * s2, 0, 0)}
                p["spine_02"] = {"rot": (0.02 * s2, 0, 0)}
                p["head"] = {
                    "rot": (0.03 * wave(t, 0.4), 0, 0.10 * wave(t, pi / 2, 1.0))
                }
                p["upper_arm_l"] = {"rot": (0.04 * s, 0, 0.02 * s2)}
                p["upper_arm_r"] = {"rot": (0.04 * s, 0, -0.02 * s2)}
                p["forearm_l"] = {"rot": (-0.08 + 0.04 * s, 0, 0)}
                p["forearm_r"] = {"rot": (-0.10 + 0.04 * s, 0, 0)}
            if elder:
                stride = wave(t) if kind in ("walk", "run") else 0
                lift = max(0, wave(t, pi/2)) if kind in ("walk", "run") else 0
                p["beard"] = {"rot": (-.09 + .055*wave(t), 0, .044*stride)}
                p["robe"] = {"rot": (.054*stride, 0, -.07*stride)}
                if kind in ("aim", "attack"):
                    # Stand the staff clear of the projected palm lightning.
                    p["staff"] = {"loc": (-.24, 0, -.20)}
                    if kind == "attack":
                        thrust = sin(pi*t)
                        p["spine_01"] = {"rot": (.23*thrust, 0, 0)}
                        for side in ("l", "r"):
                            p["upper_arm_"+side] = {"rot": (-1.04-.67*thrust, 0, 0)}
                            p["forearm_"+side] = {"rot": (-.96*(1-thrust), 0, 0)}
                elif kind in ("idle", "walk", "run", "think", "alert", "hurt", "land", "jump"):
                    lean = .16 + .023*wave(t) if kind != "alert" else .035
                    p["spine_01"] = {"rot": (lean, 0, 0)}
                    p["upper_arm_r"] = {"rot": (-lean-.31*stride, 0, 0)}
                    p["forearm_r"] = {"rot": (-.13-.19*lift, 0, 0)}
                    p["hand_r"] = {"rot": (0, -pi/2, 0)}
                    p["knuckles_r"] = {"rot": (-1.10, 0, 0)}
                    p["fingers_r"] = {"rot": (-1.27, 0, 0)}
                    if kind == "jump":
                        lift = 3*sin(pi*t)
                        p["beard"] = {"rot": (-.24*sin(pi*t), 0, 0)}
                    # Bake the grip's forward kinematics. Keep the ferrule on
                    # the ground through stance and lift it with the swing foot.
                    grip = Vector((-.435, -.27, 1.06))
                    joint = rig.data.bones["hand_r"]
                    while joint:
                        tr = p.get(joint.name, {})
                        pivot = joint.head_local
                        grip = pivot + Euler(tr.get("rot", (0, 0, 0))).to_matrix() @ (grip - pivot)
                        grip += joint.matrix_local.to_3x3() @ Vector(tr.get("loc", (0, 0, 0)))
                        joint = joint.parent
                    p["staff"] = {"loc": (grip.x+.44, .065*lift, -grip.y-.29)}
                elif kind == "die":
                    p["staff"] = {"rot": (0, -1.45*t*t, 0)}
            # Author joint deltas in character axes, then account for each
            # bone's rest roll (especially the mirrored shoulders and knees).
            for name, transform in p.items():
                if "rot" not in transform:
                    continue
                axes = rig.data.bones[name].matrix_local.to_3x3()
                delta = Euler(transform["rot"]).to_matrix()
                transform["rot"] = (axes.transposed() @ delta @ axes).to_euler()
            return p

        return fn

    clips = {
        "idle": (30, True, vort_pose("idle")),
        "walk": (39 if elder else 30, True, vort_pose("walk")),
        "run": (24, True, vort_pose("run")),
        "jump": (24, False, vort_pose("jump")),
        "land": (10, False, vort_pose("land")),
        "hurt": (18, False, vort_pose("hurt")),
        "die": (18, False, vort_pose("die")),
        "dead": (24, True, vort_pose("dead")),
        "think": (72, True, vort_pose("think")),
        "alert": (18, False, vort_pose("alert")),
        "aim": (30, True, vort_pose("aim")),
    }
    if armed:
        clips["attack"] = (18, False, vort_pose("attack"))
    else:
        clips["attack"] = (14 if ninja else 20, False, vort_pose("attack"))
    create_actions(asset, rig, clips)
    clip_manifest = {k: {"loop": bool(v[1])} for k, v in clips.items()}
    rig_manifest = {
        "body": "pelvis",
        "head": "head",
        "jaw": "jaw",
        "legs": [
            {
                "hip": "thigh_l",
                "knee": "calf_l",
                "end": "foot_l",
                "foot": "foot_l",
                "side": 1,
            },
            {
                "hip": "thigh_r",
                "knee": "calf_r",
                "end": "foot_r",
                "foot": "foot_r",
                "side": -1,
            },
        ],
        "arms": [
            {"upper": "upper_arm_l", "lower": "forearm_l", "hand": "hand_l", "side": 1},
            {
                "upper": "upper_arm_r",
                "lower": "forearm_r",
                "hand": "hand_r",
                "side": -1,
            },
        ],
        "eyes": [
            {"pivot": "head", "gaze": "eye_l", "side": 1},
            {"pivot": "head", "gaze": "eye_r", "side": -1},
        ],
    }
    if armed:
        rig_manifest["weapon"] = "weapon_r"
    add_manifest(asset, rig_manifest, clip_manifest, TEXTURES)
    return save_blend(asset)


def build_robot():
    asset = "robot"
    _, export, _ = reset_scene(asset)
    root = bpy.data.objects.new("robot_root", None)
    export.objects.link(root)

    def metal(name, rgb, glow=(0, 0, 0)):
        return make_material(
            "robot_" + name, "gear_teal", 256, (0.56, 0.57, 0.6), 96, glow, tint=rgb
        )

    steel = metal("steel", (168, 183, 197))
    armor = metal("armor", (74, 88, 106))
    black = metal("rubber", (22, 28, 37))
    red = metal("sensor", (255, 31, 16), (0.94, 0.012, 0.002))
    lime = metal("plasma", (104, 255, 33), (0.17, 0.94, 0.01))
    bones = []

    def joint(name, x, y, z, parent):
        bones.append((name, (x, y, z), (x, y, z + 0.12), parent))

    joint("root", 0, 0, 0, None)
    joint("base", 0, 0, 0.24, "root")
    joint("turret", 0, 0, 0.61, "base")
    joint("neck", 0, 0, 1.27, "turret")
    joint("optic", 0, 0, 1.69, "neck")
    joint("cannon", -0.32, 0, 1.12, "turret")
    for sign, side in [(-1, "r"), (1, "l")]:
        joint("wheel_" + side, 0.41 * sign, 0, 0.24, "base")
    rig = make_rig(asset, root, export, bones)
    parts = []

    def box(pos, size, mat, bevel=0.015, rot=(0, 0, 0)):
        add_box(parts, "panel", pos, size, mat, {bone: 1}, rot, bevel)

    def tube(start, end, r, mat, r2=None, count=32):
        add_cone(
            parts,
            "lathe",
            start,
            end,
            r,
            r if r2 is None else r2,
            mat,
            {bone: 1},
            count,
        )

    def finish():
        join_part(parts, "robot_" + bone, root, rig, export)
        parts.clear()

    bone = "base"
    box((0, 0, 0.25), (0.72, 0.78, 0.35), black, 0.08)
    box((0, 0, 0.405), (0.72, 0.79, 0.29), armor, 0.085)
    box((0, 0, 0.298), (0.76, 0.83, 0.067), steel, 0.024)
    for i in range(-3, 4):
        box((i * 0.067, -0.395, 0.426), (0.038, 0.018, 0.101), black, 0.006)
    for s in [-1, 1]:
        box((s * 0.286, -0.383, 0.428), (0.074, 0.027, 0.048), red)
        box((s * 0.415, 0, 0.514), (0.23, 0.62, 0.106), armor, 0.04)
    tube((0, 0, 0.51), (0, 0, 0.65), 0.314, steel, 0.198)
    finish()
    for s, side in [(-1, "r"), (1, "l")]:
        bone = "wheel_" + side
        for a, b, r, mat in [
            (0.31, 0.513, 0.225, black),
            (0.51, 0.525, 0.174, steel),
            (0.525, 0.54, 0.138, armor),
            (0.54, 0.56, 0.07, black),
            (0.56, 0.57, 0.047, steel),
        ]:
            tube((a * s, 0, 0.24), (b * s, 0, 0.24), r, mat)
        for i in range(20):
            t = i * pi / 10
            box(
                (0.421 * s, -0.225 * sin(t), 0.24 + 0.225 * math.cos(t)),
                (0.197, 0.05, 0.03),
                black,
                0.005,
                (t, 0, 0),
            )
            if i % 4 == 0:
                tube(
                    (0.54 * s, 0.104 * sin(t), 0.24 + 0.104 * math.cos(t)),
                    (0.552 * s, 0.104 * sin(t), 0.24 + 0.104 * math.cos(t)),
                    0.018,
                    steel,
                    count=6,
                )
        finish()
    bone = "turret"
    tube((0, 0, 0.615), (0, 0, 0.99), 0.12, black)
    for i in range(4):
        z = 0.635 + 0.077 * i
        tube((0, 0, z), (0, 0, z + 0.045), 0.161, steel)
    tube((0, 0, 0.885), (0, 0, 1.055), 0.163, armor, 0.296)
    tube((0, 0, 1.05), (0, 0, 1.27), 0.296, steel, 0.249)
    tube((0, 0, 1.25), (0, 0, 1.323), 0.265, armor, 0.18)
    box((0, -0.256, 1.154), (0.245, 0.078, 0.147), black, 0.029)
    for i in [-1, 0, 1]:
        box((i * 0.058, -0.296, 1.154), (0.035, 0.013, 0.072), lime, 0.005)
    tube((-0.345, 0, 1.12), (0.362, 0, 1.12), 0.132, black)
    tube((0.312, 0, 1.12), (0.397, 0, 1.12), 0.162, armor, 0.119)
    tube((0.396, 0, 1.12), (0.412, 0, 1.12), 0.078, steel)
    finish()
    bone = "cannon"
    box((-0.339, 0, 1.12), (0.245, 0.412, 0.311), armor, 0.055)
    for a, b, r, mat in [
        (0.18, 0.37, 0.134, steel),
        (0.37, 0.65, 0.089, black),
        (0.41, 0.44, 0.103, lime),
        (0.5, 0.53, 0.103, lime),
        (0.58, 0.68, 0.122, armor),
        (0.68, 0.704, 0.106, steel),
        (0.704, 0.71, 0.084, black),
        (0.71, 0.72, 0.055, lime),
    ]:
        tube((-0.339, -a, 1.12), (-0.339, -b, 1.12), r, mat)
    finish()
    bone = "neck"
    tube((0, 0, 1.29), (0, 0, 1.69), 0.078, black)
    for i in range(4):
        z = 1.335 + i * 0.062
        tube((0, 0, z), (0, 0, z + 0.038), 0.102, steel)
    finish()
    bone = "optic"
    box((0, 0.02, 1.69), (0.46, 0.456, 0.291), steel, 0.089)
    box((0, 0.026, 1.69), (0.479, 0.199, 0.31), armor, 0.038)
    for a, b, r, mat in [
        (0.17, 0.24, 0.167, black),
        (0.24, 0.292, 0.143, steel),
        (0.292, 0.31, 0.118, black),
    ]:
        tube((0, -a, 1.69), (0, -b, 1.69), r, mat)
    add_sphere(parts, "lens", (0, -0.305, 1.69), (0.097, 0.05, 0.097), red, {bone: 1})
    add_sphere(
        parts,
        "glint",
        (-0.032, -0.349, 1.725),
        (0.022, 0.008, 0.019),
        steel,
        {bone: 1},
        16,
        8,
    )
    finish()

    def pose(state):
        def fn(t, f, n):
            sway = wave(t)
            kick = sin(pi * t)
            yaw = {"think": 0.87 * sway, "idle": 0.13 * sway, "hurt": -0.38 * kick}.get(
                state, 0
            )
            drop = t * t if state == "die" else float(state == "dead")
            p = {
                "turret": {
                    "rot": (0.74 * drop, yaw * 0.38, 0),
                    "loc": (0, -0.14 * drop, 0),
                },
                "neck": {"rot": (0.73 * drop + 0.055 * sway, yaw, 0)},
                "optic": {
                    "rot": (
                        -0.24 * kick if state == "alert" else -0.04 * sway,
                        yaw * 0.38,
                        0,
                    )
                },
            }
            if state == "run":
                for side in "lr":
                    p["wheel_" + side] = {"rot": (2 * pi * t, 0, 0)}
            if state in ("aim", "attack"):
                recoil = kick if state == "attack" else 0
                p["cannon"] = {
                    "rot": (-0.055 - 0.1 * recoil, 0, 0),
                    "loc": (0, 0, -0.106 * recoil),
                }
                p["optic"] = {"rot": (0.092, 0, 0)}
            return p

        return fn

    clips = {
        name: (frames, loop, pose(name))
        for name, frames, loop in [
            ("idle", 48, True),
            ("think", 72, True),
            ("run", 24, True),
            ("alert", 18, False),
            ("aim", 24, True),
            ("attack", 5, False),
            ("hurt", 9, False),
            ("die", 18, False),
            ("dead", 24, True),
        ]
    }
    create_actions(asset, rig, clips)
    clip_manifest = {k: {"loop": v[1]} for k, v in clips.items()}
    clip_manifest["walk"] = {"loop": True, "action": asset + "_run"}
    add_manifest(
        asset,
        {
            "body": "base",
            "eyes": [
                {"pivot": "neck", "gaze": "optic", "origin": [0, 1.69, 0.31], "side": 0}
            ],
        },
        clip_manifest,
        TEXTURES,
    )
    save_blend(asset)


def main():
    os.makedirs(RAW_ROOT, exist_ok=True)
    if "elder" in args:
        build_vorticon("elder")
        shutil.rmtree(TMP_TEXTURE_DIR, ignore_errors=True)
        return
    if "garg" in args:
        build_garg()
    elif "yorp" in args:
        build_yorp()
    elif "vorticons" not in args:
        build_yorp()
        build_garg()
        build_robot()
    if not {"martians", "yorp", "garg"}.intersection(args):
        for role in ("guard", "grunt", "ninja", "woman", "elder"):
            build_vorticon(role)
    shutil.rmtree(TMP_TEXTURE_DIR, ignore_errors=True)


main()
