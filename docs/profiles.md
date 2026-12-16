# Game profiles

Use **Bibliothek → Spiel hinzufügen** for individual games. To import several at once, prepare a JSON array like the one below. Paths are relative to the JSON file. Keep this file and the controller's event data private.

```json
[
  {
    "Alias": "blue-moon",
    "Name": "Tournament",
    "Rules": "Win three rounds.",
    "Requirements": "64-bit Linux, 8 GiB RAM",
    "Minimum": {"linux": {"RAMMiB": 8192}},
    "Teams": 2, "MinPerTeam": 1, "MaxPerTeam": 5,
    "Cover": "cover.png",
    "Common": "assets",
    "Platforms": {"linux": {"Directory": "linux", "Entry": "bin/play"}},
    "ServerDirectory": "server",
    "Profile": {
      "Args": ["--fullscreen"],
      "JoinArgs": ["--connect", "{address}"],
      "Server": {
        "Entry": "bin/host", "Port": 31000, "Protocol": "udp",
        "OptionLabel": "Arena", "Choices": ["north", "south"],
        "Args": ["--port", "{port}", "--arena", "{choice}"],
        "ReadyLog": "bin/host.log", "ReadyContains": ["Listening"]
      }
    }
  },
  {
    "Base": "blue-moon", "Alias": "red-star",
    "Name": "Practice", "Rules": "First team to score wins.",
    "Profile": {"Args": ["--practice"]}
  }
]
```

- Supply a PNG, JPEG or WebP cover up to 2 MiB. Use `windows`, `linux` or `darwin` for macOS. A platform's own `Profile` overrides the top-level profile.
- Zockrad merges the contents of `Common` and the selected platform directory. Only a server installation gets the contents of `ServerDirectory`. Avoid overlapping paths. In this example provide `linux/bin/play` and `server/bin/host`.
- Use portable executables or package launch scripts and their dependencies with the game. Paths inside the package use forward slashes. For Windows games, `Runner` can select `proton` on Linux or `mac-wine` on macOS. The controller downloads and bundles these runtimes. Check compatibility on the target hardware.
- Each argument is one string, or one line in the UI. Zockrad passes arguments directly without shell evaluation. Joining adds `JoinArgs` with `{host}`, `{port}` or `{address}` (host and port). Server arguments can also use `{choice}` from the configured list.
- A server requires an entry and port. Use `tcp` or `udp`. With a readiness log, all markers must appear within 120 seconds. Omit both log fields to check only that the process stays alive for half a second.
- Reference an earlier alias with `Base` to reuse its encrypted game files, artwork, requirements and team sizes. Variants have separate installations. Supply each variant's complete profile and any server directory again.

During startup, **Serverprotokoll** shows preparation stages and the last 32 KiB of the configured readiness log. **Logordner öffnen** opens its directory. The projector and other players do not receive these diagnostics.

## Archive format

Zockrad compresses each file with Zstandard (ZIP method 93, Better preset) before encrypting the archive in blocks. The ZIP index lets verification and repair read individual files. All participants need a Zstandard-capable Zockrad build. Reimport collections created with older compression methods from their source directories and renew distribution shares. Repacked games require a new download.
