"""Generate Keen 1 block assets, including animated hazards."""
import json
import os
from lib.generation import REPO_ROOT, run_blender, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))
HAZARDS = {"fire", "water", "pat_pat"}


def block_names():
    style = json.load(open(os.path.join(REPO_ROOT, "source/assets/keen1/style.json")))
    names = [name for name, spec in style["variants"].items()
             if not name.startswith("auto_") and spec["mesh"].split("/")[2] == "block"]
    return names + sorted(HAZARDS - set(names))


def main():
    chosen = selection_parser(__doc__, block_names())
    kit_script = os.path.join(HERE, "blocks", "kit.py")
    hazard_script = os.path.join(HERE, "blocks", "hazards.py")
    regular = [name for name in chosen if name not in HAZARDS]
    hazards = [name for name in chosen if name in HAZARDS]
    if regular:
        run_blender(kit_script, regular)
    if hazards:
        run_blender(hazard_script, hazards)


if __name__ == "__main__":
    main()
