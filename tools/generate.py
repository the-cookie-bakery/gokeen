#!/usr/bin/env python3
"""Run a GoKeen asset or level generator."""
import importlib
import os
import sys

TOOLS_DIR = os.path.dirname(os.path.abspath(__file__))
if TOOLS_DIR not in sys.path:
    sys.path.insert(0, TOOLS_DIR)

COMMANDS = {
    ("common", "characters"): "common.generate_characters",
    ("common", "enemies"): "common.generate_enemies",
    ("common", "items"): "common.generate_items",
    ("common", "doors"): "common.generate_doors",
    ("common", "props"): "common.generate_props",
    ("common", "font"): "common.generate_font",
    ("keen1", "blocks"): "keen1.generate_blocks",
    ("keen1", "specials"): "keen1.generate_specials",
    ("keen1", "levels"): "keen1.generate_levels",
}


def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("usage: tools/generate.py PACK TYPE [TARGET ...] [--all]")
        for pack, kind in sorted(COMMANDS):
            print(f"  {pack} {kind}")
        return
    if len(sys.argv) < 3 or sys.argv[1] == "--list":
        print("\n".join(f"{pack} {kind}" for pack, kind in sorted(COMMANDS)))
        return
    key = (sys.argv[1], sys.argv[2])
    module_name = COMMANDS.get(key)
    if module_name is None:
        raise SystemExit(f"unknown generator: {' '.join(key)}")
    module = importlib.import_module(module_name)
    sys.argv = [module_name, *sys.argv[3:]]
    module.main()


if __name__ == "__main__":
    main()
