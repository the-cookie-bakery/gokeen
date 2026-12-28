"""Rebuild shared pickups from the item reference sheets. Run make generate-items."""
import os
import shutil
import sys
from math import cos, sin, pi, sqrt

import bpy
from mathutils import Matrix, Vector

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..")))
from lib import blender_kit as mesh


COLORS = dict(
    red="e43236", cherry="ac1126", gold="ffbd32", yellow="ffe784", cream="ffefd0",
    brown="8d4624", cocoa="512422", toast="cc6b27", bun="f59e42", tan="ffc282",
    leaf="71bd33", white="f6faff", ink="191932", blue="29589e", silver="bdcfe4",
    copper="d88043", pink="ff9380", rubber="384064", foil="e2e8fc",
)


class Model:
    def __init__(self, name):
        self.name = name
        self.parts = []
        self.materials = {}

    def mat(self, key):
        if key not in self.materials:
            rgb = [x / 255 for x in bytes.fromhex(COLORS[key])]
            gloss = key in ("silver", "foil", "copper", "red", "gold")
            self.materials[key] = mesh.make_material(
                self.name + "_" + key, "helmet" if gloss else "cloth", 128, rgb, rgb,
                list(COLORS).index(key), (.55,) * 3 if gloss else (.13,) * 3, 54 if gloss else 16)
        return self.materials[key]

    def oval(self, color, pos, size, angle=0):
        mesh.add_sphere(self.parts, color, pos, size, self.mat(color), None, 20, 12, (0, angle, 0))

    def box(self, color, pos, size, bevel=.01, angle=0):
        mesh.add_box(self.parts, color, pos, size, self.mat(color), None, (0, angle, 0), bevel)

    def rod(self, color, a, b, r, end=None):
        obj = mesh.add_cone(self.parts, color, a, b, r, r if end is None else end, self.mat(color), None, 32)
        for face in obj.data.polygons:
            face.use_smooth = len(face.vertices) == 4

    def disc(self, color, z, h, r, x=0, y=0):
        self.rod(color, (x, y, z), (x, y, z+h), r)

    def wedge(self, color, z, height, radius):
        points = [(0, -.54)] + [(radius*sin(i*.055), radius*cos(i*.055)-.54) for i in range(8, -9, -1)]
        n = len(points)
        data = bpy.data.meshes.new(color)
        faces = [tuple(reversed(range(n))), tuple(range(n, 2*n))]
        for i in range(n):
            j = (i+1) % n
            faces.append((i, j, j+n, i+n))
        data.from_pydata([(x, y, h) for h in (z, z+height) for x, y in points], [], faces)
        obj = bpy.data.objects.new(color, data)
        bpy.context.scene.collection.objects.link(obj)
        mesh.set_material(obj, self.mat(color))
        mesh.box_uv(obj)
        self.parts.append(obj)


def pizza(m):
    m.wedge("toast", 0, .075, 1)
    m.wedge("cherry", .075, .018, .94)
    m.wedge("yellow", .093, .032, .91)
    for i in range(-7, 8):
        m.oval("bun", (.95*sin(i*.055), .95*cos(i*.055)-.54, .109), (.067, .069, .082))
    for i, (x, y, r) in enumerate([(0,-.29,.072),(-.082,-.09,.088),(.112,-.05,.074),
                                    (-.2,.131,.079),(.015,.16,.104),(.23,.17,.078)]):
        m.disc("red" if i % 2 else "cherry", .125, .019, r, x, y)
        for a in range(3):
            m.disc("pink", .144, .003, .011, x+.5*r*cos(2*a), y+.5*r*sin(2*a))
    # Present the toppings toward the player instead of showing the thin edge.
    for part in m.parts:
        part.data.transform(Matrix.Rotation(.98, 4, "X"))


def cake(m):
    for i, color in enumerate(("cocoa", "cream", "cocoa", "cherry", "cocoa", "white")):
        m.wedge(color, .09*i, .09, .96)
    for i in range(-3, 4):
        m.oval("cream", (.105*i, .29-.007*i*i, .55), (.072,.073,.065))
    m.oval("white", (0, .05, .57), (.14,.14,.085))
    m.oval("red", (0,.05,.69), (.107,.107,.099))
    m.rod("brown", (0,.05,.77), (.075,.05,.9), .013)
    for i in range(9):
        m.box("brown", ((i%3-1)*.063, -.12-.028*i, .55), (.045,.034,.023), .004, i)


def burger(m):
    m.oval("bun", (0,0,.09), (.45,.45,.115))
    for z in (.18,.43):
        m.oval("cocoa", (0,0,z), (.47,.47,.093))
        m.box("gold", (0,0,z+.073), (.69,.69,.041), .018)
        m.disc("red", z+.099, .048, .413)
        for i in range(12):
            a = i*pi/6
            m.oval("leaf", (.379*cos(a),.379*sin(a),z+.168), (.118,.118,.043), .25*cos(i))
    m.oval("bun", (0,0,.666), (.47,.47,.188))
    for i in range(24):
        r = sqrt((i+.5)/26)
        m.oval("cream", (.46*r*cos(i*2.4),.46*r*sin(i*2.4),.666+.19*sqrt(1-r*r)), (.03,.014,.012), i*.4)


def book(m):
    m.box("cream", (0,0,0), (.69,.16,.89))
    m.box("cherry", (-.35,0,0), (.105,.226,.955), .048)
    for side in (-1,1):
        m.box("cherry", (0,.098*side,0), (.75,.037,.96))
        for z in (-.39,.39):
            m.box("gold", (0,.119*side,z), (.665,.01,.024), .003)
        for size, color, y in ((.3,"gold",.12),(.225,"red",.13),(.092,"yellow",.14)):
            m.box(color, (0,side*y,0), (size,.013,size), .005, pi/4)
    m.box("blue", (.185,0,-.455), (.084,.018,.105))


def chocolate(m):
    m.box("cocoa", (0,0,.23), (.58,.115,.5))
    for x in (-.19,0,.19):
        for z in (.19,.38):
            m.box("brown", (x,-.06,z), (.18,.095,.18), .03)
    m.box("red", (0,0,-.19), (.63,.225,.6), .026)
    m.box("foil", (0,0,.097), (.65,.24,.082))
    m.box("gold", (0,0,-.46), (.65,.237,.051))
    for side in (-1,1):
        for w,h in ((.29,.089),(.089,.29)):
            m.box("white", (0,side*.116,-.18), (w,.015,h), .004)


def soda(m):
    m.disc("silver", -.46,.92,.262)
    for color,z,h in (("red",-.398,.26),("white",-.138,.225),("blue",.087,.311)):
        m.disc(color,z,h,.301)
    for s in (-1,1):
        m.rod("foil", (0,0,s*.398), (0,0,s*.45), .301,.253)
        m.disc("silver", s*.46-.014,.028,.277)
        m.box("red", (0,s*.301,-.02), (.144,.022,.144), .01, pi/4)
    m.oval("ink", (0,-.119,.476), (.073,.084,.005))
    m.oval("foil", (0,.025,.486), (.064,.113,.014))
    m.oval("rubber", (0,.066,.496), (.034,.04,.006))


def battery(m):
    for x in (-.292,0,.292):
        m.disc("ink", -.45,.66,.144,x)
        m.disc("copper", .21,.214,.144,x)
        m.disc("silver", .424,.04,.063,x)
        m.disc("silver", -.463,.013,.124,x)
        for s in (-1,1):
            for z in (.31,-.34):
                m.box("ink" if z>0 else "white", (x,s*.144,z), (.13,.015,.031), .004)
            m.box("ink", (x,s*.144,.31), (.031,.015,.134), .004)
    m.box("rubber", (0,0,-.065), (.89,.315,.135), .035)
    m.box("gold", (0,0,-.065), (.895,.32,.037))


def lollipop(m):
    m.disc("white", -.49,.58,.046)
    m.oval("red", (0,0,.164), (.333,.297,.333))
    m.oval("pink", (-.13,-.242,.29), (.047,.025,.087), .56)
    m.oval("white", (-.053,-.259,.325), (.027,.021,.027))


def teddy(m):
    m.oval("toast", (0,0,-.145), (.26,.2,.29))
    m.oval("tan", (0,-.149,-.166), (.177,.076,.201))
    for s in (-1,1):
        m.oval("brown", (s*.223,0,.36), (.108,.078,.115))
        m.oval("tan", (s*.223,-.051,.36), (.072,.043,.076))
        m.oval("toast", (s*.299,0,-.091), (.091,.092,.185), -.74*s)
        m.oval("brown", (s*.213,-.102,-.343), (.137,.155,.14))
        m.oval("tan", (s*.213,-.235,-.343), (.092,.043,.095))
        m.oval("ink", (s*.101,-.202,.252), (.034,.026,.043))
        m.oval("white", (s*.101-.009,-.224,.267), (.011,.008,.012))
        m.oval("red", (s*.072,-.205,.008), (.079,.035,.052), -.24*s)
    m.oval("toast", (0,0,.219), (.271,.217,.227))
    m.oval("tan", (0,-.192,.143), (.132,.081,.09))
    m.oval("ink", (0,-.267,.183), (.051,.032,.035))


def pogostick(m):
    m.disc("silver", -.45,.91,.032)
    m.disc("rubber", -.49,.062,.047)
    m.disc("foil", -.25,.7,.057)
    m.disc("blue", -.22,.59,.059)
    m.box("silver", (0,-.054,.073), (.048,.021,.567))
    m.rod("silver", (-.248,0,.4), (.248,0,.4), .024)
    for s in (-1,1):
        m.rod("ink", (.106*s,0,.4), (.259*s,0,.4), .037)
        m.rod("gold", (.096*s,0,.4), (.114*s,0,.4), .041)
        m.box("rubber", (s*.13,.048,-.252), (.222,.166,.043))
        m.box("silver", (s*.13,.048,-.28), (.218,.16,.019))
    for i in range(5):
        m.disc("rubber", -.414+.031*i,.016,.051)
    m.oval("gold", (0,-.057,.278), (.042,.016,.042))


def main():
    for build in (pizza, soda, cake, burger, book, chocolate, teddy, battery, lollipop, pogostick):
        name = build.__name__
        mesh.TEXTURES.clear()
        scene, export, source = mesh.reset_scene(name)
        bpy.context.preferences.filepaths.save_version = 0
        root = bpy.data.objects.new(name + "_root", None)
        export.objects.link(root)
        model = Model(name)
        build(model)
        obj = mesh.join_objects(model.parts, name+"_body", root, None, export)
        # Bound the entire spun silhouette, leaving clearance for vertical bob.
        points = [v.co for v in obj.data.vertices]
        center = Vector([(min(v[i] for v in points)+max(v[i] for v in points))/2 for i in range(3)])
        extent = max(max((v-center).xy.length/.49, abs(v.z-center.z)/.47) for v in points)
        obj.data.transform(Matrix.Scale(1/extent,4) @ Matrix.Translation(-center))
        mesh.add_manifest(name, dict(format_version=1, asset=name, style="shared", group=name,
                          category="item", profile="item", materials=mesh.TEXTURES,
                          source="tools/common/items/generate.py"))
        path = os.path.join(mesh.REPO_ROOT, "assets", "common", "items", name)
        os.makedirs(path, exist_ok=True)
        bpy.ops.wm.save_as_mainfile(filepath=os.path.join(path, name+".blend"), check_existing=False)
    shutil.rmtree(mesh.TMP_TEXTURE_DIR)


if __name__ == "__main__":
    main()
