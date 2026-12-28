"""Small helpers shared by the public host-side generator commands."""
import argparse
import os
import subprocess
import sys


TOOLS_DIR = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
REPO_ROOT = os.path.abspath(os.path.join(TOOLS_DIR, ".."))


def selection_parser(description, names):
    parser = argparse.ArgumentParser(description=description)
    parser.add_argument("targets", nargs="*", metavar="TARGET")
    parser.add_argument("--all", action="store_true", help="select every target")
    parser.add_argument("--list", action="store_true", help="list target names")
    parser.add_argument("--campaign", action="store_true", help="select the ten campaign levels")
    args = parser.parse_args()
    if args.list:
        print("\n".join(names))
        raise SystemExit(0)
    if args.all:
        return list(names)
    chosen = list(args.targets)
    if args.campaign:
        chosen = [name for name in names if name.startswith("level") and name != "keen1_tileset_test"]
    if not chosen:
        parser.error("choose targets explicitly, or pass --all")
    unknown = [name for name in chosen if name not in names]
    if unknown:
        parser.error("unknown target(s): " + ", ".join(unknown))
    return list(dict.fromkeys(chosen))


def blender_executable():
    return os.environ.get("BLENDER", "blender")


def run_blender(script, arguments=(), factory=True):
    command = [blender_executable(), "-b"]
    if factory:
        command.append("--factory-startup")
    command += ["--python-exit-code", "1", "--python", script, "--", REPO_ROOT]
    command += [str(value) for value in arguments]
    subprocess.run(command, check=True, cwd=REPO_ROOT)


def run_python(script, arguments=()):
    command = [sys.executable, script, *(str(value) for value in arguments)]
    subprocess.run(command, check=True, cwd=REPO_ROOT)
