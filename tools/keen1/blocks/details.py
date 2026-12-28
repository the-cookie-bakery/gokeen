"""Grid fittings, signs and hazard surfaces. Gameplay is assigned by the style."""
from pathlib import Path
import re


NAMES = {
    "mars_rubble", "mars_crystal", "ice_crystal", "ice_launcher",
    "spikes", "ice_spikes", "icicle_hazard", "energy_strip",
    "lamp_ceiling", "lamp_wall", "switch_housing",
    "exit_frame", "exit_panel", "exit_sign", "sign_arrow", "sign_warning", "sign_wall",
}


def sign(block, name, rounded):
    wall = name in ("sign_wall", "exit_sign")
    if not wall:
        block.plate(0, .08, "graphite", .23, .17)
        block.plate(.08, .74, "steel", .04, .04)
    z = .5 if wall else .75
    block.loft(rounded(.5, .234, .04), [(-.055, .95, "graphite"), (0, 1, "steel"),
                                       (.05, .96, "gold"), (.057, .92, "graphite")],
               lambda u, v, d: (u, -d, v+z))
    if name == "sign_arrow":
        arrow = [(-.38, -.058), (.09, -.058), (.09, -.16), (.38, 0),
                 (.09, .16), (.09, .058), (-.38, .058)]
        block.loft(arrow, [(.055, 1, "amber"), (.072, 1, "amber")],
                   lambda u, v, d: (u, -d, v+z))
        return
    # Use the same OTF-derived glyph rows as the UI. Merge adjacent lit pixels.
    source = Path(__file__).resolve().parents[3]/"source/engine/ui/galacticGlyphRows.go"
    glyphs = dict(re.findall(r"'([A-Z])':\s+\"([.#/]+)\"", source.read_text()))
    word = {"sign_warning": "RISK", "exit_sign": "EXIT", "sign_wall": "MARS"}[name]
    for i, letter in enumerate(word):
        for j, row in enumerate(glyphs[letter].split("/")):
            for run in re.finditer("#+", row):
                x = -.42 + .21*i + .014*run.start()
                y = .14 - .02*j
                w = .014*len(run.group())
                block.loft([(0, 0), (w, 0), (w, .02), (0, .02)],
                           [(.056, 1, "amber"), (.068, 1, "amber")],
                           lambda u, v, d: (u+x, -d, v+z+y))


def build(block, name, circle, rounded):
    if name.startswith("sign_") or name == "exit_sign":
        sign(block, name, rounded)
    elif name in ("spikes", "ice_spikes", "icicle_hazard"):
        inverted = name == "icicle_hazard"
        skin, tip = ("steel", "lime") if name == "spikes" else ("ice", "frost")
        for i in range(3):
            for j in range(3):
                x, y = (i-1)*.33, (j-1)*.33
                h = 1 if i == j == 1 else .68+.07*((i+2*j) % 4)
                block.loft(circle(6), [(0, .158, skin), (.13, .132, skin),
                                       (h*.62, .073, skin), (h, .004, tip)],
                           lambda u, v, z: (x+u, y-v, 1-z) if inverted else (x+u, y+v, z))
    elif name in ("mars_rubble", "mars_crystal", "ice_crystal"):
        rubble = name == "mars_rubble"
        skin, tip = {"mars_rubble": ("rock", "dust"), "mars_crystal": ("bronze", "gold"),
                     "ice_crystal": ("ice", "frost")}[name]
        for x, y, h, r in ((-.23, 0, .67, .16), (.07, .14, .98, .206),
                           (.27, -.12, .48, .142), (-.04, -.2, .38, .14)):
            h *= .32 if rubble else 1
            block.loft(circle(7), [(0, r, skin), (.7*h, .84*r, skin),
                                   (h, r*(.53 if rubble else .08), tip)],
                       lambda u, v, z: (x+u+x*z*.3, y+v, z))
    elif name == "lamp_ceiling":
        block.loft(circle(16), [(.62, .19, "amber"), (.72, .29, "amber"),
                                (.76, .35, "steel"), (.82, .35, "cyan"),
                                (.88, .18, "graphite"), (1, .14, "steel")])
    elif name == "lamp_wall":
        block.loft(rounded(.17, .41, .06, 3), [(-.11, 1, "steel"), (0, 1, "graphite"),
                                              (.045, .84, "cyan"), (.11, .72, "amber")],
                   lambda u, v, d: (u, -d, v+.5))
    elif name == "ice_launcher":
        block.plate(0, .13, "graphite", .43, .29)
        block.loft([(-.38, 0), (.38, 0), (0, .48)], [(-.18, 1, "steel"), (.18, 1, "steel")],
                   lambda x, z, d: (x, -d, .12+z))
        block.loft(circle(4), [(-.15, .31, "cyan"), (.1, .31, "ice"), (.16, .255, "frost")],
                   lambda u, v, d: (u, -d, v+.68))
    elif name == "switch_housing":
        block.plate(0, .74, "graphite", .36, .28)
        block.plate(.74, .82, "steel", .38, .3)
        block.plate(.82, .925, "red", .23, .17)
        block.plate(.925, .95, "amber", .148, .06, .009)
    elif name == "energy_strip":
        block.plate(0, .09, "graphite", depth=.18)
        block.plate(.09, .32, "amber", depth=.14)
        block.plate(.32, .41, "steel", depth=.18)
    elif name == "exit_frame":
        block.plate(.08, .92, "purple", .41, .36)
        block.plate(0, .105, "steel", .45, .4)
        block.plate(.895, 1, "steel", .45, .4)
        for side in (-1, 1):
            block.loft(rounded(.045, .04, .01), [(.09, 1, "cyan"), (.91, 1, "cyan")],
                       lambda u, v, z: (u+side*.26, v-.36, z))
    elif name == "exit_panel":
        block.plate(0, 1, "purple", .5, .08)
        for i in range(5):
            block.loft(rounded(.066, .035, .012), [(.008, 1, "magenta"), (.992, 1, "magenta")],
                       lambda u, v, z: (u+.2*(i-2), v-.085, z))
    else:
        raise ValueError(name)
