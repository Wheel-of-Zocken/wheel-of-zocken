# Wheel of Zocken

Ein portabler LAN-Party-Controller mit Glücksrad, verschlüsseltem Spielarchiv, Team-Auslosung und eigener Beameransicht. Die Oberfläche läuft im Standardbrowser. Der lokale Client übernimmt Discovery, Downloads, Entpacken und Spielstart.

## In fünf Minuten zur ersten Runde

1. Öffne angemeldet den jüngsten erfolgreichen [Build auf main](https://github.com/Wheel-of-Zocken/wheel-of-zocken/actions/workflows/ci.yml?query=branch%3Amain+event%3Apush), lade unter **Artifacts** den passenden Snapshot herunter und entpacke das enthaltene Client-ZIP auf jeden Rechner. Wähle **windows**, **darwin** (macOS) oder **linux** und **amd64** (Intel/AMD x64) oder **arm64** (z. B. Apple Silicon).
2. Entpacke es in deinen Benutzerordner. Öffne unter Windows die EXE, unter macOS die App, unter Linux die ausführbare Datei. Die Builds sind nicht mit einem kommerziellen Herausgeberzertifikat signiert. Bei zentral verwalteten Geräten gelten die lokalen Ausführungsrichtlinien.
3. Eine Person klickt **Controller starten**, dann **Beamer öffnen** und zieht dieses Browserfenster auf den zweiten Bildschirm. Dort erscheinen nur öffentlich freigegebene Informationen.
4. Alle Spieler starten ihren eigenen Client. Er sucht im Hintergrund nach LAN-Events. Bei einem Treffer genügt der Spielername und **Beitreten**. Der Moderator kann selbst beitreten. Die Demos benötigen mindestens zwei Spieler.
5. Die Regie wählt das Punktesystem, dreht das Rad und erklärt nach der Enthüllung die Regeln. Über **Countdown starten** beginnt die Taktikpause. Die Spieler öffnen **Spiel starten** für das Training. Nach Ablauf startet die Regie das Match, trägt den Sieger ein und kündigt die nächste Runde an.

**Signaljagd** ist ein Team-Reaktionsspiel, **Codeknacker** ein Rennen um Zahlenfolgen. Beide enthalten eigene Cover und laufen unter allen drei Betriebssystemen. Der Controller führt ihre LAN-Arena. Bei importierten Spielen betreibt der Moderator den Spielserver selbst und gibt den Teilnehmern die Adresse. Das Event speichert nach jeder Änderung seinen Stand. Nach einem Neustart öffnet **Controller starten** das laufende Event wieder.

## Spiele und Hosting

Die beiden freien Demos liegen mit Quellcode unter `demo/` und sind in allen Clients enthalten. Erst beim Anlegen eines Events erzeugt der Controller frische Schlüssel und verschlüsselte Pakete. Dieses Beispiel verrät durch seinen öffentlichen Quellcode den möglichen Spielepool. Private Sammlungen und deren Schlüssel gehören ausschließlich auf den Controller. Ein vorbereiteter Abend funktioniert ohne Internet.

Für ein natives Testspiel lädt dieses Rezept die unveränderte portable Windows-Ausgabe von **Teeworlds 0.7.5** aus dem [offiziellen Release](https://github.com/teeworlds/teeworlds/releases/tag/0.7.5), prüft SHA-256 und bewahrt die mitgelieferten Lizenzen. Die ZIP-Datei bleibt beim Projekt gehostet. Windows und Linux/Proton nutzen identische verschlüsselte Blöcke.

```sh
python3 examples/teeworlds.py teeworlds-demo
./wheel-of-zocken -event ./tee-event -import teeworlds-demo/collection.json
./wheel-of-zocken -event ./tee-event -controller
```

Der Import ersetzt die Sammlung einer neuen Lobby vor dem ersten Beitritt. Für ein weiteres Event wähle einen neuen Ordner mit `-event`. Die Teeworlds-Vorlage richtet sich an x86-64-Windows und -Linux. Die integrierten Demos funktionieren auch auf macOS und ARM.

### Eigene Sammlung

Eine Sammlung ist ein JSON-Array. Pfade sind relativ zur JSON-Datei. Ein vollständiges Beispiel erzeugt das Teeworlds-Rezept. Pro Spiel sind Alias, Name, sichtbare Hardwareanforderungen, Regeln, Cover (PNG/JPEG/WebP bis 2 MiB), Anzahl der Teams sowie minimale und maximale Spielerzahl je Team erforderlich.

```json
[{
  "Alias": "silver-fox",
  "Name": "Mein LAN-Spiel",
  "Requirements": "8 GB RAM · x86-64 · 4 GB Speicher",
  "Rules": "Zwei Teams spielen Capture the Flag.",
  "Cover": "cover.png",
  "Teams": 2, "MinPerTeam": 1, "MaxPerTeam": 8,
  "Common": "shared",
  "Platforms": {
    "windows": {"Directory": "win64", "Entry": "game.exe"},
    "linux": {"Directory": "linux64", "Entry": "game"},
    "darwin": {"Directory": "macos", "Entry": "Game.app/Contents/MacOS/Game"}
  }
}]
```

`Common` ist optional und wird einmal gepackt. Jede Plattform kann einen eigenen Ordner ergänzen. Gemeinsame und plattformspezifische Dateien benötigen unterschiedliche relative Pfade. `Entry` bezeichnet eine reguläre Datei im zusammengesetzten Verzeichnis. Verwende portable Spiele mit ihren Laufzeitbibliotheken. Der Import unterstützt reguläre Dateien und Verzeichnisse. Symlinks müssen vorab aufgelöst werden. Einträge unter `web` mit `Runner: "web"` können alle Betriebssysteme verwenden.

Für Proton kann die EXE samt Daten in `Common` liegen. Unter `linux` genügt dann `{"Entry":"game.exe","Runner":"proton"}`. Der Client sucht nach einem bereits vorhandenen Steam-Proton unter `~/.steam/steam/steamapps/common/Proton*/proton`. Alternative Installationen lassen sich über `WOZ_PROTON` und `STEAM_COMPAT_CLIENT_INSTALL_PATH` auswählen. Auf NixOS nutzt der Client das vorhandene `steam-run`. Hier muss der Spielcache in einem für diese Umgebung sichtbaren Verzeichnis liegen, etwa unter dem Benutzerordner. Die Kompatibilität hängt vom Spiel und der vorhandenen Proton-Version ab.

### Externer Speicher und Peer-Verteilung

```sh
./wheel-of-zocken -event ./abend-01 -storage /pfad/zur/freigabe/blocks -import sammlung.json
./wheel-of-zocken -event ./abend-01 -storage /pfad/zur/freigabe/blocks -controller
```

Nur der Controller braucht Zugriff auf die zentrale Freigabe. Halte den Eventordner mit Schlüsseln, Identitäten und Metadaten privat. Der Import komprimiert jede Ebene als ZIP, teilt sie in 2-MiB-Blöcke und verschlüsselt jeden Block mit AES-256-GCM und eigener Nonce. SHA-256 identifiziert den verschlüsselten Inhalt. Vor der Enthüllung können Clients bereits passende Blöcke beziehen und weiterverteilen. Sie fragen bekannte Peers in zufälliger Reihenfolge und greifen bei Ausfall auf den Controller zurück. Verifizierte Blöcke bleiben nach einem Neustart erhalten. Der Client setzt die Ebenen nach der Freigabe in einem temporären Verzeichnis zusammen und schaltet das fertig entpackte Spiel atomar frei.

Alle Installationen und Proton-Präfixe liegen im Benutzerverzeichnis. Der Client ruft weder Windows Installer noch einen Paketmanager auf. Mit `-cache` lässt sich ein anderes beschreibbares Laufwerk wählen. **Spielarchiv** zeigt vor der Enthüllung für jeden Alias den lokalen Hardwarecheck sowie Prozent, geladene und gesamte Datenmenge. Die Zusammenfassung zählt passende, inkompatible und offene Spiele. CPU, installierter RAM und erkannte Grafikkarten einschließlich verfügbarem dedizierten VRAM bleiben auf dem jeweiligen Rechner. Fehlende Messwerte und manuell zu prüfende Treiberanforderungen erscheinen als **Manuell prüfen**. Ein bekanntes unterschrittenes Minimum oder ein fehlendes Plattformpaket ergibt **Nicht erfüllt**.

Ergänze die Quellenadresse des Herstellers als optionales Feld `SourceURL` (HTTPS). Der Link wird erst nach der Enthüllung angezeigt. Unter `Minimum` stehen die strukturierten Angaben pro Paketschlüssel (`windows`, `linux`, `darwin` oder `web`). Beispielsweise beschreibt `"Minimum": {"windows": {"Arch": "amd64", "RAMMiB": 8192, "CPUMHz": 2400, "GPUModels": ["NVIDIA GeForce GTX 1060"], "VRAMMiB": 6144}}` eine Windows-Vorgabe. Für die Modelllisten `CPUModels` und `GPUModels` lassen sich mehrere bestätigte Alternativen angeben. Bei unbekannter Modellgleichwertigkeit bleibt die Bewertung offen. GPU-Modell und VRAM müssen auf derselben Grafikkarte passen. `GPUReview` ergänzt einen manuell zu prüfenden Grafikpunkt. `CPUAny` und `GPUAny` sind für Spiele ohne spezifische Modellanforderung vorgesehen. Ältere Freitext-Rezepte funktionieren weiter und erhalten eine offene Bewertung.

Das Teeworlds-Rezept übernimmt 1.400 MHz und 512 MB RAM aus den [Herstellerangaben](https://store.steampowered.com/app/380840/Teeworlds/). Der Hersteller nennt kein GPU-Modell. Die OpenGL-Prüfung bleibt offen. Der Hardwarecheck bewertet die angegebenen Komponenten.

### Netzwerk

Für ein vertrauenswürdiges lokales Netz. Die Eventverbindung nutzt HTTP. Teilnehmer desselben Netzes mit Zugriff auf den Netzwerkverkehr können freigegebene Schlüssel und Sitzungsdaten mitlesen. Moderatoraktionen sind ausschließlich über die Loopback-Oberfläche erreichbar. Jeder Spielstart benötigt einen lokalen Klick.

* DNS-SD über mDNS kündigt `_woz._tcp.local.` auf UDP 5353 an. Der Client enthält den Resolver. Ein separater Bonjour- oder Avahi-Dienst ist nicht erforderlich.
* Bei blockiertem Multicast versucht der Client zusätzlich IPv4-Broadcast. Die LAN-Adresse der Regie kann immer manuell eingegeben werden.
* Controller und Bühne verwenden TCP 47831. Der Broadcast-Fallback nutzt UDP 47831. Peer-Downloads verwenden TCP 47832 oder einen freien Port. Die Computer müssen im lokalen Netz miteinander kommunizieren dürfen. Bei gesperrten eingehenden Peer-Verbindungen lädt der Client vom Controller.
* Die lokale Bedienoberfläche bindet an einen freien Loopback-Port. `-local 127.0.0.1:8080` setzt einen festen Port. `-no-browser` gibt die URL im Terminal aus.

## Entwicklung

```sh
go test -race ./...
go vet ./...
go run . -controller
```

GitHub Actions testet auf Windows, macOS und Linux und baut portable ZIPs für x64 und ARM64. Nach dem Merge liegen die sechs Downloads als Snapshot-Artefakte mit kurzem Git-Hash im zugehörigen Workflow-Lauf auf main. Dateiname und `-version` verwenden denselben kurzen Hash. Die CI-Konfiguration liegt unter `.github/workflows/ci.yml`. Zum lokalen Paketbau unter Linux/macOS dient z. B. `scripts/package.sh windows amd64`.

Der Anwendungscode und die integrierten Demos stehen unter der MIT-Lizenz. Für separat heruntergeladene Spiele gelten die mitgelieferten Projektlizenzen.
