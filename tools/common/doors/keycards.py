#!/usr/bin/env python3
"""Generate raw textures and Blender .blend assets for keycards and doors.

Doors and keycards are modeled from real Blender geometry: slabs, frames,
raised stripes, relief panels, extruded Standard Galactic glyphs, handles,
readers, slots, chips, and magnetic stripes. The only packaged textures are
flat material color swatches, not sprite-sheet door artwork.

Usage: tools/generate.py common items keycards / common doors
Requires Pillow and Blender.
"""
import json
import os
import shutil
import subprocess
import tempfile

from PIL import Image, ImageDraw, ImageFont

REPO_ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", ".."))
FONT = os.path.join(REPO_ROOT, "assets", "common", "fonts", "standard_galactic_alphabet", "standard-galactic-alphabet-b1-9-pre3.otf")
BUILDER = os.path.join(REPO_ROOT, "tools", "common", "doors", "build_keycard_blend.py")

# Exact bright palette sampled from /tmp/keycards.jpg.
CARDS = [
    ("a", "A", "yellow", (255, 238, 132), (230, 70, 58)),
    ("b", "B", "red", (230, 70, 58), (255, 238, 132)),
    ("c", "C", "green", (99, 171, 63), (230, 70, 58)),
    ("d", "D", "blue", (77, 104, 133), (230, 70, 58)),
    ("e", "E", "magenta", (204, 47, 124), (245, 255, 231)),
    ("f", "F", "orange", (255, 137, 50), (245, 255, 231)),
    ("g", "G", "brown", (189, 106, 98), (255, 238, 132)),
    ("h", "H", "cyan", (146, 232, 193), (230, 70, 58)),
]

SHADE = {
    "a": (235, 184, 68), "b": (117, 31, 70), "c": (59, 126, 75), "d": (58, 63, 93),
    "e": (156, 42, 114), "f": (234, 68, 56), "g": (143, 77, 89), "h": (77, 165, 179),
}
CORNER = {
    "a": (207, 117, 41), "b": (86, 26, 60), "c": (48, 89, 85), "d": (56, 56, 88),
    "e": (75, 29, 75), "f": (223, 71, 48), "g": (86, 50, 64), "h": (75, 101, 134),
}


def solid(path, rgb):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    Image.new("RGBA", (64, 64), (rgb[0], rgb[1], rgb[2], 255)).save(path)


def chip_texture(path):
    img = Image.new("RGBA", (64, 64), (224, 185, 75, 255))
    draw = ImageDraw.Draw(img)
    for x in (16, 32, 48):
        draw.line((x, 0, x, 64), fill=(120, 90, 30, 255), width=2)
    for y in (16, 32, 48):
        draw.line((0, y, 64, y), fill=(120, 90, 30, 255), width=2)
    draw.rectangle((1, 1, 62, 62), outline=(92, 68, 24, 255), width=2)
    img.save(path)


def glyph_rows(letter, height=18):
    font = ImageFont.truetype(FONT, 128)
    canvas = Image.new("L", (256, 256), 0)
    draw = ImageDraw.Draw(canvas)
    draw.text((48, 32), letter, font=font, fill=255)
    bbox = canvas.getbbox()
    if bbox is None:
        return ["."]
    crop = canvas.crop(bbox)
    width = max(1, round(crop.width * height / crop.height))
    crop = crop.resize((width, height), Image.Resampling.BOX)
    rows = []
    for y in range(height):
        rows.append("".join("#" if crop.getpixel((x, y)) >= 96 else "." for x in range(width)))
    return rows


def generate_all():
    base = tempfile.mkdtemp(prefix="gokeen_keycards_")
    for card_id, letter, color_name, color, symbol_color in CARDS:
        asset = "keycard_" + card_id
        card_dir = os.path.join(base, "card", asset)
        door_dir = os.path.join(base, "door", asset)
        os.makedirs(card_dir, exist_ok=True)
        os.makedirs(door_dir, exist_ok=True)
        rows = glyph_rows(letter)
        with open(os.path.join(card_dir, "glyph.json"), "w") as f:
            json.dump(rows, f)
        with open(os.path.join(door_dir, "glyph.json"), "w") as f:
            json.dump(rows, f)

        # Keycard materials (solid palette textures + modeled relief).
        solid(os.path.join(card_dir, "body.png"), color)
        solid(os.path.join(card_dir, "border.png"), (64, 72, 112))
        solid(os.path.join(card_dir, "panel.png"), (245, 255, 231))
        solid(os.path.join(card_dir, "symbol.png"), (230, 70, 58))
        solid(os.path.join(card_dir, "stripe.png"), (22, 22, 28))
        chip_texture(os.path.join(card_dir, "chip.png"))

        # Door materials (solid palette textures for modeled frame/leaf parts).
        solid(os.path.join(door_dir, "slab.png"), color)
        solid(os.path.join(door_dir, "shade.png"), SHADE[card_id])
        solid(os.path.join(door_dir, "stripe.png"), (245, 255, 231))
        solid(os.path.join(door_dir, "symbol.png"), symbol_color)
        solid(os.path.join(door_dir, "frame.png"), (255, 255, 255))
        solid(os.path.join(door_dir, "reader.png"), (64, 72, 112))
        solid(os.path.join(door_dir, "bezel.png"), (224, 224, 232))
        solid(os.path.join(door_dir, "slot.png"), (5, 6, 10))
        solid(os.path.join(door_dir, "trim.png"), color)
        solid(os.path.join(door_dir, "led.png"), color)

        leaf_dir = os.path.join(base, "door", asset + "_leaf")
        os.makedirs(leaf_dir, exist_ok=True)
        for fname in os.listdir(door_dir):
            src = os.path.join(door_dir, fname)
            if os.path.isfile(src):
                shutil.copyfile(src, os.path.join(leaf_dir, fname))
    return base


def generate(modes=("card", "door")):
    base = generate_all()
    blender = os.environ.get("BLENDER", "blender")
    try:
        for mode in modes:
            tex_dir = os.path.join(base, mode)
            cmd = [blender, "-b", "--factory-startup", "--python-exit-code", "1", "--python", BUILDER, "--", tex_dir, REPO_ROOT, mode]
            subprocess.run(cmd, check=True, cwd=REPO_ROOT)
    finally:
        shutil.rmtree(base, ignore_errors=True)


def main():
    generate()


if __name__ == "__main__":
    main()
