"""Rock transitions, ceramic housings and modular structural profiles."""
from math import cos, sin, pi


def lip(block, name):
    # Sample the original front edge profile along both axes. Outer corners
    # take the lower profile, inner corners dip only where the two lips meet.
    ice = name.startswith("ice_")
    shell, top = ("ice", "frost") if ice else ("rock", "dust")
    profile = [(-.5, .81), (-.49, .88), (-.457, .945), (-.389, .99), (-.32, 1), (.5, 1)]
    inner = "inner" in name
    edge = name.endswith("edge")
    n = len(profile)
    for y, h in profile:
        for x, g in profile:
            z = h if edge else max(g, h) if inner else min(g, h)
            block.vertices.append((x, y, z))
    for row in range(n-1):
        for col in range(n-1):
            i = row*n+col
            quad = (i, i+1, i+n+1, i+n)
            finish = top if min(block.vertices[j][2] for j in quad) >= .945 else shell
            block.face(quad, finish)
    boundary = [*range(n-1), *range(n-1, n*n-1, n),
                *range(n*n-1, n*n-n, -1), *range(n*n-n, 0, -n)]
    for i in boundary:
        x, y, _ = block.vertices[i]
        block.vertices.append((x, y, 0))
    base = n*n
    for j, i in enumerate(boundary):
        k = (j+1) % len(boundary)
        block.face((i, base+j, base+k, boundary[k]), shell)
    block.face(reversed(range(base, base+len(boundary))), shell)


def ceramic(block, name, circle):
    if name.startswith("hourglass"):
        metal = name.split("_")[1]
        half = [(0, .47, metal), (.03, .5, metal), (.09, .5, metal),
                (.12, .43, "graphite"), (.23, .34, metal), (.4, .23, metal),
                (.47, .21, metal), (.49, .215, "cyan")]
        rings = half + [(1-z, r, half[min(i+1, len(half)-1)][2])
                        for i, (z, r, _) in reversed(list(enumerate(half)))]
        block.loft(circle(16), rings)
        return
    block.plate(0, 1, "graphite", .43, .43, .025)
    sides = 8 if name == "alien_octagon" else 4
    for dx, dy in ((0, -1), (1, 0), (0, 1), (-1, 0)):
        block.loft(circle(sides), [(.425, .428, "steel"), (.45, .405, "steel"),
                                   (.46, .365, "purple"), (.46, .305, "magenta"),
                                   (.492, .285, "purple"), (.5, .25, "cyan")],
                   lambda u, v, d: (dx*d-dy*u, dy*d+dx*u, .5+v))


def support(block, name, circle, rounded):
    if name == "ice_column":
        block.loft(circle(10), [(0, .34, "frost"), (.09, .32, "frost"),
                                (.22, .246, "ice"), (.8, .22, "ice"),
                                (.94, .32, "ice"), (1, .34, "frost")])
    elif name.startswith("column_"):
        foot = [(0, .424, "graphite"), (.045, .452, "steel"), (.124, .452, "steel"),
                (.154, .405, "cyan"), (.19, .39, "graphite"), (.33, .28, "steel"),
                (.35, .29, "cyan"), (.39, .29, "steel"), (.42, .235, "graphite")]
        crown = [(1-z, r, foot[min(i+1, len(foot)-1)][2])
                 for i, (z, r, _) in reversed(list(enumerate(foot)))]
        if name == "column_cap":
            foot = [(0, .235, "steel")]
        if name == "column_base":
            crown = [(1, .235, "steel")]
        crown[0] = (crown[0][0], .235, "steel")
        block.loft(circle(16), foot+crown)
    elif name == "beam_metal":
        block.plate(0, .08, "steel", depth=.28)
        block.plate(.08, .42, "graphite", depth=.12)
        block.plate(.42, .5, "steel", depth=.28)
        for x in (-.38, 0, .38):
            block.loft(rounded(.025, .24, .01), [(.075, 1, "cyan"), (.425, 1, "cyan")],
                       lambda a, b, z: (a+x, b, z))
    elif name == "ice_arch":
        # A quarter vault, paired with a reversed copy above a clear cell.
        profile = [(1, 0), (1, 1), (0, 1)]
        profile.extend((sin(i*pi/16), cos(i*pi/16)) for i in range(1, 8))
        block.loft(profile, [(-.34, 1, "ice"), (.29, 1, "ice"), (.34, 1, "frost")],
                   lambda x, z, d: (x-.5, -d, z))
    else:
        height = {"border_corner": .996, "border_cap": .88}.get(name, 1)
        block.plate(.004 if name == "border_corner" else 0, height, "cyan", width=.32, depth=.32)
        for j in range(4):
            z = .08+.24*j
            block.plate(z, z+.067, "steel", width=.348, depth=.348)
        if name == "border_cap":
            block.plate(.86, 1, "graphite", width=.42, depth=.42)
        if name == "border_corner":
            for dx, dy in ((1, 0), (0, 1)):
                block.loft(rounded(.105, .10, .02), [(0, 1, "cyan"), (1, 1, "cyan")],
                           lambda u, v, z: (dx*(u+.395)-dy*v, dy*(u+.395)+dx*v, z))


def deck(block, name, rounded):
    if name == "hazard_grate":
        for side in (-1, 1):
            block.loft(rounded(.5, .045, .016), [(.75, 1, "graphite"), (.976, 1, "gold")],
                       lambda x, y, z: (x, y+side*.455, z))
        for j in range(8):
            block.loft(rounded(.043, .43, .01), [(.84, 1, "graphite"), (.985, 1, "steel"),
                                                (1, .93, "steel")],
                       lambda x, y, z: (x+(j-3.5)*.125, y, z))
        return
    rim, surface = {
        "platform_metal": ("graphite", "steel"), "platform_ice": ("ice", "frost"),
        "platform_glass": ("cyan", "glass"), "platform_snow": ("frost", "snow"),
        "platform_cap": ("graphite", "gold"), "bridge_anchor": ("bronze", "red"),
    }[name]
    block.loft(rounded(.5, .5, .076, 2),
               [(.75, .84, rim), (.78, .93, rim), (.85, .96, rim), (.87, .96, surface),
                (.885, .99, rim), (.915, 1, surface), (.973, 1, surface), (1, .966, surface)])
    if name in ("bridge_anchor", "platform_cap"):
        for y in (-.32, .32):
            block.loft(rounded(.092, .072, .023), [(.75, 1, "steel"), (.91, 1, "graphite")],
                       lambda u, v, z: (u+.408, v+y, z))


def build(block, name, circle, rounded):
    if name in ("mars_rock_corner", "mars_rock_inner_corner", "ice_corner", "ice_edge"):
        lip(block, name)
    elif name == "mars_rock_ramp":
        block.loft([(-.5, 0), (.5, 0), (.5, 1)], [(-.5, 1, "rock"), (.5, 1, "rock")],
                   lambda y, z, x: (x, y, z))
        block.finishes[3] = "dust"
    elif name == "mars_rock_ceiling":
        profile = [(-.5, 0), (-.3, .034), (-.1, .014), (.22, .055), (.5, 0), (.5, 1), (-.5, 1)]
        block.loft(profile, [(-.5, 1, "rock"), (.5, 1, "rock")], lambda y, z, x: (x, y, z))
    elif name in ("mars_rock_boulder", "snow_block", "snow_surface", "ice_glass"):
        base, cap = {"mars_rock_boulder": ("rock", "dust"), "snow_block": ("snow", "snow"),
                     "snow_surface": ("ice", "snow"), "ice_glass": ("cyan", "glass")}[name]
        radius = .045 if name in ("ice_glass", "snow_surface") else .138
        block.loft(rounded(.5, .5, radius, 3), [(0, 1-radius, base), (radius, 1, base),
                                              (.78, 1, base), (.89, 1, cap), (.97, .967, cap),
                                              (1, 1-radius, cap)])
    elif name.startswith(("hourglass_", "alien_")):
        ceramic(block, name, circle)
    elif name.startswith(("column_", "border_")) or name in ("beam_metal", "ice_column", "ice_arch"):
        support(block, name, circle, rounded)
    else:
        deck(block, name, rounded)
