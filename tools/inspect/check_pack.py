#!/usr/bin/env python3
"""Repeat the full asset build in a temporary directory and compare its outputs."""
import filecmp
import os
import shutil
import subprocess
import tempfile

TOOLS_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO_ROOT = os.path.dirname(TOOLS_DIR)
toolchain = os.path.join(REPO_ROOT, "toolchain")
source = os.path.join(REPO_ROOT, "source")
committed_pack = os.path.join(source, "assets", "pack", "gokeen.gkp")
committed_report = os.path.join(REPO_ROOT, "build", "asset-report.json")
work = tempfile.mkdtemp(prefix="gokeen-packcheck-")
try:
    command = ["go", "run", "-C", toolchain, "./assetconv",
               "-pack", os.path.join(work, "gokeen.gkp"),
               "-levels", os.path.join(work, "levels"),
               "-sources", os.path.join(source, "assets"),
               "-raw", os.path.join(REPO_ROOT, "assets"),
               "-blender", os.environ.get("BLENDER", "blender"),
               "-report", os.path.join(work, "asset-report.json")]
    subprocess.run(command, check=True, cwd=REPO_ROOT)
    if not filecmp.cmp(os.path.join(work, "gokeen.gkp"), committed_pack, shallow=False):
        raise SystemExit("pack rebuild is not deterministic")
    if not filecmp.cmp(os.path.join(work, "asset-report.json"), committed_report, shallow=False):
        raise SystemExit("asset report rebuild is not deterministic")
    print("pack rebuild matches committed pack")
finally:
    shutil.rmtree(work, ignore_errors=True)
