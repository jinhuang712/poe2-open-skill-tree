"""The files that the tool reads, and the programs that it calls."""
import functools
import json
import pathlib
import shutil
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parent
DATA = ROOT / "data"


@functools.cache
def tree_data():
    """Return the passive tree. Do not change it, because every tree reads this one copy."""
    return json.loads((DATA / "tree.json").read_text(encoding="utf-8"))


def run(command, reason):
    """Run another program. Exit with the reason when it is not installed."""
    if not shutil.which(command[0]):
        sys.exit(f"没有安装 {command[0]}：{reason}")
    subprocess.run(command, check=True)
