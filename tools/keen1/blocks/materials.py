"""Periodic, metre-scale finishes shared by the Keen 1 construction kit."""
from pathlib import Path
from functools import lru_cache

import bpy
import numpy as np

import os
import sys
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..")))
from lib import blender_kit as mesh


# sRGB, roughness, metallic, specular, shininess
FINISHES = {
    "rock": ("a43e2c", .86, 0, .13, 12),
    "dust": ("c76b47", .92, 0, .09, 9),
    "cyan": ("168d9d", .34, .32, .42, 52),
    "red": ("d94a37", .36, .25, .38, 48),
    "blue": ("284caa", .23, .28, .56, 84),
    "purple": ("883fa5", .24, .26, .51, 76),
    "magenta": ("d65ac3", .30, .08, .43, 62),
    "steel": ("a1b9c9", .30, .85, .58, 68),
    "graphite": ("313849", .47, .65, .30, 34),
    "ice": ("65dce7", .21, 0, .58, 86),
    "frost": ("c3eaf7", .43, 0, .40, 45),
    "green": ("369345", .32, .29, .41, 58),
    "lime": ("84cf53", .28, .10, .45, 54),
    "gold": ("e5b83e", .27, .73, .55, 74),
    "bronze": ("b96528", .38, .62, .40, 43),
    "white": ("e8eff1", .28, .05, .45, 62),
    "snow": ("eef6ff", .86, 0, .15, 14),
    "glass": ("65c5f8", .12, .08, .68, 96),
    "amber": ("ffc941", .24, .12, .52, 72),
}


@lru_cache(maxsize=None)
def textures(kind):
    color, rough, metal, _, _ = FINISHES[kind]
    stone = kind in ("rock", "dust")
    size = 1024 if kind == "ice" else 256 if kind in ("graphite", "steel") else 512
    rng = np.random.default_rng(1284)
    y, x = np.indices((size, size), dtype=np.float32) / size

    def noise(cols, rows):
        # Wrap both lattice axes so equal finishes meet across cell boundaries.
        grid = rng.uniform(-1, 1, (rows, cols)).astype(np.float32)
        u, v = x * cols, y * rows
        i, j = u.astype(int), v.astype(int)
        u, v = u - i, v - j
        u, v = u*u*(3-2*u), v*v*(3-2*v)
        a = grid[j, i]*(1-u) + grid[j, (i+1) % cols]*u
        b = grid[(j+1) % rows, i]*(1-u) + grid[(j+1) % rows, (i+1) % cols]*u
        return a*(1-v) + b*v

    grain = rng.standard_normal(x.shape)
    cloud = noise(4, 4) + .42*noise(13, 13) + .18*noise(37, 37)
    if stone:
        strata = np.sin(2*np.pi*(y*9 + .55*cloud + .07*noise(52, 48)))
        fissure = np.maximum(0, 1 - 32*abs(noise(6, 8) + .2*cloud))
        relief = .35*cloud + .18*strata + .28*noise(96, 96) - .48*fissure + .055*grain
        tint = .47*relief + .07*grain
    elif kind == "snow":
        relief = .08*noise(48, 48) + .04*grain
        tint = .04*cloud + .38*relief
    elif kind in ("ice", "frost", "glass"):
        vein = np.maximum(0, 1 - 34*abs(noise(5, 6) + .08*noise(25, 30)))
        frost = np.maximum(0, noise(15, 15) + cloud - .6)
        relief = -.12*vein + .035*cloud + .02*grain*frost
        tint = .09*cloud + .34*vein + .12*frost + .008*grain
        rough += .17*frost
    else:
        brush = noise(6, size//2)
        wear = np.maximum(0, noise(15, 120) - .83)
        relief = .023*brush + .006*grain - .14*wear
        tint = .032*cloud + .046*brush + .011*grain + .4*wear
    rgb = np.array(list(bytes.fromhex(color))) / 255
    albedo = np.ones((*x.shape, 4))
    albedo[:, :, :3] = rgb * (1+tint[:, :, None])
    # PNG rows run down, tangent +Y runs up.
    dx = np.roll(relief, 1, 1) - np.roll(relief, -1, 1)
    dy = np.roll(relief, -1, 0) - np.roll(relief, 1, 0)
    length = np.sqrt(1 + dx*dx + dy*dy)
    surface = np.stack((.5+.5*dx/length, .5+.5*dy/length,
                        rough+.07*cloud+.016*grain, np.full_like(x, metal)), axis=2)
    return [mesh.png_bytes(np.clip(a*255+.5, 0, 255).astype(np.uint8)) for a in (albedo, surface)]


def material(asset, kind):
    name = asset + "_" + kind
    color, _, _, spec, shine = FINISHES[kind]
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    mat.diffuse_color = [((c/255+.055)/1.055)**2.4 for c in bytes.fromhex(color)] + [1]
    tree = mat.node_tree
    shader = tree.nodes.get("Principled BSDF")
    data = dict(base_color=[1]*4, specular=[spec]*3, shininess=shine,
                emissive=[0]*3, alpha_mode="opaque", double_sided=False)
    mesh.TEXTURES[name] = data
    if kind == "amber":
        data["emissive"] = [.8, .38, .035]
        shader.inputs["Emission Color"].default_value = (*data["emissive"], 1)
        shader.inputs["Emission Strength"].default_value = 1
    for channel, pixels in zip(("albedo", "surface"), textures(kind)):
        key = name + "_" + channel
        data[channel] = key
        path = Path(mesh.TMP_TEXTURE_DIR) / (key + ".png")
        path.write_bytes(pixels)
        image = bpy.data.images.load(str(path))
        image.name = key
        image.pack()
        image.filepath_raw = "//textures/" + path.name
        node = tree.nodes.new("ShaderNodeTexImage")
        node.image = image
        node.name = key
        if channel == "albedo":
            node.location = (-900, 400)
            tree.links.new(node.outputs["Color"], shader.inputs["Base Color"])
            continue
        image.colorspace_settings.name = "Non-Color"
        image.alpha_mode = "CHANNEL_PACKED"
        node.location = (-900, 50)
        split = tree.nodes.new("ShaderNodeSeparateColor")
        split.location = (-600, 50)
        combine = tree.nodes.new("ShaderNodeCombineColor")
        combine.location = (-420, -180)
        combine.inputs[2].default_value = 1
        normal = tree.nodes.new("ShaderNodeNormalMap")
        normal.location = (-230, -180)
        tree.links.new(node.outputs["Color"], split.inputs[0])
        for i in range(2):
            tree.links.new(split.outputs[i], combine.inputs[i])
        tree.links.new(combine.outputs[0], normal.inputs["Color"])
        tree.links.new(normal.outputs[0], shader.inputs["Normal"])
        tree.links.new(split.outputs[2], shader.inputs["Roughness"])
        tree.links.new(node.outputs["Alpha"], shader.inputs["Metallic"])
    return mat
