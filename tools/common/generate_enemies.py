"""Generate shared enemy assets."""
import os
from lib.generation import run_blender, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))
GROUPS = ["martians", "vorticons"]


def main():
    chosen = selection_parser(__doc__, GROUPS)
    script = os.path.join(HERE, "enemies", "generate.py")
    for group in chosen:
        run_blender(script, [group])


if __name__ == "__main__":
    main()
