"""Prepare the official portable Teeworlds build for Windows and Linux/Proton."""
import hashlib
import io
import json
from pathlib import Path
import sys
import urllib.request
import zipfile

URL = "https://github.com/teeworlds/teeworlds/releases/download/0.7.5/teeworlds-0.7.5-win64.zip"
DIGEST = "83cd75884a0e8339b4910da1bfe4d737af794d35600cd065e7c2222750b37585"

def main(destination):
    with urllib.request.urlopen(URL, timeout=60) as response:
        payload = response.read()
    if hashlib.sha256(payload).hexdigest() != DIGEST:
        raise ValueError("Unexpected upstream archive digest")
    destination.mkdir(parents=True, exist_ok=False)
    with zipfile.ZipFile(io.BytesIO(payload)) as archive:
        archive.extractall(destination)
    minimum = {"Arch": "amd64", "CPUMHz": 1400, "RAMMiB": 512,
               "GPUReview": "OpenGL-Unterstützung prüfen. Der Herausgeber nennt kein GPU-Modell."}
    game = {
        "Alias": "iron-comet",
        "Name": "Teeworlds",
        "Requirements": "x86-64 · Windows oder Linux mit Steam-Proton · OpenGL",
        "SourceURL": "https://store.steampowered.com/app/380840/Teeworlds/",
        "Minimum": {"windows": minimum, "linux": minimum},
        "Rules": "Die Regie startet teeworlds_srv. Verbindet euch im LAN-Browser und spielt Team-Deathmatch auf der angesagten Karte.",
        "Cover": "teeworlds-0.7.5-win64/data/ui/menuimages/play_game.png",
        "Teams": 2, "MinPerTeam": 1, "MaxPerTeam": 8,
        "Common": "teeworlds-0.7.5-win64",
        "Platforms": {
            "windows": {"Entry": "teeworlds.exe"},
            "linux": {"Entry": "teeworlds.exe", "Runner": "proton"},
        },
    }
    manifest = destination / "collection.json"
    manifest.write_text(json.dumps([game], indent=2, ensure_ascii=False), encoding="utf-8")
    print(manifest)

if __name__ == "__main__":
    main(Path(sys.argv[1] if len(sys.argv) > 1 else "teeworlds-demo"))
