"""Rebuild label sign props for the showcase_test animation gallery."""
import math
import os
import shutil
import sys

import bpy

sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..")))
from lib import blender_kit as mesh

STATES = [
    "idle", "walk", "run", "jump", "land", "think", "alert", "aim", "attack",
    "hurt", "die", "dead", "special", "special_jump", "special_land",
    "dodge_forward", "dodge_backward", "dodge_left", "dodge_right",
]


def build_sign(index, state):
    asset = "showcase_sign_" + state
    mesh.TEXTURES.clear()
    scene, export, source = mesh.reset_scene(asset)
    bpy.context.preferences.filepaths.save_version = 0
    root = bpy.data.objects.new(asset + "_root", None)
    export.objects.link(root)
    board_mat = mesh.make_material(
        asset + "_board", "cloth", 128, (0.06, 0.10, 0.22), (0.025, 0.045, 0.10),
        index + 3, specular=(0.28, 0.30, 0.34), shininess=28,
    )
    ink_mat = mesh.make_material(
        asset + "_ink", "helmet", 128, (1.0, 0.91, 0.68), (1.0, 0.76, 0.28),
        index + 11, specular=(0.4, 0.4, 0.4), shininess=48, emissive=(0.32, 0.24, 0.10),
    )
    parts = []
    # Compact sign: board top stays below the character heads behind it.
    mesh.add_box(parts, "board", (0, 0, 0.65), (3.4, 0.16, 0.62), board_mat, None, bevel=0.04)
    for side in (-1.0, 1.0):
        mesh.add_box(parts, "post", (1.34 * side, 0, 0.20), (0.14, 0.14, 0.40), board_mat, None, bevel=0.012)
        mesh.add_box(parts, "foot", (1.34 * side, 0, 0.04), (0.50, 0.40, 0.08), board_mat, None, bevel=0.016)

    curve = bpy.data.curves.new(asset + "_label_curve", "FONT")
    curve.body = state.replace("_", " ")
    curve.align_x = "CENTER"
    curve.align_y = "CENTER"
    curve.size = 0.34
    curve.resolution_u = 2
    curve.extrude = 0.018
    curve.bevel_depth = 0.0
    label = bpy.data.objects.new(asset + "_label", curve)
    scene.collection.objects.link(label)
    label.location = (0, -0.15, 0.65)
    label.rotation_euler = (math.pi / 2, 0, 0)
    bpy.ops.object.select_all(action="DESELECT")
    label.select_set(True)
    bpy.context.view_layer.objects.active = label
    bpy.ops.object.convert(target="MESH")
    label = bpy.context.object
    mesh.apply_transform(label, location=True)
    # Centre the scaling pivot on the sign board; scaling around world origin
    # would also multiply the text height coordinate and lift it off the board.
    scene.cursor.location = (0.0, -0.15, 0.65)
    bpy.context.view_layer.objects.active = label
    label.select_set(True)
    bpy.ops.object.origin_set(type="ORIGIN_CURSOR")
    if label.dimensions.x > 2.95:
        factor = 2.95 / label.dimensions.x
        label.scale.x = factor
        mesh.apply_transform(label, location=True)
    elif label.dimensions.x < 1.35:
        # Short labels such as "aim" and "run" are enlarged for readability
        # while staying inside the 0.72 m board height.
        factor = min(2.35, 1.35 / max(label.dimensions.x, 0.05), 0.42 / max(label.dimensions.z, 0.05))
        label.scale.x = factor
        label.scale.z = factor
        mesh.apply_transform(label, location=True)
    mesh.set_material(label, ink_mat)
    mesh.ensure_uv0(label)
    parts.append(label)

    obj = mesh.join_objects(parts, asset + "_sign", root, None, export)
    manifest = dict(
        format_version=1, asset=asset, style="shared", category="prop", group=asset,
        profile="prop", materials=dict(mesh.TEXTURES), mesh_name=state + " showcase sign",
        source="tools/common/props/signs.py",
        metadata={"animation_state": state},
    )
    mesh.add_manifest(asset, manifest)
    out_dir = os.path.join(mesh.REPO_ROOT, "assets", "common", "props", asset)
    os.makedirs(out_dir, exist_ok=True)
    path = os.path.join(out_dir, asset + ".blend")
    bpy.ops.wm.save_as_mainfile(filepath=path, check_existing=False)
    print("saved", path, "tris", len(obj.data.loop_triangles))


def main():
    for index, state in enumerate(STATES):
        build_sign(index, state)
    shutil.rmtree(mesh.TMP_TEXTURE_DIR, ignore_errors=True)


if __name__ == "__main__":
    main()
