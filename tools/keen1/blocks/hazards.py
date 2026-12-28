"""Rebuild the three one-metre Keen 1 hazard blocks (make generate-hazards)."""
import os
import shutil
import sys
from math import cos, sin, pi
from random import Random

import bpy
from mathutils import Vector

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..")))
from lib import blender_kit as mesh


def material(name, color, glow=(0, 0, 0)):
    rgb = [v / 255 for v in bytes.fromhex(color)]
    return mesh.make_material(name, "helmet", 128, rgb, rgb, 12, (.6,)*3, 70, glow)


def fire(parts):
    amber = material("fire_amber", "ff5710", (1.1, .09, .002))
    gold = material("fire_gold", "ffbc29", (2, .58, .01))
    core = material("fire_core", "fffacf", (3, 2, .36))
    rng = Random(14)
    for i in range(16):
        x = (i % 4 - 1.5)*.21 + rng.uniform(-.044, .044)
        y = (i // 4 - 1.5)*.21 + rng.uniform(-.044, .044)
        h = rng.uniform(.55, 1.22) - .7*(x*x+y*y)
        phase = rng.random()*2*pi
        obj = mesh.add_sphere(parts, "tongue", (0, 0, 0), (1, 1, 1), amber, None, 12, 12)
        obj.data.materials.append(gold)
        obj.data.materials.append(core)
        for v in obj.data.vertices:
            t = (v.co.z+1)*.5
            r = .21*(1-t)**.59
            v.co = (x+r*v.co.x+.11*t*sin(phase+9*t),
                    y+r*v.co.y+.095*t*cos(phase+6*t), h*t*t)
        for face in obj.data.polygons:
            z = face.center.z/h
            face.material_index = 2 if z < .07 else 1 if z < .28 else 0


def water(parts):
    deep = material("water_deep", "124eb7", (.01, .045, .18))
    crest = material("water_crest", "66ddff", (.04, .2, .3))
    foam = material("water_foam", "d3fbff", (.2, .36, .44))
    mesh.add_box(parts, "pool", (0, 0, .45), (1, 1, .9), deep, None, bevel=0)
    mesh.add_box(parts, "surface", (0, 0, .945), (1, 1, .09), crest, None, bevel=0)
    rng = Random(31)
    for i in range(24):
        x, y = rng.uniform(-.39, .39), rng.uniform(-.45, .45)
        mesh.add_sphere(parts, "foam", (x, y, .989),
                        (rng.uniform(.02, .108), .014, .011), foam, None, 10, 6)


def pat_pat(parts):
    violet = material("pat_pat_violet", "7821b1")
    ridge = material("pat_pat_ridge", "bd53ee")
    nacre = material("pat_pat_nacre", "ea80fa")
    lip = material("pat_pat_lip", "bf2056")
    tooth = material("pat_pat_tooth", "fff2cf")
    mesh.add_sphere(parts, "hinge", (0, 0, .13), (.4, .31, .13), lip, None)
    for side in (-1, 1):
        # Two fluted valves open along the local X axis.
        for mat, depth, width in ((violet, .11, .5), (nacre, .063, .475), (lip, .04, .403)):
            obj = mesh.add_sphere(parts, "valve", (0, 0, 0), (1, 1, 1), mat, None, 72, 24)
            if mat == violet:
                obj.data.materials.append(ridge)
            for v in obj.data.vertices:
                x, y, z = v.co
                t = (1+z)*.5
                flute = cos(28*y/(.72+.5*t))
                rib = .027*flute*t if mat == violet else 0
                v.co = (side*(.035+depth+.28*t+rib)+x*depth,
                        y*width*(.72+.5*t), .54+z*width*.88+rib*.55)
            if mat == violet:
                for face in obj.data.polygons:
                    x, y, z = face.center
                    t = (z-.1)/.88
                    if x*side > .145+.28*t and cos(56*y/(.72+.5*t)**2) > .25:
                        face.material_index = 1
        for j in range(-3, 4):
            y = j*.106
            z = .9-.95*y*y
            mesh.add_cone(parts, "fang", (side*.35, y, z), (side*.18, y, z-.085),
                          .047, .003, tooth, None, 10)


def main():
    argv = sys.argv
    args = argv[argv.index("--") + 1:] if "--" in argv else []
    selected = set(args[1:])
    for build in (fire, water, pat_pat):
        name = build.__name__
        if selected and name not in selected:
            continue
        mesh.TEXTURES.clear()
        _, export, _ = mesh.reset_scene(name)
        bpy.context.preferences.filepaths.save_version = 0
        root = bpy.data.objects.new(name+"_root", None)
        export.objects.link(root)
        parts = []
        build(parts)
        obj = mesh.join_objects(parts, name+"_body", root, None, export)
        # Centre the pivot horizontally; the origin sits on the cell floor.
        vertices = obj.data.vertices
        low = Vector(min(v.co[i] for v in vertices) for i in range(3))
        high = Vector(max(v.co[i] for v in vertices) for i in range(3))
        for v in vertices:
            v.co = [(v.co[i]-low[i])/(high[i]-low[i])-(.5 if i < 2 else 0) for i in range(3)]
        mesh.add_manifest(name, dict(format_version=1, asset=name, style="keen1", group=name,
                                     category="block", profile="block", materials=mesh.TEXTURES,
                                     source="tools/keen1/blocks/hazards.py"))
        path = os.path.join(mesh.REPO_ROOT, "assets", "keen1", "blocks", name)
        os.makedirs(path, exist_ok=True)
        bpy.ops.wm.save_as_mainfile(filepath=os.path.join(path, name+".blend"), check_existing=False)
    shutil.rmtree(mesh.TMP_TEXTURE_DIR)


if __name__ == "__main__":
    main()
