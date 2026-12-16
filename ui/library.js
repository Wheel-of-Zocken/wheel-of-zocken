"use strict";
if (!stage) {
  const panel = $("library"),
    content = $("libContent"),
    status = $("libStatus");
  const api = (Op, data = {}) => request("/library", { Op, ...data });
  let info,
    busy = false;
  const free = (n) =>
    n >= 0 ? formatBytes(n) + " frei" : "Freier Speicher unbekannt";
  const btn = (label, action, primary = false) =>
    '<button type="button" data-lib="' +
    action +
    '" class="' +
    (primary ? "primary" : "") +
    '">' +
    label +
    "</button>";
  function show(title, html) {
    $("libraryTitle").textContent = title;
    content.innerHTML = html;
    panel.scrollTop = 0;
  }
  async function perform(task, message = "Bitte warten …") {
    if (busy) return;
    busy = true;
    content.inert = true;
    $("libClose").disabled = true;
    status.textContent = message;
    let active = true;
    const timer = setInterval(async () => {
      try {
        const p = await api("progress");
        if (!active || !p) return;
        const fmt = (n) => (p.Bytes ? formatBytes(n) : n);
        status.textContent =
          p.Label + " · " + fmt(p.Done) + " / " + fmt(p.Total);
        const bar = document.createElement("progress");
        bar.max = p.Total || 1;
        bar.value = p.Done;
        status.append(bar);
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
      $("libClose").disabled = false;
    }
  }
  function home() {
    const storage = (label, kind, data) =>
      "<section><h3>" +
      label +
      "</h3><span>" +
      formatBytes(data.Size) +
      " · " +
      free(data.Free) +
      "</span><p>" +
      esc(data.Path) +
      "</p>" +
      btn("Speicherort ändern", "move-" + kind) +
      "</section>";
    show(
      "Meine Bibliothek",
      '<div class="libStorage">' +
        storage("Spiele", "games", info.Games) +
        storage("Download-Cache", "downloads", info.Downloads) +
        "</div><h3>Meine Spiele</h3>" +
        (info.Items?.map(
          (g) =>
            '<button class="libGame" data-lib="item" data-id="' +
            g.ID +
            '"><span>' +
            esc(g.Name) +
            "<small>" +
            esc(g.Alias) +
            "</small></span><span>" +
            (g.Running
              ? "Läuft"
              : g.Installed
                ? "Verwalten →"
                : "Reparieren →") +
            "</span></button>",
        ).join("") ||
          "<p>Hier erscheinen deine Spiele nach der Enthüllung und dem Download. Verschlüsselte Spiele findest du im Spielarchiv.</p>") +
        '<div class="actions">' +
        btn("Aktualisieren", "reload") +
        "</div>",
    );
  }
  let game, kind, folder;
  function details(g) {
    game = g;
    show(
      g.Name,
      btn("← Bibliothek", "back") +
        '<div class="libBlock"><h3>' +
        esc(g.Alias) +
        "</h3><p>" +
        esc(g.Path) +
        '</p><div class="actions">' +
        (g.Installed && !g.Running ? btn("Spiel starten", "play", true) : "") +
        btn("Ordner öffnen", "open") +
        "</div></div>" +
        '<div class="libBlock"><h3>Spieldateien</h3><p>Mit dem Original im Download-Cache vergleichen. Reparieren ersetzt fehlende oder veränderte Originaldateien. Zusätzliche Dateien bleiben erhalten.</p><div class="actions">' +
        btn("Dateien prüfen", "verify") +
        btn("Reparieren", "repair") +
        '</div><div id="checkedFiles"></div></div>' +
        (g.Runner === "web"
          ? ""
          : '<div class="libBlock"><h3>Startbefehl</h3><p>Standard: ' +
            esc((g.Runner === "proton" ? "Proton · " : "") + g.Entry) +
            '</p><label>Eigener Befehl für diesen PC<input id="libCommand" spellcheck="false" placeholder="%command%" maxlength="2048"></label><p><code>%command% -windowed</code> ergänzt den Standardstart. Alternativ einen Programmpfad mit Argumenten eingeben. Pfade mit Leerzeichen in Anführungszeichen setzen. Keine Shell.</p><div class="actions">' +
            btn("Speichern", "save", true) +
            btn("Zurücksetzen", "reset") +
            "</div></div>"),
    );
    if ($("libCommand")) $("libCommand").value = g.Command;
  }
  async function load(alias) {
    info = await api("list");
    const g = alias && info.Items?.find((x) => x.Alias === alias && x.Current);
    if (g) details(g);
    else home();
    if (alias && !g)
      return "Nach dem vollständigen Download kannst du dieses Spiel verwalten.";
  }
  function openLibrary(alias) {
    panel.showModal();
    content.replaceChildren();
    perform(() => load(alias), "Bibliothek wird eingelesen …");
  }
  $("libraryBtn").hidden = false;
  $("libraryBtn").onclick = () => openLibrary();
  $("libClose").onclick = () => panel.close();
  panel.oncancel = (e) => {
    if (busy) e.preventDefault();
  };
  document.addEventListener("click", (e) => {
    const button = e.target.closest("[data-library]");
    if (button) openLibrary(button.dataset.library);
  });
  async function browse(Path) {
    folder = await api("browse", { Path });
    const label = kind === "games" ? "WoZ-Spiele" : "WoZ-Downloads";
    show(
      kind === "games" ? "Spiele verschieben" : "Download-Cache verschieben",
      '<form id="browseForm"><label>Zielordner auswählen oder absoluten Pfad eingeben<input id="libPath" required></label><div class="actions">' +
        btn("Überordner", "up") +
        btn("Benutzerordner", "home") +
        '<button type="submit">Pfad öffnen</button></div></form>' +
        '<div class="libFolders">' +
        (folder.Folders?.map(
          (path, i) =>
            '<button data-index="' +
            i +
            '" data-lib="folder">▸　' +
            esc(path.split(/[\\/]/).pop()) +
            "</button>",
        ).join("") || "<p>Keine Unterordner</p>") +
        "</div>" +
        "<p>" +
        esc(folder.Path) +
        " → <b>" +
        label +
        "</b></p><p>" +
        formatBytes((kind === "games" ? info.Games : info.Downloads).Size) +
        " zu verschieben · " +
        free(folder.Free) +
        "</p>" +
        '<div class="actions">' +
        btn("Abbrechen", "back") +
        btn("Hierher verschieben", "move", true) +
        "</div>",
    );
    $("libPath").value = folder.Path;
    $("browseForm").onsubmit = (e) => {
      e.preventDefault();
      perform(() => browse($("libPath").value));
    };
  }
  content.onclick = async (e) => {
    const b = e.target.closest("[data-lib]");
    if (!b || busy) return;
    e.preventDefault();
    const op = b.dataset.lib;
    if (op === "move" && $("libPath").value !== folder.Path)
      return perform(() => browse($("libPath").value));
    if (
      op === "move" &&
      !(await ask(
        "Alle zugehörigen Dateien verschieben? Schließe vorher deine Spiele. Die Synchronisierung pausiert während des Umzugs.",
      ))
    )
      return;
    if (
      op === "repair" &&
      !(await ask(
        "Veränderte Originaldateien einschließlich angepasster Konfigurationen ersetzen?",
      ))
    )
      return;
    perform(async () => {
      if (op === "reload") return load();
      if (op === "back") return home();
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
        await load();
        return "Speicherort geändert und Dateien geprüft.";
      }
      const ID = game.ID;
      if (op === "save" || op === "reset") {
        const Command = op === "reset" ? "" : $("libCommand").value.trim();
        await api("command", { ID, Command });
        game.Command = Command;
        $("libCommand").value = Command;
        return Command
          ? "Startbefehl gespeichert."
          : "Standardstart wiederhergestellt.";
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
          " geprüft · " +
          (op === "repair"
            ? result.Repaired + " repariert"
            : result.Damaged
              ? result.Damaged + " fehlen oder sind verändert"
              : "Alle Dateien in Ordnung.")
        );
      }
      if (op === "play") return "Spiel gestartet.";
    }, { move: "Dateien werden kopiert und geprüft …", verify: "Spieldateien werden geprüft …", repair: "Spieldateien werden repariert …" }[op]);
  };
}
