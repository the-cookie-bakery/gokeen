"""Generate shared keycard door assets."""
from lib.generation import selection_parser


def main():
    chosen = selection_parser(__doc__, ["keycards"])
    import common.doors.keycards as keycards
    keycards.generate(("door",))


if __name__ == "__main__":
    main()
