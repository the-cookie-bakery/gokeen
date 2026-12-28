"""Generate Keen 1 special assets."""
import json
import os
from lib.generation import REPO_ROOT, run_blender, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))


def special_names():
    style = json.load(open(os.path.join(REPO_ROOT, "source/assets/keen1/style.json")))
    return [name for name, spec in style["variants"].items()
            if not name.startswith("auto_") and spec["mesh"].split("/")[2] == "special"]


def main():
    chosen = selection_parser(__doc__, special_names())
    run_blender(os.path.join(HERE, "blocks", "kit.py"), chosen)


if __name__ == "__main__":
    main()
