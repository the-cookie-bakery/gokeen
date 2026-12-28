"""Rebuild the dim indoor test hall from the same catalog as the Blender kit."""
import json
from pathlib import Path


root = Path(__file__).resolve().parents[1]/"source"
catalog = json.loads((root/"assets/keen1/style.json").read_text())["variants"]
catalog = {name: spec for name, spec in catalog.items() if not name.startswith("auto_")}
tiles = []
lights = []
entities = []


def pose(x, y, z):
    return dict(position=[x, y, z], rotation=[0, 0, 0])


def tile(name, x, y, z):
    tiles.append(dict(id=f"tile_{x}_{y}_{z}", kind=catalog[name]["kind"],
                      variant=name, position=[x, y, z]))


def entity(name, kind, x, y, z, **props):
    entities.append(dict(id=name, type=kind, transform=pose(x, y, z), properties=props))


rows = (len(catalog)+8)//9
for z in range(-rows*4-4, 7):
    for x in range(-15, 15):
        tile("mars_rock_top", x, 0, z)
        tile("mars_rock_ceiling", x, 6, z)
        if z in (-rows*4-4, 6) or x in (-15, 14) or (z == 1 and x not in (-1, 0)):
            for h in range(1, 6):
                tile("mars_rock", x, h, z)

for i, name in enumerate(catalog):
    x, z = (i % 9-4)*3, -3-4*(i//9)
    tile(name, x, 1, z)
    if i % 9 == 4:
        entity(f"sample_{i//9}", "pickup", x+1, 1, z+2, item="lollipop")

for z in range(4, -4*rows-4, -6):
    for x in (-10, 0, 10):
        tile("lamp_ceiling", x, 5, z)
        lights.append(dict(id=f"pool_{x}_{z}", type="point", transform=pose(x, 5, z),
                           range=10, intensity=4, color=[1, .84, .64] if x else [.6, .82, 1]))
entity("player", "keen_spawn", 0, 1, 5, slot=1)
entity("card", "pickup", 0, 1, 4, item="keycard_a")
entity("gate", "key_door", 0, 3, 1, key="a", size=[2, 4, 2])
level = dict(format_version=3, id="keen1_tileset_test", name="Keen 1 Material Hall",
             style="keen1", mode="campaign", environment=dict(ambient=[.22, .24, .31]),
             metadata=dict(tags=["test", "keen1"], notes="Take card A to enter. Nine samples per row, in style registry order. Spike samples are live."),
             view=dict(default="first_person", allowed=["first_person", "third_person"], toggle=True),
             rules=dict(runtime="session", pogo_allowed=True), geometry=[], spawn=entities[-3]["transform"],
             entities=entities, lights=lights, triggers=[])
assert len(set(t["id"] for t in tiles)) == len(tiles)
lines = ",\n".join("\t\t"+json.dumps(t) for t in tiles)
path = root/"levels/data/keen1_tileset_test.json"
path.write_text(json.dumps(level, indent="\t")[:-2]+',\n\t"tiles": [\n'+lines+"\n\t]\n}\n")
