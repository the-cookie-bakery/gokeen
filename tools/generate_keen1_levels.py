"""Rebuild one of the six follow-on courses. See make generate-keen1-levels."""
import sys

from keen1_builder import block, cells, chamber, enclosure, entities, entity, exit_sign, glow, item, lights, write


number = int(sys.argv[1])
colors = dict(a=[1, .84, .1], b=[1, .12, .08], c=[.1, 1, .3], d=[.1, .4, 1],
              e=[1, .1, .85], f=[1, .45, .05], g=[.62, .32, .15], h=[.1, 1, 1])
cards = "ab", "abc", "abd", "abcd", "abcde", "abcdefgh", "abcd", "abcdefgh", ""
keys = cards[number-2]
wall = ("pyramid_cyan", "pyramid_green", "ice_brick", "mars_rock",
        "pyramid_red", "ice_brick", "pyramid_steel", "metal_red", "pyramid_gold")[number-2]
rules = dict(runtime="session", pogo_allowed=number not in (8, 10), spawn_protection=2)


def start():
    entity("player", "keen_spawn", 3, 1, 0, slot=1)
    if number in (8, 10):
        return
    item("pogostick", 5, 1, 0)
    item("gun", 7, 1, 0)
    item("battery", 9, 1, 0)


def checkpoint(x, y):
    entity(f"save_{x}_{y}", "checkpoint", x, y, 0, size=[2, 4, 10])
    item("pizza", x, y, 2)


def guard(kind, x, y, z):
    entity(f"guard_{x}_{y}_{z}", kind+"_spawn", x, y, z, -90)


def deck(material, x, end, y, z=-5, width=10):
    block(material, x, y-1, z, end-x, depth=width)


def piers(material, xs, y, height=5):
    for x in xs:
        for z in (-5, 4):
            block(material, x, y, z, height=height)
        block(material, x, y+height-1, -4, depth=8)


def flight(x, y, direction, material):
    """Two flights turn through 180 degrees at a shared half-landing."""
    for i in range(3):
        left = x+2*i if direction == 1 else x-2*i-2
        deck(material, left, left+2, y+i+1, -5, 5)
        deck(material, left, left+2, y+6-i, 0, 5)
        for h, z in ((y+i+1, -2), (y+6-i, 2)):
            item("lollipop", left+1, h, z)
    left = x+6 if direction == 1 else x-10
    deck(material, left, left+4, y+3)
    item("soda", left+2, y+3, 0)
    glow(f"turn_{y}", left+2, y+6, 0, [.4, .85, 1])


def lift(x, y, rise, z=7):
    entity(f"lift_{x}_{y}", "elevator", x, y-1, z, size=[4, 2, 4],
           activation="rider", mode="ping_pong", speed=3, wait=1,
           path=[dict(position=[x, y+rise-1, z], wait=2)])


def gate(key, x, y, z, material):
    for side in (-3, 1):
        block(material, x, y, z+side, height=4, depth=2)
    entity("lock_"+key, "key_door", x, y+2, z, -90, key=key, size=[2, 4, 2])
    glow("reader_"+key, x-2, y+3, z, colors[key])


def portal(key, x, y, side, room, material, *, lock=None, enemy=None):
    """A side aperture and an eastbound approach inside its destination.

    Remote islands occupy separate depth lanes, even on stacked floors.
    Both exits are two metres in front of their aperture, facing away.
    """
    lane = keys.index(key)
    z = side*(38+24*(lane//2))
    h = y+6 if room in ("spire", "island") else 1
    a, b = "to_"+key, "from_"+key
    for name, target, px, py, pz, yaw, dx, dz in (
            (a, b, x, y, 4*side, 0 if side > 0 else 180, 0, -side),
            (b, a, x, h, z, 90, 1, 0)):
        entity(name, "transport_door", px, py+2, pz, yaw, link=target,
               size=[2, 4, 2], exit_position=[px+2*dx, py, pz+2*dz],
               exit_rotation=[0, yaw, 0], cooldown=.5)
        glow(name+"_light", px+dx, py+3, pz+dz, colors[key])
    for off in (-2, 1):
        block(material, x+off, y, 4 if side > 0 else -5, height=4)
    item("lollipop", x, y, side)
    item("book" if number == 8 else "battery", x+3, h, z+2)
    if room in ("vault", "maze", "tunnel"):
        # Use flat bedrock rather than hundreds of detailed blocks above and
        # below the room. Keep the distinctive facade at eye level.
        deck("snow_surface" if number in (4, 7) else "mars_rock_top", x-2, x+16, h, z-4, 8)
        deck("mars_rock_ceiling", x-2, x+16, h+6, z-4, 8)
        for edge in (-4, 3):
            block(material, x-2, h, z+edge, 18, 5)
        for end in (-2, 15):
            block(material, x+end, h, z-3, 1, 5, 6)
        if lock:
            gate(lock, x+4, h, z, material)
            block(material, x+4, h+4, z-3, depth=6)
        if room == "maze":
            for dx, dz in ((7, -3), (10, -1)):
                block(material, x+dx, h, z+dz, 1, 5, 4)
            item("book", x+8, h, z)
        elif room == "tunnel":
            block("water", x+8, h, z-3, 2, depth=4)
            block("ice_icicle", x+8, h+4, z-3, 2, depth=4)
        else:
            block("spikes", x+8, h, z+1, depth=2)
            block("metal_gold", x+10, h, z-3, 2, 2, 2)
        for dx in (2, 12):
            block("lamp_ceiling", x+dx, h+4, z)
            glow(f"vault_{key}_{dx}", x+dx, h+3, z, [1, .78, .54])
        item("keycard_"+key, x+13, h, z)
    else:
        deck(material, x-2, x+5, h, z-3, 6)
        for i, dz in enumerate((-2, 0, 2)):
            left = x+6+4*i
            top = h+(i+1 if room == "spire" else 0)
            deck(material, left, left+3, top, z+dz-2, 4)
            item("lollipop", left+1, top, z+dz)
        deck(material, x+18, x+25, top, z-2, 7)
        item("keycard_"+key, x+21, top, z+1)
        item("teddy", x+23, top, z+3)
        hazard = {(3, "a"): "pat_pat", (4, "b"): "water", (6, "e"): "pat_pat",
                  (7, "a"): "water", (7, "c"): "ice_spikes",
                  (9, "c"): "water", (9, "f"): "pat_pat"}.get((number, key), "fire")
        chamber(x, h, z, top, material, hazard)
    if enemy:
        guard(enemy, x+12, h, z-2)


def finish(x, y, locks, material):
    """A closed six-sided passage; no roof or back-door pogo shortcut."""
    end = x+4*len(locks)+6
    deck(material, x, end+1, y, -4, 8)
    deck(material, x, end+1, y+5, -4, 8)
    for z in (-4, 3):
        block(material, x, y, z, end-x+1, 4)
    for i, key in enumerate(locks):
        gate(key, x+2+4*i, y, 0, material)
    for z in (-3, 2):
        block("exit_frame", end-2, y, z, 2, 4, yaw=-90)
    block("exit_panel", end, y, -3, 1, 4, 6, yaw=-90)
    glow("exit_glow", end-2, y+2, 0, [1, .18, .8])
    entity("exit", "exit", end-1, y+2, 0, size=[2, 4, 4],
           target_level=f"level{number+1:02}" if number < 10 else "")
    return [exit_sign(x, y+3, 0), dict(exit_sign(end, y+1, 0), id="exit_panel_sign")]


def industrial():
    deck("mars_rock_top", 0, 74, 1)
    for i in range(6):
        for z in (-5, 4):
            block(wall, 6+i, 1, z, height=i+1)
    for y in (7, 12):
        deck(wall, 12, 38, y, -5, 3)
        deck(wall, 12, 38, y, 2, 3)
    piers(wall, (16, 36), 1)
    piers("beam_diamond", (16, 36), 7, 4)
    for x in (13, 19, 25, 31):
        item("chocolate", x, 12, -3)
    lift(15, 1, 11, -7)
    portal("a", 21, 1, -1, "vault", "metal_blue", enemy="robot")
    for i in range(5):
        deck("metal_blue", 25+2*i, 27+2*i, i+2, 1, 3)
        item("lollipop", 26+2*i, i+2, 2)
    item("book", 37, 7, 3)
    guard("yorp", 31, 1, -2)
    piers("pyramid_gold", (40, 45, 50), 1, 7)
    for i in range(4):
        block("hourglass_gold", 42+2*i, 1, -4, 2, 4-i, 2)
    checkpoint(47, 1)
    block("fire", 52, 1, -5, 2, depth=10)
    piers("pyramid_red", (56, 68, 73), 1, 6)
    portal("b", 62, 1, 1, "spire", "metal_blue")
    guard("garg", 69, 1, -3)
    return finish(74, 1, keys, "pyramid_red")


def citadel():
    deck("mars_rock_top", 0, 42, 1)
    piers(wall, (6, 18, 33), 1)
    portal("a", 12, 1, -1, "island", "platform_purple")
    block("fire", 22, 1, -5, 2, depth=10)
    guard("yorp", 28, 1, 2)
    flight(42, 1, 1, "metal_green")
    deck(wall, 0, 16, 7)
    deck("bridge_green", 16, 27, 7, -3, 4)
    deck(wall, 27, 42, 7)
    checkpoint(38, 7)
    portal("b", 32, 7, 1, "maze", wall, enemy="garg")
    for i in range(3):
        deck("platform_purple", 17+4*i, 19+4*i, 7, 2, 3)
        item("cake", 18+4*i, 7, 3)
    flight(0, 7, -1, wall)
    checkpoint(6, 13)
    deck("metal_green", 0, 18, 13)
    deck("platform_purple", 18, 32, 13, 0, 4)
    deck(wall, 32, 42, 13)
    lift(40, 1, 12)
    portal("c", 9, 13, -1, "spire", "crystal_green")
    guard("vorticon", 35, 13, 2)
    piers(wall, (4, 15, 33), 13, 6)
    return finish(42, 13, keys, "metal_green")


def laboratory():
    deck("snow_surface", 0, 22, 1)
    deck("water", 22, 40, 1)
    deck("platform_snow", 22, 28, 2, -4, 4)
    deck("platform_ice", 29, 34, 2, -2, 4)
    deck("platform_glass", 35, 40, 2, 0, 4)
    deck("ice_solid", 40, 68, 1)
    portal("a", 15, 1, 1, "tunnel", wall, enemy="robot")
    for y in (7, 12, 17):
        for z in (-5, 2):
            deck(wall, 2, 48, y, z, 3)
            for x in range(4, 48, 5):
                block("ice_icicle", x, y-2, z)
    for x in (2, 20, 45):
        for y in (1, 7, 12):
            block("ice_column", x, y, -5, height=5 if y == 1 else 4)
    # Optional high observation route above the freezing pool.
    lift(6, 1, 16)
    for x in (8, 15, 22, 29, 36, 43):
        item("chocolate", x, 17, 3)
    deck("platform_glass", 45, 48, 17, -2, 4)
    item("teddy", 46, 17, -3)
    lift(43, 1, 16, -7)
    checkpoint(44, 1)
    portal("b", 51, 1, -1, "island", "platform_glass")
    guard("robot", 59, 1, 2)
    for i in range(5):
        deck("metal_blue", 58+2*i, 68, i+2, -5, 4)
    deck("bridge_ice", 68, 83, 6, -5, 5)
    deck(wall, 83, 101, 6)
    portal("d", 90, 6, 1, "tunnel", "ice_glass", lock="a", enemy="vorticon")
    piers("ice_column", (84, 96), 6, 7)
    return finish(101, 6, "bd", wall)


def catacombs():
    deck("mars_rock_top", 0, 78, 1, -7, 14)
    deck("mars_rock_ceiling", 14, 78, 7, -7, 14)
    for z in (-7, 6):
        block(wall, 14, 1, z, 64, 5)
    # Seal the front except for the low central arch, with a rooftop detour.
    for z in (-6, 2):
        block(wall, 14, 1, z, height=5, depth=4)
    block("metal_gold", 14, 5, -2, depth=4)
    for x in (16, 21, 26):
        item("cake", x, 7, 3)
    for i in range(4):
        deck("metal_red", 2+3*i, 4+3*i, 2+i, 2, 3)
        item("book", 3+3*i, 2+i, 3)
    for i, (key, room) in enumerate(zip(keys, ("maze", "tunnel", "vault", "maze"))):
        x = 18+16*i
        side = -1 if i%2 == 0 else 1
        portal(key, x, 1, side, room, wall, enemy="robot" if i == 3 else None)
        for dx, dz in ((4, -6), (9, -2)):
            block(wall, x+dx, 1, dz, 2, 5, 8)
            block("lamp_ceiling", x+dx, 5, 4 if dz < -2 else -4)
            glow(f"bend_{i}_{dx}", x+dx, 3, 4 if dz < -2 else -4, [1, .56, .26])
        block("fire" if i%2 else "water", x+7, 1, -1, depth=2)
        item("lollipop", x+5, 1, 4)
        item("lollipop", x+10, 1, -4)
        guard("yorp" if i < 2 else "garg", x+7, 1, 4)
    checkpoint(46, 1)
    return finish(78, 1, keys, "metal_red")


def fortress():
    for y in (1, 7, 13):
        deck(wall, 0, 18, y)
        deck(wall, 32, 50, y)
        piers("pyramid_gold", (3, 16, 33, 48), y)
    deck("fire", 18, 32, 1)
    for i, top in enumerate((2, 3, 3, 2)):
        deck("hourglass_gold", 18+4*i, 20+4*i, top, -3+i, 4)
        item("lollipop", 19+4*i, top, i-1)
    deck("bridge_red", 18, 32, 7, -4, 3)
    deck("bridge_red", 18, 32, 13, 1, 3)
    lift(36, 1, 12)
    flight(50, 1, 1, wall)
    flight(0, 7, -1, "hourglass_gold")
    checkpoint(5, 13)
    portal("a", 11, 1, -1, "spire", "hourglass_gold")
    portal("b", 42, 1, 1, "vault", wall, enemy="vorticon")
    checkpoint(45, 7)
    portal("c", 38, 7, -1, "maze", "metal_red", lock="a")
    block("spikes", 13, 7, -5, 2, depth=6)
    item("keycard_d", 8, 7, 3)
    guard("vorticon_guard", 6, 7, -2)
    portal("e", 10, 13, 1, "island", "pyramid_gold")
    for i in range(5):
        for z in (-5, 4):
            block(wall, 34+i, 13, z, height=i+1)
            block(wall, 43-i, 13, z, height=i+1)
    guard("vorticon", 45, 13, 0)
    return finish(50, 13, "bcde", wall)


def palace():
    deck("snow_surface", 0, 20, 1)
    deck("water", 20, 38, 1)
    for i in range(6):
        deck("platform_snow", 20+3*i, 23+3*i, 2+i, -4+i, 4)
        item("lollipop", 21+3*i, 2+i, -2+i)
    deck("ice_solid", 38, 60, 7)
    portal("a", 13, 1, -1, "island", "snow_block")
    portal("b", 46, 7, 1, "tunnel", wall, enemy="robot")
    for x in range(39, 60, 4):
        for z in (-5, 4):
            block("auto_column", x, 0, z, height=6)
    for x in (40, 52, 58):
        block("ice_crystal", x, 7, -5)
        block("ice_crystal", x, 7, 4)
    checkpoint(42, 7)
    flight(60, 7, 1, wall)
    deck(wall, 0, 60, 13)
    piers("ice_column", (2, 19, 40, 57), 13)
    checkpoint(55, 13)
    portal("c", 49, 13, -1, "spire", "metal_blue")
    block("fire", 36, 13, -5, 2, depth=10)
    item("keycard_d", 29, 13, 3)
    guard("vorticon", 26, 13, -2)
    portal("e", 11, 13, 1, "vault", "metal_white", lock="b", enemy="robot")
    flight(0, 13, -1, "snow_block")
    deck("snow_surface", 0, 23, 19)
    deck("bridge_ice", 23, 38, 19, -4, 4)
    deck(wall, 38, 80, 19)
    portal("f", 15, 19, -1, "tunnel", wall, lock="c")
    checkpoint(41, 19)
    portal("g", 47, 19, 1, "maze", "ice_solid", enemy="vorticon_guard")
    for x in (39, 55, 70, 78):
        for z in (-5, 4):
            block("ice_column", x, 19, z, height=9 if x >= 55 else 10)
            block("ice_crystal", x, 29, z)
    deck(wall, 55, 79, 29)
    for x in range(56, 79, 3):
        block("ice_icicle", x, 27, -4, depth=8)
    block("ice_spikes", 57, 19, -5, 2, depth=7)
    item("keycard_h", 64, 19, -3)
    item("battery", 61, 19, 2)
    guard("vorticon_guard", 74, 19, 0)
    return finish(80, 19, "adefgh", "ice_glass")


def infiltration():
    rules.update(ammo_mode="disabled", patrol_distance=6)
    deck("mars_rock", 0, 100, 1, -8, 16)
    # Ten short patrols across the aisles. Staggered full-height machine
    # housings hide the service lane; the slits between them expose the patrol.
    for i in range(10):
        x = 10+9*i
        side = 1 if i%2 else -1
        entity(f"sentry_{i}", "robot_spawn", x, 1, -3*side, 180 if side > 0 else 0)
        for offset in (-3, 2):
            block("metal_blue" if i%2 else "pyramid_steel", x+offset, 1, -2, 2, 3, 4)
        # A conveyor housing shields one side of each patrol. The protected
        # flank changes after the third and sixth sentries.
        block("metal_cyan", x-3, 1, -5 if 3 <= i < 6 else 4, 6, 3)
        block("beam_metal", x, 7, -8, depth=16)
        for z in (-8, 7):
            block("auto_column", x, 1, z, height=6)
        block("lamp_ceiling", x, 6, 0)
        glow(f"scanner_{i}", x, 5, 0, [1, .2, .08] if i%2 else [.2, .72, 1])
        item("lollipop", x+1, 1, 6*side)
    for i, x in enumerate((15, 42, 69)):
        # A portal in each protected cross-aisle.
        side = -1 if i != 1 else 1
        portal(keys[i], x, 1, side, ("vault", "maze", "vault")[i], "mars_rock")
        checkpoint(x, 1)
    item("keycard_d", 96, 1, 6)
    block("metal_gold", 94, 1, 3, 5, 3)
    return finish(100, 1, keys, wall)


def gauntlet():
    # Furnace, coolant crossing, tower switchbacks, containment and bridge.
    for left, end in ((0, 20), (34, 48), (62, 76)):
        deck("mars_rock", left, end, 1)
    for x, key, side, room, material in (
            (14, "a", -1, "spire", "hourglass_gold"),
            (39, "b", 1, "vault", "metal_red"),
            (68, "c", -1, "island", "platform_glass")):
        portal(key, x, 1, side, room, material)
    for start_x, hazard, mat in ((20, "fire", "hourglass_gold"), (48, "water", "platform_ice")):
        block(hazard, start_x, 0, -5, 14, depth=10)
        deck("mars_rock", start_x, start_x+14, 0)
        for i, z in enumerate((-3, 0, -2, 0)):
            deck(mat, start_x+4*i-(i in (1, 2)), start_x+4*i+2, 2+(i in (1, 2)), z, 3)
        checkpoint(start_x-3, 1)
    flight(76, 1, 1, "pyramid_steel")
    deck("ice_solid", 48, 76, 7)
    portal("d", 58, 7, 1, "tunnel", "ice_brick", lock="b")
    flight(48, 7, -1, "ice_brick")
    deck("mars_rock", 48, 76, 13)
    item("keycard_e", 64, 13, -3)
    checkpoint(55, 13)
    flight(76, 13, 1, "hourglass_gold")
    deck("mars_rock", 0, 76, 19)
    portal("f", 64, 19, 1, "island", "platform_purple")
    block("pat_pat", 44, 19, -5, 2, depth=10)
    portal("g", 30, 19, -1, "maze", "mars_rock", lock="e")
    checkpoint(39, 19)
    flight(0, 19, -1, "metal_gold")
    deck("mars_rock", 0, 26, 25)
    deck("bridge_red", 26, 58, 25, -2, 4)
    deck("mars_rock", 58, 82, 25)
    item("keycard_h", 12, 25, 3)
    block("fire", 30, 25, -2, 2, depth=4)
    block("spikes", 49, 25, -2, 2, depth=4)
    checkpoint(21, 25)
    for x, y, z in ((12, 1, 7), (38, 1, -7), (53, 7, -7), (72, 13, 7),
                    (19, 19, -7), (61, 19, -7)):
        lift(x, y, 18 if y == 1 else 6, z)
    for y, xs in ((1, (11, 37, 43, 72)), (7, (51, 65, 72)), (13, (52, 60, 70)),
                  (19, (7, 21, 36, 54, 68)), (25, (8, 19, 62, 70, 77))):
        for i, x in enumerate(xs):
            guard(("robot", "vorticon_grunt", "vorticon_ninja", "vorticon_guard")[i%4], x, y, 3)
        item("battery", xs[0]+1, y, -2)
    return finish(82, 25, "acdfgh", "pyramid_steel")


def stronghold():
    deck("mars_rock", 0, 56, 1, -16, 32)
    for side in (-1, 1):
        z = -16 if side < 0 else 12
        deck("pyramid_red", 15, 50, 6, z, 4)
        for x in (15, 26, 37, 48):
            block("auto_column", x, 1, z+1, height=4)
            block("auto_column", x, 6, z+1, height=7)
            block("ice_crystal", x, 13, z+1)
            glow(f"gallery_{x}_{side}", x, 8, side*11, [1, .25, .6])
        for x in (13, 24, 36, 46):
            block("pyramid_gold", x, 1, side*7-1, 3, 3, 3)
            item("pizza", x-1, 1, side*7)
            item("battery", x+1, 1, side*10)
        for i in range(5):
            deck("metal_red", 5+i*2, 7+i*2, 2+i, z, 4)
    for x in (4, 6, 8):
        entity(f"arsenal_{x}", "pickup", x, 1, 0, item="gun", amount=100)
    checkpoint(10, 1)
    for x in (19, 33, 43):
        block("metal_purple", x, 1, -1, 2, 2, 2)
    groups = {
        "grunt": [(x, 1, z) for x in (21, 28, 38, 49) for z in (-4, 4)],
        "guard": [(x, 6, z) for x in (22, 42) for z in (-13, 13)],
        "ninja": [(x, 1, z) for x in (17, 41) for z in (-9, 9)],
        "woman": [(x, 1, z) for x in (31, 51) for z in (-6, 6)],
    }
    for kind, markers in groups.items():
        for i, pos in enumerate(markers):
            entity(f"{kind}_{i}", f"vorticon_{kind}_spawn", *pos, -90)
    waves = [[f"{kind}_{i}" for kind, count in zip(groups, counts) for i in range(count)]
             for counts in ((8, 2, 0, 0), (6, 4, 2, 0), (4, 0, 4, 2), (6, 4, 4, 4))]
    rules["encounter"] = dict(start=[12, 7, 0], size=[3, 16, 32], gate="lock_h", waves=waves)
    return finish(56, 1, "h", "pyramid_gold")


def surround():
    if number == 5:
        enclosure(0, 100, -8, 7, 0, 15, "mars_rock", "metal_gold")
        for z in (-8, 7):
            block("mars_rock", 0, 0, z, 101)
        return
    left, right, radius, roof = (
        (0, 73, 9, 18), (-10, 51, 9, 30), (0, 100, 9, 24),
        (0, 77, 7, 14), (-10, 59, 9, 23), (-10, 79, 5, 40),
        (0, 99, 8, 8), (-10, 85, 9, 34), (0, 55, 16, 16),
    )[number-2]
    stone = "ice_solid" if number in (4, 7) else "mars_rock"
    if number == 8:
        stone = "wall"
    if number == 10:
        stone = "high"
    # Include the sealed exit wing inside the perimeter.
    end = max(right, next(e["transform"]["position"][0] for e in entities if e["id"] == "exit")+1)
    enclosure(left, end, -radius, radius-1, -2, roof, stone, wall, outdoor=number in (3, 7))
    shafts = {(x+dx, z+dz) for e in entities if e["type"] == "elevator"
              for x, _, z in [e["transform"]["position"]]
              for dx in range(-2, 2) for dz in range(-2, 2)}
    for x in range(left, end+1):
        for z in range(-radius, radius):
            if (x, 0, z) not in cells:
                block(stone, x, -2, z)
                if (x, z) in shafts or -5 <= z < 5:
                    block("spikes", x, -1, z)
                else:
                    # Stepped shoulders keep side runs inside the intended
                    # course and avoid a trigger per cell along every wall.
                    block(stone, x, -1, z, height=2)
                    if z in (-6, 5):
                        block(stone, x, 1, z, height=4)
    if number not in (8, 10):
        for x in range(left+3, right, 10):
            for z in (-radius, radius-1):
                for y in range(1, roof-2):
                    if (x, y, z) not in cells and (x, z) not in shafts and radius > 5:
                        block(wall if y%6 == 0 else stone, x, y, z)


start()
name, build, ambient = (
    ("Industrial Complex", industrial, [.46, .45, .52]),
    ("Green Citadel", citadel, [.4, .52, .45]),
    ("Frozen Laboratory", laboratory, [.46, .54, .68]),
    ("Martian Catacombs", catacombs, [.31, .23, .24]),
    ("Vorticon Fortress", fortress, [.48, .34, .29]),
    ("Ice Palace", palace, [.36, .44, .6]),
    ("Industrial Infiltration", infiltration, [.34, .38, .47]),
    ("The Gauntlet", gauntlet, [.4, .36, .45]),
    ("The Vorticon Stronghold", stronghold, [.48, .34, .38]),
)[number-2]
geometry = build()
surround()
for key in keys:
    assert sum(e["properties"].get("item") == "keycard_"+key for e in entities) == 1
    assert sum(e["properties"].get("key") == key for e in entities) == 1
notes = f"Recover cards {keys.upper()} from the side portals and galleries. Follow the sweets to the exit."
if number == 8:
    notes = "No ammunition. Use the machinery to break robot sightlines. Recover ABCD."
elif number == 10:
    notes = "Enter the courtyard and defeat all four Vorticon waves to open the command gate."
write(dict(format_version=3, id=f"level{number:02}", name=name, style="keen1", mode="campaign",
           metadata=dict(author="gokeen", tags=["keen1", "campaign"],
                         notes=notes),
           environment=dict(ambient=ambient, sun=dict(direction=[-.45, -.8, .36],
                                                     color=[1, .91, .8], intensity=.95)),
           view=dict(default="third_person", allowed=["first_person", "third_person"], toggle=True),
           rules=rules,
           geometry=geometry, spawn=entities[0]["transform"], entities=entities, lights=lights, triggers=[]))
