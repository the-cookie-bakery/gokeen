"""Keen's skinned mesh and non-exported portrait studio. Run via characters/keen.py."""

import json
import random
from math import copysign, cos, pi, radians, sin, sqrt

import bmesh
import bpy
from mathutils import Matrix as M
from mathutils import Vector as V

random = random.Random(5)
D = bpy.data
S = bpy.context.scene
P = "keen_skinned_"
# Model in reference-image units; convert to metres when writing the rig and meshes.
U = 720
rig = D.objects[P + "rig"]
root = D.objects[P + "root"]
exp = D.collections[P + "export"]
studio = D.collections[P + "source"]


def R(a, axis="Z"):
    return M.Rotation(radians(a), 3, axis)


def tr(v):
    return M.Translation(V(v))


I = M.Identity(4)
IDENTITY_3D = M.Identity(3)


def rot(a, axis="Z"):
    return R(a, axis).to_4x4()


def ln(c):
    return tuple((int(c[i : i + 2], 16) / 255) ** 2.2 for i in (0, 2, 4)) + (1,)


materials = {}


def mat(k, c, rough=0.52, metal=0, emit=0):
    m = D.materials.get(P + k) or D.materials.new(k)
    materials[k] = m
    m.use_nodes = True
    m.diffuse_color = ln(c)
    nt = m.node_tree
    b = next(n for n in nt.nodes if n.type == "BSDF_PRINCIPLED")
    s = b.inputs["Base Color"]
    for l in list(s.links):
        nt.links.remove(l)
    s.default_value = ln(c)
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    b.inputs["Emission Color"].default_value = ln(c)
    b.inputs["Emission Strength"].default_value = emit
    if k in ["skin", "jeans", "shirt", "helmet_yellow", "shoe_white", "gear_dark"]:
        n = nt.nodes.new("ShaderNodeTexNoise")
        n.location = (-800, -400)
        n.inputs["Scale"].default_value = 36 if k != "jeans" else 12
        n.inputs["Detail"].default_value = 5
        bump = nt.nodes.new("ShaderNodeBump")
        bump.location = (-430, -400)
        bump.inputs["Strength"].default_value = 0.16
        bump.inputs["Distance"].default_value = 0.0008
        nt.links.new(n.outputs[0], bump.inputs["Height"])
        nt.links.new(bump.outputs[0], b.inputs["Normal"])
        if k == "jeans":
            ramp = nt.nodes.new("ShaderNodeValToRGB")
            ramp.location = (-500, 260)
            for e, p, col in zip(ramp.color_ramp.elements, [0.22, 0.78], ["302170", "6056ae"]):
                e.position = p
                e.color = ln(col)
            nt.links.new(n.outputs[0], ramp.inputs[0])
            nt.links.new(ramp.outputs[0], s)
    return m


for k, c in {
    "skin": "ffbdb8",
    "shirt": "da1fc4",
    "book_cover": "aa1022",
    "book_trim": "ffd260",
    "paper": "fff5dc",
    "jeans": "463592",
    "gear_dark": "443c43",
    "shoe_red": "c71623",
    "shoe_white": "fff2dc",
    "hair": "9e400e",
    "mouth": "611b33",
    "freckle": "c37379",
    "lip": "eb8190",
    "seam": "7866b3",
    "scorch": "49303a",
    "gun": "c91621",
    "sole": "d9bfa5",
    "lining": "d5840d",
    "band": "b410a5",
}.items():
    mat(k, c)
for k, c in {
    "helmet_yellow": "ffbc09",
    "helmet_white": "fffdf8",
    "helmet_green": "009129",
    "eye_white": "fff9ed",
    "iris": "107dd7",
    "pupil": "09071b",
}.items():
    mat(k, c, 0.24)
mat("gear_metal", "98919c", 0.32, 0.56)
mat("glint", "ffffff", 0.2, 0, 1.3)
mat("bolt", "ffce39", 0.35, 0, 0.32)
mat("watch_led", "45fafd", 0.2, 0, 1)
Y = "helmet_yellow"
W = "helmet_white"
G = "helmet_green"
K = "skin"
B = "gear_dark"
T = "gear_metal"
# Bone endpoints are in bind space. Pose matrices carry them to the portrait;
# invert the weighted matrices below to recover export vertices in bind space.
rest = {}
pose = {}


def bone(n, h, t, r=I):
    rest[n] = (V(h), V(t))
    pose[n] = r


for n, z, t in [
    ("PelvisC", 410, 500),
    ("Spine", 500, 584),
    ("ShoulderC", 584, 668),
    ("Neck", 668, 730),
    ("Head", 730, 960),
]:
    bone(n, (0, 0, z), (0, 0, t))
chest = tr((-10, 0, 410)) @ rot(12, "Y") @ rot(14) @ tr((0, 0, -410))
for n in ["PelvisC", "Spine", "ShoulderC", "Neck"]:
    pose[n] = chest
pose["Head"] = tr((99, -10, 910)) @ rot(34) @ rot(-7, "Y") @ rot(-6, "X") @ tr((0, 0, -910))
pose["EyeL"] = pose["EyeR"] = pose["Head"]
for side, s in [("L", 1), ("R", -1)]:
    sh = V((s * 119, 0, 628))
    a = chest @ sh
    e = V((241, -8, 485) if s == 1 else (-202, -38, 636))
    w = V((251, -31, 360) if s == 1 else (-249, -58, 811))
    h = V((260, -36, 324) if s == 1 else (-245, -62, 858))

    def limb(n, p, q, orig, d, spin=0, side=side):
        d = V(d).normalized()
        end = orig + d * (q - p).length
        r = tr(p) @ rot(spin, (q - p).normalized()) @ d.rotation_difference(q - p).to_matrix().to_4x4() @ tr(-orig)
        bone(n + side, orig, end, r)
        return end

    mid = limb("Shoulder", a, e, sh, (s * 0.42, 0, -1))
    wrist = limb("Elbow", e, w, mid, (s * 0.19, 0, -1), 0)
    hand = limb("Wrist", w, h, wrist, (s * 0.1, 0, -1))
    bone("Hand" + side, hand, hand + V((0, 0, -60)), pose["Wrist" + side])
    if side == "R":
        # Local -Y is the muzzle direction, +Z is up. Store the fist pointing
        # down in bind space and rotate the complete wrist for the portrait.
        grip_frame = tr(w) @ rot(-90) @ rot(-63, "X")
        pose["WristR"] = pose["HandR"] = grip_frame @ rot(-90, "X") @ tr(-wrist)
        bone("WatchHand", wrist, hand, pose["WristR"])
        print("HandR grip centre (Blender metres):", (wrist + R(90, "X") @ V((30, -62, 0))) / U)
    hip = V((s * 66, 0, 389))
    p = chest @ hip
    knee = V((40, 10, 244) if s == 1 else (-169, -50, 236))
    ank = V((30, 30, 87) if s == 1 else (-241, -15, 87))
    j = V((s * 80, -15, 240))
    f = V((s * 93, 0, 87))
    for k, a1, a2, b1, b2 in [("Pelvis", hip, j, p, knee), ("Knee", j, f, knee, ank)]:
        r = tr(b1) @ (a2 - a1).rotation_difference(b2 - b1).to_matrix().to_4x4() @ tr(-a1)
        bone(k + side, a1, a2, r)
    foot = tr(ank) @ rot(42 if s == 1 else -37) @ tr(-f)
    bone("Ankle" + side, f, f + V((0, -54, -20)), foot)
    bone("Foot" + side, f + V((0, -54, -20)), f + V((0, -160, -30)), foot)
bpy.context.view_layer.objects.active = rig
rig.hide_set(False)
rig.select_set(True)
bpy.ops.object.mode_set(mode="EDIT")
for n, (a, b) in rest.items():
    eb = rig.data.edit_bones[n]
    eb.head = a / U
    eb.tail = b / U
bpy.ops.object.mode_set(mode="OBJECT")
for b in rig.pose.bones:
    if b.name in pose:
        r = pose[b.name].copy()
        r.translation /= U
        b.matrix = r @ b.bone.matrix_local
        bpy.context.view_layer.update()
rig.hide_set(True)
root.hide_set(True)
parts = {}
space = I
group = "head"
joint = "Head"


def setup(g, j, sp=I):
    global group, joint, space
    group = g
    joint = j
    space = sp


def mesh(v, f, m, bevel=0, sub=0, flat=False):
    me = D.meshes.new(group)
    me.from_pydata(v, [], f)
    me.update()
    o = D.objects.new(group, me)
    exp.objects.link(o)
    keys = [m] if isinstance(m, str) else list(dict.fromkeys(m))
    for k in keys:
        me.materials.append(materials[k])
    for i, p in enumerate(me.polygons):
        p.use_smooth = not flat
        if len(keys) > 1:
            p.material_index = keys.index(m[i])
    bm = bmesh.new()
    bm.from_mesh(me)
    bmesh.ops.recalc_face_normals(bm, faces=list(bm.faces))
    bm.to_mesh(me)
    bm.free()
    if bevel or sub:
        bpy.context.view_layer.objects.active = o
        if bevel:
            mod = o.modifiers.new("Round", "BEVEL")
            mod.width = bevel
            mod.segments = 4
            mod.harden_normals = True
            bpy.ops.object.modifier_apply(modifier=mod.name)
        if sub:
            mod = o.modifiers.new("Smooth", "SUBSURF")
            mod.levels = sub
            bpy.ops.object.modifier_apply(modifier=mod.name)
    parts.setdefault(group, []).append((o, joint, space))
    return o


def rings(rows, m, cap=True, sub=0, bevel=0):
    n = len(rows[0])
    l = len(rows)
    faces = []
    for i in range(l - 1):
        for j in range(n):
            a = i * n + j
            b = i * n + (j + 1) % n
            faces.append((a, b, b + n, a + n))
    if cap:
        faces += [tuple(reversed(range(n))), tuple(range((l - 1) * n, l * n))]
    return mesh([v for row in rows for v in row], faces, m, bevel, sub)


def angles(n):
    return [2 * pi * i / n for i in range(n)]


def ell(c, r, m, rot=IDENTITY_3D, n=28):
    rows = []
    for i in range(n // 2 + 1):
        a = (i / (n // 2) - 0.5) * 3.1414
        rows.append(
            [V(c) + rot @ V((r[0] * cos(a) * cos(t), r[1] * cos(a) * sin(t), r[2] * sin(a))) for t in angles(n)]
        )
    return rings(rows, m)


def loft(rows, m, n=40, sub=2):
    return rings([[(x + a * cos(t), y + b * sin(t), z) for t in angles(n)] for z, x, y, a, b in rows], m, sub=sub)


def tube(pts, rad, m, n=16, sub=1):
    pts = list(map(V, pts))
    rows = []
    u = None
    for i, p in enumerate(pts):
        d = (pts[min(i + 1, len(pts) - 1)] - pts[max(i - 1, 0)]).normalized()
        if u == None:
            u = d.orthogonal()
        v = d.cross(u).normalized()
        u = v.cross(d)
        r = rad[i] if isinstance(rad, list) else rad
        rows.append([p + r * (cos(t) * u + sin(t) * v) for t in angles(n)])
    return rings(rows, m, sub=sub)


def box(c, r, m, b=4, rot=IDENTITY_3D):
    return mesh(
        [
            V(c) + rot @ V((x * r[0], y * r[1], z * r[2]))
            for z in [-1, 1]
            for x, y in [(-1, -1), (1, -1), (1, 1), (-1, 1)]
        ],
        [(0, 1, 2, 3), (4, 5, 6, 7)] + [(i, (i + 1) % 4, (i + 1) % 4 + 4, i + 4) for i in range(4)],
        m,
        b,
        flat=True,
    )


def blend(a, b, t):
    t = max(0, min(1, t))
    return {a: 1 - t, b: t}


def torso(v):
    return (
        blend("PelvisC", "Spine", (v.z - 439) / 105)
        if v.z < 544
        else blend("Spine", "ShoulderC", (v.z - 544) / 65)
    )


slim = chest @ M.Diagonal((0.78, 0.93, 1, 1))
setup("shirt", torso, slim)
loft(
    [
        (399, 0, 0, 146, 101),
        (418, 0, 0, 166, 110),
        (450, 0, 0, 175, 114),
        (462, 0, 0, 161, 106),
        (498, 0, 0, 166, 108),
        (565, 0, 0, 178, 116),
        (618, 0, 0, 193, 111),
        (657, 0, 0, 151, 92),
        (678, 0, 0, 77, 69),
        (677, 0, 0, 50, 45),
    ],
    "shirt",
)
loft([(663, 0, 0, 102, 79), (667, 0, 0, 103, 79), (680, 0, 0, 96, 72), (682, 0, 0, 87, 68)], "band", sub=1)
setup("body", "Neck", chest)
loft([(645, 0, 0, 67, 61), (677, 0, 0, 63, 59), (731, 18, 0, 78, 66), (782, 24, 0, 94, 83)], K)
setup("gear", "PelvisC", slim @ rot(-9))
loft(
    [
        (362, 0, 0, 166, 113),
        (363, 0, 0, 179, 122),
        (377, 0, 0, 187, 125),
        (430, 0, 0, 188, 124),
        (441, 0, 0, 179, 122),
        (443, 0, 0, 168, 113),
    ],
    B,
)
box((0, -128, 399), (42, 11, 29), T, 7)
box((0, -140, 399), (27, 5, 17), B, 4)
for s in [-1, 1]:
    q = R(s * 48)
    for c, r, m, b in [
        ((0, -121, 398), (49, 26, 54), B, 14),
        ((0, -141, 417), (51, 14, 24), B, 9),
        ((0, -154, 402), (10, 4, 15), T, 3),
    ]:
        box(q @ V(c), r, m, b, q)
        if r[0] == 49:
            box(q @ V((0, -125, 395)), (51, 26, 56), B, 11, q)
for x in [-57, 57]:
    box((x, -120, 397), (9, 9, 23), T, 3, R(x / 4))
pose["Holster"] = chest
setup("gear", "Holster", slim @ rot(-9))
box((-200, -45, 302), (35, 46, 74), B, 16, R(24, "Y"))
tube([(-32, -144, 398), (-74, -147, 361), (-190, -104, 309), (-218, -61, 310)], [17, 18, 19, 21], B)
setup("jeans", "PelvisC", slim)
loft([(325, 0, 0, 102, 73), (341, 0, 0, 159, 102), (396, 0, 0, 175, 107), (429, 0, 0, 159, 102)], "jeans")
for side, s in [("L", 1), ("R", -1)]:

    def at(n, side=side):
        k = n + side
        return pose[k] @ rest[k][0]

    hip, knee, ank = map(at, ["Pelvis", "Knee", "Ankle"])

    def leg(v, k=knee.z, sd=side):
        if v.z < 160:
            return blend("Ankle" + sd, "Knee" + sd, (v.z - 101) / 59)
        return (
            blend("Knee" + sd, "Pelvis" + sd, (v.z - k + 42) / 84)
            if v.z < 340
            else blend("Pelvis" + sd, "PelvisC", (v.z - 340) / 66)
        )

    setup("jeans", leg)
    rows = []
    seam = []
    for z, r in [
        (91, 48),
        (100, 54),
        (116, 59),
        (127, 70),
        (135, 77),
        (143, 74),
        (178, 71),
        (221, 69),
        (248, 73),
        (299, 76),
        (357, 88),
        (389, 86),
        (400, 77),
    ]:
        p = (
            ank.lerp(knee, (z - 87) / (knee.z - 87))
            if z < knee.z
            else knee.lerp(hip, (z - knee.z) / (hip.z - knee.z))
        )
        rows.append((z, p.x, p.y, r, r * 1.04))
        seam.append((p.x + s * r * 0.69, p.y - r * 0.76, z))
    loft(rows, "jeans")
    tube(seam, 1.7, "seam", 8)
    setup(
        "shoes",
        "Ankle" + side,
        tr(ank) @ rot(42 if s == 1 else -37) @ M.Diagonal((1, 1.05, 1, 1)) @ tr((0, 0, -87)),
    )

    def shoe(rows, m):
        return rings([[(a * cos(t), y, z + b * sin(t)) for t in angles(40)] for y, z, a, b in rows], m, sub=2)

    shoe(
        [
            (-193, 66, 33, 23),
            (-163, 69, 76, 45),
            (-96, 76, 82, 58),
            (-41, 84, 81, 62),
            (40, 85, 78, 64),
            (79, 76, 70, 53),
            (88, 72, 48, 36),
        ],
        "shoe_red",
    )
    shoe(
        [
            (-221, 55, 8, 7),
            (-216, 61, 44, 31),
            (-199, 73, 73, 60),
            (-166, 79, 85, 67),
            (-129, 78, 84, 65),
            (-125, 76, 83, 63),
        ],
        "shoe_white",
    )

    def powr(x):
        return copysign(abs(x) ** 0.72, x)

    rings(
        [
            [(a * powr(cos(t)), -66 + b * powr(sin(t)), z) for t in angles(56)]
            for z, a, b in [(0, 75, 149), (1, 84, 155), (9, 87, 158), (42, 87, 158), (48, 85, 157), (49, 78, 150)]
        ],
        "sole",
        sub=2,
    )
    for y in [-113, -88, -63]:
        tube(
            [(x, y, 81 + sqrt(max(0, 1 - (x / 84) ** 2)) * 60 + (y + 76) * 0.18) for x in range(-72, 73, 12)],
            6,
            "shoe_white",
        )
        for x in [-71, 71]:
            ell((x, y, 109 + (y + 76) * 0.18), (6, 8, 8), T, n=14)
    a, e, w, h = map(at, ["Shoulder", "Elbow", "Wrist", "Hand"])
    upper_arm = (e - a).normalized()
    setup(
        "shirt",
        lambda v, sd=side, p=a, d=upper_arm: blend("ShoulderC", "Shoulder" + sd, ((v - p).dot(d) + 19) / 78),
    )
    tube(
        [a.lerp(e, i) for i in [-0.52, -0.30, -0.10, 0.14, 0.48, 0.68, 0.71, 0.72]],
        [30, 58, 68, 72, 61, 64, 64, 50],
        "shirt",
        32,
        2,
    )
    # Build the arm directly in bind space. Inverting the portrait's folded
    # right elbow produces a near-singular blend at the joint.
    a, e, w, h = [rest[n + side][0] for n in ("Shoulder", "Elbow", "Wrist", "Hand")]
    axis = (w - a).normalized()
    setup("arms", lambda v, sd=side, p=e, d=axis:
          blend("Shoulder" + sd, "Elbow" + sd, ((v - p).dot(d) + 31) / 62))
    tube([a, a.lerp(e, .55), a.lerp(e, .86), e, e.lerp(w, .14),
          e.lerp(w, .48), w, w.lerp(h, .36)],
         [45, 43, 39, 39, 40, 36, 26, 24], K, 28, 2)

# The two covers and a turning leaf share the same hinge. All three are
# weighted to dedicated prop bones, independent of the pistol attachment.
for side, sign in (("L", 1), ("R", -1)):
    setup("book", "Book" + side, tr((0, 0, 504)))
    box((sign * 85, -10, 0), (85, 5, 111), "book_cover", 4)
    box((sign * 85, 2, 0), (80, 8, 104), "paper", 3)
    box((sign * 7, -13, 0), (7, 5, 111), "book_cover", 3)
    for z in (-94, 94):
        box((sign * 88, -16, z), (70, 1, 2), "book_trim", 0)
    for z in range(-72, 81, 16):
        box((sign * 86, 11, z), (57 if z != -72 else 33, 1, 1.5), B, 0)
    if side == "R":
        box((-85, -16, 23), (25, 1, 25), "book_trim", 1, R(45, "Y"))
        box((-85, -18, 23), (16, 1, 16), "book_cover", 1, R(45, "Y"))
setup("book", "Page", tr((0, 0, 504)))
box((83, 12, 0), (79, 1, 102), "paper", 1)
setup("watch", "ElbowL")
tube([(246, -24, 443), (248, -26, 438), (252, -28, 400), (252, -28, 396)], [38, 41, 40, 36], B, 32)
q = R(48)
for y, r, m in [(-38, (35, 14, 54), B), (-52, (25, 6, 41), T), (-59, (20, 4, 36), B)]:
    box(V((250, -24, 420)) + q @ V((0, y, 0)), r, m, 5, q)
for z in range(401, 443, 8):
    box(V((250, -24, z)) + q @ V((0, -64, 0)), (12, 2, 2), "watch_led", 1, q)
head = pose["Head"] @ tr((0, 0, 910)) @ M.Diagonal((0.92, 1, 1, 1))
setup("head", "Head", head)
loft(
    [
        (-202, 0, -58, 17, 28),
        (-197, 0, -66, 72, 80),
        (-175, 0, -60, 116, 112),
        (-137, 0, -50, 148, 142),
        (-94, 0, -35, 158, 153),
        (-48, 0, -20, 153, 155),
        (20, 0, -5, 166, 173),
        (100, 0, 2, 165, 164),
        (170, 0, 5, 121, 113),
        (189, 0, 5, 40, 44),
    ],
    K,
    64,
)
for s in [-1, 1]:
    ell((s * 164, 3, -97), (26, 37, 48), K)
ell((0, -181, -91), (24, 22, 17), "freckle")
ell((0, -174, -77), (18, 15, 28), K)
setup("face", "Head", head)
for s in [-1, 1]:
    q = R(14 * s)
    c = V((44 * s, -162, -50))
    ell(c, (36, 27, 42), "eye_white", q, 40)
    setup("face", "EyeL" if s == 1 else "EyeR", head)
    for off, r, m in [
        ((5, -25, 2), (13, 6, 19), "iris"),
        ((6, -29, 5), (8, 4, 14), "pupil"),
        ((5, -32, 15), (4, 2, 5), "glint"),
    ]:
        ell(c + q @ V(off), r, m, q)
    setup("face", "Head", head)
    tube(
        [
            c + q @ V((x, -19 * sqrt(max(0, 1 - (x / 36) ** 2)), 31 - 17 * (x / 34) ** 2))
            for x in range(-34, 35, 4)
        ],
        [1 + 2 * sin(pi * i / 17) for i in range(18)],
        "mouth",
        10,
    )
    tube(
        [
            (s * x, y, z)
            for x, y, z in [(17, -181, -8), (30, -181, -6), (56, -174, 5), (78, -163, -1), (92, -151, -9)]
        ],
        [2, 5, 6, 4, 1],
        "hair",
    )
    for x, z, r in [(36, -99, 2.4), (50, -103, 3), (66, -97, 3.8), (77, -108, 2.1), (53, -112, 1.8)]:
        y = -36 - 152 * sqrt(1 - (x / 156) ** 2)
        ell((s * x, y - 1, z), (r, 2, r), "freckle", n=14)
ell((-5, -185, -155), (18, 6, 8), "mouth")
ell((-5, -190, -158), (12, 2, 3), "lip")
head = pose["Head"] @ tr((0, 0, 910))
setup("hair", "Head", head @ tr((0, -14, -21)))
for i in range(4):
    tube(
        [
            (-48, -142, 66),
            (2, -186, 54),
            (52, -193, 36 + i * 4),
            (85, -211, 12 + i * 4),
            (119, -229, 8 + i * 4),
            (143 - i * 4, -235, 25 + i * 4),
        ],
        [24, 23, 17 - i * 2, 11 - i * 2, 5, 1],
        "hair",
        20,
        2,
    )
setup("helmet", "Head", head)


def shell(a, t, offset=0):
    from math import exp

    # The cutout follows a rolled peak and two dropped ear guards.
    b = abs((a + pi) % (2 * pi) - pi)
    edge = (
        1.36
        + 0.80 / (1 + exp(-11 * (b - 0.59)))
        + 0.45 * exp(-(((b - 1.29) / 0.58) ** 2))
        - 0.15 / (1 + exp(-9 * (b - 2.04)))
    )
    u = t * edge
    f = 1 + 0.16 * exp(-(((t - 1) / 0.08) ** 2)) * exp(-((b / 0.61) ** 4))
    radius = sin(u) if u < pi / 2 else 1 - 0.237 * (u - pi / 2) ** 2
    for az, lat, r in [(-0.36, 0.88, 0.15), (0.05, 1.02, 0.135), (-0.08, 0.72, 0.125), (-0.64, 0.79, 0.048)]:
        d = ((a - az + pi) % (pi * 2) - pi) ** 2 + (u - lat) ** 2
        offset -= 13 * exp(-d / r**2 * 1.8) - 2 * exp(-((sqrt(d) / r - 1) ** 2) * 16)
    return V(
        ((223 + offset) * radius * sin(a), -(233 + offset) * radius * cos(a) * f, 7 + (212 + offset) * cos(u))
    )


n = 144
rows = [[shell(a, t) for a in angles(n)] for t in [0.0001] + [i / 48 for i in range(1, 49)]]
colors = []
for i in range(len(rows) - 1):
    for j in range(n):
        x = abs(sum(rows[k][l].x for k in (i, i + 1) for l in (j, (j + 1) % n)) / 4)
        colors.append(W if x < 45 else G if x < 65 else Y)
helmet = rings(rows, colors, False)
bm = bmesh.new()
bm.from_mesh(helmet.data)
for x in [-65, -46, 46, 65]:
    bmesh.ops.bisect_plane(
        bm,
        geom=list(bm.verts) + list(bm.edges) + list(bm.faces),
        dist=0.0001,
        plane_co=(x, 0, 0),
        plane_no=(1, 0, 0),
    )
colidx = list(dict.fromkeys(colors))
for face in bm.faces:
    x = abs(face.calc_center_median().x)
    face.material_index = colidx.index(W if x < 46 else G if x < 65 else Y)
bm.to_mesh(helmet.data)
bm.free()
bpy.context.view_layer.objects.active = helmet
mod = helmet.modifiers.new("Shell", "SOLIDIFY")
mod.thickness = 13
mod.offset = -1
bpy.ops.object.modifier_apply(modifier=mod.name)
for s in [-1, 1]:
    bpy.ops.mesh.primitive_cylinder_add(
        vertices=64, radius=38, depth=150, location=(s * 181, -85, -65), rotation=(0, pi / 2, 0)
    )
    cut = bpy.context.object
    bpy.context.view_layer.objects.active = helmet
    mod = helmet.modifiers.new("Ear port", "BOOLEAN")
    mod.object = cut
    mod.operation = "DIFFERENCE"
    bpy.ops.object.modifier_apply(modifier=mod.name)
    D.objects.remove(cut, do_unlink=True)
mod = helmet.modifiers.new("Rolled rim", "BEVEL")
mod.width = 4
mod.segments = 3
mod.limit_method = "ANGLE"
mod.angle_limit = 0.6
bpy.ops.object.modifier_apply(modifier=mod.name)
for p in helmet.data.polygons:
    p.use_smooth = True
    if abs(p.center.x) > 150:
        p.material_index = colidx.index(Y)
for s in [-1, 1]:
    ell((s * 157, -85, -65), (13, 42, 44), "freckle")
    ell((s * 168, -90, -68), (7, 21, 24), K)


def scorch(a, t, size):
    p = shell(a, t, 1)

    def project(x, z):
        az = a + x / 215
        tt = t - z / 560
        for _ in range(3):
            tt += (shell(az, tt).z - p.z - z) / 510
        return shell(az, tt, 1.1)

    for i in range(33):
        ang = i * 2 * pi / 33
        rad = size * random.uniform(0.26, 1)
        width = size * random.uniform(0.023, 0.12)
        vs = []
        for j in range(9):
            r = rad * j / 8
            for sign in [-1, 1]:
                w = sign * width * (1 - j / 8) ** 0.8 + random.uniform(-1, 1)
                vs.append(project(r * cos(ang) - w * sin(ang), r * sin(ang) + w * cos(ang)))
        mesh(vs, [(j, j + 1, j + 3, j + 2) for j in range(0, 16, 2)], "scorch")


scorch(-0.92, 0.47, 88)
scorch(-1.61, 0.68, 31)


def finger(points, radius):
    """Taper from the knuckle to a rounded pad, preserving joint creases."""
    tube(points, [radius * (1.12 - 0.24 * i / (len(points) - 1)) for i in range(len(points))], K, 16, 2)
    ell(points[-1], (radius * 0.88,) * 3, K, n=16)


# Relaxed left fist. The four knuckles run from front to back; the fingertips
# turn in toward the hip. The thumb lies outside the bent index finger.
setup("hand_l", "HandL", tr((251, -31, 360)) @ rot(-10) @ rot(-9, "Y"))
loft([(-75, 4, 0, 15, 36), (-60, 4, 0, 26, 54), (-32, 1, 0, 27, 48), (-8, 0, 0, 25, 30), (10, 0, 0, 22, 23)], K)
for y, length, radius in [(-36, 93, 10), (-11, 99, 10), (14, 95, 9.5), (37, 86, 8.5)]:
    finger(
        [
            (7, y, -46),
            (13, y, -66),
            (8, y, -length + 6),
            (-6, y, -length),
            (-23, y, -length + 4),
            (-32, y, -length + 19),
        ],
        radius,
    )
finger([(-6, -20, -23), (-19, -36, -34), (-31, -46, -44), (-42, -40, -53), (-46, -26, -55)], 13)

# Right fist: wrap three fingers around the inclined handle and keep the
# index finger forward on the trigger. The thumb opposes them on the inside.
setup("hand_r", "HandR", grip_frame)
ell((0, -30, 0), (24, 42, 44), K)
ell((0, 0, 0), (25, 25, 26), K)
finger([(0, -43, 31), (0, -69, 37), (2, -97, 36), (9, -116, 31), (25, -122, 24), (34, -119, 19)], 10)
for z, radius in [(10, 10), (-14, 9.5), (-37, 8.5)]:
    y = -62 - z * 0.11 / 0.30
    finger(
        [(0, y + 24, z), (-2, y - 3, z), (4, y - 24, z), (22, y - 32, z), (42, y - 29, z), (55, y - 15, z)], radius
    )
finger([(9, -13, 10), (28, -22, 18), (49, -34, 24), (62, -52, 28), (64, -70, 30)], 13)

# The pistol grip is a closed mesh. For the watch action use an extended
# index, three tucked fingers and a thumb resting along the upper knuckle.
# Draw in wrist-relative coordinates with the back of the hand toward -Y.
setup("watch_hand", "WatchHand", pose["WatchHand"] @ tr(rest["WatchHand"][0]) @ rot(90, "Y"))
ell((5, 0, 0), (32, 27, 27), K)
ell((42, 0, 0), (46, 26, 40), K)
finger([(51, -5, 22), (75, -7, 26), (98, -5, 24), (115, 0, 19), (126, 6, 13), (135, 11, 8)], 11)
for i, (z, length) in enumerate([(6, 94), (-14, 88), (-31, 78)]):
    finger([(49, -8, z), (length-20, -14, z), (length, -8, z-1),
            (length+3, 10, z-4), (length-8, 24, z-5), (length-25, 26, z-3)], 11-i)
finger([(20, 7, 13), (31, 5, 30), (49, 4, 43), (64, 10, 43), (73, 16, 36)], 13)
setup("Atom pistol", "HandR", tr((-205, -88, 955)) @ rot(-15, "Y") @ M.Diagonal((1.07, 1, 1.14, 1)))


def plate(poly, y, d, m, b):
    return rings([[(x, y + j, z) for x, z in poly] for j in [-d, d]], m, bevel=b)


plate([(-69, 156), (74, 156), (64, 76), (33, 0), (6, -13), (-24, 17), (-53, 46)], 0, 35, "gun", 10)
plate(
    [(-36, 58), (-4, 58), (9, -38), (-126, -100), (-154, -88), (-152, -61), (-123, -57), (-21, -11), (-17, 6)],
    0,
    16,
    B,
    9,
)
plate([(-140, -69), (-30, -23), (-33, -47), (-127, -89), (-143, -79)], -16, 3, "gun", 4)
plate([(-6, 127), (28, 82), (8, 86), (21, 33), (-19, 98), (3, 93)], -37, 3, "bolt", 1)
plate([(6, -12), (26, -31), (56, -42), (13, -39)], 0, 9, T, 3)
tube([(-26, 0, 27), (-92, 0, 31), (-129, 0, 7), (-97, 0, -57)], 7, B)
for z, r, h, m in [
    (152, 34, 27, B),
    (174, 74, 14, T),
    (192, 11, 45, B),
    (214, 35, 10, T),
    (231, 8, 33, B),
    (251, 16, 26, T),
]:
    loft(
        [
            (z - h / 2, 0, 0, r * 0.82, r * 0.82),
            (z - h / 2, 0, 0, r, r),
            (z + h / 2, 0, 0, r, r),
            (z + h / 2, 0, 0, r * 0.82, r * 0.82),
        ],
        m,
        48,
        1,
    )
for x, z in [(-38, 53), (-130, -76)]:
    ell((x, -39 if z > 0 else -20, z), (7, 4, 7), T)


def fuse(name, m, voxel, j):
    lst = parts[name]
    objs = [i for i in lst if i[0].data.materials[0] == materials[m]]
    bpy.ops.object.select_all(action="DESELECT")
    for o, _, sp in objs:
        o.data.transform(sp)
        o.select_set(True)
    o = objs[0][0]
    bpy.context.view_layer.objects.active = o
    bpy.ops.object.join()
    o.data.remesh_voxel_size = voxel
    bpy.ops.object.voxel_remesh()
    for typ in ["SMOOTH", "DECIMATE"]:
        if typ == "DECIMATE" and j == "WatchHand":
            continue
        mod = o.modifiers.new(typ, typ)
        if typ == "SMOOTH":
            mod.factor = 0.62
            mod.iterations = 13
        else:
            mod.ratio = 0.33
        bpy.ops.object.modifier_apply(modifier=mod.name)
    clean = bmesh.new()
    clean.from_mesh(o.data)
    bmesh.ops.dissolve_degenerate(clean, dist=0.000002, edges=list(clean.edges))
    clean.to_mesh(o.data)
    clean.free()
    o.data.update()
    for p in o.data.polygons:
        p.use_smooth = True
    parts[name] = [it for it in lst if it not in objs] + [(o, j, I)]


def shirtweight(v):
    p = chest.inverted() @ v
    if abs(p.x) < 89 or p.z < 523:
        return torso(p)
    return blend("ShoulderC", "ShoulderL" if p.x > 0 else "ShoulderR", (abs(p.x) - 89) / 78)


fuse("shirt", "shirt", 4, shirtweight)
for sd in "LR":
    fuse("hand_" + sd.lower(), K, 1.65, "Hand" + sd)
fuse("watch_hand", K, 2.1, "WatchHand")
for name, lst in parts.items():
    verts = []
    faces = []
    slots = []
    idx = []
    smooth = []
    weights = []
    for o, j, sp in lst:
        off = len(verts)
        me = o.data
        for v in me.vertices:
            p = sp @ v.co
            ws = j(v.co) if callable(j) else {j: 1}
            if name in ("arms", "book"):
                q = p
            elif len(ws) == 1:
                q = pose[next(iter(ws))].inverted() @ p
            else:
                q = sum((pose[k] * w for k, w in ws.items()), M.Identity(4) * 0).inverted() @ p
            verts.append(q / U)
            weights.append(ws)
        for i, m in enumerate(me.materials):
            if not m:
                me.materials[i] = m = materials[Y]
            if m not in slots:
                slots.append(m)
        for f in me.polygons:
            faces.append(tuple(off + i for i in f.vertices))
            idx.append(slots.index(me.materials[f.material_index]))
            smooth.append(f.use_smooth)
        D.objects.remove(o, do_unlink=True)
        D.meshes.remove(me)
    gun = name == "Atom pistol"
    name = name if gun else P + name
    me = D.meshes.new(name)
    me.from_pydata(verts, [], faces)
    me.update()
    for m in slots:
        me.materials.append(m)
    me.polygons.foreach_set("material_index", idx)
    me.polygons.foreach_set("use_smooth", smooth)
    ob = D.objects.new(name, me)
    (studio if gun else exp).objects.link(ob)
    ob.parent = root
    if name == P + "helmet":
        bm = bmesh.new()
        bm.from_mesh(me)
        bmesh.ops.remove_doubles(bm, verts=list(bm.verts), dist=0.000002)
        bmesh.ops.delete(bm, geom=[v for v in bm.verts if not v.link_faces], context="VERTS")
        bm.to_mesh(me)
        bm.free()
        me.update()
        verts = [v.co.copy() for v in me.vertices]
        weights = [{"Head": 1} for v in verts]
    uv = me.uv_layers.new(name="uv0")
    for f in me.polygons:
        a, b = [(1, 2), (0, 2), (0, 1)][max(range(3), key=lambda i: abs(f.normal[i]))]
        for i in f.loop_indices:
            v = verts[me.loops[i].vertex_index]
            uv.data[i].uv = (v[a] * 3, v[b] * 3)
    groups = {k: ob.vertex_groups.new(name=k) for k in set().union(*weights)}
    for i, ws in enumerate(weights):
        for k, w in ws.items():
            if w > 0:
                groups[k].add([i], w, "REPLACE")
    mod = ob.modifiers.new("Armature", "ARMATURE")
    mod.object = rig


def obj(name, data, p):
    o = D.objects.new(name, data)
    studio.objects.link(o)
    o.location = p
    return o


target = V((0, 0, 0.82))
cam = obj("Portrait • 1440 × 1430", D.cameras.new("Portrait"), target + V((0, -7, 1.16)))
S.camera = cam
cam.rotation_euler = (target - cam.location).to_track_quat("-Z", "Y").to_euler()
cam.data.type = "ORTHO"
cam.data.ortho_scale = 2


def light(name, p, power, size, col):
    l = D.lights.new(name, "AREA")
    o = obj(name, l, p)
    o.rotation_euler = (target - o.location).to_track_quat("-Z", "Y").to_euler()
    l.energy = power
    l.shape = "DISK"
    l.size = size
    l.color = col


light("Key", (2, -2, 3.8), 115, 0.82, (1, 0.94, 0.89))
light("Fill", (-2, -4, 2), 48, 4, (0.86, 0.88, 1))
light("Rim", (1, 2, 4), 80, 2, (1, 0.95, 0.9))
l = D.lights.new("Window", "SUN")
o = obj("Window", l, (3, -4.5, 4))
o.rotation_euler = (target - o.location).to_track_quat("-Z", "Y").to_euler()
l.energy = 1.85
l.angle = 0.21
world = D.worlds.new("Studio")
S.world = world
world.use_nodes = True
world.node_tree.nodes.get("Background").inputs[0].default_value = (0.19, 0.15, 0.17, 1)
floor = D.meshes.new("Seamless")
floor.from_pydata([(-60, -60, 0), (60, -60, 0), (60, 60, 0), (-60, 60, 0)], [], [(0, 1, 2, 3)])
floor.materials.append(mat("Slate", "788888", 1, 0.0, 0.042))
obj("Slate", floor, (0, 0, 0))
for o in studio.objects:
    if o.type == "LIGHT" and o.data.type == "AREA":
        receivers = D.collections.new(o.name + " subjects")
        for item in list(exp.objects) + [D.objects["Atom pistol"]]:
            receivers.objects.link(item)
        o.light_linking.receiver_collection = receivers
S.render.engine = "CYCLES"
S.cycles.samples = 6
S.cycles.max_bounces = 3
S.cycles.use_denoising = True
S.render.resolution_x = 1440
S.render.resolution_y = 1430
S.view_settings.view_transform = "Khronos PBR Neutral"
S.render.image_settings.file_format = "PNG"
S.render.film_transparent = False
manifest = D.texts["gokeen.asset.json"]
doc = json.loads(manifest.as_string())
for m in sorted({m for o in exp.objects if o.type == "MESH" for m in o.data.materials}, key=lambda mat: mat.name):
    if not m.name.startswith(P):
        m.name = P + m.name
    if m.name not in doc["materials"]:
        img = D.images.new(m.name + "_albedo", width=32, height=32)
        img.pixels[:] = [c ** (1 / 2.2) for c in m.diffuse_color] * 1024
        img.filepath_raw = "//textures/" + img.name + ".png"
        img.file_format = "PNG"
        img.pack()
        img.use_fake_user = True
        tex = m.node_tree.nodes.new("ShaderNodeTexImage")
        tex.image = img
        tex.location = (-400, 250)
        bsdf = next(n for n in m.node_tree.nodes if n.type == "BSDF_PRINCIPLED")
        m.node_tree.links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])
        doc["materials"][m.name] = dict(doc["materials"][P + "skin"], albedo=img.name)
doc["materials"][P + "watch_led"]["emissive"] = [.12, .8, 1]
doc["metadata"]["style_reference"] = "references/artstyle/keen.jpg"
manifest.clear()
manifest.write(json.dumps(doc, indent=2, sort_keys=True))
for area in [a for screen in D.screens for a in screen.areas if a.type == "VIEW_3D"]:
    sp = area.spaces.active
    sp.region_3d.view_perspective = "CAMERA"
    sp.region_3d.view_camera_zoom = 4
    sp.overlay.show_overlays = False
    sp.shading.color_type = "MATERIAL"
    sp.shading.show_cavity = True
    sp.shading.cavity_type = "WORLD"
bpy.ops.object.select_all(action="DESELECT")
bpy.context.view_layer.objects.active = D.objects[P + "helmet"]
S.render.resolution_percentage = 100
S.cycles.samples = 48
S.render.filepath = "//keen_portrait.png"
