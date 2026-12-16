# Zockrad

## Rule #1 — NEVER, EVER put game-specific code in Zockrad

Zockrad is a generic platform for hosting competitive gaming events. Each round reveals a game, assigns teams and awards points.

A normal user must be able to add, launch and host a game or game mode without changing Go code, editing the application UI, recompiling or releasing Zockrad. Distribute launch scripts, executable paths, command-line flags and configuration with the game. Keep game-specific dependencies, presets, requirements, maps, rules, readiness checks and artwork in external collection data or the game package.

Never branch on game titles, aliases, executable names or modes in the app, including in migrations and defaults. Never embed a game in the client. If a collection needs a new capability, implement a reusable mechanism, test it with a neutral fixture and document how to configure it.

Keep private profiles and keys off the public stage. A game or server process may start only after an explicit local action. Treat launch scripts as executable content.

## Pull requests

Steward each pull request through merge. Monitor checks and reviews, resolve failures and verify the merged state unless the user asks to stop earlier.
