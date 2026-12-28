"""Rebuild the editable level01.json from the landmark layout of level01.png.

X runs left to right in the reference, Y is up, and Z separates the routes.
Run explicitly: this replaces any manual edits to the level JSON.
"""
import json
from pathlib import Path


cells = {}
entities = []
lights = []


def transform(x, y, z, yaw=90):
    return dict(position=[x, y, z], rotation=[0, yaw, 0])


def block(variant, x, y, z, width=1, height=1, depth=1, yaw=0):
    if variant in ("water", "fire", "pat_pat"):
        kind = variant
    elif variant in ("bridge_red", "platform_purple"):
        kind = "platform"
    elif variant in ("column_shaft", "beam_diamond", "ice_icicle"):
        kind = "cover"
    else:
        kind = "floor" if y == 0 else "wall"
    for i in range(x, x + width):
        for j in range(y, y + height):
            for k in range(z, z + depth):
                assert (i, j, k) not in cells, (variant, i, j, k)
                tile = dict(id=f"{variant}_{i}_{j}_{k}", kind=kind)
                if variant != kind:
                    tile["variant"] = variant
                tile["position"] = [i, j, k]
                if yaw:
                    tile["rotation"] = [0, yaw, 0]
                cells[i, j, k] = tile


def entity(name, kind, x, y, z, yaw=90, **props):
    entities.append(dict(id=name, type=kind, transform=transform(x, y, z, yaw),
                         properties=props))


def item(kind, x, y, z):
    entity(f"{kind}_{x}_{z}", "pickup", x, y, z, item=kind)


def glow(name, x, y, z, color):
    lights.append(dict(id=name, type="point", transform=transform(x, y, z),
                       color=color, intensity=3, range=6))


# The 116-tile skyline opens onto a twelve-metre-wide mesa. Break both
# shoulders at the rifts; the hazards cannot be bypassed along an outer lip.
for x in range(116):
    if x in (65, 66, 84, 85):
        block("water" if x < 70 else "fire", x, 0, -6, depth=12)
        block("mars_rock", x, -1, -6, depth=12)
    else:
        block("mars_rock_top", x, 0, -5, depth=10)
        block("mars_rock_edge", x, 0, -6, yaw=180)
        block("mars_rock_edge", x, 0, 5)

# Broken sandstone shoulders frame the open routes without fencing the mesa.
for x, z, heights in ((12, -6, [1, 2, 1]), (23, -6, [1, 2, 3, 2, 1]),
                      (32, 5, [1, 1, 2, 1]), (47, 5, [1, 2, 3, 2, 1]),
                      (68, -6, [1, 2, 2, 1]), (87, 5, [1, 2, 1]),
                      (101, -6, [1, 2, 3, 4, 3, 2, 1])):
    for i, h in enumerate(heights):
        if h > 1:
            block("mars_rock", x+i, 1, z, height=h-1)
        block("mars_rock_edge", x+i, h, z, yaw=180 if z > 0 else 0)

# Cyan portico, blue stair pyramid and an elevated book trail.
entity("player", "keen_spawn", 3, 1, 0, slot=1)
for x in (1, 5, 9):
    for z in (-4, 3):
        block("column_shaft", x, 1, z, height=4)
for z in (-4, 3):
    block("pyramid_cyan", 1, 5, z, width=9)
    block("beam_diamond", 1, 6, z, width=9)
block("pyramid_cyan", 1, 5, -3, width=3, depth=6)
block("pyramid_cyan", 1, 6, -3, width=2, height=3, depth=6)
glow("portico", 4, 4, 0, [.2, .85, 1])
item("pogostick", 8, 1, 0)
for i in range(3):
    block("metal_blue", 13+i, 1+i, -2, width=6-2*i, depth=4)
    item("lollipop", 14+i, 2+i, 0)
for i, x in enumerate((12, 16, 20, 24)):
    block("metal_blue", x, 6, -4, width=2, depth=2)
    item("book" if i == 0 else "lollipop", x+1, 7, -3)

# An ice grotto on the far shoulder. Walk around it or jump the pool for ammo.
block("ice_solid", 20, 1, 5, width=6, height=3)
block("ice_brick", 20, 4, 2, width=6, depth=4)
for x in (20, 22, 24):
    block("ice_icicle", x, 3, 2)
block("water", 21, 1, 3, width=2, depth=2)
item("soda", 25, 1, 4)
glow("glacier", 23, 3, 4, [.12, .68, 1])

# Climb the rock outcrop and purple stack to reach the first viaduct.
for i in range(8):
    x = 26+2*i
    if i < 3:
        block("mars_rock", x, 1, -4, width=2, height=i+1, depth=3)
    else:
        block("metal_purple", x, i+1, -4, width=2, depth=3)
    item("lollipop", x+1, i+2, -2)
block("metal_purple", 37, 1, 2, width=3, height=5, depth=3)
block("pat_pat", 40, 1, 0, width=2)
item("gun", 45, 1, 2)
block("mars_rock", 51, 1, 1, width=6, height=2, depth=3)
block("mars_rock_edge", 53, 3, 1, width=2, depth=3)
item("pizza", 54, 4, 2)
entity("first_cairn", "checkpoint", 59, 1, 0, size=[3, 4, 12])

# Two parallel-height spans on opposite sides. Shift laterally across a
# staggered set of violet slabs to switch bridges above the freezing trench.
for x, end, z in ((42, 63, -4), (77, 99, 1)):
    block("bridge_red", x, 8, z, width=end-x, depth=3)
    for anchor in (x, end-2):
        for side in (z-1, z+3):
            block("pyramid_red", anchor, 6, side, width=2, height=4)
        block("column_shaft", anchor, 1, z-1 if z < 0 else z+3, height=5)
    for step in range(x+2, end, 3):
        item("lollipop", step, 9, z+1)
for x, z in ((64, -3), (69, -1), (74, 1)):
    block("platform_purple", x, 8, z, width=3, depth=3)
    item("lollipop", x+1, 9, z+1)
item("teddy", 98, 9, 3)

# Lower bypass with one-metre steps, a Pat Pat slalom and a fire jump.
for i, (x, z) in enumerate(((60, 2), (64, 1), (68, -1), (72, -3))):
    block("platform_purple", x, 1+i, z, width=3, depth=3)
    item("lollipop", x+1, 2+i, z+1)
block("pat_pat", 70, 1, 2, depth=2)
block("pat_pat", 74, 1, -1)
entity("second_cairn", "checkpoint", 78, 1, 0, size=[3, 4, 12])
item("pizza", 80, 1, -2)
glow("rift", 85, 2, 0, [1, .24, .04])

# Purple terraced climb. A second set of descending steps connects the
# high route to the exit without a damaging eight-metre drop.
for i, z in enumerate((-4, -4, -3, -2, -1, -2, -2)):
    x = 88+3*i
    block("crystal_purple", x, 1, z, width=3, height=i+1, depth=3)
    item("lollipop", x+1, i+2, z+1)
block("metal_purple", 100, 7, 2, width=3, depth=2)
block("metal_purple", 104, 6, 2, width=3, depth=2)
block("mars_rock", 109, 1, -4, width=7, height=6, depth=8)
block("mars_rock_top", 109, 7, -4, width=7, depth=8)
for z in (-3, 2):
    block("metal_purple", 113, 8, z, width=2, height=4)
block("pyramid_cyan", 113, 12, -3, width=2, depth=6)
block("crystal_purple", 115, 8, -2, height=4, depth=4)
glow("exit_glow", 113, 10, 0, [1, .18, .8])
item("soda", 110, 8, 0)
entity("summit", "exit", 114, 9, 0, size=[2, 4, 4], target_level="")

for i, (x, y, z) in enumerate(((19, 1, -3), (32, 1, 3), (46, 9, -2),
                                (57, 1, -3), (81, 9, 2), (91, 1, 3))):
    entity(f"yorp_{i}", "yorp_spawn", x, y, z, -90)
entity("rift_guard", "garg_spawn", 82, 1, 3, -90)

level = dict(format_version=3, id="level01", name="level01", style="keen1", mode="campaign",
             metadata=dict(author="gokeen", tags=["keen1", "campaign"],
                           notes="Follow the sweets east to the violet summit gate. Take the twin bridges or jump the ice and fire below."),
             environment=dict(ambient=[.46, .45, .52],
                              sun=dict(direction=[-.45, -.8, .36], color=[1, .91, .8], intensity=.95)),
             view=dict(default="third_person", allowed=["first_person", "third_person"], toggle=True),
             rules=dict(runtime="session", pogo_allowed=True, spawn_protection=2),
             geometry=[], spawn=entities[0]["transform"], entities=entities,
             lights=lights, triggers=[])
path = Path(__file__).resolve().parents[1]/"source"/"levels"/"data"/"level01.json"
rows = ",\n".join("\t\t"+json.dumps(t) for t in cells.values())
path.write_text(json.dumps(level, indent="\t")[:-2]+',\n\t"tiles": [\n'+rows+"\n\t]\n}\n")
print(f"{path}: {len(cells)} tiles, {len(entities)} entities")
