# Zockrad

Zocken trifft Glücksrad. **fun & games** für eure LAN-Party. Bestehende Profile, Spielarchive und Einladungen bleiben verwendbar.

Ein portabler LAN-Party-Controller mit Glücksrad, verschlüsseltem Spielarchiv, Team-Auslosung und eigener Beameransicht. **fun & games** – das farbenfrohe Disco-Club-Design begleitet euch von der Lobby bis zur Siegerehrung. Die App startet in einem eigenen Desktopfenster. Der lokale Client übernimmt Discovery, Downloads, Entpacken und Spielstart.

## In fünf Minuten zur ersten Runde

1. Lade das passende ZIP auf der [Downloadseite](https://zockrad.github.io/Zockrad/) oder unter [GitHub Releases](https://github.com/Zockrad/Zockrad/releases) herunter. Wähle **windows**, **darwin** (macOS) oder **linux** und **amd64** (Intel/AMD x64) oder **arm64** (z. B. Apple Silicon).
2. Entpacke es in deinen Benutzerordner. Öffne unter Windows die EXE, unter macOS die App, unter Linux die ausführbare Datei. Die Builds sind nicht mit einem kommerziellen Herausgeberzertifikat signiert. Bei zentral verwalteten Geräten gelten die lokalen Ausführungsrichtlinien.
3. Eine Person klickt **Controller starten**. Unter **Regie → Event-Auswahl öffnen → Spiel hinzufügen** packt sie eigene Spiele oder die nativen Beispiele. Danach die gewünschten Karten über **+ Hinzufügen** ins Event aufnehmen. Die Auswahl wird beim ersten Beitritt gesperrt. Unter **Live → Beamer öffnen** lässt sich das Bühnenfenster auf einen zweiten Bildschirm ziehen. Dort erscheinen nur öffentlich freigegebene Informationen.
4. Alle Spieler starten ihren eigenen Client. Er sucht im Hintergrund nach LAN-Events. Bei einem Treffer genügt der Spielername und **Beitreten**. Der Moderator kann selbst beitreten. Die Demos benötigen mindestens zwei Spieler.
5. Die Regie wählt das Punktesystem, dreht das Rad und erklärt nach der Enthüllung die Regeln. Über **Countdown starten** beginnt die Taktikpause. Die Spieler öffnen **Spiel starten** für das Training. Nach Ablauf startet die Regie das Match, trägt den Sieger ein und kündigt die nächste Runde an.

### Desktop und Beamer

Das Hauptfenster verwendet WebView2 unter Windows, WebKit unter macOS und WebKitGTK 4.1 unter Linux. Wenn die benötigte Laufzeit fehlt, öffnet der Client den Standardbrowser. Die App installiert keine Systempakete. Mit `-browser` öffnest du die Browseransicht direkt. Mit `-no-browser` läuft der Client ohne Fenster.

**Beamer öffnen** zeigt die öffentliche Ansicht in einem eigenen Fenster. Du kannst es unabhängig von der Regie verschieben, maximieren, schließen und erneut öffnen. Beim Schließen des Hauptfensters laufen die Regie, das Beamerfenster und die Übertragungen weiter. Wähle am Symbol von Zockrad im Infobereich oder in der macOS-Menüleiste **Öffnen** oder **Beenden**. Unter Linux ohne unterstützten Infobereich (StatusNotifier) beendet das Schließen des Hauptfensters die App. Im Browser- und Terminalmodus beendest du sie im Terminal mit Strg+C.

### Bibliothek auf deinem PC

Mit **Event** und **Bibliothek** in der Kopfzeile wechselst du zwischen der LAN-Party und deiner Spielesammlung. Unter **Bibliothek → Spiele → Alle Spiele** erscheinen auch die verdeckten Titel des aktuellen Events. Du siehst Alias und Downloadfortschritt. Ein Klick auf eine Fragezeichenkarte zeigt die Systemanforderungen im Spielarchiv. Titel und Cover werden erst bei der Enthüllung sichtbar.

Die Bibliothek kannst du auch ohne LAN-Verbindung öffnen. Nach der Enthüllung und dem Download findest du das Spiel dort und unter **Spielarchiv → Spiel verwalten**. Bereits installierte Spiele aus älteren Versionen werden beim nächsten Kontakt mit dem zugehörigen Event zugeordnet. Native Spiele kannst du anschließend auch offline starten. Die Browserdemos benötigen das laufende Event.

* Durchsuche die Bibliothek, markiere Favoriten oder filtere nach installierten Spielen. Cover und Poster bleiben nach der Enthüllung offline verfügbar. **Eigenes Poster** ändert das Bild nur auf diesem PC. Die Spielzeit entspricht der Laufzeit des gestarteten Prozesses. Bei separaten Launchern kann sie abweichen.
* **Speicherort ändern** verschiebt alle Spiele oder den Download-Cache unabhängig voneinander. Wähle einen Zielordner oder gib seinen vollständigen Pfad ein. Der Client erstellt darin `Zockrad-Spiele` bzw. `Zockrad-Downloads`. Schließe vorher alle Spiele und lasse beide Laufwerke verbunden. Die Quelle bleibt erhalten, bis die Kopien geprüft und die neuen Einstellungen gespeichert sind. Der Cache enthält auch die Syncthing-Transferordner. Geräteidentität, private Bibliotheksdaten und das zentrale Archiv der Regie bleiben an ihrem bisherigen Ort.
* **Ordner öffnen** zeigt das Spiel im Dateimanager. Unter **Startbefehl** ergänzt z. B. `%command% -windowed` den Standardstart inklusive Proton. Du kannst auch einen eigenen Programmaufruf wie `"D:\Meine Spiele\Launcher.exe" -play` hinterlegen. Der Client startet das Programm ohne Shell. **Zurücksetzen** stellt den Standard wieder her. Startbefehle gelten nur lokal für diese Installation.
* **Dateien prüfen** vergleicht die Originaldateien per SHA-256 mit dem authentifizierten Archiv. **Reparieren** ersetzt fehlende oder veränderte Originaldateien, auch selbst bearbeitete Konfigurationen. Sichere solche Änderungen vorher. Zusätzliche Dateien bleiben erhalten. Bei beschädigtem Cache benötigt der Client einen verbundenen Teilnehmer oder Controller mit den passenden Blöcken.

Halte das Clientprofil privat. Es enthält die Startbefehle und die zum Prüfen und Reparieren bereits enthüllter Spiele benötigten Paketinformationen einschließlich der Schlüssel. Das Beamerfenster zeigt keine lokalen Bibliotheksdaten.

### Vor der Party über das Internet laden

1. Der Spieler öffnet **Spiele vorab laden → Eigenen Gerätecode anzeigen** und schickt den Code privat an die Moderation. Das geht bereits vor dem LAN-Beitritt.
2. Nach der Event-Auswahl öffnet die Moderation **Regie → Spiele vorab laden**, fügt den Gerätecode ein und klickt auf **Einladung für diesen Gerätecode erstellen**. Sie schickt die Einladung zurück.
3. Der Spieler fügt die Einladung unter **Spiele vorab laden** ein und klickt auf **Einladung annehmen**. Dort stehen der lokale Fortschritt und die Pausentaste. Beide Clients müssen zeitweise gleichzeitig laufen. Kopplung und heruntergeladene Blöcke bleiben nach dem Beenden erhalten.
4. Am Veranstaltungsort tritt der Spieler normal bei. Der Client prüft die vorab geladenen Blöcke per SHA-256 und holt fehlende oder beschädigte Blöcke im LAN. Der Schlüssel kommt bei der Enthüllung.

Der Client enthält die Go-Bibliothek von [Syncthing 2.2.0](https://github.com/syncthing/syncthing/tree/v2.2.0) und steuert sie direkt im eigenen Prozess. LAN und Internet verwenden das Block Exchange Protocol. Beim LAN-Beitritt vermittelt die Regie die Geräte-IDs und lokalen Adressen der Teilnehmer automatisch. Für die LAN-Verteilung verwenden alle Teilnehmer den neuen Client. Bestehende Gerätecodes, Einladungen und verschlüsselte Downloads bleiben verwendbar. Die Geräte verwenden ein eigenes Syncthing-Profil und tauschen verschlüsselte Archivblöcke über eine direkte Verbindung oder über ein [Syncthing-Relay](https://docs.syncthing.net/users/relaying.html) aus. Dafür ist kein eigener Internetserver erforderlich. Wegen eines Fehlers beim Beenden von Syncthing 2.2.0 ist STUN vorerst deaktiviert. Automatische Portfreigaben bleiben aktiv. Hinter manchen Routern kommt dadurch häufiger ein Relay zum Einsatz. Die Controller- und Beamerports bleiben im LAN. Jede Einladung gilt für den vorbereiteten Stand der Sammlung und enthält gemeinsame sowie passende plattformspezifische Daten. Nach einer Änderung der Sammlung erstellt die Moderation eine neue Einladung.

### NAS als Verteiler über LAN und Internet

Auf dem NAS genügt ein normales [Syncthing](https://docs.syncthing.net/intro/getting-started.html). Getestet mit 2.2.0. Die NAS-Oberfläche bleibt privat. Du brauchst weder einen API-Schlüssel noch einen zusätzlichen Wheel-of-Zocken-Client auf dem NAS.

1. **NAS verbinden.** Kopiere in Syncthing unter **Aktionen → Eigene ID** die Geräte-ID. Öffne in der Regie **NAS als Verteiler → Syncthing verbinden**. Füge die ID ein und wähle das Betriebssystem der Spieler. Für die Party trägst du die im LAN erreichbare NAS-Adresse ein, z. B. `192.168.1.12` (TCP-Port 22000) oder `nas.local:22001`.
2. **Internet optional einschalten.** Aktiviere für Vorabdownloads **Internet**. Dann darf die LAN-Adresse leer bleiben. Lass am NAS globale Gerätesuche, [Relays](https://docs.syncthing.net/users/relaying.html) und die Geräteadresse `dynamic` aktiviert. Klicke **NAS verbinden**. Für ein rein lokales Event genügt die LAN-Adresse ohne Häkchen.
3. **Regie bestätigen.** Füge am NAS die angezeigte Geräte-ID der Regie als entferntes Gerät hinzu. Nimm das Ordnerangebot mit der passenden Ordner-ID an. Wähle je Freigabe einen eigenen leeren Ordner und [Nur empfangen](https://docs.syncthing.net/users/foldertypes.html). Syncthing verteilt die empfangenen Blöcke weiter. Die Spiele sind bereits verschlüsselt. Wiederhole die Ordnerfreigabe für jede benötigte Spielerplattform. Warte, bis Syncthing den Ordner als aktuell meldet.
4. **Spieler zulassen.** Jeder Spieler schickt dir unter **Spiele vorab laden → Eigenen Gerätecode anzeigen** seinen Code. Bei `woz1/linux/GERÄTE-ID` ist der letzte Teil die Syncthing-ID. Füge diese auf dem NAS als Gerät hinzu und teile nur den passenden Ordner. Alternativ kann ein vertrauenswürdiger Controller als [Verteiler (Introducer)](https://docs.syncthing.net/users/introducer.html) auf dem NAS die bereits mit ihm gekoppelten Geräte für gemeinsame Ordner automatisch bekannt machen.
5. **Vorab laden.** Sende den zugelassenen Spielern über **Einladung kopieren** die NAS-Einladung für ihr System. Sie fügen sie unter **Spiele vorab laden → Einladung annehmen** ein. Der Controller darf nach vollständiger Übertragung auf das NAS ausgeschaltet bleiben. Im LAN vermittelt die laufende Regie beim Beitritt die eingetragene NAS-Adresse automatisch.

**Keine Verbindung?** Kontrolliere Geräte-ID, beidseitige Freigabe, Plattform und globale Suche. Falls die Suche verzögert ist, kannst du unter **Erweitert** die aktuelle vollständige öffentliche Relay-Adresse des NAS (`relay://…/?id=…`) einfügen, die Freigabe erneut speichern und den neuen Code schicken. Direkte Verbindungen und Relays verwenden dieselbe Syncthing-Geräteidentität. Bei aktivierter Internetsuche werden unter anderem Geräte-ID und Netzwerkadressen an die Suchdienste übermittelt.

**Nach Änderungen** bleibt der bisherige Stand separat verfügbar. Erstelle für die neue Auswahl eine neue Freigabe. **Internet pausieren** gilt für alle Internetübertragungen dieses Clients. Lokale Verbindungen bleiben möglich. **Regie trennen** beendet die Kopplung der Regie für diesen Ordner. Entferne nicht mehr gewünschte Spielerfreigaben auch auf dem NAS. Bereits übertragene Dateien bleiben auf den Geräten.

### Virtuelles LAN für Gäste

Die Option **Virtuelles LAN** ist für Freunde gedacht, die von außerhalb mitspielen. Für eine normale Party im selben Netz und alle Syncthing-Downloads kann sie ausgeschaltet bleiben.

1. **Vorab laden.** Remote-Spieler laden die verschlüsselten Pakete über die Regie oder das NAS. Der Client schließt das virtuelle IPv4-Netz von Syncthing aus. Bei einem Beitritt über die virtuelle IP ist für fehlende Dateien eine eigene Syncthing-Freigabe erforderlich.
2. **Regie.** Starte den Controller, öffne **Virtuelles LAN → Privates LAN erstellen** und bestätige den Netzwerkhelfer. Nur dieser Helfer benötigt erhöhte Rechte. Er läuft für die Sitzung und enthält [EasyTier 2.6.4](https://github.com/EasyTier/EasyTier/tree/v2.6.4). Unter Linux werden TUN, iproute2 und für die grafische Freigabe pkexec mit einem laufenden Polkit-Agenten benötigt.
3. **Einladen.** Trage für jedes Gerät einen Namen und eine Gültigkeit ein und sende den persönlichen Code privat. Die Regie versucht mit aktivierter Option eine zeitlich begrenzte UDP-Freigabe über den Router. Wenn keine erreichbare Adresse gemeldet wird, kannst du unter **Eigene Internetadresse der Regie** einen erreichbaren Endpunkt angeben. Der Standardport ist 11010. Bei gesperrten eingehenden Verbindungen oder Carrier-Grade NAT ist eine Verbindung aus dem Internet ohne erreichbaren Einstiegspunkt nicht garantiert. Gib die Weboberfläche und Port 47831 nicht im Internet frei.
4. **Schon im Event?** Die Regie klickt unter **Person einladen** auf den Spielernamen. Auf dem eingeladenen Rechner erscheint **Event-LAN beitreten**. Ein Klick und die Freigabe des Betriebssystems genügen. Die Einladung ist für dieses Gerät verschlüsselt. Die erste Anmeldung am Event sollte in einem vertrauenswürdigen Netzwerk stattfinden.
5. **Gäste über das Internet.** Öffne **Virtuelles LAN**, füge den Code ein und bestätige den Netzwerkhelfer. Sobald die Regie erreichbar ist, öffnet sich die Namenseingabe mit vorausgefüllter Controller-Adresse. **Zum Event** öffnet sie bei Bedarf erneut. Gib deinen Spielernamen ein und tritt bei. Wenn ein getrennter Rechner den Matchserver betreibt, braucht er ebenfalls Zugang zum virtuellen LAN.
6. **Spielen.** Starte das Spiel nach dem Verbindungsaufbau. Linux und macOS leiten den begrenzten IPv4-Broadcast (255.255.255.255) für diese Sitzung zum Spieladapter. Windows nutzt die [UDP-Weiterleitung von EasyTier](https://github.com/EasyTier/EasyTier/releases/tag/v2.6.4). Spiele mit eigener Adapterwahl, anderen Suchprotokollen oder Onlinepflicht können weiterhin eine direkte Verbindung zur virtuellen IP oder eine Anmeldung erfordern. Lade nur vertrauenswürdige Personen ein. Auch andere lokale UDP-Broadcasts und freigegebene Dienste können im virtuellen Netz sichtbar sein.
7. **Verwalten.** Die Verbindungsliste zeigt den Pfad und für direkte Verbindungen Latenz, Paketverlust und übertragene Bytes. **Entziehen** widerruft eine Einladung. Unter **Netzwerkeinstellungen** kannst du LAN-Suche, MTU und Routenwahl anpassen und den Adapter neu einrichten. Ein Neuaufbau durch die Regie ersetzt die Netzwerkidentität und erfordert neue Einladungen. **LAN verlassen**, **Netzwerk schließen** oder das Beenden der App entfernt den lokalen Adapter und die zugehörige Route. Der nächste Start des Helfers benötigt erneut eine Freigabe.

### Während des Events

Unter **Live** kann die Regie den Countdown pausieren, fortsetzen, mit neuer Dauer starten, abbrechen oder überspringen. Ein laufendes Match lässt sich neu starten oder ohne Wertung abbrechen. **Ergebnis zurücknehmen** zieht die ursprünglich vergebenen Siegpunkte bei den damaligen Empfängern ab. Anschließend kann die Regie das Ergebnis neu erfassen. Den Prop-Hunt-Server startet die Regie unter **Matchserver**. Andere native Spielserver bedient sie separat im jeweiligen Spiel oder auf dessen Host. Die Controlleraktionen steuern den Eventablauf und die eingebauten Testarenen.

Neue Events starten mit **Steigende Punkte**. Jeder Spieler des Siegerteams bekommt in Runde 1 einen Punkt, in Runde 2 zwei Punkte und so weiter. Bei **1 Punkt pro Sieg** zählt jeder Sieg gleich. Die Rangliste zeigt, wie viele Punkte eine Person durch Siege in allen noch offenen Runden maximal gewinnen kann. Ein eigener Rundenwert ersetzt nur den Wert der aktuellen Runde. Bereits vergebene Punkte bleiben bei einem Wechsel der Wertung erhalten.

Unter **Spieler & Punkte** lassen sich Namen, Gesamtpunkte, Teamzugehörigkeit und Ersatzbank ändern. Die **Regie** verwaltet Rundennummer, Wertung, individuellen Rundenwert, Nachmeldungen, Spielauswahl, Wiederholungen, Regeln, Teamgrößen, Neuverlosung und Serveradresse. Aktive Teams müssen beim Matchstart das festgelegte Format erfüllen. Eine abgebrochene Runde vergibt keine Punkte. Bereits enthüllte Spiele können erneut gewählt werden. Der Eventstand bleibt bei einem Neustart erhalten.

## Spiele und Hosting

Die private Bibliothek der Regie darf mehr Spiele enthalten als die aktuelle Runde oder das Event. Nur ausgewählte Karten erscheinen unter ihrem Alias im Spielarchiv, am Rad und in neuen Downloads. Wiederholte Starts laden den Katalog aus `catalog.json` im Event-Verzeichnis. Halte dieses Verzeichnis mit Titeln und Schlüsseln privat. Gib auf dem NAS ausschließlich die von Syncthing angebotenen Ordner frei.

* **Portables PC-Spiel** packt einen vorhandenen Spielordner. Gib den Einstiegspunkt relativ zu diesem Ordner an, etwa `bin/game.exe`. Verwende für jedes Spiel einen eindeutigen Alias. Für mehrere Plattformen pro Spiel nutze die JSON-Datei.

* **Sammlungs-JSON** liest die Sammlungs-JSON direkt auf dem Moderatorrechner. Der Controller komprimiert und verschlüsselt die angegebenen Ordner. Alternativ funktioniert der CLI-Import weiter.
* **Teeworlds & Lix** lädt die originalen Windows-x64-ZIPs einmalig vom jeweiligen Projekt, prüft die fest hinterlegte SHA-256-Prüfsumme und packt die Spiele samt Lizenzdateien. Auf Windows startet der Spieler die entpackte EXE direkt. Linux verwendet dieselben Spielblöcke und lädt zusätzlich das Proton-Paket über Syncthing. Für macOS oder eine native Linux-Version hinterlegt die eigene Sammlung ein passendes Paket. [Teeworlds 0.7.5](https://github.com/teeworlds/teeworlds/releases/tag/0.7.5) · [Lix 0.10.36](https://github.com/SimonN/LixD/releases/tag/v0.10.36)
* **Signaljagd & Codeknacker** packt die beiden mitgelieferten Browserspiele Signaljagd und Codeknacker aus `demo/`. Damit lässt sich der Ablauf auch ohne Internet und Originalarchive testen.

Der Controller speichert die verschlüsselten Blöcke unter `event/blocks` oder auf der mit `-storage` gewählten Freigabe. Spieler laden diese Blöcke im Voraus vom Controller oder von Peers. Nach der Enthüllung entschlüsselt und entpackt der Client das Spiel. Ein Klick startet die konfigurierte Datei. Für einen neuen Abend wähle ein neues Verzeichnis mit `-event`.

### Counter-Strike: Source mit Prop Hunt

1. Öffne **Bibliothek → Spiel hinzufügen → Counter-Strike: Source · Prop Hunt**. Wähle einen vertrauenswürdigen, zur Weitergabe freigegebenen Spielordner mit `cstrike_win64.exe`, `srcds_win64.exe` und dem Unterordner `cstrike`. Gib Alias, Coverpfad und Teamgröße an. Die App packt den gesamten Ordner. Entferne vorher private Daten. Die Spielbinärdateien sind kein Bestandteil der App.
2. Beim Import braucht die Regie Internet. Der Controller prüft und speichert [Metamod:Source](https://mms.alliedmods.net/mmsdrop/1.12/), [SourceMod](https://www.sourcemod.net/downloads.php) und [Hide and Seek 1.6.0](https://github.com/blackdevil72/SM-Hide-and-Seek/releases/tag/1.6.0) für den separaten Matchserver. Windows x64 startet das Spiel direkt. Linux x64 erhält Proton, macOS ein eigenes [Wine-Paket](https://github.com/Gcenx/macOS_Wine_builds/releases/tag/11.0_1). Die Mac-Variante ist experimentell, auf Apple Silicon kann Rosetta erforderlich sein. Rechne für einen typischen Linux-Client mit mindestens 12 GB einschließlich Download-Cache und für die Regie mit weiteren 8 GB für den Server.
3. Nimm das Spiel in die Event-Auswahl auf und lass alle vorladen. Nach der Enthüllung wählt der Controller **Regie → Matchserver**, eine Karte und **Matchserver starten**. Beim ersten Start wird eine eigene Serverkopie angelegt. Der Controller zeigt die Adresse erst an, wenn Karte und Plugin geladen sind. UDP 27015 muss im lokalen oder virtuellen Netz erreichbar sein. Bei einem Portkonflikt zuerst laufende lokale Spiele beenden.
4. Über **Server beitreten** startet das Spiel mit der Controller-Adresse, über die der Client mit dem Event verbunden ist. Ist das Spiel bereits geöffnet, verwende im Spiel `connect <Controller-IP>:27015`. Team 1 wählt T und versteckt sich mit `/hide`, Team 2 wählt CT und wartet während der Versteckzeit. Teamwahl und Spieleridentität im Spiel sind unabhängig vom Eventnamen. Alle Spieler benötigen jeweils eine gültige Spielberechtigung.
5. Mit **Server beenden** wird der Server gestoppt. Danach kann die Regie mit einer anderen Karte starten. Beim Wechsel zur nächsten Runde oder Beenden der App wird der Server ebenfalls beendet. Die Matchuhr der App und die Runden des Spiels laufen unabhängig.

**Generalprobe und freies Spiel** — In der Regie sind die echten Titel und Cover immer sichtbar. Unter **Regie → Generalprobe & freies Spiel** oder direkt im Spielarchiv kannst du vor der Auslosung spielen, einen LAN-Server starten und ihm beitreten. Das verändert weder die öffentliche Anzeige noch die Wertung. Ein gestarteter Server ist im LAN sichtbar. Nach der Enthüllung können Teilnehmer über die Bibliothek auch ohne Controller spielen und selbst hosten. Bei älteren Events einmal mit der aktualisierten Regie verbinden, damit die Serverdateien im Cache landen. Erstelle alte Vorabfreigaben für Prop Hunt neu.

**CS:S nur einmal herunterladen** — Unter **Bibliothek → Event-Auswahl** beim vorhandenen Prop-Hunt-Spiel einen neuen Alias eintragen und **Teamwettkampf zur Bibliothek hinzufügen** wählen. Dann beide Kacheln ins Event aufnehmen. Beide Varianten verwenden dieselben verschlüsselten Spieldaten und dieselbe Laufzeitumgebung. Nur der Prop-Hunt-Server lädt die Plugins. Der Client entpackt getrennte Installationen für eigene Einstellungen und Spielstände. Plane zusätzlichen lokalen Speicher pro Variante ein.

Für den JSON-Import setze `"PropHunt": true` und `"Common"` auf den Spielordner. Die App setzt zwei Teams und die drei Plattformen automatisch. Alias, Name, Regeln, Anforderungen, Cover und Spielerzahl pro Team bleiben Teil des Rezepts.

### Eigene Sammlung

Für die breite Ansicht dient `Cover`. Optional ergänzt `"Poster": "poster.webp"` ein Hochformat im Verhältnis 2:3 (z. B. 600 × 900 Pixel). Für beide gilt dieselbe Größenbegrenzung.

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

`Common` ist optional. Verweisen mehrere Spiele in derselben Sammlung auf denselben Ordner unter `Common` oder `Directory`, packt und verschlüsselt die Regie ihn nur einmal. Das gilt auch für identische Laufzeitpakete. Separate Importe packen die Ordner erneut, weil sich ihr Inhalt geändert haben kann. Lege nur gemeinsam freizugebende Daten in den gemeinsamen Ordner. Sobald eine Variante enthüllt wird, sind alle Dateien in diesem Ordner lesbar. Jede Plattform kann einen eigenen Ordner ergänzen. Gemeinsame und plattformspezifische Dateien benötigen unterschiedliche relative Pfade. `Entry` bezeichnet eine reguläre Datei im zusammengesetzten Verzeichnis. Verwende portable Spiele mit ihren Laufzeitbibliotheken. Der Import unterstützt reguläre Dateien und Verzeichnisse. Symlinks müssen vorab aufgelöst werden. Einträge unter `web` mit `Runner: "web"` können alle Betriebssysteme verwenden.

Für Proton kann die EXE samt Daten in `Common` liegen. Unter `linux` genügt dann `{"Entry":"game.exe","Runner":"proton"}`. Beim Import lädt der Controller [GE-Proton 11-19](https://github.com/GloriousEggroll/proton-ge-custom/releases/tag/GE-Proton11-19) samt [Python-Laufzeit für den Proton-Starter](https://github.com/astral-sh/python-build-standalone/releases/tag/20261215) herunter und prüft die SHA-256-Werte. Die Linux-Spieler erhalten die verschlüsselten Laufzeitdateien über dieselbe Syncthing-Freigabe wie das Spiel. Unter Linux x86-64 werden ein aktuelles glibc-System, tar und passende Grafiktreiber benötigt. Für NixOS nutzt die App `steam-run`. Falls es fehlt, versucht sie den FHS-Wrapper über den lokalen nixpkgs-Kanal ohne Profilinstallation bereitzustellen. Das kann beim ersten Start eine Internetverbindung erfordern. Für ältere Sammlungen ohne Laufzeitpaket bleibt die Suche nach lokalem Proton verfügbar. Importiere sie erneut, um die Laufzeit mitzuliefern.

### Externer Speicher und Peer-Verteilung

```sh
./zockrad -event ./abend-01 -storage /pfad/zur/freigabe/blocks -import sammlung.json
./zockrad -event ./abend-01 -storage /pfad/zur/freigabe/blocks -controller
```

Nur der Controller braucht Zugriff auf die zentrale Freigabe. Halte den Eventordner mit Schlüsseln, Identitäten und Metadaten privat. Der Import komprimiert jede Ebene als ZIP, teilt sie in 2-MiB-Blöcke und verschlüsselt jeden Block mit AES-256-GCM und eigener Nonce. SHA-256 identifiziert den verschlüsselten Inhalt. Vor der Enthüllung können Clients bereits passende Blöcke beziehen und weiterverteilen. Der Controller und Teilnehmer mit passenden Blöcken dienen als Quellen. Verifizierte Blöcke bleiben nach einem Neustart erhalten. Der Client setzt die Ebenen nach der Freigabe in einem temporären Verzeichnis zusammen und schaltet das fertig entpackte Spiel atomar frei.

Standardmäßig liegen die Spiele und Proton-Präfixe im Benutzerverzeichnis. Der Client ruft weder Windows Installer noch einen Paketmanager auf. Mit `-cache` wählst du das Clientprofil einschließlich Geräteidentität und Bibliothekseinstellungen. **Spielarchiv** zeigt vor der Enthüllung für jeden Alias den lokalen Hardwarecheck sowie Prozent, geladene und gesamte Datenmenge. Unter **Mein PC** findest du die Gerätedaten. Auf Linux fragt die App über den Vulkan-Loader die API-Version der Hardware ab. Vulkan 1.4 ist ein Richtwert für Proton und garantiert keine Unterstützung aller benötigten Erweiterungen. CPU, installierter RAM und erkannte Grafikkarten einschließlich verfügbarem dedizierten VRAM bleiben auf dem jeweiligen Rechner. Fehlende Messwerte und manuell zu prüfende Treiberanforderungen erscheinen als **Manuell prüfen**. Ein bekanntes unterschrittenes Minimum oder ein fehlendes Plattformpaket ergibt **Nicht erfüllt**.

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

### Versionen und Downloads

GitHub Actions testet Windows, macOS und Linux. Jeder erfolgreiche Build auf `main` veröffentlicht eine nummerierte Vorschau, z. B. `v0.0.0-alpha.42`. Die Basis `0.0.0` sperrt stabile Veröffentlichungen. Die zehn neuesten Vorschauen bleiben verfügbar. Pull Requests veröffentlichen nichts. Für eine stabile Ausgabe zuerst die gewünschte neue Versionsnummer in `VERSION` auf main bringen und dann unter **Actions → Build and verify → Run workflow** auf main **Publish VERSION as the stable release** aktivieren. Erst nach der Prüfung der Downloads wird diese Ausgabe als aktuell markiert.

Neben den portablen ZIPs gibt es ein Windows-Setup für das eigene Benutzerkonto, macOS-Disk-Images, DEB- und RPM-Pakete. Jede Ausgabe enthält signierte SHA-256-Prüfsummen. Der öffentliche Schlüssel liegt unter [packaging/zockrad.asc](packaging/zockrad.asc) und hat den Fingerabdruck `86D6 F662 01BE 3709 B922 F764 CA88 2CE7 91A3 4EEE`. Die Signatur des Paketarchivs ist unabhängig von der Betriebssystemsignatur.

Auf macOS folgt `brew install --cask zockrad/tap/zockrad` nach dem ersten stabilen Release dem stabilen Kanal. Für Vorschauen gibt es `zockrad/tap/zockrad@alpha`. Der Tap prüft regelmäßig die signierten Metadaten.

Die Paketquellen liegen unter `https://zockrad.github.io/Zockrad/<Kanal>/`. Verwende `alpha` oder nach der ersten stabilen Veröffentlichung `stable`. Für APT ist `apt/` eine flache Quelle mit Suite `./` und signierter InRelease-Datei. Unter `rpm/` sind die Metadaten signiert. Verwende dafür `repo_gpgcheck=1` und den geprüften Schlüssel. Die einzelnen RPM-Dateien werden über die signierten Metadaten geprüft.

### Lokale Pakete

Für das vollständige Paket brauchst du auf dem Zielbetriebssystem zusätzlich aktuelles Rust (mindestens 1.95), Cargo, protoc, Python 3 und die nativen Build-Werkzeuge. Python wird ausschließlich beim Paketbau verwendet. Beispiel für Linux/x64: `scripts/package.sh linux amd64`. Für einen lokalen Entwicklungsbuild mit virtuellem LAN baue `cargo build --locked --manifest-path overlay/Cargo.toml` und kopiere `zockrad-lan` aus `overlay/target/debug` neben die mit `go build -tags noassets .` erzeugte App. Windows benötigt die mit dem Paket gelieferten Treiberdateien. Die macOS-Pakete werden auf macOS mit CGO und dem Apple SDK gebaut und lokal signiert (Ad-hoc-Signatur).

Die von uns geschriebenen Quellen und die integrierten Demos stehen unter der MIT-Lizenz. Für EasyTier gilt die LGPL-3.0. Das Paket enthält den Quelltext des Netzwerkhelfers samt Cargo.lock unter `network-source` und Hinweise zu Abhängigkeiten unter `licenses`. Ein eigener Build mit einer geänderten Bibliothek ist mit den mitgelieferten Quellen und dem [App-Repository](https://github.com/Zockrad/Zockrad) möglich. Die App prüft in Snapshots den Hash des Helfers, den der Paketbau automatisch neu setzt. Für separat heruntergeladene Spiele gelten die mitgelieferten Projektlizenzen.
