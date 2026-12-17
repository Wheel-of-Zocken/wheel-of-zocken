# Party controls

## Before the event

Open **Bibliothek → Spiel hinzufügen** in controller mode. Enter a folder path or drop a folder onto the form. Dropping copies the files into temporary storage until the app exits. Use the original path for large archives and native Unix executables with special permissions. Select **Startdateien suchen** and verify the detected entry.

A Steam App ID lets the controller request artwork and minimum requirements from the public store. Availability varies. Check the imported text for spoilers and confirm the numerical requirements before saving. Add separate native platform directories, common files or a bundled compatibility runtime as needed. For a second mode, choose an existing base game. Enter arguments one per line and environment variables as NAME=VALUE. Never include secrets. See [launch profiles](profiles.md).

Use **Frisch entpackt testen** for a fresh temporary installation of the packaged client. It runs under your normal account and can access your files. Only launch trusted content. Test the dedicated server separately from the same game page.

## During play

**Regie → Startklar?** shows self-reported player status. Reports expire after 15 seconds. The optional draw filter requires complete downloads and passing hardware checks for every active player. Unknown requirements need moderator review. Space estimates exclude temporary runtime expansion. No private readiness data appears on the projector.

Open **Downloads** from the header or library. The chart samples incoming Syncthing bytes and verified cache or extraction bytes. Hard links can make cache throughput exceed physical writes. Peer totals cover this process. Priority requests use existing Syncthing connections. Match throttling caps receive and send at 256 and 128 KiB/s respectively, preserving lower manual limits.

**Regie → Show, Pausen & Wiederherstellung** controls wheel colors, sound and a timed projector intermission. Breaks leave round timers running. The final standings include round results and player awards.

## Recovery and controller handoff

The controller saves each event transaction. Reopen the same event to continue. Countdown deadlines use wall time. Restart any game server manually. The last moderator decision can be undone until a newer transaction or reveal supersedes it.

1. Stop the match server. Pick a private destination and choose **Event sichern**. Keep the event unchanged while copying.
2. Transfer the resulting Zockrad folder securely. It contains all scheduled game blocks, decryption keys and player credentials. Keep it outside Syncthing distribution folders. Unscheduled games, player installs and machine settings remain on their original computers.
3. Quit the old controller through the tray. On the new machine, start a controller with an empty lobby, select the exported folder and choose **In leere Lobby übernehmen**. Only restore trusted exports.
4. LAN clients look for the matching event and challenge the new controller before reconnecting. Where discovery cannot cross networks, enter the new address. Recreate any virtual LAN and send fresh invitations.

## Optional LAN service

**Virtuelles LAN → Dienst einrichten** registers an OS service after administrator approval. It supports one paired user profile and listens on loopback TCP 47832. The client signs each request with a private key in its profile. The adapter runs only during a LAN session. Close the LAN and use **Dienst entfernen** before uninstalling or changing the paired user.

Direct in-app updates pass the release signature and new helper to the service for independent verification. The service launcher itself stays installed. Reinstall the service to replace that launcher or after a manual package replacement that changes the helper. [NixOS](nix.md) can use the system package directly. Without service registration, starting a virtual LAN requests elevation as needed. Downloads work independently of the LAN service.

Use **LAN-Suche testen** to check controller discovery by mDNS and UDP. The connection panel shows direct or relayed paths, latency variation and loss. Individual games may use their own discovery protocols.
