"""Generate the canonical Keen character asset."""
import os
from lib.generation import run_blender, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))


def main():
    chosen = selection_parser(__doc__, ["keen"])
    run_blender(os.path.join(HERE, "characters", "keen.py"))


if __name__ == "__main__":
    main()
