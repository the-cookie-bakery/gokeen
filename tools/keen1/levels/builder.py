"""Shared metre-grid authoring helpers. Each generator runs in its own process."""
import json
from pathlib import Path


root = Path(__file__).resolve().parents[3]/"source"
catalog = json.loads((root/"assets/keen1/style.json").read_text())["variants"]
cells = {}
entities = []
lights = []


def transform(x, y, z, yaw=90):
    return dict(position=[x, y, z], rotation=[0, yaw, 0])


def block(variant, x, y, z, width=1, height=1, depth=1, yaw=0):
    if variant in ("water", "fire", "pat_pat", "wall", "high"):
        kind = variant
    else:
        kind = catalog[variant]["kind"]
        if kind in ("floor", "wall"):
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
    name = f"{kind}_{x}_{z}"
    if any(e["id"] == name for e in entities):
        name += f"_{y}"
    entity(name, "pickup", x, y, z, item=kind)


def glow(name, x, y, z, color):
    lights.append(dict(id=name, type="point", transform=transform(x, y, z),
                       color=color, intensity=3, range=6))


def exit_sign(x, y, z):
    return dict(id="exit_marker", mesh="shared/mesh/prop/exit_sign", visible=True,
                transform=transform(x, y, z, 0))


def enclosure(left, right, near, far, bottom, top, stone, trim, *, outdoor=False):
    """Bounds are inclusive interior X/Z cells, exterior floor/roof heights."""
    for z in (near-1, far+1):
        for x in range(left, right+1):
            height = top + (abs(x % 12-6)//2 if outdoor else 0)
            block(stone, x, bottom, z, height=height-bottom-2)
            # Slab and hourglass trim leaves gaps in an otherwise sealed wall.
            band = trim if catalog[trim]["kind"] == "wall" and not trim.startswith("hourglass") else stone
            block(band, x, height-2, z)
            block(stone, x, height-1, z)
    for x in (left-1, right+1):
        block(stone, x, bottom, near-1, 1, top-bottom, far-near+3)
    if not outdoor:
        block(stone, left-1, top, near-1, right-left+3, depth=far-near+3)


def chamber(x, h, z, top, material, hazard):
    """Seal the stepping islands; water has a climbable return stair."""
    shell = "ice_solid" if hazard in ("water", "ice_spikes") else "mars_rock"
    enclosure(x-2, x+24, z-4, z+4, h-4, h+10, shell, material)
    block(shell, x-2, h-4, z-4, 27, depth=9)
    for dx in range(-2, 25):
        for dz in range(-4, 5):
            # Close off the space under the two safe landings.
            if dx < 5 and -3 <= dz <= 2:
                block(shell, x+dx, h-3, z+dz, height=2)
                continue
            if dx >= 18 and dz >= -2:
                block(shell, x+dx, h-3, z+dz, height=top-h+2)
                continue
            if hazard == "water" and dx in (5, 6) and abs(dz) <= 1:
                block(shell, x+dx, h-3, z+dz, height=7-dx)
            elif hazard == "pat_pat" and (dx % 4 != 1 or dz % 2):
                # Rows of animated jaws separated by fixed teeth.
                block("spikes", x+dx, h-3, z+dz)
            else:
                block(hazard, x+dx, h-3, z+dz)
    for dx in (3, 11, 21):
        block("lamp_ceiling", x+dx, h+9, z)
        glow(f"pit_{x}_{z}_{dx}", x+dx, h+5, z, [.38, .77, 1] if shell == "ice_solid" else [1, .55, .25])
        for side in (-4, 4):
            base = top if dx == 21 and side == 4 else h-2
            block("ice_column" if shell == "ice_solid" else "auto_column",
                  x+dx, base, z+side, height=h+9-base)
        block("beam_metal", x+dx, h+9, z-4, depth=4)
        block("beam_metal", x+dx, h+9, z+1, depth=4)


def write(level):
    path = root/"levels/data"/(level["id"]+".json")
    rows = ",\n".join("\t\t"+json.dumps(t) for t in cells.values())
    path.write_text(json.dumps(level, indent="\t")[:-2]+',\n\t"tiles": [\n'+rows+"\n\t]\n}\n")
    print(f"{path}: {len(cells)} tiles, {len(entities)} entities")
