"""Collect licenses from the exact Cargo checkout used by the build."""
import json
from pathlib import Path
import shutil
import sys

root, arch, platform = sys.argv[1:]
dest = Path(root) / "licenses"
dest.mkdir(exist_ok=True)
with (dest / "network.txt").open("w", encoding="utf-8") as out:
    for package in json.load(sys.stdin)["packages"]:
        source = Path(package["manifest_path"]).parent
        print(package["name"], package["version"], package["license"] or "",
              package["source"] or "", file=out)
        files = set()
        for pattern in ("LICENSE*", "LICENCE*", "COPYING*", "NOTICE*"):
            files.update(source.glob(pattern))
        if package["license_file"]:
            files.add(source / package["license_file"])
        for path in sorted(files):
            if path.is_file():
                print(path.read_text(encoding="utf-8", errors="replace"), file=out)
        if package["name"] == "easytier" and platform == "windows" and arch == "amd64":
            shutil.copyfile(source / "third_party/x86_64/WinDivert64.sys", dest.parent / "WinDivert64.sys")
