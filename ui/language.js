"use strict";
const translations = {
  "Relay gedrosselt": "Relay rate limited",
  "Nur vertrauenswürdigen Events beitreten. STUN und Pkarr helfen bei der Suche. Teilnehmer können verschlüsselte Pakete weiterleiten. Bei Bedarf helfen öffentliche Iroh-Relays. Syncthing verteilt Downloads separat.":
    "Only join trusted events. STUN and Pkarr help with discovery. Players may forward encrypted packets. Public Iroh relays can help if needed. Syncthing handles downloads separately.",
  "Öffentliche Iroh-Relays als letzten Ausweg erlauben":
    "Allow public Iroh relays as a last resort",
  "Gilt für Event und virtuelles LAN. Änderungen können Verbindungen trennen. Danach neue Codes senden.":
    "Applies to the event and virtual LAN. Changes can disconnect players. Send new codes afterwards.",
  "Über Mitspieler": "Via participant",
  "Öffentliches Relay": "Public relay",
  "Verbindung wird gesucht …": "Finding a route \u2026",
  "Öffentliche Relays abschalten? Betroffene Spieler können die Verbindung verlieren.":
    "Disable public relays? Players using them may disconnect.",
  "Bitte neue Einladung erstellen.": "Create a new invitation.",
  "Verbindung wird gesucht. Bei Problemen UDP, HTTPS und Relay-Einstellungen prüfen und neuen Code anfordern.":
    "Connecting. If this fails, check UDP, HTTPS and relay settings and request a new code.",
  "· Über Mitspieler": "\u00b7 Via participant",
  "Internet-Code innerhalb von drei Minuten verwenden. Bei Zeitüberschreitung einen neuen Code senden. Direktverbindungen haben Vorrang.":
    "Use the internet code within three minutes. Send a new one if it expires. Direct connections take priority.",
  "Verbindung fehlgeschlagen": "Connection failed",
  "Kein Verbindungsweg erreichbar. UDP, HTTPS und Relay-Einstellungen prüfen und neuen Code anfordern.":
    "No route available. Check UDP, HTTPS and relay settings and request a new code.",

  "Event beitreten": "Join an event",
  "Mit Event-Code": "Use event code",
  "Vor Ort im LAN": "On the local network",
  Verbindung: "Connection",
  "Persönlicher Event-Code": "Personal event code",
  "Heute beitreten und verschlüsselt vorladen. Vor Ort verbindet sich Zockrad automatisch.":
    "Join now and preload encrypted games. Zockrad reconnects at the venue automatically.",
  "Wähle die Regie im selben Netzwerk. Bestehende Anmeldungen werden automatisch erkannt.":
    "Choose a controller on this network. Zockrad recognizes returning players.",
  "Nur vertrauenswürdigen Events beitreten. STUN und Pkarr unterstützen die Direktsuche. Syncthing kann verschlüsselte Downloads über Relays übertragen.":
    "Only join trusted events. STUN and Pkarr help peers connect. Syncthing can relay encrypted downloads.",
  "Event starten": "Start event",
  "Online einladen": "Invite online",
  "Von zu Hause mitspielen": "Remote play",
  "Zum Event einladen": "Invite to event",
  "Pro Person einen Code privat senden. Die Regie muss beim Beitritt online sein.":
    "Send a separate code privately to each player. Keep the controller online while they join.",
  "STUN und Pkarr helfen bei der Direktsuche und sehen IP-Adressen. Syncthing verteilt verschlüsselte Spiele bei Bedarf über Relays.":
    "STUN and Pkarr see IP addresses during discovery. Syncthing can use relays for encrypted games.",
  "Code erstellen": "Create code",
  "Beitreten bis": "Join by",
  "Direktverbindung wird vorbereitet …":
    "Setting up a direct connection \u2026",
  "Verbinden …": "Connecting \u2026",
  Kopiert: "Copied",
  "LOBBY / REGIE": "LOBBY / HOST",
  "ONLINE / VORABDOWNLOAD": "ONLINE / PRELOAD",
  "VOR ORT / LAN": "ON SITE / LAN",
  "Online einladen oder vor Ort über die LAN-Suche beitreten. Ein virtuelles LAN braucht ihr nur für Mitspieler zu Hause.":
    "Invite online or join at the venue using LAN discovery. Enable the virtual LAN only if someone plays from home.",
  "Download wird vorbereitet …": "Preparing download \u2026",
  "Vor Ort einfach Zockrad öffnen. Dein Platz und deine Downloads bleiben erhalten.":
    "Open Zockrad at the venue to keep your seat and downloads.",
  "Mit der Regie im LAN verbunden.": "Connected to the controller over LAN.",
  "Manuelle Kopplung mit Syncthing": "Manual Syncthing pairing",
  "Nur wenn jemand von zu Hause mitspielt, aktiviert die ganze Gruppe das virtuelle LAN. Beitritt und Vorabdownload funktionieren unabhängig davon.":
    "If someone plays from home, everyone enables the virtual LAN. Joining and preloading work independently.",
  "Internet-Gäste direkt über STUN und verschlüsselte Adresssuche (Pkarr) verbinden":
    "Connect remote players directly with STUN and encrypted address discovery (Pkarr)",
  "Internet-Code innerhalb von drei Minuten verwenden. Bei Zeitüberschreitung einen neuen Code senden. Spielverkehr läuft nur direkt.":
    "Use the internet code within three minutes. Send a new one if it expires. Game traffic is direct only.",
  "Direktverbindung wird gesucht. Wenn sie scheitert, ausgehendes UDP prüfen und neuen Code anfordern.":
    "Looking for a direct path. If this fails, check outbound UDP and request a new code.",
  "Keine direkte Verbindung": "No direct connection",
  "Direktverbindung fehlgeschlagen": "Direct connection failed",
  "STUN nicht erreichbar. Ausgehendes UDP prüfen oder lokal verbinden.":
    "STUN unavailable. Check outbound UDP or join over LAN.",
  "Keine direkte UDP-Verbindung möglich. Netzwerk prüfen und neuen Code anfordern. Striktes NAT kann die Verbindung verhindern.":
    "No direct UDP connection. Check your network and request a new code. Strict NAT can prevent a connection.",
  "Einladung abgelaufen. Bitte neuen Code anfordern.":
    "Invitation expired. Request a new code.",
  "Event offline. Im LAN automatisch verbinden oder neuen Event-Code anfordern.":
    "Event offline. Reconnect automatically over LAN or request a new event code.",
  "Ungültige Verbindungsadresse": "Invalid connection address",
  "Zum Mitspielen das virtuelle LAN verbinden.":
    "Connect to the virtual LAN to play remotely.",

  "Verbindung prüfen": "Check connection",
  "Dienst neu starten": "Restart service",
  "Verbindung reparieren": "Troubleshooting",
  "Nur im lokalen Netzwerk einladen": "Invite on the local network only",
  "LAN-Dienst mit Administratorrechten neu starten?":
    "Restart the LAN service with administrator privileges?",
  "Dienst erreichbar": "Service reachable",
  "Dienst neu starten. Bei abweichender Version den Dienst entfernen und neu einrichten.":
    "Restart the service. If the versions differ, remove the service and set it up again.",
  "Adapter aktiv": "Adapter active",
  "Regel gefunden": "rule found",
  "keine passende Regel gefunden": "no matching rule found",
  blockiert: "blocked",
  "Regel nicht prüfbar": "rule could not be checked",
  "UDP-Listener fehlt. Einen freien Port wählen und das LAN neu erstellen.":
    "No UDP listener. Choose an available port and recreate the LAN.",
  "Event über den Adapter nicht erreichbar. LAN-Event starten und TCP 47831 prüfen.":
    "Event unreachable through adapter. Start the LAN event and check TCP 47831.",
  "Eingehend erlauben: UDP": "Allow inbound UDP",
  "für EasyTier und TCP 47831 nur am virtuellen Adapter. Keine TCP-Freigabe am Router.":
    "for EasyTier and TCP 47831 only on the virtual adapter. Keep TCP closed on the router.",
  "NixOS-Konfiguration aktivieren und erneut prüfen.":
    "Activate the NixOS configuration and check again.",
  "Windows Defender Firewall → Erweiterte Einstellungen → Eingehende Regeln. Aktives Profil und den Bereich der virtuellen LAN-Adressen prüfen.":
    "Windows Defender Firewall → Advanced settings → Inbound Rules. Check the active profile and virtual LAN address range.",
  "Systemeinstellungen → Netzwerk → Firewall → Optionen. Eingehende Verbindungen für Zockrad und zockrad-lan erlauben.":
    "System Settings → Network → Firewall → Options. Allow incoming connections for Zockrad and zockrad-lan.",
  "Firewall-Regeln der physischen und virtuellen Schnittstelle getrennt prüfen.":
    "Check the firewall rules for the physical and virtual interfaces separately.",
  "Die Einladung enthält nur lokale Adressen. Für Internet-Spiel einen neuen Code mit öffentlicher Adresse anfordern.":
    "This invitation only contains local addresses. For internet play request a new code with a public address.",
  "Adapter verbunden, aber das Event antwortet nicht. Die Regie muss das LAN-Event starten und TCP 47831 am virtuellen Adapter erlauben.":
    "Adapter connected but the event is unreachable. The host needs to start the event and allow TCP 47831 on the virtual adapter.",
  "Event erreichbar": "Event reachable",
  "⚠ Virtuelles LAN": "⚠ Virtual LAN",
  "LAN-Dienst nicht erreichbar": "LAN service unreachable",
  "LAN-Dienst nicht bestätigt. Dienst entfernen und neu einrichten.":
    "Cannot verify LAN service. Remove the service and set it up again.",
  "LAN-Dienst und Netzwerkhelfer passen nicht zusammen":
    "LAN service and network helper versions differ",
  "LAN-Dienst antwortet nicht": "LAN service is unresponsive",
  "LAN-Dienst belegt": "LAN service busy",
  "Netzwerkhelfer antwortet nicht. Bitte erneut verbinden.":
    "Network helper unresponsive. Reconnect.",
  "Verbindung zum Netzwerkhelfer verloren. Bitte erneut verbinden.":
    "Lost connection to network helper. Reconnect.",
  "Virtueller Adapter nicht verfügbar. Bitte erneut verbinden.":
    "Virtual adapter unavailable. Reconnect.",
  "Virtueller Adapter nicht bereit. Berechtigungen und Treiber prüfen.":
    "Virtual adapter not ready. Check permissions and drivers.",
  "Eventordner wechseln": "Switch event folder",
  "Nur eigene, vertrauenswürdige Eventordner öffnen. Die Dateien werden direkt dort verwendet.":
    "Only open trusted folders you control. Files will be used in place.",
  Eventordner: "Event folder",
  "Verschlüsselte Spieldateien": "Encrypted game files",
  "Ordner verwenden": "Use folder",
  "Kein Zockrad-Event in diesem Ordner": "No Zockrad event in this folder",
  "Ungültiger Eventordner": "Invalid event folder",
  "Meine Events": "My events",
  Eventname: "Event name",
  "＋ Neues Event": "＋ New event",
  "Archiv anzeigen": "Show archived",
  "Privat · Das Event ist im LAN nicht sichtbar.":
    "Private · This event is hidden on the LAN.",
  "Zum Eventstart": "Go to event launch",
  VORBEREITUNG: "PREPARATION",
  Vorbereiten: "Prepare",
  "LAN-Event starten": "Start LAN event",
  "LAN-Event stoppen": "Stop LAN event",
  Duplizieren: "Duplicate",
  Archivieren: "Archive",
  Wiederherstellen: "Restore",
  "Neuer Eventname": "New event name",
  Kopie: "Copy",
  Privat: "Private",
  "Privat vorbereiten, Spiele auswählen und erst zum Start im LAN sichtbar machen.":
    "Prepare privately and choose games before making your event visible on the LAN.",
  "Ein Event ist live. Zum Wechseln die Übertragung im LAN stoppen. Der Spielstand bleibt gespeichert.":
    "One event is live. Stop hosting to switch events. Progress is saved.",
  "LAN-Event stoppen? Alle Spieler werden getrennt. Der Spielstand bleibt gespeichert.":
    "Stop hosting? All players will be disconnected. Progress is saved.",
  "Bitte einen Eventnamen mit 1–64 Zeichen wählen.":
    "Enter an event name with 1–64 characters.",
  "Eventname bereits vergeben": "This event name is already in use",
  "Zuerst ein anderes Event öffnen": "Open another event first",
  "Zuerst Spiele auswählen": "Choose games first",
  "Zuerst das LAN-Event starten": "Start the LAN event first",
  "Zuerst das LAN-Event stoppen": "Stop hosting first",
  "Zuerst Import, Auslosung, Countdown, Server oder Match beenden":
    "Finish any import, draw, countdown, server or match first",
  "Zuerst Generalprobe und virtuelles LAN beenden":
    "End rehearsal and leave the virtual LAN first",
  "Keine Events vorhanden. Gib oben einen Namen ein.":
    "No events yet. Enter a name above.",

  "Speicher und LAN prüfen": "Check storage and LAN",
  "Verteiler-ID": "Distributor ID",
  "Ordner-ID": "Folder ID",
  "Verteiler-Einladung für Spieler": "Distributor invitation for players",
  "Einladung kopieren": "Copy invitation",
  "Regie trennen": "Disconnect controller",
  "Serverdateien werden vorbereitet …": "Preparing server files …",
  "Spieldateien werden vorbereitet …": "Preparing game files …",
  "Server wird beendet …": "Stopping server …",
  "Spiel wird beendet …": "Stopping game …",
  "Spiel nicht in der Bibliothek": "Game missing from library",
  "Vorhandene Serverdateien verwenden": "Using existing server files",
  "LAN-Adresse ungültig": "Invalid LAN address",
  "Bitte laufende Spiele zuerst beenden": "Close running games first",
  "Zu wenig Speicherplatz am Ziel": "Insufficient space at the destination",
  "Paket wird geladen und geprüft …": "Downloading and verifying package …",
  "Suche nach Updates …": "Checking for updates …",
  "Signatur und Prüfsumme bestätigt.": "Signature and checksum verified.",
  "Du bist auf dem neuesten Stand.": "Up to date.",

  Entpacken: "Extracting",
  "Kopiert und geprüft": "Copied and verified",
  Spieldateien: "Game files",
  "Download-Blöcke": "Download blocks",
  "Über Zockrad und Updates": "About Zockrad and updates",
  Bereich: "Workspace",
  Einstellungen: "Settings",
  Sprache: "Language",
  Schließen: "Close",
  "Glücksrad mit Spielaliasen": "Wheel with game aliases",
  "Dein Spielername": "Your player name",
  "Automatische Suche läuft …": "Searching automatically …",
  "Absoluter Pfad": "Absolute path",
  "z. B. Mias PC": "e.g. Mia’s PC",
  Bibliothek: "Library",
  Seitenleiste: "Sidebar",
  "Spiele suchen": "Search games",
  "Virtuelles LAN": "Virtual LAN",
  "Controller starten ↗": "Start controller ↗",
  "Willkommen zur LAN-Party": "Welcome to the LAN party",
  "Mitspielen →": "Play →",
  "Namen wählen und einem Event beitreten.":
    "Choose your name and join an event.",
  "Event ausrichten →": "Host an event →",
  "Controller starten, Spiele auswählen und Freunde einladen.":
    "Start the controller, pick games and invite friends.",
  "Bibliothek ansehen": "Browse library",
  Allgemein: "General",
  "Speicher & Netzwerk": "Storage & network",
  Diagnose: "Diagnostics",
  "Bei der Anmeldung starten": "Start at login",
  "Benachrichtigungen im Hintergrund": "Background notifications",
  "Willkommen anzeigen": "Show welcome screen",
  "Spiele und Download-Cache verwalten": "Manage games and download cache",
  Speicher: "Storage",
  "Übertragung und Verbindung": "Transfers and connections",
  "Das Protokoll enthält nur System, Version, Zeitpunkt, Aktion, Dauer und Status der letzten Anfragen.":
    "The log includes system, version, time, action, duration and status of recent requests only.",
  "Protokoll exportieren": "Export log",
  "Erneut versuchen": "Retry",
  "Cache & Entpacken": "Cache & extraction",
  "Empfang · KiB/s": "Download · KiB/s",
  "Versand · KiB/s": "Upload · KiB/s",
  "0 = unbegrenzt": "0 = unlimited",
  "Im Match auf 256 / 128 KiB/s begrenzen":
    "Limit to 256 / 128 KiB/s during matches",
  Speichern: "Save",
  "Automatisch nach Updates suchen": "Check for updates automatically",
  "Die Regie lädt dich ins virtuelle LAN ein. Der Netzwerkhelfer benötigt Administratorrechte. Nur in vertrauenswürdigen Gruppen verbinden.":
    "The host invited you to the virtual LAN. The network helper requires administrator privileges. Only connect to trusted groups.",
  "Event-LAN beitreten": "Join event LAN",
  "Spieler & Punkte": "Players & points",
  Regie: "Host",
  "Ein Rad. Verdeckte Spiele. Jede Runde neue Teams.":
    "One wheel. Hidden games. New teams every round.",
  "LAN-Party beitreten": "Join a LAN party",
  Spielername: "Player name",
  "LAN-Event": "LAN event",
  "Controller-Adresse": "Controller address",
  "Beitreten →": "Join →",
  "LAN durchsuchen": "Scan LAN",
  "CONTROLLER / PRIVAT": "CONTROLLER / PRIVATE",
  "Startklar?": "Ready to play?",
  "Nur Spiele auslosen, die bei allen aktiven Spielern vollständig geladen und kompatibel sind":
    "Only draw compatible games that all active players have downloaded",
  "Show, Pausen & Wiederherstellung": "Show, breaks & recovery",
  Glücksrad: "Wheel",
  Polarlicht: "Aurora",
  Sonnenuntergang: "Sunset",
  Pausentext: "Break message",
  "Start in Minuten": "Start in minutes",
  "Dauer in Minuten": "Duration in minutes",
  "Klänge bei Auslosung und Siegerehrung":
    "Play sounds during draws and award ceremonies",
  "Show übernehmen": "Apply show settings",
  "Pause beenden": "End break",
  "Letzte Entscheidung zurücknehmen": "Undo last decision",
  "Private Sicherung mit Zugangsdaten und Spielschlüsseln. Nur über einen geschützten Ordner weitergeben. Vor der Übernahme die alte Regie beenden.":
    "Private backup containing credentials and game keys. Share via a protected folder only. Stop the old controller before restoring.",
  Ordner: "Folder",
  "Event sichern": "Back up event",
  "In leere Lobby übernehmen": "Restore into empty lobby",
  "Event-Auswahl": "Event selection",
  "Generalprobe & freies Spiel": "Rehearsal & free play",
  "Ohne Auslosung oder Punkte. Die Spiele bleiben für die Teilnehmer verdeckt.":
    "No draws or points. Games stay hidden from participants.",
  "Event steuern": "Manage event",
  "Spiel & Regeln": "Game & rules",
  "Syncthing-Verteiler": "Syncthing distributor",
  "Syncthing verbinden": "Connect Syncthing",
  "Jeder Rechner mit Syncthing kann verschlüsselte Dateien verteilen. Er braucht weder Zockrad noch einen Spielerplatz.":
    "Any Syncthing computer can distribute encrypted files without Zockrad or a player slot.",
  "1. In Syncthing auf dem Verteiler unter „Aktionen → Eigene ID“ die Geräte-ID kopieren. Pro Spielerplattform eine Freigabe erstellen.":
    "1. On the distributor, copy the device ID from Actions → Show ID in Syncthing. Create a share per player platform.",
  "Geräte-ID des Verteilers": "Distributor device ID",
  "Plattform der Spieler": "Player platform",
  "LAN-Adresse des Verteilers (optional mit Port)":
    "Distributor LAN address (optional port)",
  "Internet über globale Suche und Relays aktivieren (auch ohne LAN-Adresse)":
    "Enable internet access via global discovery and relays (LAN address optional)",
  Erweitert: "Advanced",
  "Aktuelles öffentliches Relay des Verteilers (optional)":
    "Current public relay of distributor (optional)",
  "Verteiler verbinden": "Connect distributor",
  "2. In Syncthing diese Regie als Gerät hinzufügen und den angebotenen Ordner als „Nur empfangen“ in einem leeren Verzeichnis annehmen.":
    "2. Add this controller as a device in Syncthing. Accept the offered folder as Receive Only in an empty directory.",
  "Geräte-ID der Regie": "Controller device ID",
  "3. Spieler unter „Spiele vorab laden“ ihren Gerätecode anzeigen lassen. Die letzte Zeichenfolge nach / als Gerät auf dem Verteiler hinzufügen und den passenden Ordner freigeben. Für Internet-Downloads die Verteiler-Einladung senden.":
    "3. Ask players to show their device code under Preload games. Add the part after the last / as a device on the distributor and share the matching folder. Send the distributor invitation for internet downloads.",
  Matchserver: "Match server",
  Serverprotokoll: "Server log",
  "EVENT / RANGLISTE": "EVENT / LEADERBOARD",
  "↓ Spiele vorab laden": "↓ Preload games",
  "Vor der LAN-Party lädt Syncthing die verschlüsselten Spiele. Dein PC und die Quelle (Regie oder Verteiler) müssen gleichzeitig online sein.":
    "Syncthing downloads encrypted games before the LAN party. Your PC and the source (controller or distributor) must be online at the same time.",
  "Eigenen Gerätecode anzeigen": "Show my device code",
  "Zum Weitergeben": "To share",
  "Code kopieren": "Copy code",
  "Code der Gegenstelle": "Peer code",
  "Einladung für diesen Gerätecode erstellen":
    "Create invitation for this device code",
  "Einladung annehmen": "Accept invitation",
  Startprotokoll: "Launch log",
  "Logordner öffnen ↗": "Open log folder ↗",
  "EASYTIER / PRIVAT": "EASYTIER / PRIVATE",
  "LAN-Suche testen": "Test LAN discovery",
  "Dienst einrichten": "Set up service",
  "Der Netzwerkhelfer benötigt Administratorrechte, solange das LAN aktiv ist. Verbinde dich nur mit vertrauenswürdigen Personen. Im virtuellen LAN können auch andere freigegebene Dienste erreichbar sein.":
    "The network helper needs administrator privileges while the LAN is active. Only connect to trusted people. Other shared services may be accessible on the virtual LAN.",
  "Persönlicher Einladungscode": "Personal invitation code",
  "Meine IP kopieren": "Copy my IP",
  "Zum Event →": "Go to event →",
  "Person einladen": "Invite a player",
  "Gerät oder Name": "Device or name",
  "Gültig für": "Valid for",
  "4 Stunden": "4 hours",
  "12 Stunden": "12 hours",
  "24 Stunden": "24 hours",
  "Eigene Internetadresse der Regie": "Controller internet address",
  "Optional · öffentlicher Hostname oder IP mit Port":
    "Optional · public hostname or IP with port",
  "Einladung erstellen": "Create invitation",
  "Nur an diese Person senden": "Send only to this person",
  Verbindungen: "Connections",
  Netzwerkeinstellungen: "Network settings",
  "LAN-Suche automatisch über den virtuellen Adapter leiten":
    "Route LAN discovery through the virtual adapter automatically",
  "Während der Sitzung können auch andere UDP-Broadcasts im virtuellen LAN ankommen. Der Standardweg ins Internet bleibt unverändert.":
    "Other UDP broadcasts may reach the virtual LAN during the session. Your default internet route stays unchanged.",
  "Route mit geringer Latenz bevorzugen": "Prefer low latency",
  "Verbindung zur Regie": "Connection to controller",
  "Automatisch · UDP und TCP": "Automatic · UDP and TCP",
  "Automatisch nutzt beide Wege. Bei Paketverlust UDP und TCP einzeln testen.":
    "Automatic uses both paths. If packets are lost, try UDP and TCP separately.",
  "MTU in Bytes": "MTU in bytes",
  "Lokaler Port · UDP & TCP": "Local port · UDP & TCP",
  "Adapter neu einrichten": "Reinstall adapter",
  "Virtuelles LAN starten": "Start virtual LAN",
  "LAN verlassen": "Leave LAN",
  Spiele: "Games",
  "Alle Spiele": "All games",
  "★ Favoriten": "★ Favorites",
  Installiert: "Installed",
  "＋ Spiel hinzufügen": "＋ Add game",
  "Mein PC": "My PC",
  "Lobby geöffnet": "Lobby open",
  "Das Rad dreht": "Spinning",
  "Spiel enthüllt": "Game revealed",
  Taktikpause: "Strategy break",
  "Countdown pausiert": "Countdown paused",
  "Teams bereit": "Teams ready",
  "Match läuft": "Match in progress",
  Siegerehrung: "Awards",
  "Event beendet": "Event over",
  RUNDE: "ROUND",
  MATCHSTART: "MATCH START",
  "SPIEL ENTHÜLLT": "GAME REVEALED",
  Erfüllt: "Supported",
  "Nicht erfüllt": "Unsupported",
  "Prüfung offen": "Check pending",
  "Manuell prüfen": "Check manually",
  "Nicht erkannt": "Unknown",
  Prozessor: "Processor",
  "Nutzbarer RAM": "Available RAM",
  Arbeitsspeicher: "Memory",
  Grafikkarte: "Graphics card",
  "Versiegeltes Spiel": "Sealed game",
  "· Enthüllt": "· Revealed",
  "· Nur für die Regie": "· Host only",
  "Herstellerangaben ↗": "Official requirements ↗",
  "Teams ·": "teams ·",
  "Spieler je Team": "players per team",
  STARTBEREIT: "READY",
  "WIRD ENTPACKT": "EXTRACTING",
  "VERSCHLÜSSELT IM CACHE": "ENCRYPTED IN CACHE",
  LÄDT: "DOWNLOADING",
  "Spiel verwalten": "Manage game",
  "BEAMER / LIVE": "PROJECTOR / LIVE",
  "SPIELER / LIVE": "PLAYER / LIVE",
  "Die Lobby": "Lobby",
  "Das Los": "The draw",
  Pause: "Break",
  "Bereit?": "Ready?",
  Endstand: "Final standings",
  "Versammelt eure Crew. Die Spiele bleiben bis zur Auslosung verdeckt.":
    "Get your crew together. Games stay hidden until the draw.",
  "Ein Alias fällt. Ein neues Match beginnt.":
    "An alias falls. A new match begins.",
  "Das Match läuft. Viel Erfolg an alle Teams!":
    "The match is on. Good luck to all teams!",
  "Die Regie hat den Countdown angehalten.": "The host paused the countdown.",
  "Die Taktikpause ist vorbei. Die Regie startet das Match.":
    "Strategy time is over. The host will start the match.",
  "gewinnt Runde": "wins round",
  "Punkt(e) pro Spieler": "point(s) per player",
  "Alle Spiele sind gespielt. Die Rangliste steht fest.":
    "All games played. The standings are final.",
  EVENTSIEG: "EVENT WINNER",
  PUNKTE: "POINTS",
  SPIELER: "PLAYERS",
  SPIEL: "GAME",
  SPIELE: "GAMES",
  "Server beitreten ↗": "Join server ↗",
  "Spiel starten ↗": "Launch game ↗",
  "Spiel wird vorbereitet …": "Preparing game …",
  "LAN-Adresse": "LAN address",
  "Beamer öffnen ↗": "Open projector ↗",
  "BÜHNE / SPIEL": "STAGE / GAME",
  "REGIE / STEUERUNG": "HOST / CONTROLS",
  "CLIENT / SPIEL": "CLIENT / GAME",
  "Matchserver ·": "Match server ·",
  Spieler: "players",
  Ersatzbank: "Bench",
  "Ohne Team": "No team",
  "(du)": "(you)",
  "Die Spieler können jetzt über die LAN-Adresse beitreten.":
    "Players can now join via the LAN address.",
  Punkt: "point",
  Punkte: "points",
  "noch pro Spieler zu gewinnen": "left to win per player",
  "offene Runde": "round left",
  "offene Runden": "rounds left",
  "Noch keine Spieler.": "No players yet.",
  "Verbindung unterbrochen ·": "Connection lost ·",
  "Controller gefunden.": "Controller found.",
  "Kein Controller gefunden. LAN-Adresse beim Beitreten eingeben.":
    "No controller found. Enter the LAN address when joining.",
  "Event auswählen": "Select event",
  "Adresse manuell eingeben": "Enter address manually",
  "Keine Antwort. Gib die LAN-Adresse des Controllers ein.":
    "No response. Enter the controller LAN address.",
  "Neuer Spielername": "New player name",
  Abbrechen: "Cancel",
  "Freier Speicher unbekannt": "Free space unknown",
  "Bitte warten …": "Please wait …",
  "· Im Event": "· In event",
  "· Katalog": "· Catalog",
  "Nicht für diese Plattform": "Unavailable on this platform",
  "Zum Download beitreten": "Join to download",
  "Verschlüsselt · im Event": "Encrypted · in event",
  "Wartet auf Download": "Waiting for download",
  "Vollständig · verschlüsselt": "Complete · encrypted",
  Spielbereit: "Ready to play",
  "Wird entpackt": "Extracting",
  Systemanforderungen: "System requirements",
  "NR.": "NO.",
  Läuft: "Running",
  "Dateien fehlen": "Missing files",
  "Zuletzt gespielt": "Last played",
  Favoriten: "Favorites",
  Sortierung: "Sort by",
  "Name A–Z": "Name A–Z",
  "Spiele der Regie": "Host games",
  "Eventspiele · noch nicht installiert": "Event games · pending installation",
  "Meine Spiele": "My games",
  "Keine passenden Spiele gefunden.": "No matching games.",
  "Dein Regal wartet auf die erste Runde.":
    "Your shelf is waiting for the first round.",
  "Nach der Enthüllung und dem Download findest du deine Spiele hier.":
    "Your games will appear here after reveal and download.",
  "Event-Auswahl öffnen": "Open event selection",
  "Downloads anzeigen": "Show downloads",
  "Noch nie": "Never",
  "Spiel läuft": "Game running",
  "▶ Spielen": "▶ Play",
  Reparieren: "Repair",
  Spielzeit: "Play time",
  "★ Favorit": "★ Favorite",
  "☆ Favorit": "☆ Favorite",
  "Freies Spiel": "Free play",
  Eigenschaften: "Properties",
  "Installierte Dateien": "Installed files",
  "Ordner öffnen": "Open folder",
  "Dateien prüfen": "Verify files",
  "Reparieren ersetzt geänderte Originaldateien und stellt fehlende Dateien wieder her. Zusätzliche Dateien bleiben erhalten.":
    "Repair replaces changed originals and restores missing files. Extra files are kept.",
  Startoptionen: "Launch options",
  "Standard:": "Default:",
  "Startbefehl auf diesem PC": "Launch command on this PC",
  "ergänzt den Standardstart. Alternativ einen Programmpfad mit Argumenten eingeben. Pfade mit Leerzeichen in Anführungszeichen setzen. Keine Shell.":
    "adds to the default command. Or enter a program path with arguments. Quote paths containing spaces. No shell.",
  Zurücksetzen: "Reset",
  "Poster wählen": "Select poster",
  "Eigenes Poster": "Custom poster",
  "Nur auf diesem PC · empfohlen 600 × 900 px · PNG, JPEG oder WebP bis 2 MiB":
    "On this PC only · recommended 600 × 900 px · PNG, JPEG or WebP up to 2 MiB",
  "Original verwenden": "Use original",
  "Maximal 2 MiB": "Maximum 2 MiB",
  "Poster gespeichert.": "Poster saved.",
  "Speicherort ändern": "Change location",
  "Download-Cache": "Download cache",
  "Alle Dateien des gewählten Bereichs werden zusammen verschoben. Geräteidentität und Regiedaten bleiben an ihrem bisherigen Ort.":
    "All files in the selected area move together. Device identity and controller data stay in place.",
  Spiel: "game",
  Spielen: "games",
  "im Event · Nur ausgewählte Spiele werden mit den Spielern geteilt.":
    "in event · Only selected games are shared with players.",
  "Die Regie bereitet Spiele vor …": "The host is preparing games …",
  "Die Auswahl ist nach dem ersten Beitritt gesperrt.":
    "Selection locks when the first player joins.",
  "Nach Änderungen eine neue Einladung zum Vorabladen erstellen.":
    "Create a new preload invitation after making changes.",
  "✓ Im Event": "✓ In event",
  "＋ Hinzufügen": "＋ Add",
  "Spiel hinzufügen": "Add game",
  "← Event-Auswahl": "← Event selection",
  Quelle: "Source",
  "Portables PC-Spiel": "Portable PC game",
  "Neuer Modus für ein vorhandenes Spiel": "New mode for an existing game",
  "Sammlungs-JSON": "Collection JSON",
  "Zur Bibliothek hinzufügen": "Add to library",
  "Startoptionen & LAN-Server": "Launch options & LAN server",
  "Eine Zeile pro Argument. Leerzeichen bleiben erhalten. Nur Dateien aus vertrauenswürdigen Spielordnern starten.":
    "One argument per line. Spaces are preserved. Only launch files from trusted game folders.",
  "NAME=WERT": "NAME=VALUE",
  "Umgebung · eine Variable pro Zeile": "Environment · one variable per line",
  Startargumente: "Launch arguments",
  "Server-Startdatei im Paket": "Server executable in package",
  "Zusätzlicher Serverordner zum Einpacken":
    "Additional server folder to package",
  Protokoll: "Protocol",
  Serverargumente: "Server arguments",
  "Argumente zum Beitreten": "Join arguments",
  "{host} und {port} sind einzeln verfügbar. {address} enthält beides. {choice} übernimmt die ausgewählte Option.":
    "Use {host} and {port} separately or {address} for both. {choice} uses the selected option.",
  "Name der Auswahl": "Option name",
  "z. B. Karte": "e.g. map",
  "Optionen, eine pro Zeile": "Options, one per line",
  "Logdatei relativ zum Spielordner": "Log file relative to game directory",
  "Bereit, sobald alle Zeilenabschnitte im Log stehen":
    "Ready when all snippets appear in the log",
  "Steam-App-ID (optional)": "Steam app ID (optional)",
  "Cover und Mindestanforderungen abrufen":
    "Fetch cover and minimum requirements",
  Spielname: "Game name",
  "Alias · Kleinbuchstaben, Zahlen, Bindestrich":
    "Alias · lowercase letters, digits, hyphens",
  "Spielordner hier ablegen oder Pfad eintragen. Beim Ablegen entsteht eine temporäre Kopie.":
    "Drop a game folder here or enter a path. Dropping creates a temporary copy.",
  "Startdateien suchen": "Find executables",
  "Spielordner · vollständiger Pfad": "Game folder · full path",
  "Startdatei relativ zum Spielordner": "Executable relative to game folder",
  Plattform: "Platform",
  "Windows + Linux mit Proton": "Windows + Linux with Proton",
  "Windows + Linux mit Proton + macOS mit Wine":
    "Windows + Linux with Proton + macOS with Wine",
  "Weitere native Pakete": "Additional native packages",
  "Optional separate Plattformordner angeben. Bereits gewählte Plattformen werden ersetzt. Gemeinsame Dateien dürfen nicht doppelt enthalten sein.":
    "Optional separate platform folders replace previous selections. Include shared files only once.",
  "Gemeinsame Dateien": "Shared files",
  "· Ordner": "· Folder",
  "· Startdatei": "· Executable",
  Hardwareanforderungen: "Hardware requirements",
  "Automatischer Hardwarecheck": "Automatic hardware check",
  "Für alle gewählten Plattformen. Angaben aus dem Shop bitte prüfen.":
    "For all selected platforms. Check store details.",
  "Grafikspeicher · MiB": "Graphics memory · MiB",
  "CPU-Modelle": "CPU models",
  "mit Komma trennen": "comma-separated",
  "GPU-Modelle": "GPU models",
  "Vulkan erforderlich": "Requires Vulkan",
  "Cover · Bildpfad, Querformat": "Cover · landscape image path",
  "Poster · Bildpfad, optional": "Poster · optional image path",
  Spielregeln: "Game rules",
  "Mindestens je Team": "Minimum per team",
  "Höchstens je Team": "Maximum per team",
  "Der gesamte Spielordner wird gepackt. Verwende einen eigenen Ordner ohne persönliche Dateien. Für eine Generalprobe danach „Frisch entpackt testen“ wählen.":
    "The whole game folder is packaged. Use a dedicated folder without personal files. Then choose Test clean extraction to rehearse.",
  "Gemeinsame Spieldateien und Laufzeit werden wiederverwendet. Gib eigene Regeln und Startoptionen für den Modus an.":
    "Reuses the game files and runtime. Enter rules and launch options for the new mode.",
  Grundspiel: "Base game",
  "Spiel auswählen": "Select game",
  "Name des Modus": "Mode name",
  "Neuer Alias": "New alias",
  "Vollständiger Pfad zur Sammlungs-JSON": "Full path to collection JSON",
  "Für Proton ist der Spielordner bereits die gemeinsame Basis.":
    "With Proton the game folder is already shared.",
  "Ordner und Startdatei für": "Specify folder and executable for",
  "ergänzen.": "to continue.",
  "Bitte eine Server-Startdatei eintragen.": "Enter a server executable.",
  "Hinzugefügt. Wähle jetzt die Spiele für das Event.":
    "Added. Select the games for the event.",
  "Spiele werden vorbereitet …": "Preparing games …",
  "Nach dem vollständigen Download kannst du dieses Spiel verwalten.":
    "Manage this game once the download finishes.",
  "Bibliothek wird eingelesen …": "Reading library …",
  "Spiele verschieben": "Move games",
  "Download-Cache verschieben": "Move download cache",
  "Zielordner auswählen oder absoluten Pfad eingeben":
    "Select a destination or enter an absolute path",
  Überordner: "Parent folder",
  Benutzerordner: "Home folder",
  "Pfad öffnen": "Open path",
  "Keine Unterordner": "No subfolders",
  "zu verschieben ·": "to move ·",
  "Hierher verschieben": "Move here",
  "Kein natives Paket für diesen PC.": "No native package for this PC.",
  "Alle zugehörigen Dateien verschieben? Schließe vorher deine Spiele. Die Synchronisierung pausiert während des Umzugs.":
    "Move all associated files? Close your games first. Sync pauses during the move.",
  "Veränderte Originaldateien einschließlich angepasster Konfigurationen ersetzen?":
    "Replace modified original files, including customized settings?",
  "Speicherort geändert und Dateien geprüft.":
    "Location changed and files verified.",
  "Startbefehl gespeichert.": "Launch command saved.",
  "Standardstart wiederhergestellt.": "Default launch restored.",
  "geprüft ·": "verified ·",
  "fehlen oder sind verändert": "missing or modified",
  "Alle Dateien in Ordnung.": "All files verified.",
  "Spiel gestartet.": "Game launched.",
  "Dateien werden kopiert und geprüft …": "Copying and verifying files …",
  "Spieldateien werden geprüft …": "Verifying game files …",
  "Spieldateien werden repariert …": "Repairing game files …",
  "Steigende Punkte": "Increasing points",
  "1 Punkt pro Sieg": "1 point per win",
  Punktesystem: "Scoring",
  "Wähle eine Spielsammlung in der Regie.": "Choose a game collection in Host.",
  "Eventspiele vorbereiten": "Prepare event games",
  "Rad drehen ↗": "Spin wheel ↗",
  "Auslosung abbrechen": "Cancel draw",
  "Taktikpause in Sekunden": "Strategy time in seconds",
  "Countdown starten": "Start countdown",
  "Countdown neu starten": "Restart countdown",
  Pausieren: "Pause",
  Fortsetzen: "Resume",
  "Countdown abbrechen": "Cancel countdown",
  "Taktikpause überspringen": "Skip strategy break",
  "Match starten": "Start match",
  "Welches Team hat gewonnen?": "Which team won?",
  "Match neu starten": "Restart match",
  "Match neu starten?": "Restart match?",
  "Match abbrechen": "Abort match",
  "Match ohne Wertung abbrechen und zur Startfreigabe zurückkehren?":
    "Abort without scoring and return to match setup?",
  "Endstand anzeigen": "Show final standings",
  "Nächste Runde": "Next round",
  "Ergebnis zurücknehmen": "Undo result",
  "Siegpunkte dieser Runde zurücknehmen und das Ergebnis neu erfassen?":
    "Remove this round’s points and enter a new result?",
  "Event fortsetzen": "Resume event",
  Umbenennen: "Rename",
  "Punkte setzen": "Set points",
  Aktiv: "Active",
  Aufstellung: "Roster",
  "für dieses Event ausgewählt.": "selected for this event.",
  "Füge deiner Bibliothek Spiele hinzu und wähle vor dem ersten Beitritt die Titel für das Glücksrad.":
    "Add games to your library and choose titles for the wheel before anyone joins.",
  Rundennummer: "Round number",
  "Rundennummer setzen": "Set round number",
  "Beitritt während der Runde auf die Ersatzbank erlauben":
    "Allow mid-round joins on the bench",
  "Siegpunkte dieser Runde (0 = Punktesystem)":
    "Points for this round (0 = scoring scheme)",
  "Rundenwert setzen": "Set round value",
  "Spiel gezielt auswählen oder wiederholen": "Choose or replay a game",
  "Gewähltes Spiel auslosen": "Draw selected game",
  "Runde ohne Wertung beenden": "End round without scoring",
  "Ohne Punkte zur Lobby zurückkehren? Bereits enthüllte Spiele bleiben sichtbar.":
    "Return to the lobby without scoring? Revealed games will stay visible.",
  "Event jetzt beenden und Endstand anzeigen?":
    "End event and show final standings?",
  "Teams neu auslosen": "Shuffle teams",
  "Aktive Spieler neu auf die Teams verteilen?":
    "Redistribute active players among teams?",
  Regeln: "Rules",
  "Anzahl Teams": "Team count",
  "Spielregeln speichern": "Save game rules",
  "Bereite zuerst eine Sammlung vor.": "Prepare a collection first.",
  "Server beenden": "Stop server",
  "Matchserver starten": "Start match server",
  "Adresse oder Verbindungsanleitung": "Address or connection instructions",
  "Für alle anzeigen": "Show everyone",
  "Für externe Server kannst du hier die Adresse eintragen.":
    "Enter an external server address here.",
  "Nach der Enthüllung kannst du die Serveradresse an alle Spieler senden.":
    "After the reveal, send the server address to all players.",
  "Gesamtpunkte für": "Total points for",
  "Bitte eine ganze Punktzahl eingeben.": "Enter a whole number.",
  "Matchserver für alle beenden?": "Stop the match server for everyone?",
  Auswahl: "Selection",
  "Aktiv ·": "Active ·",
  "Frisch entpackt testen": "Test clean extraction",
  "LAN-Server starten": "Start LAN server",
  "Auch bei der Generalprobe ist der Server im LAN sichtbar.":
    "The server is visible on the LAN during rehearsal too.",
  Spielprotokoll: "Game log",
  "Sitzung beenden": "End session",
  "wird beendet": "stopping",
  "Protokoll wird geladen …": "Loading log …",
  "Suche über mDNS und UDP …": "Searching via mDNS and UDP …",
  "Keine Regie gefunden. Netzwerk, Firewall und UDP-Broadcast prüfen.":
    "No controller found. Check network, firewall and UDP broadcast.",
  "Systemdienst entfernen?": "Remove system service?",
  "Optionalen Systemdienst für dieses Benutzerprofil installieren? Er startet beim Systemstart und benötigt einmalig Administratorrechte.":
    "Install the optional service for this profile? It starts at boot and needs administrator privileges once.",
  "Dienst entfernen": "Remove service",
  "● Virtuelles LAN": "● Virtual LAN",
  "Privates LAN erstellen": "Create private LAN",
  "Mit Code verbinden": "Connect with code",
  "Netzwerk schließen": "Close network",
  "Adapter wird vorbereitet …": "Preparing adapter …",
  "LAN-Suche manuell": "Manual LAN discovery",
  "LAN-Suche automatisch": "Automatic LAN discovery",
  "Broadcast-Weiterleitung aktiv": "Broadcast forwarding active",
  "Wird vorbereitet …": "Preparing …",
  STARTET: "STARTING",
  REGIE: "HOST",
  VERBUNDEN: "CONNECTED",
  "WARTE AUF REGIE": "WAITING FOR HOST",
  "· Keine Verbindung zur Regie": "· No connection to host",
  "· Paketverlust erhöht. Netzwerk prüfen.":
    "· Elevated packet loss. Check the network.",
  "· Indirekte Verbindung. UDP-Erreichbarkeit prüfen.":
    "· Indirect connection. Check UDP reachability.",
  "gemeldet.": "as address.",
  "Lokale Adressen werden in der Einladung mitgesendet.":
    "Local addresses are included in the invitation.",
  Mitspieler: "Players",
  Direkt: "Direct",
  "Über Zwischenstation": "Relayed",
  "% Verlust": "% loss",
  Abgelaufen: "Expired",
  "· bis": "· until",
  Entziehen: "Revoke",
  "Noch keine Gegenstelle verbunden.": "No peers connected yet.",
  "Bitte den Netzwerkhelfer freigeben …": "Authorize the network helper …",
  "Einladung direkt an das Gerät gesendet.":
    "Invitation sent directly to the device.",
  "Virtueller Adapter entfernt.": "Virtual adapter removed.",
  "Netzwerk für alle schließen? Alle Einladungen verfallen.":
    "Close the network for everyone? All invitations will expire.",
  "Virtuelles LAN verlassen?": "Leave virtual LAN?",
  "Adapter neu einrichten? Alle benötigen neue Einladungen.":
    "Reinstall adapter? Everyone will need new invitations.",
  "Adapter mit diesen Einstellungen neu einrichten?":
    "Reinstall adapter with these settings?",
  "Zugang für diese Person entziehen?": "Revoke access for this person?",
  "Kopiert.": "Copied.",
  "Zum Kopieren markieren.": "Select to copy.",
  "· ca.": "· approx.",
  "Fehlt:": "Missing:",
  "Zu wenig Speicherplatz": "Insufficient disk space",
  "Cache zu klein": "Cache too small",
  "Hardware prüfen": "Check hardware",
  Paketfehler: "Package error",
  "% geladen": "% downloaded",
  "Entpacken …": "Extracting …",
  Bank: "Bench",
  Prüfen: "Check",
  Bereit: "Ready",
  "geladen ·": "downloaded ·",
  Frei: "Free",
  "Noch keine Teilnehmer.": "No participants yet.",
  "Nur Sicherungen aus vertrauenswürdiger Quelle übernehmen. Alte Regie beendet?":
    "Only restore trusted backups. Is the old controller stopped?",
  "Blöcke werden geprüft und kopiert …": "Verifying and copying blocks …",
  "Das Finale": "Final standings",
  "Pkt. ·": "pts ·",
  Siege: "Wins",
  "🏆 Spitzenplatz": "🏆 Top spot",
  "✨ Dreifacher Sieg": "✨ Triple win",
  Unbesiegt: "Undefeated",
  Runde: "Round",
  PAUSE: "BREAK",
  "Gleich geht’s weiter": "Back soon",
  "Downloads pausieren": "Pause downloads",
  Empfang: "Download",
  "gemeinsam genutzt": "shared",
  "· Matchlimit aktiv": "· Match limit active",
  "· Vorab": "· Preload",
  "Priorität entfernen": "Clear priority",
  "Bevorzugt laden": "Prioritize",
  "Keine Event-Downloads.": "No event downloads.",
  Gespeichert: "Saved",
  "mögliche Startdateien. Auswahl prüfen.":
    "possible executables. Check selection.",
  "Steam-App-ID eingeben": "Enter Steam app ID",
  "Shopdaten werden geladen …": "Fetching store details …",
  "Shopdaten prüfen. Fehlende Bilder und Hardwarewerte ergänzen.":
    "Check store details. Add missing images and hardware requirements.",
  "Bitte einen Ordner ablegen oder den Pfad eintragen.":
    "Drop a folder or enter a path.",
  Kopiere: "Copying",
  "Kopieren fehlgeschlagen ·": "Copy failed ·",
  "Internet pausieren": "Pause internet",
  "Internet fortsetzen": "Resume internet",
  Freigegeben: "Shared",
  Vorabdownload: "Preload",
  "Code kopiert.": "Code copied.",
  "Markierten Code kopieren.": "Copy selected code.",
  "Archiv und Internetverbindung werden vorbereitet …":
    "Preparing archive and internet connection …",
  "Sende den Gerätecode an die Moderation.":
    "Send the device code to the host.",
  "Sende diese Einladung an den Spieler.":
    "Send this invitation to the player.",
  "Einladung angenommen.": "Invitation accepted.",
  "Alte Auswahl · neue Freigabe erstellen":
    "Old selection · create a new share",
  "Freigabe gespeichert. Ordner auf dem Verteiler bestätigen.":
    "Share saved. Confirm the folder on the distributor.",
  "Regie getrennt. Spielerfreigaben direkt am Verteiler entfernen.":
    "Controller disconnected. Remove player shares on the distributor.",
  "Einladung kopiert.": "Invitation copied.",
  "Markierte Einladung kopieren.": "Copy selected invitation.",
  "Verbindung unterbrochen": "Connection lost",
  "Auswählen …": "Choose …",
  "Bitte eine Datei im gewählten Spielordner auswählen.":
    "Select a file inside the game folder.",
  Systemsprache: "System language",
  "Hardware erkannt": "Hardware detected",
  "Hardware wird geprüft …": "Checking hardware …",
  "Event verbunden": "Connected to event",
  "Kein aktives Event": "No active event",
  "Bereits mit einem Event verbunden.": "Already connected to an event.",
  Stabil: "Stable",
  "Update verfügbar ·": "Update available ·",
  "Neue Version verfügbar.": "New version available.",
  "Updates über die Installationsquelle beziehen.":
    "Get updates from your installation source.",
  "Jetzt installieren und neu starten": "Install now and restart",
  "Nach Updates suchen": "Check for updates",
  "/ SIEG": "/ VICTORY",
  frei: "free",
  von: "of",
  Abgebrochen: "Canceled",
  herunterladen: "download",
  relativ: "relative",
  noch: "still",
};
let english = navigator.language?.startsWith("en");
function translatedText(value) {
  const key = value.trim().replace(/\s+/g, " ").replaceAll("&amp;", "&");
  return Object.hasOwn(translations, key)
    ? value.replace(value.trim(), translations[key])
    : value;
}
// Called only on UI literals. Never process interpolated game data, names or logs.
function t(value) {
  if (!english) return value;
  return value
    .replace(
      /((?:aria-label|placeholder|title)=")([^"]+)"/g,
      (_, prefix, text) => prefix + translatedText(text) + '"',
    )
    .split(/(<[^>]*>?)/)
    .map((s) =>
      s.startsWith("<")
        ? s
        : s.replace(
            /(^[^>]*>)?([^>]*)$/,
            (_, prefix, text) => (prefix || "") + translatedText(text),
          ),
    )
    .join("");
}
function applyLanguage(language) {
  english = (language || navigator.language || "de").startsWith("en");
  document.documentElement.lang = english ? "en" : "de";
  if (!english) return;
  const nodes = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (nodes.nextNode()) {
    const node = nodes.currentNode;
    if (node.nodeValue.trim()) node.nodeValue = translatedText(node.nodeValue);
  }
  for (const attr of ["aria-label", "placeholder", "title"])
    for (const el of document.querySelectorAll("[" + attr + "]"))
      el.setAttribute(attr, translatedText(el.getAttribute(attr)));
}
