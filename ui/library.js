"use strict";
if (!stage) {
  const panel = $("library"),
    content = $("libContent"),
    status = $("libStatus");
  const api = (Op, data = {}) => request("/library", { Op, ...data });
  let info,
    busy = false;
  const free = (n) =>
    n >= 0 ? formatBytes(n) + t(" frei") : t("Freier Speicher unbekannt");
  const btn = (label, action, primary = false) =>
    '<button type="button" data-lib="' +
    action +
    '" class="' +
    (primary ? "primary" : "") +
    '">' +
    label +
    "</button>";
  async function perform(task, message = t("Bitte warten …")) {
    if (busy) return;
    busy = true;
    content.inert = true;
    $("libSearch").disabled = true;
    status.textContent = message;
    let active = true;
    const timer = setInterval(async () => {
      try {
        const p = await api("progress");
        if (!active || !p) return;
        const fmt = (n) => (p.Bytes ? formatBytes(n) : n);
        status.textContent =
          t(p.Label) + " · " + fmt(p.Done) + " / " + fmt(p.Total);
        const bar = document.createElement("progress");
        bar.max = p.Total || 1;
        bar.value = p.Done;
        status.append(bar);
        const cancel = document.createElement("button");
        cancel.textContent = t("Abbrechen");
        cancel.onclick = () => safe(() => api("cancel"));
        status.append(cancel);
      } catch {}
    }, 800);
    try {
      const result = await task();
      status.textContent = result || "";
    } catch (e) {
      status.textContent = e.message;
    } finally {
      active = false;
      clearInterval(timer);
      busy = false;
      content.inert = false;
      $("libSearch").disabled = false;
    }
  }
  let game,
    kind,
    folder,
    screen = "home",
    filter = "all",
    ordering = "name",
    catalog;
  const list = () => info?.Items || [];
  const matches = (text) =>
    text.toLowerCase().includes($("libSearch").value.trim().toLowerCase());
  // Private catalog titles never enter the shared event view.
  const sourceGames = () =>
    local.Host && local.Desk?.Catalog
      ? local.Desk.Catalog
      : local.View?.Games || [];
  function pendingGames() {
    if (filter !== "all") return [];
    const known = new Set(
      list()
        .filter((g) => g.Current)
        .map((g) => g.Alias),
    );
    return sourceGames().filter(
      (g) => !known.has(g.Alias) && matches((g.Name || "") + " " + g.Alias),
    );
  }
  function transferLabel(g) {
    const s = local.Status?.[g.Alias];
    if (local.Host && !s)
      return g.Alias + (g.Selected ? t(" · Im Event") : t(" · Katalog"));
    if (g.Available === false) return t("Nicht für diese Plattform");
    if (s?.Error) return s.Error;
    if (!local.Player)
      return g.Name
        ? t("Zum Download beitreten")
        : t("Verschlüsselt · im Event");
    if (!s?.Total) return t("Wartet auf Download");
    if (s.Have < s.Total)
      return "Download · " + Math.floor((100 * s.Have) / s.Total) + " %";
    if (!g.Name) return t("Vollständig · verschlüsselt");
    return s.Ready ? t("Spielbereit") : t("Wird entpackt");
  }
  function checkFor(g) {
    return (
      (!g.ID || g.Current ? local.Compatibility?.[g.Alias] : null) ||
      g.Compatibility
    );
  }
  function fitIcon(g) {
    const fit = checkFor(g);
    const state = fit?.State || "unknown";
    const label = "Hardware · " + fitLabels[state];
    const hint = (fit?.Checks || [])
      .filter((c) => c.State !== "pass")
      .map((c) => c.Label + " · " + c.Detail)
      .join("\n");
    return (
      '<i class="tileFit ' +
      state +
      '" role="img" aria-label="' +
      esc(label) +
      '" title="' +
      esc(label + (hint ? "\n" + hint : "")) +
      '">' +
      { pass: "✓", fail: "×", unknown: "?" }[state] +
      "</i>"
    );
  }
  function gameHardware(g) {
    return (
      t('<section class="libBlock"><h3>Systemanforderungen</h3>') +
      (g.Requirements ? "<p>" + esc(g.Requirements) + "</p>" : "") +
      hardwareCard(checkFor(g)) +
      "</section>"
    );
  }
  function pendingTile(g) {
    const title = esc(g.Name || g.Alias);
    const index = sourceGames().indexOf(g);
    return (
      '<button class="libTile pending" data-lib="archive" data-index="' +
      index +
      '">' +
      (g.Name
        ? art(g)
        : '<span class="mystery shade' +
          (index % 4) +
          t('"><b>?</b><small>NR. ') +
          String(index + 1).padStart(2, "0") +
          "</small></span>") +
      fitIcon(g) +
      "<span>" +
      title +
      '</span><small></small><progress aria-label="Download ' +
      title +
      '"></progress></button>'
    );
  }
  function updateTransfers() {
    for (const tile of content.querySelectorAll(".pending")) {
      const g = sourceGames()[tile.dataset.index];
      if (!g) continue;
      const s = local.Status?.[g.Alias];
      tile.querySelector(":scope > small").textContent = transferLabel(g);
      const bar = tile.querySelector("progress");
      bar.hidden = !s?.Total;
      bar.max = s?.Total || 1;
      bar.value = s?.Have || 0;
    }
  }
  function eventState() {
    return JSON.stringify([
      local.View?.ID,
      !!local.Hardware,
      local.Compatibility,
      local.Desk?.Catalog,
      local.Host,
      local.Player,
      local.View?.Games?.map((g) => [
        g.Alias,
        g.Name,
        local.Status?.[g.Alias]?.Ready,
      ]),
    ]);
  }
  let lastEvent;
  const active = () =>
    list().filter(
      (g) =>
        (filter === "all" ||
          (filter === "favorites" ? g.Favorite : g.Installed)) &&
        matches(g.Name + " " + g.Alias),
    );
  function show(title, html, where) {
    screen = where || "browse";
    content.hidden = screen === "checks";
    $("libChecks").hidden = screen !== "checks" && screen !== "details";
    $("cards").hidden = !content.hidden;
    if (!content.hidden) delete $("libChecks").dataset.alias;
    if (!$("libChecks").hidden) renderCompatibility(local.View?.Games || []);
    panel
      .querySelectorAll(".libHead [data-lib]")
      .forEach((b) =>
        b.classList.toggle(
          "current",
          b.dataset.lib ===
            (["home", "details"].includes(screen)
              ? "reload"
              : screen === "add"
                ? "catalog"
                : screen),
        ),
      );
    content.innerHTML = (title ? "<h2>" + esc(title) + "</h2>" : "") + html;
    content.parentElement.scrollTop = 0;
    rail();
    updateFreePlay();
  }
  function rail() {
    $("libList").innerHTML = active()
      .map(
        (g) =>
          '<button class="' +
          (screen === "details" && g.ID === game?.ID ? "current" : "") +
          '" data-lib="item" data-id="' +
          g.ID +
          '"><img alt="" loading="lazy" src="' +
          esc(g.Custom || g.Cover || g.Poster || "/ui/mark.svg") +
          '"><span>' +
          esc(g.Name) +
          "</span>" +
          (g.Favorite ? "★" : "") +
          "</button>",
      )
      .join("");
    $("libList").insertAdjacentHTML(
      "beforeend",
      pendingGames()
        .map(
          (g) =>
            '<button data-lib="archive" data-index="' +
            sourceGames().indexOf(g) +
            '">◇ <span>' +
            esc(g.Name || g.Alias) +
            "</span></button>",
        )
        .join(""),
    );
    panel
      .querySelectorAll(".libFilters button")
      .forEach((b) => b.classList.toggle("current", b.dataset.lib === filter));
  }
  function art(g) {
    const poster = g.Custom || g.Poster;
    if (poster)
      return (
        '<img class="libPoster" alt="" loading="lazy" src="' +
        esc(poster) +
        '">'
      );
    return (
      '<span class="libIllustration"><small>✦　fun &amp; games</small>' +
      (g.Cover
        ? '<img loading="lazy" alt="" src="' + esc(g.Cover) + '">'
        : '<img alt="" src="/ui/mark.svg">') +
      "<b>" +
      esc(g.Name) +
      "</b></span>"
    );
  }
  function tile(g) {
    return (
      '<button data-lib="item" data-id="' +
      g.ID +
      '" class="libTile">' +
      art(g) +
      fitIcon(g) +
      "<span>" +
      (g.Favorite ? "★ " : "") +
      esc(g.Name) +
      "</span><small>" +
      esc(
        g.Running ? t("Läuft") : g.Installed ? g.Alias : t("Dateien fehlen"),
      ) +
      "</small></button>"
    );
  }
  function home() {
    const games = active(),
      pending = pendingGames();
    const recent = games
      .filter((g) => g.LastPlayed)
      .sort((a, b) => b.LastPlayed - a.LastPlayed);
    if (ordering === "recent")
      games.sort((a, b) => b.LastPlayed - a.LastPlayed);
    const recentRow =
      recent.length && filter === "all" && !$("libSearch").value
        ? t('<h3>Zuletzt gespielt</h3><div class="recentRow">') +
          recent
            .slice(0, 4)
            .map(
              (g) =>
                '<button data-lib="item" data-id="' +
                g.ID +
                '"><img alt="" src="' +
                esc(g.Cover || g.Custom || "/ui/mark.svg") +
                '">' +
                fitIcon(g) +
                "<span>" +
                esc(g.Name) +
                "</span></button>",
            )
            .join("") +
          "</div>"
        : "";
    show(
      "",
      recentRow +
        '<div class="libLine"><h2>' +
        {
          all: t("Alle Spiele"),
          favorites: t("Favoriten"),
          installed: t("Installiert"),
        }[filter] +
        " <small>" +
        (games.length + pending.length) +
        t(
          '</small></h2><select aria-label="Sortierung" id="libSort"><option value="name">Name A–Z</option><option value="recent">Zuletzt gespielt</option></select></div>',
        ) +
        (pending.length
          ? (local.Host
              ? t("<h3>Spiele der Regie</h3>")
              : t("<h3>Eventspiele · noch nicht installiert</h3>")) +
            '<div class="shelf">' +
            pending.map(pendingTile).join("") +
            "</div>"
          : "") +
        (games.length
          ? (pending.length ? t("<h3>Meine Spiele</h3>") : "") +
            '<div class="shelf">' +
            games.map(tile).join("") +
            "</div>"
          : pending.length
            ? ""
            : list().length || local.View?.Games?.length
              ? t("<p>Keine passenden Spiele gefunden.</p>")
              : t(
                  '<div class="emptyShelf"><img alt="" src="/ui/mark.svg" width="72"><h3>Dein Regal wartet auf die erste Runde.</h3><p>Nach der Enthüllung und dem Download findest du deine Spiele hier.</p>',
                ) +
                (local.Host
                  ? btn(t("Event-Auswahl öffnen"), "catalog", true)
                  : btn(t("Downloads anzeigen"), "downloads", true)) +
                "</div>"),
      "home",
    );
    updateTransfers();
    $("libSort").value = ordering;
    $("libSort").onchange = (e) => {
      ordering = e.target.value;
      home();
    };
  }
  function details(g) {
    game = g;
    const played = g.LastPlayed
      ? new Date(g.LastPlayed).toLocaleDateString(document.documentElement.lang)
      : t("Noch nie");
    const duration =
      g.PlayedMS < 60000
        ? g.LastPlayed
          ? "< 1 Min."
          : "–"
        : Math.round(g.PlayedMS / 60000) + " Min.";
    const cover = g.Cover || g.Custom || g.Poster;
    show(
      "",
      '<div class="libBanner">' +
        (cover ? '<img alt="" src="' + esc(cover) + '">' : "") +
        "<div><small>" +
        esc(g.Alias) +
        "</small><h2>" +
        esc(g.Name) +
        "</h2></div></div>" +
        '<div class="libPlay">' +
        (g.Running
          ? t("<button disabled>Spiel läuft</button>")
          : g.Installed
            ? btn(t("▶　Spielen"), "play", true)
            : btn(t("Reparieren"), "repair", true)) +
        t("<span>Zuletzt gespielt<b>") +
        played +
        "</b></span>" +
        (g.Runner === "web"
          ? ""
          : t("<span>Spielzeit<b>") + duration + "</b></span>") +
        btn(g.Favorite ? t("★ Favorit") : t("☆ Favorit"), "favorite") +
        "</div>" +
        (g.Server
          ? t('<section class="libBlock"><h3>Freies Spiel</h3>') +
            playPanel(g, false) +
            "</section>"
          : "") +
        gameHardware(g) +
        t(
          '<h3>Eigenschaften</h3><div class="libBlock"><h3>Installierte Dateien</h3><p>',
        ) +
        esc(g.Path) +
        '</p><div class="actions">' +
        btn(t("Ordner öffnen"), "open") +
        btn(t("Dateien prüfen"), "verify") +
        btn(t("Reparieren"), "repair") +
        t(
          '</div><p>Reparieren ersetzt geänderte Originaldateien und stellt fehlende Dateien wieder her. Zusätzliche Dateien bleiben erhalten.</p><div id="checkedFiles"></div></div>',
        ) +
        (g.Runner === "web"
          ? ""
          : t('<div class="libBlock"><h3>Startoptionen</h3><p>Standard: ') +
            esc(
              (g.Runner === "proton"
                ? "Proton · "
                : g.Runner === "mac-wine"
                  ? "Wine · "
                  : "") + g.Entry,
            ) +
            t(
              '</p><label>Startbefehl auf diesem PC<input id="libCommand" spellcheck="false" maxlength="2048" placeholder="%command%"></label><p><code>%command% -windowed</code> ergänzt den Standardstart. Alternativ einen Programmpfad mit Argumenten eingeben. Pfade mit Leerzeichen in Anführungszeichen setzen. Keine Shell.</p><div class="actions">',
            ) +
            btn(t("Speichern"), "save", true) +
            btn(t("Zurücksetzen"), "reset") +
            "</div></div>") +
        '<div class="libBlock posterEdit">' +
        art(g) +
        t(
          '<div><h3>Eigenes Poster</h3><p>Nur auf diesem PC · empfohlen 600 × 900 px · PNG, JPEG oder WebP bis 2 MiB</p><input aria-label="Poster wählen" type="file" id="posterFile" accept="image/png,image/jpeg,image/webp">',
        ) +
        (g.Custom ? btn(t("Original verwenden"), "resetArt") : "") +
        "</div></div>",
      "details",
    );
    if ($("libCommand")) $("libCommand").value = g.Command;
    $("posterFile").onchange = (e) => {
      const file = e.target.files[0];
      if (!file) return;
      perform(async () => {
        if (file.size > 2 * 1024 * 1024) throw Error(t("Maximal 2 MiB"));
        const res = await fetch("/library/art/" + g.ID, {
          method: "POST",
          headers: { "X-WOZ": "1" },
          body: file,
        });
        if (!res.ok) throw Error((await res.json()).error);
        g.Custom = "/library/art/" + g.ID + "/custom?" + Date.now();
        details(g);
        return t("Poster gespeichert.");
      });
    };
  }
  function storage() {
    const row = (label, key, data) =>
      "<section><h3>" +
      label +
      "</h3><span>" +
      formatBytes(data.Size) +
      " · " +
      free(data.Free) +
      "</span><p>" +
      esc(data.Path) +
      "</p>" +
      btn(t("Speicherort ändern"), "move-" + key) +
      "</section>";
    show(
      t("Speicher"),
      '<div class="libStorage">' +
        row(t("Spiele"), "games", info.Games) +
        row(t("Download-Cache"), "downloads", info.Downloads) +
        t(
          "</div><p>Alle Dateien des gewählten Bereichs werden zusammen verschoben. Geräteidentität und Regiedaten bleiben an ihrem bisherigen Ort.</p>",
        ),
      "storage",
    );
  }
  function eventShelf(state) {
    catalog = state;
    const games = state.Items || [];
    const count = games.filter((g) => g.Selected).length;
    show(
      "",
      t('<div class="libLine"><h2>Event-Auswahl</h2>') +
        (state.Editable ? btn(t("＋ Spiel hinzufügen"), "add", true) : "") +
        "</div>" +
        "<p>" +
        count +
        t(" von ") +
        games.length +
        (games.length === 1 ? t(" Spiel") : t(" Spielen")) +
        t(
          " im Event · Nur ausgewählte Spiele werden mit den Spielern geteilt.</p>",
        ) +
        (state.Error ? '<p role="alert">' + esc(state.Error) + "</p>" : "") +
        (state.Preparing
          ? t("<p>Die Regie bereitet Spiele vor …</p>")
          : !state.Editable
            ? t("<p>Die Auswahl ist nach dem ersten Beitritt gesperrt.</p>")
            : t(
                "<p>Nach Änderungen eine neue Einladung zum Vorabladen erstellen.</p>",
              )) +
        '<div class="shelf">' +
        games
          .map(
            (g) =>
              '<button data-lib="toggle" data-alias="' +
              esc(g.Alias) +
              '" aria-pressed="' +
              g.Selected +
              '" class="libTile" ' +
              (state.Editable ? "" : "disabled") +
              ">" +
              art(g) +
              fitIcon(g) +
              "<span>" +
              esc(g.Name) +
              "</span><small>" +
              esc(g.Alias) +
              "</small><strong>" +
              (g.Selected ? t("✓ Im Event") : t("＋ Hinzufügen")) +
              "</strong></button>",
          )
          .join("") +
        "</div>",
      "catalog",
    );
  }
  function addGame() {
    show(
      t("Spiel hinzufügen"),
      btn(t("← Event-Auswahl"), "catalog") +
        t(
          '<form class="libBlock" id="addGameForm"><label>Quelle<select id="gameSource"><option value="game">Portables PC-Spiel</option><option value="variant">Neuer Modus für ein vorhandenes Spiel</option><option value="file">Sammlungs-JSON</option></select></label><div id="recipe"></div><button class="primary">Zur Bibliothek hinzufügen</button></form>',
        ),
      "add",
    );
    function fields() {
      const field = (key, label, hint = "", required = true) =>
        "<label>" +
        label +
        '<input name="' +
        key +
        '" placeholder="' +
        hint +
        '" ' +
        (required ? "required" : "") +
        "></label>";
      const num = (key, label, value, max) =>
        "<label>" +
        label +
        '<input type="number" min="1" max="' +
        max +
        '" required name="' +
        key +
        '" value="' +
        value +
        '"></label>';
      const launch =
        t(
          '<details class="libBlock"><summary>Startoptionen &amp; LAN-Server</summary><p>Eine Zeile pro Argument. Leerzeichen bleiben erhalten. Nur Dateien aus vertrauenswürdigen Spielordnern starten.</p>',
        ) +
        t(
          '<label>Umgebung · eine Variable pro Zeile<textarea name="Environment" placeholder="NAME=WERT"></textarea></label>',
        ) +
        t(
          '<label>Startargumente<textarea name="Args" placeholder="--fullscreen"></textarea></label>',
        ) +
        field(
          "ServerEntry",
          t("Server-Startdatei im Paket"),
          "bin/server.exe",
          false,
        ) +
        field(
          "ServerDirectory",
          t("Zusätzlicher Serverordner zum Einpacken"),
          "optional",
          false,
        ) +
        t(
          '<div class="recipeGrid"><label>Port<input type="number" name="Port" min="1" max="65535"></label><label>Protokoll<select name="Protocol"><option value="udp">UDP</option><option value="tcp">TCP</option></select></label></div>',
        ) +
        t(
          '<label>Serverargumente<textarea name="ServerArgs" placeholder="--port&#10;{port}"></textarea></label>',
        ) +
        t(
          '<label>Argumente zum Beitreten<textarea name="JoinArgs" placeholder="--connect&#10;{address}"></textarea></label>',
        ) +
        t(
          "<p>{host} und {port} sind einzeln verfügbar. {address} enthält beides. {choice} übernimmt die ausgewählte Option.</p>",
        ) +
        field("OptionLabel", t("Name der Auswahl"), t("z. B. Karte"), false) +
        t(
          '<label>Optionen, eine pro Zeile<textarea name="Choices"></textarea></label>',
        ) +
        field(
          "ReadyLog",
          t("Logdatei relativ zum Spielordner"),
          "optional",
          false,
        ) +
        t(
          '<label>Bereit, sobald alle Zeilenabschnitte im Log stehen<textarea name="ReadyContains"></textarea></label></details>',
        );
      $("recipe").innerHTML =
        {
          game:
            '<div class="recipeGrid">' +
            t(
              '<label>Steam-App-ID (optional)<input id="steamID" inputmode="numeric"></label><button type="button" id="shopLookup">Cover und Mindestanforderungen abrufen</button><input type="hidden" name="SourceURL">',
            ) +
            field("Name", t("Spielname")) +
            field(
              "Alias",
              t("Alias · Kleinbuchstaben, Zahlen, Bindestrich"),
              "silver-fox",
            ) +
            t(
              '<div id="dropZone">Spielordner hier ablegen oder Pfad eintragen. Beim Ablegen entsteht eine temporäre Kopie.</div><button id="scanEntry" type="button">Startdateien suchen</button><datalist id="candidates"></datalist>',
            ) +
            field("Directory", t("Spielordner · vollständiger Pfad")) +
            field(
              "Entry",
              t("Startdatei relativ zum Spielordner"),
              "bin/game.exe",
            ) +
            t(
              '<label>Plattform<select name="Platform"><option value="windows">Windows</option><option value="proton">Windows + Linux mit Proton</option><option value="proton-wine">Windows + Linux mit Proton + macOS mit Wine</option><option value="linux">Linux</option><option value="darwin">macOS</option></select></label>',
            ) +
            t(
              "<details><summary>Weitere native Pakete</summary><p>Optional separate Plattformordner angeben. Bereits gewählte Plattformen werden ersetzt. Gemeinsame Dateien dürfen nicht doppelt enthalten sein.</p>",
            ) +
            field("Common", t("Gemeinsame Dateien"), "optional", false) +
            ["windows", "linux", "darwin"]
              .map(
                (k) =>
                  field(k + "Dir", k + t(" · Ordner"), "optional", false) +
                  field(k + "Exe", k + t(" · Startdatei"), t("relativ"), false),
              )
              .join("") +
            "</details>" +
            field("Requirements", t("Hardwareanforderungen"), "CPU, GPU, RAM") +
            t(
              "<details><summary>Automatischer Hardwarecheck</summary><p>Für alle gewählten Plattformen. Angaben aus dem Shop bitte prüfen.</p>",
            ) +
            ["RAMMiB", "CPUMHz", "VRAMMiB"]
              .map(
                (key) =>
                  "<label>" +
                  {
                    RAMMiB: "RAM · MiB",
                    CPUMHz: "CPU · MHz",
                    VRAMMiB: t("Grafikspeicher · MiB"),
                  }[key] +
                  '<input name="' +
                  key +
                  '" min="0" type="number"></label>',
              )
              .join("") +
            field(
              "CPUModels",
              t("CPU-Modelle"),
              t("mit Komma trennen"),
              false,
            ) +
            field(
              "GPUModels",
              t("GPU-Modelle"),
              t("mit Komma trennen"),
              false,
            ) +
            t(
              '<label><input type="checkbox" name="Vulkan"> Vulkan erforderlich</label></details>',
            ) +
            field("Cover", t("Cover · Bildpfad, Querformat")) +
            field(
              "Poster",
              t("Poster · Bildpfad, optional"),
              "600 × 900 px",
              false,
            ) +
            t(
              '</div><label>Spielregeln<textarea required name="Rules"></textarea></label><div class="recipeGrid">',
            ) +
            num("Teams", "Teams", 2, 32) +
            num("MinPerTeam", t("Mindestens je Team"), 1, 256) +
            num("MaxPerTeam", t("Höchstens je Team"), 8, 256) +
            t(
              "</div><p>Der gesamte Spielordner wird gepackt. Verwende einen eigenen Ordner ohne persönliche Dateien. Für eine Generalprobe danach „Frisch entpackt testen“ wählen.</p>",
            ),
          variant:
            t(
              '<p>Gemeinsame Spieldateien und Laufzeit werden wiederverwendet. Gib eigene Regeln und Startoptionen für den Modus an.</p><label>Grundspiel<select name="Base" required><option value="">Spiel auswählen</option>',
            ) +
            (local.Desk?.Catalog || [])
              .map(
                (g) =>
                  '<option value="' +
                  esc(g.Alias) +
                  '">' +
                  esc(g.Name) +
                  "</option>",
              )
              .join("") +
            "</select></label>" +
            field("Name", t("Name des Modus")) +
            field("Alias", t("Neuer Alias")) +
            t(
              '<label>Spielregeln<textarea required name="Rules"></textarea></label>',
            ),
          file: field("Path", t("Vollständiger Pfad zur Sammlungs-JSON")),
        }[$("gameSource").value] +
        ($("gameSource").value === "file" ? "" : launch);
      if ($("scanEntry")) window.setupStudio(status);
    }
    fields();
    $("gameSource").onchange = fields;
    $("addGameForm").onsubmit = (e) => {
      e.preventDefault();
      const data = Object.fromEntries(new FormData(e.target)),
        Mode = $("gameSource").value;
      const body = { Mode, CatalogOnly: true, Path: data.Path };
      if (Mode === "variant") {
        body.Mode = "game";
        body.Game = {
          Base: data.Base,
          Alias: data.Alias,
          Rules: data.Rules,
          Name: data.Name,
        };
      }
      if (Mode === "game") {
        const { Directory, Entry, Platform } = data;
        const recipe = Object.fromEntries(
          [
            "Alias",
            "Name",
            "Rules",
            "Cover",
            "Poster",
            "Teams",
            "MaxPerTeam",
            "MinPerTeam",
            "Requirements",
            "SourceURL",
          ].map((k) => [k, data[k]]),
        );
        for (const key of ["Teams", "MinPerTeam", "MaxPerTeam"])
          recipe[key] = Number(recipe[key]);
        const file = Entry.replaceAll("\\", "/");
        if (Platform.startsWith("proton")) {
          recipe.Common = Directory;
          recipe.Platforms = {
            windows: { Entry: file },
            linux: { Entry: file, Runner: "proton" },
          };
          if (Platform === "proton-wine")
            recipe.Platforms.darwin = { Entry: file, Runner: "mac-wine" };
        } else recipe.Platforms = { [Platform]: { Directory, Entry: file } };
        if (data.Common) {
          if (recipe.Common) {
            status.textContent = t(
              "Für Proton ist der Spielordner bereits die gemeinsame Basis.",
            );
            return;
          }
          recipe.Common = data.Common;
        }
        for (const platform of ["windows", "linux", "darwin"]) {
          const dir = data[platform + "Dir"],
            entry = data[platform + "Exe"];
          if (dir || entry) {
            if (!dir || !entry) {
              status.textContent =
                t("Ordner und Startdatei für ") + platform + t(" ergänzen.");
              return;
            }
            recipe.Platforms[platform] = {
              Directory: dir,
              Entry: entry.replaceAll("\\", "/"),
            };
          }
        }
        const m = {
          RAMMiB: +data.RAMMiB,
          CPUMHz: +data.CPUMHz,
          VRAMMiB: +data.VRAMMiB,
          Vulkan: !!data.Vulkan,
        };
        for (const key of ["CPUModels", "GPUModels"])
          if (data[key])
            m[key] = data[key]
              .split(",")
              .map((x) => x.trim())
              .filter(Boolean);
        if (Object.values(m).some(Boolean))
          recipe.Minimum = Object.fromEntries(
            Object.keys(recipe.Platforms).map((p) => [p, m]),
          );
        body.Game = recipe;
      }
      if (body.Game) {
        const lines = (key) => data[key].split(/\r?\n/).filter((s) => s.length);
        const profile = {
          Environment: lines("Environment"),
          Args: lines("Args"),
          JoinArgs: lines("JoinArgs"),
        };
        if (data.ServerEntry) {
          profile.Server = {
            Entry: data.ServerEntry.replaceAll("\\", "/"),
            Port: Number(data.Port),
            Protocol: data.Protocol,
            Args: lines("ServerArgs"),
            OptionLabel: data.OptionLabel,
            Choices: lines("Choices"),
            ReadyLog: data.ReadyLog.replaceAll("\\", "/"),
            ReadyContains: lines("ReadyContains"),
          };
          body.Game.ServerDirectory = data.ServerDirectory;
        } else if (
          data.ServerDirectory ||
          data.ServerArgs ||
          data.ReadyLog ||
          data.Choices ||
          data.Port
        ) {
          status.textContent = t("Bitte eine Server-Startdatei eintragen.");
          return;
        }
        body.Game.Profile = profile;
      }
      perform(async () => {
        await request("/collection", body);
        let state;
        do {
          await new Promise((r) => setTimeout(r, 500));
          state = await request("/catalog", {});
        } while (state.Preparing);
        if (state.Error) throw Error(state.Error);
        eventShelf(state);
        return t("Hinzugefügt. Wähle jetzt die Spiele für das Event.");
      }, t("Spiele werden vorbereitet …"));
    };
  }
  async function load(alias, section) {
    $("libCatalog").hidden = $("libAdd").hidden = !local.Host;
    const snapshot = eventState();
    info = await api("list");
    lastEvent = snapshot;
    if (section === "catalog") return eventShelf(await request("/catalog", {}));
    const g = alias && info.Items?.find((x) => x.Alias === alias && x.Current);
    if (g) details(g);
    else home();
    if (alias && !g)
      return t(
        "Nach dem vollständigen Download kannst du dieses Spiel verwalten.",
      );
  }
  function openLibrary(alias, section) {
    if (!panel.hidden) {
      if (alias && !busy) perform(() => load(alias));
      return;
    }
    switchArea(true);
    if (busy) return;
    if (
      !alias &&
      !section &&
      info &&
      lastEvent === eventState() &&
      content.childElementCount
    ) {
      if (screen === "home") updateTransfers();
      return;
    }
    $("libSearch").value = "";
    filter = "all";
    content.replaceChildren();
    perform(() => load(alias, section), t("Bibliothek wird eingelesen …"));
  }
  let eventScroll = 0;
  function switchArea(library) {
    if (library) eventScroll = window.scrollY;
    panel.hidden = !library;
    savePreference({ Library: library });
    document.body.classList.toggle("libraryOpen", library);
    $("eventBtn").setAttribute("aria-pressed", String(!library));
    $("libraryBtn").setAttribute("aria-pressed", String(library));
    window.scrollTo(0, library ? 0 : eventScroll);
  }
  window.showLibrarySection = (section) => {
    if (busy) return;
    if (panel.hidden) switchArea(true);
    perform(async () => {
      if (section === "storage") {
        info = await api("storage");
        return storage();
      }
      return load(null, section);
    });
  };
  panel.addEventListener("contextmenu", (e) => {
    const item = e.target.closest('[data-lib="item"]');
    if (!item || busy) return;
    const entry = list().find((g) => g.ID === item.dataset.id);
    if (!entry) return;
    const actions = [
      [t("Eigenschaften"), ""],
      [t("☆ Favorit"), "favorite"],
      [t("Dateien prüfen"), "verify"],
    ];
    if (entry.Installed) actions.push([t("Ordner öffnen"), "open"]);
    quickMenu(
      e,
      actions.map(([label, action]) => [
        label,
        () => {
          if (busy) return;
          details(entry);
          if (action)
            content.querySelector('[data-lib="' + action + '"]')?.click();
        },
      ]),
    );
  });
  panel.addEventListener("dragover", (e) => {
    if ($("posterFile") || $("dropZone")) e.preventDefault();
  });
  panel.addEventListener("drop", (e) => {
    e.preventDefault();
    if (busy || e.target.closest("#dropZone")) return;
    const input = $("posterFile");
    if (input && e.dataTransfer.files.length === 1) {
      input.files = e.dataTransfer.files;
      input.dispatchEvent(new Event("change"));
    } else if ($("dropZone")) $("dropZone").ondrop(e);
  });
  $("workspace").hidden = false;
  $("libraryBtn").onclick = () => openLibrary();
  $("eventBtn").onclick = () => {
    if (!panel.hidden) switchArea(false);
  };
  document.addEventListener("keydown", (e) => {
    if (
      !panel.hidden &&
      e.key === "Escape" &&
      !document.querySelector("dialog:modal")
    )
      switchArea(false);
  });
  $("libSearch").oninput = () => {
    if (!busy && info) home();
  };
  setInterval(async () => {
    if (panel.hidden || busy) return;
    if (screen === "home") {
      if (info && lastEvent !== eventState()) return perform(() => load());
      updateTransfers();
    }
    if (screen === "checks" && lastEvent !== eventState()) {
      const snapshot = eventState();
      return perform(async () => {
        info = await api("list");
        lastEvent = snapshot;
        rail();
      });
    }
    if (screen === "details" && game?.Running) {
      try {
        const id = game.ID;
        if (
          !(await api("running", { ID: id })) &&
          !panel.hidden &&
          screen === "details" &&
          game.ID === id &&
          !busy
        ) {
          const updated = await api("list");
          if (screen !== "details" || game.ID !== id || busy) return;
          info = updated;
          game = list().find((g) => g.ID === id);
          const launch = $("libContent").querySelector(".libPlay button");
          if (launch) launch.outerHTML = btn(t("▶　Spielen"), "play", true);
          rail();
        }
      } catch {}
    }
  }, 1500);
  document.addEventListener("click", (e) => {
    const button = e.target.closest("[data-library]");
    if (button) openLibrary(button.dataset.library);
    if (panel.hidden && e.target.closest('[data-lib="catalog"]'))
      openLibrary(null, "catalog");
  });
  async function browse(Path) {
    folder = await api("browse", { Path });
    const label = kind === "games" ? "Zockrad-Spiele" : "Zockrad-Downloads";
    show(
      kind === "games"
        ? t("Spiele verschieben")
        : t("Download-Cache verschieben"),
      t(
        '<form id="browseForm"><label>Zielordner auswählen oder absoluten Pfad eingeben<input id="libPath" required></label><div class="actions">',
      ) +
        btn(t("Überordner"), "up") +
        btn(t("Benutzerordner"), "home") +
        t('<button type="submit">Pfad öffnen</button></div></form>') +
        '<div class="libFolders">' +
        (folder.Folders?.map(
          (path, i) =>
            '<button data-index="' +
            i +
            '" data-lib="folder">▸　' +
            esc(path.split(/[\\/]/).pop()) +
            "</button>",
        ).join("") || t("<p>Keine Unterordner</p>")) +
        "</div>" +
        "<p>" +
        esc(folder.Path) +
        " → <b>" +
        label +
        "</b></p><p>" +
        formatBytes((kind === "games" ? info.Games : info.Downloads).Size) +
        t(" zu verschieben · ") +
        free(folder.Free) +
        "</p>" +
        '<div class="actions">' +
        btn(t("Abbrechen"), "back") +
        btn(t("Hierher verschieben"), "move", true) +
        "</div>",
    );
    $("libPath").value = folder.Path;
    $("browseForm").onsubmit = (e) => {
      e.preventDefault();
      perform(() => browse($("libPath").value));
    };
  }
  panel.onclick = async (e) => {
    const b = e.target.closest("[data-lib]");
    if (!b || busy) return;
    e.preventDefault();
    const op = b.dataset.lib;
    if (op === "archive") {
      const item = sourceGames()[b.dataset.index];
      if (local.Host && item) {
        show(
          "",
          '<div class="libBanner"><img alt="" src="' +
            esc(item.Cover) +
            '"><div><small>' +
            esc(item.Alias) +
            "</small><h2>" +
            esc(item.Name) +
            t(
              '</h2></div></div><section class="libBlock"><h3>Generalprobe &amp; freies Spiel</h3>',
            ) +
            (item.Playable
              ? playPanel(item, true)
              : t("<p>Kein natives Paket für diesen PC.</p>")) +
            "</section>" +
            gameHardware(item),
          "details",
        );
        game = null;
        return;
      }
      if (!item) return;
      $("libChecks").dataset.alias = item.Alias;
      show("", "", "checks");
      const card = $("cards").firstElementChild;
      if (card) {
        card.tabIndex = -1;
        card.focus({ preventScroll: true });
        card.scrollIntoView({ block: "center" });
      }
      return;
    }
    if (op === "move" && $("libPath").value !== folder.Path)
      return perform(() => browse($("libPath").value));
    if (
      op === "move" &&
      !(await ask(
        t(
          "Alle zugehörigen Dateien verschieben? Schließe vorher deine Spiele. Die Synchronisierung pausiert während des Umzugs.",
        ),
      ))
    )
      return;
    if (
      op === "repair" &&
      !(await ask(
        t(
          "Veränderte Originaldateien einschließlich angepasster Konfigurationen ersetzen?",
        ),
      ))
    )
      return;
    perform(
      async () => {
        if (op === "reload") {
          $("libSearch").value = "";
          filter = "all";
          return load();
        }
        if (op === "back" || op === "storage") {
          info = await api("storage");
          return storage();
        }
        if (op === "downloads") return $("downloadsBtn").click();
        if (op === "catalog") return eventShelf(await request("/catalog", {}));
        if (op === "toggle") {
          const response = await request("/catalog", {
            Alias: b.dataset.alias,
            Selected: b.getAttribute("aria-pressed") !== "true",
          });
          eventShelf(response);
          return;
        }
        if (op === "add") {
          const state = await request("/catalog", {});
          if (!state.Editable) return eventShelf(state);
          return addGame();
        }
        if (["all", "installed", "favorites"].includes(op)) {
          filter = op;
          return home();
        }
        if (op === "item")
          return details(info.Items.find((x) => x.ID === b.dataset.id));
        if (op.startsWith("move-")) {
          kind = op.slice(5);
          return browse("");
        }
        if (op === "folder") return browse(folder.Folders[b.dataset.index]);
        if (op === "up") return browse(folder.Parent);
        if (op === "home") return browse("");
        if (op === "move") {
          await api("move", { Kind: kind, Path: folder.Path });
          info = await api("storage");
          storage();
          return t("Speicherort geändert und Dateien geprüft.");
        }
        const ID = game.ID;
        if (op === "save" || op === "reset") {
          const Command = op === "reset" ? "" : $("libCommand").value.trim();
          await api("command", { ID, Command });
          game.Command = Command;
          $("libCommand").value = Command;
          return Command
            ? t("Startbefehl gespeichert.")
            : t("Standardstart wiederhergestellt.");
        }
        const result = await api(op, { ID });
        if (op === "verify" || op === "repair") {
          if (op === "repair") {
            game.Installed = true;
            details(game);
          }
          $("checkedFiles").textContent = (result.Files || []).join(" · ");
          return (
            result.Checked +
            t(" geprüft · ") +
            (op === "repair"
              ? result.Repaired + " repariert"
              : result.Damaged
                ? result.Damaged + t(" fehlen oder sind verändert")
                : t("Alle Dateien in Ordnung."))
          );
        }
        if (op === "favorite") {
          game.Favorite = result;
          details(game);
          return;
        }
        if (op === "resetArt") {
          game.Custom = "";
          details(game);
          return;
        }
        if (op === "play") {
          game.LastPlayed = Date.now();
          game.Running = game.Runner !== "web";
          details(game);
          return t("Spiel gestartet.");
        }
      },
      {
        move: t("Dateien werden kopiert und geprüft …"),
        verify: t("Spieldateien werden geprüft …"),
        repair: t("Spieldateien werden repariert …"),
      }[op],
    );
  };
}
