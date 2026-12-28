#!/usr/bin/env python3
"""Lint every raw Blender asset."""
import os
import subprocess
import tempfile
import sys

TOOLS_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO_ROOT = os.path.dirname(TOOLS_DIR)
raw_root = os.path.join(REPO_ROOT, "assets")
blends = sorted(str(path) for path in __import__("pathlib").Path(raw_root).rglob("*.blend"))
command = ["go", "run", "-C", os.path.join(REPO_ROOT, "toolchain"), "./assetimport", "lint",
           "--blender", os.environ.get("BLENDER", "blender"), *blends]
raise SystemExit(subprocess.run(command).returncode)
