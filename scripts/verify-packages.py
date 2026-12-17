"""Validate the complete release matrix before allowing publication."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import zipfile

version = subprocess.check_output(["scripts/ci-version.sh"], text=True).strip()
root = Path("dist")
files = {}
helpers = {}
for platform, suffixes in {
    "darwin": [".dmg"],
    "windows": ["-setup.exe"],
    "linux": [".deb", ".rpm"],
}.items():
    for arch in ("amd64", "arm64"):
        stem = f"zockrad-{platform}-{arch}-{version}"
        for suffix in [".zip", *suffixes]:
            name = stem + suffix
            path = root / name
            if path.stat().st_size < 1_000_000:
                raise ValueError(f"Incomplete package: {name}")
            files[name] = hashlib.sha256(path.read_bytes()).hexdigest()
        with zipfile.ZipFile(root / (stem + ".zip")) as z:
            prefix = "Zockrad.app/Contents/MacOS/" if platform == "darwin" else ""
            ext = ".exe" if platform == "windows" else ""
            for entry in ("LICENSE", "licenses/network.txt", "network-source/Cargo.lock",
                          prefix + "zockrad" + ext, prefix + "zockrad-lan" + ext):
                if z.getinfo(entry).file_size == 0:
                    raise ValueError(entry)
            helpers[platform+"-"+arch] = hashlib.sha256(z.read(prefix+"zockrad-lan"+ext)).hexdigest()
            if platform == "windows":
                dll = z.read("wintun.dll")
                sysfile = z.read("WinDivert64.sys") if arch == "amd64" else b""
                helpers["wintun-"+arch] = hashlib.sha256(len(dll).to_bytes(4, "big") + dll + sysfile).hexdigest()
            if z.testzip():
                raise ValueError(stem)
if set(files) != {p.name for p in root.iterdir()}:
    raise ValueError("Unexpected release assets")
manifest = {"version": version, "channel": os.environ["RELEASE_CHANNEL"],
            "commit": os.environ["GITHUB_SHA"], "sha256": files, "helpers": helpers}
(root / "latest.json").write_text(json.dumps(manifest, indent=2) + "\n")
