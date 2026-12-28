"""Author the Keen 1 modular kit. Run make generate-keen1."""
from math import cos, pi, sin
from pathlib import Path
import json
import shutil
import sys

import bpy

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from lib import blender_kit as mesh
from keen1.blocks.materials import material
from keen1.blocks import architecture, details


def rounded(x, y, radius, steps=1):
    points = []
    for i, (sx, sy) in enumerate(((1, 1), (-1, 1), (-1, -1), (1, -1))):
        for j in range(steps+1):
            a = (i+j/steps)*pi/2
            points.append((sx*(x-radius)+radius*cos(a), sy*(y-radius)+radius*sin(a)))
    return points


def circle(n):
    return [(cos(2*pi*i/n), sin(2*pi*i/n)) for i in range(n)]


class Block:
    def __init__(self):
        self.vertices = []
        self.faces = []
        self.finishes = []

    def face(self, indices, finish):
        self.faces.append(list(indices))
        self.finishes.append(finish)

    def loft(self, outline, sections, transform=lambda x, y, z: (x, y, z)):
        """Join CCW rings. Each finish covers the band ending at that ring."""
        n = len(outline)
        for i, (z, scale, finish) in enumerate(sections):
            start = len(self.vertices)
            self.vertices.extend(transform(x*scale, y*scale, z) for x, y in outline)
            if not i:
                self.face(reversed(range(start, start+n)), finish)
            else:
                for j in range(n):
                    a, b = start+j, start+(j+1) % n
                    self.face((a-n, b-n, b, a), finish)
        self.face(range(start, start+n), finish)

    def plate(self, low, high, finish, width=.5, depth=.5, bevel=.012):
        s = 1 - bevel/max(width, depth)
        self.loft(rounded(width, depth, min(.038, depth*.3)),
                  [(low, s, finish), (low+bevel, 1, finish),
                   (high-bevel, 1, finish), (high, s, finish)])

    def save(self, name, category, kind):
        _, export, _ = mesh.reset_scene(name)
        bpy.context.preferences.filepaths.save_version = 0
        root = bpy.data.objects.new(name+"_root", None)
        export.objects.link(root)
        body = bpy.data.meshes.new(name+"_body")
        body.from_pydata(self.vertices, [], self.faces)
        body.update()
        assert not body.validate() and all(p.area > 1e-8 for p in body.polygons), name
        floor = .75 if kind == "platform" else 0
        assert all(abs(x) <= .500001 and abs(y) <= .500001 and floor <= z <= 1
                   for x, y, z in self.vertices), name
        obj = bpy.data.objects.new(body.name, body)
        export.objects.link(obj)
        obj.parent = root
        kinds = list(dict.fromkeys(self.finishes))
        for kind in kinds:
            body.materials.append(material(name, kind))
        uv = body.uv_layers.new(name="uv0")
        for poly, kind in zip(body.polygons, self.finishes):
            poly.material_index = kinds.index(kind)
            axis = max(range(3), key=lambda i: abs(poly.normal[i]))
            sign = 1 if poly.normal[axis] > 0 else -1
            for loop in poly.loop_indices:
                x, y, z = body.vertices[body.loops[loop].vertex_index].co
                u, v = ((sign*y, z), (-sign*x, z), (sign*x, y))[axis]
                uv.data[loop].uv = (u+.5, v+(.5 if axis == 2 else 0))
        mesh.add_manifest(name, dict(format_version=1, asset=name, style="keen1",
                                     group=name, category=category, profile="block",
                                     metadata={"texture_pool": "content"},
                                     materials=mesh.TEXTURES, source="tools/keen1/blocks/kit.py"))
        path = Path(mesh.REPO_ROOT)/"assets"/"keen1"/(category+"s")/name
        path.mkdir(parents=True, exist_ok=True)
        print("KIT", name, len(body.loop_triangles), "triangles", kinds, flush=True)
        bpy.ops.wm.save_as_mainfile(filepath=str(path/(name+".blend")), check_existing=False)


def terrain(block, name):
    # Extrude along X. The front (-Y) lip rounds down only on exposed edges.
    profile = [(-.5, 0), (.5, 0), (.5, 1)]
    if name == "mars_rock_edge":
        profile.extend([(-.32, 1), (-.389, .99), (-.457, .945), (-.49, .88), (-.5, .81)])
    else:
        profile.append((-.5, 1))
    kind = "ice" if name == "ice_solid" else "rock"
    block.loft(profile, [(-.5, 1, kind), (.5, 1, kind)], lambda y, z, x: (x, y, z))
    if name in ("mars_rock_edge", "mars_rock_top"):
        block.finishes[3] = "dust"
        if name == "mars_rock_edge":
            block.finishes[4:6] = ["dust", "dust"]


def panels(block, name):
    kind = name.split("_")[-1]
    crystal = name.startswith("crystal_")
    facet = "lime" if kind == "green" else "magenta"
    block.plate(0, 1, kind, .439, .439, .019)
    for dx, dy in ((0, -1), (1, 0), (0, 1), (-1, 0)):
        # A low truncated pyramid leaves a glint at the peak. The ceramic
        # version instead has a broad jewel face with a second violet bevel.
        block.loft([(.432, .47), (-.432, .47), (-.432, -.47), (.432, -.47)],
                   [(.438, 1, "graphite"), (.448, .965, "graphite"),
                    (.45, .94, kind), (.495, .73 if crystal else .075, facet if crystal else kind),
                    (.5, .66 if crystal else .055, kind)],
                   lambda u, v, d: (dx*d-dy*u, dy*d+dx*u, .5+v))


def enamel(block, name):
    kind = name.split("_")[-1]
    block.loft(rounded(.5, .5, .13, 3),
               [(0, .90, "graphite"), (.022, .95, "graphite"), (.04, .95, "steel"),
                (.054, .975, kind), (.09, 1, kind), (.91, 1, kind), (.946, .975, kind),
                (.96, .95, "steel"), (.978, .95, "steel"), (1, .90, kind)])


def column(block):
    block.loft(circle(24), [(0, .23, "graphite"), (.018, .235, "steel"),
                            (.055, .235, "steel"), (.073, .21, "graphite"),
                            (.095, .189, "cyan"), (.905, .189, "steel"),
                            (.927, .21, "cyan"), (.945, .235, "graphite"),
                            (.982, .235, "steel"), (1, .23, "steel")])


def beam(block):
    block.plate(0, .07, "steel", depth=.27)
    block.plate(.43, .5, "steel", depth=.27)
    block.plate(.061, .439, "graphite", depth=.19)
    for side in (-1, 1):
        for x in (-.25, .25):
            block.loft([(.24, 0), (0, .184), (-.24, 0), (0, -.184)],
                       [(.186, 1, "cyan"), (.241, .82, "cyan"), (.259, .65, "steel")],
                       lambda u, v, d: (x-side*u, side*d, .25+v))


def platform(block):
    block.loft(rounded(.5, .5, .045, 2),
               [(.75, .83, "graphite"), (.78, .93, "purple"), (.84, .956, "purple"),
                (.855, .956, "graphite"), (.866, .99, "magenta"), (.892, 1, "magenta"),
                (.973, 1, "magenta"), (1, .96, "magenta")])


def bridge(block):
    block.plate(.927, 1, "red")
    for side in (-1, 1):
        block.loft(rounded(.5, .032, .012), [(.75, 1, "graphite"), (.796, 1, "red")],
                   lambda x, y, z: (x, y+.45*side, z))
        for i in range(4):
            slope = side*(-1)**i
            block.loft([(-.12, -.018), (.12, -.018), (.12, .018), (-.12, .018)],
                       [(.42, 1, "red"), (.478, 1, "red")],
                       lambda u, v, d: (-.375+.25*i-side*u, side*d, .862+v+slope*u*.645))
        for x in (-.25, .25):
            block.loft(circle(8), [(.465, .046, "graphite"), (.491, .046, "graphite"),
                                   (.496, .033, "steel")],
                       lambda u, v, d: (x-side*u, side*d, .80+v))


def icicles(block):
    for i, (x, y, length, radius) in enumerate([
            (-.38, .08, .42, .091), (-.216, -.06, .83, .119), (-.04, .11, .68, .097),
            (.136, -.05, 1, .128), (.318, .09, .54, .093), (.414, -.085, .34, .071)]):
        block.loft(circle(7), [(1-length, .004, "ice"), (1-length*.69, radius*.46, "ice"),
                               (1-length*.19, radius*.86, "ice"), (1, radius, "frost")],
                   lambda u, v, z: (x+u+.032*sin(i)*(1-z), y+v, z))


def build(name):
    block = Block()
    if name in ("mars_rock", "mars_rock_top", "mars_rock_edge", "ice_solid"):
        terrain(block, name)
    elif name.startswith(("pyramid_", "crystal_")):
        panels(block, name)
    elif name.startswith("metal_"):
        enamel(block, name)
    elif name == "ice_brick":
        block.plate(0, 1, "frost", bevel=.033)
    elif name == "column_shaft":
        column(block)
    elif name == "beam_diamond":
        beam(block)
    elif name == "ice_icicle":
        icicles(block)
    elif name in ("bridge_red", "bridge_green", "bridge_ice"):
        bridge(block)
        finish = name.split("_")[1]
        block.finishes = [finish if f == "red" else f for f in block.finishes]
    elif name == "platform_purple":
        platform(block)
    elif name in details.NAMES:
        details.build(block, name, circle, rounded)
    else:
        architecture.build(block, name, circle, rounded)
    return block


def main():
    style = json.loads((Path(mesh.REPO_ROOT)/"source/assets/keen1/style.json").read_text())
    argv = sys.argv
    args = argv[argv.index("--") + 1:] if "--" in argv else []
    selected = set(args[1:])
    for name, spec in style["variants"].items():
        if name.startswith("auto_") or (selected and name not in selected):
            continue
        category = spec["mesh"].split("/")[2]
        assert spec["mesh"] == f"keen1/mesh/{category}/{name}"
        build(name).save(name, category, spec["kind"])


if __name__ == "__main__":
    try:
        main()
    finally:
        shutil.rmtree(mesh.TMP_TEXTURE_DIR)
