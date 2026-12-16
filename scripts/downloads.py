"""Render channel links from verified manifests only."""
import json
from pathlib import Path
import re

site = Path("site")
page = ['''<!doctype html><html lang="de"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Zockrad · Downloads</title>
<style>
body{background:#21162e;color:#fff4df;max-width:60rem;margin:auto;padding:5vw;font:1rem/1.6 system-ui}
header{display:flex;align-items:center;gap:1em}h1{font-size:clamp(2rem,7vw,5rem);margin:0;letter-spacing:-.06em}
section{margin:2em 0;padding:1.6em;background:#31233f;border-radius:20px}
a{color:#ebff79;text-underline-offset:.25em}p a{display:inline-block;margin-right:1em}h2{color:#ffacd2}
</style><header><img src="mark.svg" width="92" alt=""><div><h1>Zockrad</h1>fun &amp; games</div></header>
<p>Wähle die Version für deinen Rechner. Für die portable Variante genügt es, das ZIP zu entpacken.</p>''']
for channel, title in [('stable', 'Stabil'), ('alpha', 'Vorschau')]:
    path = site / channel / 'latest.json'
    if not path.exists():
        continue
    info = json.loads(path.read_text())
    version = info['version']
    if not re.fullmatch(r'\d+\.\d+\.\d+(-alpha\.\d+)?', version):
        raise ValueError(version)
    base = f'https://github.com/Zockrad/Zockrad/releases/download/v{version}'
    page.append(f'<section><h2>{title} · {version}</h2>')
    for os, label in [('windows','Windows'),('darwin','macOS'),('linux','Linux')]:
        page.append(f'<h3>{label}</h3>')
        for arch in ['amd64','arm64']:
            page.append(f'<p>{"Intel / AMD" if arch=="amd64" else "ARM64"} · ')
            for ext, text in [('.zip','ZIP'),('.dmg','DMG'),('-setup.exe','Setup'),('.deb','DEB'),('.rpm','RPM')]:
                name = f'zockrad-{os}-{arch}-{version}{ext}'
                if name in info['sha256']:
                    page.append(f'<a href="{base}/{name}">{text}</a>')
            page.append('</p>')
    page.append(f'<a href="{base}/SHA256SUMS">SHA-256</a> · <a href="{base}/SHA256SUMS.asc">Signatur</a></section>')
page.append('<a href="https://github.com/Zockrad/Zockrad">Anleitung &amp; Quellcode</a> · <a href="zockrad.asc">Signaturschlüssel</a></html>')
(site / 'index.html').write_text('\n'.join(page))
