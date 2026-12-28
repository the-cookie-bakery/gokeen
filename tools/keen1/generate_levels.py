"""Generate editable Keen 1 campaign and test level JSON."""
import os
from lib.generation import run_python, selection_parser

HERE = os.path.dirname(os.path.abspath(__file__))
TARGETS = [f"level{n:02}" for n in range(1, 11)] + ["keen1_tileset_test"]


def main():
    chosen = selection_parser(__doc__, TARGETS)
    for name in chosen:
        if name == "level01":
            run_python(os.path.join(HERE, "levels", "level01.py"))
        elif name == "keen1_tileset_test":
            run_python(os.path.join(HERE, "levels", "gallery.py"))
        else:
            number = int(name.removeprefix("level"))
            run_python(os.path.join(HERE, "levels", "campaign.py"), [str(number)])


if __name__ == "__main__":
    main()
