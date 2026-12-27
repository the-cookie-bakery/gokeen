#!/usr/bin/env python3
"""Headless 90-degree showcase capture wrapper.

Calls source/build/gokeen-showcase (offscreen Vulkan renderer, no window or
mouse capture) to capture the asset showcase level from fixed camera poses.
"""
import argparse
import os
import subprocess


def main():
    root = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=root)
    ap.add_argument("--bin", default="")
    ap.add_argument("--level", default="showcase_test")
    ap.add_argument("--ids", default="keen_idle,keen_walk,keen_run,keen_attack,keen_die")
    ap.add_argument("--out", default=os.path.join(root, "source", "build", "showcase_shots"))
    ap.add_argument("--width", type=int, default=720)
    ap.add_argument("--height", type=int, default=900)
    ap.add_argument("--fov", type=float, default=32.0)
    ap.add_argument("--distance", type=float, default=0.0)
    ap.add_argument("--angles", default="0,90,180,270")
    ap.add_argument("--frames", type=int, default=3)
    args = ap.parse_args()
    binary = args.bin or os.path.join(args.root, "source", "build", "gokeen-showcase")
    if not os.path.exists(binary):
        raise SystemExit("missing helper tool: %s (run make build in source/)" % binary)
    cmd = [binary, "-level", args.level, "-ids", args.ids, "-out", args.out,
           "-width", str(args.width), "-height", str(args.height),
           "-fov", str(args.fov), "-distance", str(args.distance),
           "-angles", args.angles, "-frames", str(args.frames)]
    raise SystemExit(subprocess.call(cmd, cwd=args.root))


if __name__ == "__main__":
    main()
