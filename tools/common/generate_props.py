"""Generate shared prop assets."""
import os
from lib.generation import run_blender, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))
TARGETS = ["signs", "spaceship"]


def main():
    chosen = selection_parser(__doc__, TARGETS)
    if "signs" in chosen:
        run_blender(os.path.join(HERE, "props", "signs.py"))
    if "spaceship" in chosen:
        run_blender(os.path.join(HERE, "props", "spaceship.py"))


if __name__ == "__main__":
    main()
