"""Generate shared pickup and weapon item assets."""
import os
import tempfile
from lib.generation import run_blender, run_python, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))
TARGETS = ["standard", "gun", "keycards"]


def main():
    chosen = selection_parser(__doc__, TARGETS)
    if "standard" in chosen:
        run_blender(os.path.join(HERE, "items", "generate.py"))
    if "gun" in chosen:
        run_blender(os.path.join(HERE, "items", "gun.py"))
    if "keycards" in chosen:
        import common.doors.keycards as keycards
        keycards.generate(("card",))


if __name__ == "__main__":
    main()
