# Zockrad

**Fun & games for LAN parties.** Spin the wheel, reveal a game, shuffle teams and keep score. The moderator controls the event from a private desktop window and can put the wheel, countdown and standings on a projector.

[Download snapshots](https://github.com/Zockrad/Zockrad/releases) for Windows, macOS or Linux (x64 and ARM64). Choose English or German in **Settings**. Portable builds run without administrator rights. Windows needs WebView2 and Linux needs WebKitGTK 4.1.

Use **Settings** for startup, notifications, storage, network checks and diagnostic exports. Right-click a game or player for quick actions.

Select the **Zockrad logo** to check for updates. Direct desktop installs check automatically and stay on their snapshot or stable channel. Download a verified update and restart when ready. For Nix, Homebrew, DEB and RPM, use your package manager.

On x64 or ARM64 Linux, run `nix run github:Zockrad/Zockrad` or [add the flake to NixOS](docs/nix.md). Main builds are available through Cachix.

## Host a party

See [party controls](docs/party.md) for packaging, downloads, the readiness dashboard, projector breaks, controller handoff and optional LAN service setup.

1. In **Events**, name a new event or open a saved one with **Prepare**. In **Library → Add game**, add portable games you have permission to share. Zockrad ships without games. [Configure launch commands, servers and shared game files](docs/profiles.md).
2. Pick games in **Event selection** and rehearse from the library. Choose **Events → Start event** when ready. Stop hosting to switch events.
3. Before the party, choose **Invite online → Create code** for each player. They choose **Use event code**, enter their name and paste the code within three minutes. Syncthing preloads encrypted games automatically.
4. At the venue, reopen Zockrad to resume. New players choose **On the local network**. Zockrad discovers it via DNS-SD over mDNS (`_zockrad._tcp.local.`) and UDP broadcast. If discovery fails, enter the controller address manually (port 47831).
5. If someone plays from home, everyone enables **Remote play**. The host invites each player from the virtual LAN panel.
6. Each game in **Bibliothek** has a hardware indicator, even before reveal. Select a game for details. Encrypted files sync ahead of the reveal. Spin the wheel to unlock a game, start practice and record the winning team. Players can later launch or host unlocked games from their library.

Only join trusted events. Games and scripts run with your account's permissions. The optional EasyTier virtual LAN needs elevated setup. Event and game traffic prefers direct UDP, with [participant and optional public relay fallback](docs/party.md#connection-fallback). File sharing works independently over LAN or the internet.

## Add a Syncthing distribution node

Any computer running standard Syncthing can serve encrypted files without Zockrad, game keys or a player slot.

1. Copy the node's device ID from **Actions → Show ID** in Syncthing.
2. In **Regie → Syncthing-Verteiler**, enter that ID and select the **players'** operating system. Supply a LAN address (default port 22000) or enable internet sharing with discovery and relays.
3. On the node, add the controller using the displayed ID. Accept each offered folder in an empty directory as **Receive Only**. Let it finish syncing.
4. Ask each player for their device code under **Spiele vorab laden**. Add the part after the last slash as a device on the node and share the matching folder with it. For remote downloads, send the player the node invitation.

Once synced, the node can serve downloads while the controller is offline. Refresh shares after changing the schedule. The controller must be online for reveals.

## Development

Run `go test -race -tags noassets ./...` and `go run -tags noassets . -controller`. See [AGENTS.md](AGENTS.md) for contribution rules. Successful main builds publish numbered alpha snapshots. Verify signatures with the [public key](packaging/zockrad.asc).
