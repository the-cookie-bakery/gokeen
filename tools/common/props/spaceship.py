"""Rebuild the landing craft and the Martian title set."""
import os
import random
import shutil
import sys
from math import cos, pi, sin

import bpy

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..")))
from lib import blender_kit as mesh


def begin(name):
    mesh.TEXTURES.clear()
    _, export, _ = mesh.reset_scene(name)
    root = bpy.data.objects.new(name + "_root", None)
    export.objects.link(root)
    return export, root


def paint(name, a, b, glow=(0, 0, 0)):
    name = bpy.context.scene.name + "_" + name.split("_", 1)[1]
    return mesh.make_material(name, "helmet", 128, a, b, len(mesh.TEXTURES)+7, emissive=glow)


def save(name, parts, export, root, rig=None, actions=None):
    mesh.join_objects(parts, name + "_body", root, rig, export)
    manifest = dict(format_version=1, asset=name, style="shared", category="prop",
                    group=name, profile="prop", materials=mesh.TEXTURES,
                    source="tools/common/props/spaceship.py")
    if rig:
        mesh.create_actions(name, rig, actions)
        manifest["skeleton_id"] = "shared/skeleton/prop/" + name
        manifest["clips"] = {k: dict(loop=True, name=k, id="shared/clip/prop/"+name+"_"+k)
                             for k in actions}
    mesh.add_manifest(name, manifest)
    mesh.RAW_ROOT = os.path.join(mesh.REPO_ROOT, "assets", "common", "props", name)
    mesh.save_blend(name)


def spaceship():
    export, root = begin("spaceship")
    rig = mesh.make_rig("spaceship", root, export, [
        ("Hull", (0, 0, 0), (0, 0, 1), None, True),
        ("Engine", (0, 2, 1.15), (0, 3, 1.15), "Hull", True),
        ("Hatch", (0, 1.5, 2), (0, 2, 2), "Hull", True)])
    hull, engine, hatch = ({"Hull": 1}, {"Engine": 1}, {"Hatch": 1})
    white = paint("ship_enamel", (.99, .98, .93), (.71, .74, .82))
    dark = paint("ship_carbon", (.09, .09, .15), (.19, .18, .24))
    steel = paint("ship_steel", (.42, .48, .58), (.26, .29, .36))
    red = paint("ship_red", (.94, .08, .11), (.62, .04, .07))
    glass = paint("ship_glass", (.12, .29, .96), (.25, .65, 1), (.02, .06, .3))
    cyan = paint("ship_arc", (.26, .96, 1), (.1, .6, .95), (.15, .65, .95))
    alloy = paint("ship_alloy", (.74, .81, .91), (.54, .62, .78))
    rubber = paint("ship_rubber", (.035, .033, .075), (.095, .08, .14))
    navy = paint("ship_tint", (.04, .08, .32), (.05, .14, .56))
    sky = paint("ship_reflection", (.22, .62, 1), (.54, .83, 1), (.02, .13, .32))
    glint = paint("ship_glint", (.93, 1, 1), (.66, .91, 1), (.39, .52, .75))
    amber = paint("ship_amber", (1, .55, .08), (.96, .31, .035), (.63, .18, .01))
    parts = []

    def box(pos, size, mat, joint=hull, radius=.035):
        mesh.add_box(parts, "panel", pos, size, mat, joint, bevel=radius)

    def pipe(a, b, r, mat, joint=hull):
        mesh.add_cone(parts, "pipe", a, b, r, r, mat, joint, vertices=12)

    def skin(name, sections, palette, finish):
        # Paint each strip of the curved surface rather than floating decals
        # above it. Keep the reflections readable even at menu distance.
        n = 48
        obj = mesh.add_y_loft(parts, name, sections, palette[0], hull, segments=n)
        for material in palette[1:]:
            obj.data.materials.append(material)
        for face in obj.data.polygons:
            if len(face.vertices) == 4:
                row = min(face.vertices) // n
                angle = (face.index % n + .5) * 2*pi/n
                face.material_index = finish(row, sin(angle))

    def enamel(row, height):
        if row in (2, 6, 10, 14):
            return 2
        if height < -.57:
            return 1
        if -.22 < height < -.09 and row < 10:
            return 3
        return 0

    skin("hull", [
        (-3.9, 0, 1.14, .025, .02), (-3.4, 0, 1.1, .31, .13),
        (-3.02, 0, 1.07, .47, .22), (-2.99, 0, 1.07, .48, .23),
        (-2.4, 0, 1.04, .67, .35), (-2, 0, 1.04, .76, .44),
        (-1.6, 0, 1.055, .85, .53), (-1.575, 0, 1.057, .855, .536),
        (-.7, 0, 1.14, 1, .73), (-.25, 0, 1.2, 1.06, .86),
        (.23, 0, 1.26, 1.095, .93), (.259, 0, 1.261, 1.095, .931),
        (.45, 0, 1.27, 1.1, .94), (1.48, 0, 1.27, 1.09, .94),
        (1.81, 0, 1.27, 1.065, .94), (1.84, 0, 1.27, 1.06, .94),
        (2.1, 0, 1.25, .93, .8)], [white, alloy, steel, red], enamel)

    def reflection(row, height):
        if row in (0, 6, 8):
            return 4
        if height < .06:
            return 1
        if .57 < height < .73 and row in (2, 3, 4):
            return 3
        return 2 if height > .44 else 0

    skin("cockpit", [
        (-2.14, 0, 1.42, .23, .046), (-2.04, 0, 1.46, .38, .08),
        (-1.81, 0, 1.53, .52, .16), (-1.48, 0, 1.64, .65, .27),
        (-.99, 0, 1.766, .75, .39), (-.65, 0, 1.83, .78, .465),
        (-.43, 0, 1.86, .78, .48), (-.37, 0, 1.87, .78, .48),
        (-.16, 0, 1.89, .75, .46), (.08, 0, 1.91, .65, .32)],
        [glass, navy, sky, glint, dark], reflection)
    # Lifting the cowling exposes the charred turbine and hot coils.
    box((0, 1.86, 2.09), (.79, .64, .19), dark)
    for y in (1.72, 1.87, 2.02):
        pipe((-.29, y, 2.19), (.29, y, 2.19), .04, red)
    box((0, 1.73, 2.26), (.86, .93, .38), white, hatch)
    box((0, 1.94, 2.46), (.39, .32, .13), dark, hatch)
    for y in (1.43, 1.55, 1.67):
        box((0, y, 2.45), (.59, .052, .02), steel, hatch, .007)
    # A caged warning beacon and heat shielding behind the access hatch.
    pipe((0, 2.12, 1.58), (0, 2.12, 2.21), .12, steel)
    pipe((0, 2.12, 2.18), (0, 2.12, 2.48), .095, cyan)
    pipe((0, 2.12, 2.45), (0, 2.12, 2.52), .11, red)
    for s in (-1, 1):
        # Recessed cooling slots and navigation lamps along the nose.
        for i in range(4):
            box((s*(.92+i*.016), -1.17+i*.107, 1.26+i*.012),
                (.042, .055, .17), dark, radius=.012)
        pipe((s*.735, -2.01, 1.14), (s*.79, -2.01, 1.14), .078, steel)
        pipe((s*.79, -2.01, 1.14), (s*.81, -2.01, 1.14), .051, amber)
        box((s*1.04, 1.05, 1.32), (.18, 1.25, .81), steel)
        box((s*1.14, 1.05, 1.32), (.05, 1.12, .68), dark)
        for y in (.49, 1.61):
            for z in (.99, 1.65):
                pipe((s*1.13, y, z), (s*1.175, y, z), .036, alloy)
        for y in (.78, 1.29):
            box((s*1.17, y, 1.47), (.075, .42, .23), rubber)
            for j in range(4):
                box((s*1.213, y-.135+j*.09, 1.47), (.025, .068, .135),
                    cyan if j < 3 else sky, radius=.008)
            box((s*1.18, y, 1.17), (.08, .38, .21), steel)
            for z in (1.13, 1.2):
                box((s*1.23, y, z), (.03, .27, .034), rubber, radius=.006)
        for y, mat in [(.94, red), (1.05, amber), (1.16, cyan)]:
            pipe((s*1.17, y, 1.31), (s*1.22, y, 1.31), .029, mat)
        box((s*1.25, .58, .69), (1.33, 2.05, .28), white, radius=.11)
        box((s*1.45, .64, .833), (.42, 1.43, .033), alloy, radius=.012)
        for y in (.94, 1.07, 1.2):
            box((s*1.45, y, .858), (.31, .065, .02), steel, radius=.008)
        pipe((s*1.84, -.61, .63), (s*1.84, -.53, .63), .164, steel)
        pipe((s*1.84, -.62, .63), (s*1.84, -.61, .63), .107, rubber)
        for i in range(7):
            y = -.53 + .29*i
            pipe((s*1.84, y, .63), (s*1.84, y+.29, .63), .16, red if i%2 else white)
        pipe((s*.78, 1, .58), (s*.96, 1.37, .1), .11, dark)
        pipe((s*.96, 1.37, .14), (s*.91, 1.71, .67), .062, alloy)
        box((s*.96, 1.37, .08), (.41, .95, .16), dark)
        box((s*.96, 1.37, .155), (.38, .77, .065), steel, radius=.025)
        pipe((s*.56, 1.94, 1.4), (s*.56, 2.83, 1.41), .075, red, engine)
        box((s*.56, 2.78, 1.38), (.12, .22, .86), cyan, engine)
        for z in (1, 1.76):
            box((s*.56, 2.78, z), (.18, .29, .12), dark, engine)
        for z, color in [(1.48, amber), (1.29, red)]:
            pipe((s*.72, 2.16, z), (s*.8, 2.48, z-.12), .038, color, engine)
            pipe((s*.8, 2.48, z-.12), (s*.61, 2.77, z), .038, color, engine)
    pipe((0, -1.87, .78), (0, -2.29, .1), .12, dark)
    pipe((0, -2.2, .22), (0, -1.45, .65), .055, alloy)
    pipe((0, -2.02, .54), (0, -2.17, .295), .13, steel)
    box((0, -2.32, .08), (.5, .99, .16), dark)
    box((0, -2.32, .16), (.43, .79, .075), steel)
    for y, length, radius, mat in [(1.98, .25, .77, steel), (2.22, .54, .58, dark),
                                    (2.43, .14, .61, red), (2.75, .13, .7, steel),
                                    (2.87, .02, .55, dark), (2.89, .02, .34, cyan)]:
        pipe((0, y, 1.15), (0, y+length, 1.15), radius, mat, engine)
    for i in range(16):
        a = i*pi/8
        x, z = .61*cos(a), 1.15+.61*sin(a)
        pipe((x, 2.25, z), (x, 2.71, z), .053, steel, engine)
        pipe((x, 2.86, z), (x, 2.91, z), .032, alloy, engine)

    def wrecked(t, *_):
        return {"Engine": {"rot": (-.46+.012*sin(6*pi*t), .18, .08)},
                "Hatch": {"rot": (.77+.025*sin(4*pi*t), .24, 0)}}

    save("spaceship", parts, export, root, rig,
         {"idle": (30, True, lambda *_: {}), "wrecked": (60, True, wrecked)})


def mars():
    export, root = begin("mars_landing")
    rng = random.Random(42)
    parts = []
    sand = paint("mars_sand", (1, .29, .27), (.85, .13, .17))
    rocks = [paint("mars_basalt", (.32, .05, .12), (.13, .02, .1)),
             paint("mars_oxide", (.73, .08, .12), (.45, .04, .1)),
             paint("mars_coral", (.99, .22, .19), (.68, .06, .11))]
    mesh.add_box(parts, "plain", (0, 27, -.16), (160, 60, .3), sand, None, bevel=0)
    for i in range(60):
        x, y = rng.uniform(-60, 60), rng.uniform(27, 48)
        h = rng.uniform(2, 8)
        mesh.add_cone(parts, "peak", (x, y, -1), (x+rng.uniform(-2, 2), y, h),
                      rng.uniform(4, 10), rng.uniform(.1, 1.7), rng.choice(rocks), None, vertices=7)
    for i in range(450):
        x, y = rng.uniform(-18, 18), rng.uniform(1, 25)
        r = rng.uniform(.04, .36) * (4 if y > 18 else 1)
        mesh.add_sphere(parts, "stone", (x, y, 0), (r*1.5, r, r*.73),
                        rng.choice(rocks), None, segments=7, rings=4)
    save("mars_landing", parts, export, root)


spaceship()
mars()
shutil.rmtree(mesh.TMP_TEXTURE_DIR, ignore_errors=True)
