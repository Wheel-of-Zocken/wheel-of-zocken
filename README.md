# Wheel of Zocken

Ein portabler LAN-Party-Controller mit Glücksrad, verschlüsseltem Spielarchiv, Team-Auslosung und eigener Beameransicht. **fun & games** – das farbenfrohe Disco-Club-Design begleitet euch von der Lobby bis zur Siegerehrung. Die App startet in einem eigenen Desktopfenster. Der lokale Client übernimmt Discovery, Downloads, Entpacken und Spielstart.

## In fünf Minuten zur ersten Runde

1. Öffne angemeldet den jüngsten erfolgreichen [Build auf main](https://github.com/Wheel-of-Zocken/wheel-of-zocken/actions/workflows/ci.yml?query=branch%3Amain+event%3Apush), lade unter **Artifacts** den passenden Snapshot herunter und entpacke das enthaltene Client-ZIP auf jeden Rechner. Wähle **windows**, **darwin** (macOS) oder **linux** und **amd64** (Intel/AMD x64) oder **arm64** (z. B. Apple Silicon).
2. Entpacke es in deinen Benutzerordner. Öffne unter Windows die EXE, unter macOS die App, unter Linux die ausführbare Datei. Die Builds sind nicht mit einem kommerziellen Herausgeberzertifikat signiert. Bei zentral verwalteten Geräten gelten die lokalen Ausführungsrichtlinien.
3. Eine Person klickt **Controller starten**. In der privaten **Regie** wählt sie eine eigene PC-Sammlung oder die nativen Beispielspiele. **Sammlung vorbereiten** packt die Dateien vor dem ersten Beitritt. Unter **Live → Beamer öffnen** lässt sich das Bühnenfenster auf einen zweiten Bildschirm ziehen. Dort erscheinen nur öffentlich freigegebene Informationen.
4. Alle Spieler starten ihren eigenen Client. Er sucht im Hintergrund nach LAN-Events. Bei einem Treffer genügt der Spielername und **Beitreten**. Der Moderator kann selbst beitreten. Die Demos benötigen mindestens zwei Spieler.
5. Die Regie wählt das Punktesystem, dreht das Rad und erklärt nach der Enthüllung die Regeln. Über **Countdown starten** beginnt die Taktikpause. Die Spieler öffnen **Spiel starten** für das Training. Nach Ablauf startet die Regie das Match, trägt den Sieger ein und kündigt die nächste Runde an.

### Desktop und Beamer

Das Hauptfenster verwendet WebView2 unter Windows, WebKit unter macOS und WebKitGTK 4.1 unter Linux. Wenn die benötigte Laufzeit fehlt, öffnet der Client den Standardbrowser. Die App installiert keine Systempakete. Mit `-browser` öffnest du die Browseransicht direkt. Mit `-no-browser` läuft der Client ohne Fenster.

**Beamer öffnen** zeigt die öffentliche Ansicht in einem eigenen Fenster. Du kannst es unabhängig von der Regie verschieben, maximieren, schließen und erneut öffnen. Wenn du das Hauptfenster schließt, enden auch der lokale Controller, das Beamerfenster und die Übertragungen. Im Browsermodus verwendest du dazu **Client beenden**.

### Bibliothek auf deinem PC

Öffne **Bibliothek** oben im Fenster, auch ohne LAN-Verbindung. Nach der Enthüllung und dem Download findest du das Spiel dort und unter **Spielarchiv → Spiel verwalten**. Bereits installierte Spiele aus älteren Versionen werden beim nächsten Kontakt mit dem zugehörigen Event zugeordnet. Native Spiele kannst du anschließend auch offline starten. Die Browserdemos benötigen das laufende Event.

* **Speicherort ändern** verschiebt alle Spiele oder den Download-Cache unabhängig voneinander. Wähle einen Zielordner oder gib seinen vollständigen Pfad ein. Der Client erstellt darin `WoZ-Spiele` bzw. `WoZ-Downloads`. Schließe vorher alle Spiele und lasse beide Laufwerke verbunden. Die Quelle bleibt erhalten, bis die Kopien geprüft und die neuen Einstellungen gespeichert sind. Der Cache enthält auch die Syncthing-Transferordner. Geräteidentität, private Bibliotheksdaten und das zentrale Archiv der Regie bleiben an ihrem bisherigen Ort.
* **Ordner öffnen** zeigt das Spiel im Dateimanager. Unter **Startbefehl** ergänzt z. B. `%command% -windowed` den Standardstart inklusive Proton. Du kannst auch einen eigenen Programmaufruf wie `"D:\Meine Spiele\Launcher.exe" -play` hinterlegen. Der Client startet das Programm ohne Shell. **Zurücksetzen** stellt den Standard wieder her. Startbefehle gelten nur lokal für diese Installation.
* **Dateien prüfen** vergleicht die Originaldateien per SHA-256 mit dem authentifizierten Archiv. **Reparieren** ersetzt fehlende oder veränderte Originaldateien, auch selbst bearbeitete Konfigurationen. Sichere solche Änderungen vorher. Zusätzliche Dateien bleiben erhalten. Bei beschädigtem Cache benötigt der Client einen verbundenen Teilnehmer oder Controller mit den passenden Blöcken.

Halte das Clientprofil privat. Es enthält die Startbefehle und die zum Prüfen und Reparieren bereits enthüllter Spiele benötigten Paketinformationen einschließlich der Schlüssel. Das Beamerfenster zeigt keine lokalen Bibliotheksdaten.

### Vor der Party über das Internet laden

1. Der Spieler öffnet **Internet-Vorabladen → Eigenen Gerätecode anzeigen** und schickt den Code privat an die Moderation. Das geht bereits vor dem LAN-Beitritt.
2. Nach **Sammlung vorbereiten** öffnet die Moderation **Regie → Internet-Vorabladen**, fügt den Gerätecode ein und klickt auf **Einladung für diesen Gerätecode erstellen**. Sie schickt die Einladung zurück.
3. Der Spieler fügt die Einladung unter **Internet-Vorabladen** ein und klickt auf **Einladung annehmen**. Dort stehen der lokale Fortschritt und die Pausentaste. Beide Clients müssen zeitweise gleichzeitig laufen. Kopplung und heruntergeladene Blöcke bleiben nach dem Beenden erhalten.
4. Am Veranstaltungsort tritt der Spieler normal bei. Der Client prüft die vorab geladenen Blöcke per SHA-256 und holt fehlende oder beschädigte Blöcke im LAN. Der Schlüssel kommt bei der Enthüllung.

Der Client enthält die Go-Bibliothek von [Syncthing 2.2.0](https://github.com/syncthing/syncthing/tree/v2.2.0) und steuert sie direkt im eigenen Prozess. LAN und Internet verwenden das Block Exchange Protocol. Beim LAN-Beitritt vermittelt die Regie die Geräte-IDs und lokalen Adressen der Teilnehmer automatisch. Für die LAN-Verteilung verwenden alle Teilnehmer den neuen Client. Bestehende Gerätecodes, Einladungen und verschlüsselte Downloads bleiben verwendbar. Die Geräte verwenden ein eigenes Syncthing-Profil und tauschen verschlüsselte Archivblöcke über eine direkte Verbindung oder über ein [Syncthing-Relay](https://docs.syncthing.net/users/relaying.html) aus. Dafür ist kein eigener Internetserver erforderlich. Wegen eines Fehlers beim Beenden von Syncthing 2.2.0 ist STUN vorerst deaktiviert. Automatische Portfreigaben bleiben aktiv. Hinter manchen Routern kommt dadurch häufiger ein Relay zum Einsatz. Die Controller- und Beamerports bleiben im LAN. Jede Einladung gilt für den vorbereiteten Stand der Sammlung und enthält gemeinsame sowie passende plattformspezifische Daten. Nach einer Änderung der Sammlung erstellt die Moderation eine neue Einladung.

### Während des Events

Unter **Live** kann die Regie den Countdown pausieren, fortsetzen, mit neuer Dauer starten, abbrechen oder überspringen. Ein laufendes Match lässt sich neu starten oder ohne Wertung abbrechen. **Ergebnis zurücknehmen** zieht die ursprünglich vergebenen Siegpunkte bei den damaligen Empfängern ab. Anschließend kann die Regie das Ergebnis neu erfassen. Native Spielserver bedient sie separat im jeweiligen Spiel oder auf dessen Host. Die Controlleraktionen steuern den Eventablauf und die eingebauten Testarenen.

Unter **Spieler & Punkte** lassen sich Namen, Gesamtpunkte, Teamzugehörigkeit und Ersatzbank ändern. Die **Regie** verwaltet Rundennummer, Wertung, individuellen Rundenwert, Nachmeldungen, Spielauswahl, Wiederholungen, Regeln, Teamgrößen, Neuverlosung und Serveradresse. Aktive Teams müssen beim Matchstart das festgelegte Format erfüllen. Eine abgebrochene Runde vergibt keine Punkte. Bereits enthüllte Spiele können erneut gewählt werden. Der Eventstand bleibt bei einem Neustart erhalten.

## Spiele und Hosting

Eine neue Lobby beginnt mit einem leeren Archiv. Im Controller stehen drei Wege zur Auswahl.

* **Eigene portable PC-Spiele** liest die Sammlungs-JSON direkt auf dem Moderatorrechner. Der Controller komprimiert und verschlüsselt die angegebenen Ordner. Alternativ funktioniert der CLI-Import weiter.
* **Teeworlds & Lix** lädt die originalen Windows-x64-ZIPs einmalig vom jeweiligen Projekt, prüft die fest hinterlegte SHA-256-Prüfsumme und packt die Spiele samt Lizenzdateien. Auf Windows startet der Spieler die entpackte EXE direkt. Linux kann dieselben Blöcke mit vorhandenem Steam-Proton verwenden. Für macOS oder eine native Linux-Version hinterlegt die eigene Sammlung ein passendes Paket. [Teeworlds 0.7.5](https://github.com/teeworlds/teeworlds/releases/tag/0.7.5) · [Lix 0.10.36](https://github.com/SimonN/LixD/releases/tag/v0.10.36)
* **Offline-Funktionstest** packt die beiden mitgelieferten Browserspiele Signaljagd und Codeknacker aus `demo/`. Damit lässt sich der Ablauf auch ohne Internet und Originalarchive testen.

Der Controller speichert die verschlüsselten Blöcke unter `event/blocks` oder auf der mit `-storage` gewählten Freigabe. Spieler laden diese Blöcke im Voraus vom Controller oder von Peers. Nach der Enthüllung entschlüsselt und entpackt der Client das Spiel. Ein Klick startet die konfigurierte Datei. Für einen neuen Abend wähle ein neues Verzeichnis mit `-event`.

### Eigene Sammlung

Eine Sammlung ist ein JSON-Array. Pfade sind relativ zur JSON-Datei. Pro Spiel sind Alias, Name, sichtbare Hardwareanforderungen, Regeln, Cover (PNG/JPEG/WebP bis 2 MiB), Anzahl der Teams sowie minimale und maximale Spielerzahl je Team erforderlich.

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

Nur der Controller braucht Zugriff auf die zentrale Freigabe. Halte den Eventordner mit Schlüsseln, Identitäten und Metadaten privat. Der Import komprimiert jede Ebene als ZIP, teilt sie in 2-MiB-Blöcke und verschlüsselt jeden Block mit AES-256-GCM und eigener Nonce. SHA-256 identifiziert den verschlüsselten Inhalt. Vor der Enthüllung können Clients bereits passende Blöcke beziehen und weiterverteilen. Der Controller und Teilnehmer mit passenden Blöcken dienen als Quellen. Verifizierte Blöcke bleiben nach einem Neustart erhalten. Der Client setzt die Ebenen nach der Freigabe in einem temporären Verzeichnis zusammen und schaltet das fertig entpackte Spiel atomar frei.

Standardmäßig liegen die Spiele und Proton-Präfixe im Benutzerverzeichnis. Der Client ruft weder Windows Installer noch einen Paketmanager auf. Mit `-cache` wählst du das Clientprofil einschließlich Geräteidentität und Bibliothekseinstellungen. **Spielarchiv** zeigt vor der Enthüllung für jeden Alias den lokalen Hardwarecheck sowie Prozent, geladene und gesamte Datenmenge. Die Zusammenfassung zählt passende, inkompatible und offene Spiele. CPU, installierter RAM und erkannte Grafikkarten einschließlich verfügbarem dedizierten VRAM bleiben auf dem jeweiligen Rechner. Fehlende Messwerte und manuell zu prüfende Treiberanforderungen erscheinen als **Manuell prüfen**. Ein bekanntes unterschrittenes Minimum oder ein fehlendes Plattformpaket ergibt **Nicht erfüllt**.

Ergänze die Quellenadresse des Herstellers als optionales Feld `SourceURL` (HTTPS). Der Link wird erst nach der Enthüllung angezeigt. Unter `Minimum` stehen die strukturierten Angaben pro Paketschlüssel (`windows`, `linux`, `darwin` oder `web`). Beispielsweise beschreibt `"Minimum": {"windows": {"Arch": "amd64", "RAMMiB": 8192, "CPUMHz": 2400, "GPUModels": ["NVIDIA GeForce GTX 1060"], "VRAMMiB": 6144}}` eine Windows-Vorgabe. Für die Modelllisten `CPUModels` und `GPUModels` lassen sich mehrere bestätigte Alternativen angeben. Bei unbekannter Modellgleichwertigkeit bleibt die Bewertung offen. GPU-Modell und VRAM müssen auf derselben Grafikkarte passen. `GPUReview` ergänzt einen manuell zu prüfenden Grafikpunkt. `CPUAny` und `GPUAny` sind für Spiele ohne spezifische Modellanforderung vorgesehen. Ältere Freitext-Rezepte funktionieren weiter und erhalten eine offene Bewertung.

Das Teeworlds-Rezept übernimmt 1.400 MHz und 512 MB RAM aus den [Herstellerangaben](https://store.steampowered.com/app/380840/Teeworlds/). Der Hersteller nennt kein GPU-Modell. Die OpenGL-Prüfung bleibt offen. Der Hardwarecheck bewertet die angegebenen Komponenten.

### Netzwerk

Für ein vertrauenswürdiges lokales Netz. Die Eventverbindung nutzt HTTP. Teilnehmer desselben Netzes mit Zugriff auf den Netzwerkverkehr können freigegebene Schlüssel und Sitzungsdaten mitlesen. Moderatoraktionen sind ausschließlich über die Loopback-Oberfläche erreichbar. Jeder Spielstart benötigt einen lokalen Klick.

* DNS-SD über mDNS kündigt `_woz._tcp.local.` auf UDP 5353 an. Der Client enthält den Resolver. Ein separater Bonjour- oder Avahi-Dienst ist nicht erforderlich.
* Bei blockiertem Multicast versucht der Client zusätzlich IPv4-Broadcast. Die LAN-Adresse der Regie kann immer manuell eingegeben werden.
* Controller und Bühne verwenden TCP 47831. Der Broadcast-Fallback nutzt UDP 47831. Der Client meldet seinen freien TCP-Port für Peer-Downloads beim Controller an. Die Computer müssen im lokalen Netz miteinander kommunizieren dürfen. Bei gesperrten eingehenden Peer-Verbindungen lädt der Client vom Controller.
* Die lokale Bedienoberfläche bindet an einen freien Loopback-Port. `-local 127.0.0.1:8080` setzt einen festen Port. `-no-browser` gibt die URL im Terminal aus.

## Entwicklung

```sh
go test -tags noassets -race ./...
go vet -tags noassets ./...
go run -tags noassets . -controller
```

GitHub Actions testet auf Windows, macOS und Linux und baut portable ZIPs für x64 und ARM64. Nach dem Merge liegen die sechs Downloads als Snapshot-Artefakte mit kurzem Git-Hash im zugehörigen Workflow-Lauf auf main. Dateiname und `-version` verwenden denselben kurzen Hash. Die CI-Konfiguration liegt unter `.github/workflows/ci.yml`. Zum lokalen Paketbau unter Linux/macOS dient z. B. `scripts/package.sh windows amd64`. Die macOS-Pakete werden auf macOS mit CGO und dem Apple SDK gebaut und lokal signiert (Ad-hoc-Signatur).

Der Anwendungscode und die integrierten Demos stehen unter der MIT-Lizenz. Für separat heruntergeladene Spiele gelten die mitgelieferten Projektlizenzen.
