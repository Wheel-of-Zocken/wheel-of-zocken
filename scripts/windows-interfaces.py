"""Keep native Windows interface enumeration without requiring Npcap.

EasyTier normally uses network-interface. Its fallback in pnet 0.35.0
enumerates adapters using GetAdaptersInfo, then unnecessarily filters the
result for WinPcap capture support. We only need addresses. Build from
a private copy of the locked crate and leave the Cargo cache untouched.
"""
import json
from pathlib import Path
import shutil
import sys

packages = json.load(sys.stdin)["packages"]
crate = next(p for p in packages if p["name"] == "pnet_datalink")
if crate["version"] != "0.35.0":
    sys.exit("Review Windows interface enumeration before updating pnet")
dest = Path(sys.argv[1]).resolve() / "pnet_datalink"
shutil.copytree(Path(crate["manifest_path"]).parent, dest)
source = dest / "src/winpcap.rs"
data = source.read_text(encoding="utf-8")
start = data.index("    let mut buf = vec![0u8; 4096];", data.index("pub fn interfaces()"))
end = data.index("\n}\n\nfn parse_ip_network", start)
if "PacketGetAdapterNames" not in data[start:end]:
    sys.exit("Unexpected pnet source")
source.chmod(0o644)
source.write_text(data[:start] + "    all_ifaces" + data[end:], encoding="utf-8")
print(dest.as_posix())
