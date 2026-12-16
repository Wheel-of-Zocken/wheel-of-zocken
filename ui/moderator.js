"use strict";
let deskEvent = "",
  editedGame = "";
function opButton(op, label, ask = "") {
  return (
    '<button data-op="' +
    op +
    '" ' +
    (ask ? 'data-ask="' + esc(ask) + '"' : "") +
    ">" +
    label +
    "</button>"
  );
}
function numberInput(id, label, value, min, max) {
  return (
    "<label>" +
    label +
    '<input type="number" id="' +
    id +
    '" value="' +
    value +
    '" min="' +
    min +
    '" max="' +
    max +
    '" required></label>'
  );
}
function liveControls(phase, g, games, win) {
  let html = "";
  if (phase === "lobby") {
    if (!games.length)
      return '<p>Wähle eine Spielsammlung in der Regie.</p><button data-tab="desk">Spielarchiv vorbereiten</button>';
    html +=
      '<label>Punktesystem<select id="scheme"><option value="flat" ' +
      (v.Scheme === "flat" ? "selected" : "") +
      '>1 Sieg · 1 Punkt</option><option value="rising" ' +
      (v.Scheme === "rising" ? "selected" : "") +
      ">Schlag den Star · steigende Punkte</option></select></label>";
    html += '<button class="primary" data-op="spin">Rad drehen ↗</button>';
  }
  if (phase === "spin") html += opButton("cancelRound", "Auslosung abbrechen");
  if (["brief", "practice", "paused", "ready"].includes(phase)) {
    html +=
      numberInput(
        "seconds",
        "Taktikpause in Sekunden",
        v.PracticeSeconds || 60,
        1,
        3600,
      ) +
      opButton(
        "practice",
        phase === "brief" ? "Countdown starten" : "Countdown neu starten",
      );
    if (phase === "practice") html += opButton("pause", "Pausieren");
    if (phase === "paused") html += opButton("resume", "Fortsetzen");
    if (["practice", "paused"].includes(phase))
      html += opButton("cancelTimer", "Countdown abbrechen");
    if (phase !== "ready")
      html += opButton("skipTimer", "Taktikpause überspringen");
    if (phase === "ready")
      html += '<button class="primary" data-op="match">Match starten</button>';
  }
  if (phase === "match") {
    html +=
      "<p>Welches Team hat gewonnen?</p>" +
      Array.from(
        { length: g.Teams },
        (_, i) =>
          '<button data-team="' + (i + 1) + '">Team ' + (i + 1) + "</button> ",
      ).join("");
    html +=
      '<div class="actions">' +
      opButton(
        "restartMatch",
        "Match neu starten",
        "Match neu starten und das laufende Demo-Ergebnis verwerfen?",
      ) +
      opButton(
        "abortMatch",
        "Match abbrechen",
        "Match ohne Wertung abbrechen und zur Startfreigabe zurückkehren?",
      ) +
      "</div>";
  }
  if (win)
    html +=
      '<button class="primary" data-op="next">' +
      (games.every((x) => x.Name) ? "Endstand anzeigen" : "Nächste Runde") +
      "</button>" +
      opButton(
        "undoWin",
        "Ergebnis zurücknehmen",
        "Siegpunkte dieser Runde zurücknehmen und das Ergebnis neu erfassen?",
      );
  if (phase === "finished") html += opButton("reopen", "Event fortsetzen");
  return html;
}
function playerControls(player, g, phase) {
  let html =
    '<button data-rename="' +
    esc(player.ID) +
    '">Umbenennen</button><button data-score="' +
    esc(player.ID) +
    '">Punkte setzen</button>';
  if (!["spin", "winner", "finished"].includes(phase)) {
    const opts = [[-1, "Ersatzbank"]];
    if (g) for (let t = 1; t <= g.Teams; t++) opts.push([t, "Team " + t]);
    else opts.push([0, "Aktiv"]);
    const selected = player.Benched ? -1 : player.Team;
    html +=
      '<label>Aufstellung<select data-seat="' +
      esc(player.ID) +
      '">' +
      (!opts.some(([n]) => n === selected)
        ? "<option selected disabled>Ohne Team</option>"
        : "") +
      opts
        .map(
          ([n, s]) =>
            '<option value="' +
            n +
            '" ' +
            (selected === n ? "selected" : "") +
            ">" +
            s +
            "</option>",
        )
        .join("") +
      "</select></label>";
  }
  return html;
}
function showDesk(view) {
  const host = !!(local.Host && local.Desk && view && !stage);
  $("deskTab").hidden = !host;
  if (host && deskEvent !== view.ID) {
    deskEvent = view.ID;
    if (!local.Desk.Games?.length) tab = "desk";
  }
  $("desk").hidden = !host || tab !== "desk";
  if (!host || tab !== "desk") return;
  const desk = local.Desk,
    games = desk.Games || [],
    phase = view.Phase;
  const replace =
    phase === "lobby" &&
    view.Round === 1 &&
    !view.Players?.length &&
    !view.Games?.some((x) => x.Name);
  changed(
    "libraryEditor",
    desk.Preparing
      ? '<p role="status">Die Regie lädt und verschlüsselt die Spielpakete …</p>'
      : (desk.Error ? '<p role="alert">' + esc(desk.Error) + "</p>" : "") +
          (replace
            ? '<label>Sammlung<select id="libraryMode"><option value="file">Eigene portable PC-Spiele</option><option value="native">Teeworlds &amp; Lix · PC-Beispiele</option><option value="demo">Offline-Funktionstest · Browserspiele</option></select></label><div id="libraryHelp"></div><button id="prepareCollection">Sammlung vorbereiten</button>'
            : "<p>" +
              games.length +
              " Spiele im Event. Die Sammlung wird vor dem ersten Beitritt vorbereitet.</p>"),
  );
  if ($("libraryMode") && !$("libraryHelp").dataset.mode) libraryHelp();
  const choice = games
    .map(
      (x) =>
        '<option value="' +
        esc(x.Alias) +
        '">' +
        esc(x.Name) +
        " · " +
        esc(x.Alias) +
        "</option>",
    )
    .join("");
  let html =
    numberInput("roundValue", "Rundennummer", view.Round, 1, 10000) +
    (phase === "winner"
      ? ""
      : '<button data-edit="round">Rundennummer setzen</button>') +
    '<label>Wertung<select id="deskScheme"><option value="flat" ' +
    (view.Scheme === "flat" ? "selected" : "") +
    '>1 Punkt pro Sieg</option><option value="rising" ' +
    (view.Scheme === "rising" ? "selected" : "") +
    ">Punkte nach Rundennummer</option></select></label>" +
    '<label><input class="inlineCheck" type="checkbox" id="lateJoin" ' +
    (view.LateJoin ? "checked" : "") +
    "> Beitritt während der Runde auf die Ersatzbank erlauben</label>";
  if (phase !== "winner")
    html +=
      numberInput(
        "prize",
        "Siegpunkte dieser Runde (0 = Punktesystem)",
        view.Prize || 0,
        0,
        10000,
      ) + '<button data-edit="prize">Rundenwert setzen</button>';
  if (
    games.some((x) => x.Name === "Signaljagd" || x.Name === "Codeknacker") &&
    phase !== "match"
  )
    html +=
      numberInput(
        "demoSeconds",
        "Spielzeit der Browser-Demo in Sekunden",
        view.DemoSeconds || 60,
        1,
        3600,
      ) + '<button data-edit="demoSeconds">Demo-Spielzeit setzen</button>';
  if (phase === "lobby" && choice)
    html +=
      '<label>Spiel gezielt auswählen oder wiederholen<select id="pickAlias">' +
      choice +
      '</select></label><button data-op="spin" data-choose="yes">Gewähltes Spiel auslosen</button>';
  if (!["finished", "winner", "lobby"].includes(phase))
    html += opButton(
      "cancelRound",
      "Runde ohne Wertung beenden",
      "Ohne Punkte zur Lobby zurückkehren? Bereits enthüllte Spiele bleiben sichtbar.",
    );
  if (["lobby", "winner"].includes(phase))
    html += opButton(
      "finish",
      "Endstand anzeigen",
      "Event jetzt beenden und Endstand anzeigen?",
    );
  if (phase === "finished") html += opButton("reopen", "Event fortsetzen");
  if (view.Selected && !["spin", "winner"].includes(phase))
    html += opButton(
      "shuffle",
      "Teams neu auslosen",
      "Aktive Spieler neu auf die Teams verteilen?",
    );
  changed("eventEditor", html);
  if (!games.some((x) => x.Alias === editedGame))
    editedGame = view.Selected || games[0]?.Alias;
  const game = games.find((x) => x.Alias === editedGame);
  if (game) {
    const opts = games
      .map(
        (x) =>
          '<option value="' +
          esc(x.Alias) +
          '" ' +
          (x === game ? "selected" : "") +
          ">" +
          esc(x.Name) +
          "</option>",
      )
      .join("");
    changed(
      "gameEditor",
      '<label>Spiel<select id="editGame">' +
        opts +
        '</select></label><label>Regeln<textarea id="editRules" maxlength="2000">' +
        esc(game.Rules) +
        "</textarea></label>" +
        numberInput("editTeams", "Anzahl Teams", game.Teams, 1, 32) +
        numberInput("minTeam", "Mindestens je Team", game.MinPerTeam, 1, 256) +
        numberInput("maxTeam", "Höchstens je Team", game.MaxPerTeam, 1, 256) +
        '<button data-edit="settings">Spielregeln speichern</button>',
    );
  } else changed("gameEditor", "<p>Bereite zuerst eine Sammlung vor.</p>");
  changed(
    "serverEditor",
    view.Selected && phase !== "spin"
      ? '<label>Adresse oder Verbindungsanleitung<input id="serverText" maxlength="500" value="' +
          esc(view.Server) +
          '"></label><button data-edit="server">Für alle anzeigen</button><p>Native Spielserver werden im Spiel oder auf dem externen Host gestartet und zurückgesetzt.</p>'
      : "<p>Nach der Enthüllung kannst du die Serveradresse an alle Spieler senden.</p>",
  );
}
function libraryHelp() {
  const mode = $("libraryMode").value;
  $("libraryHelp").dataset.mode = mode;
  $("libraryHelp").innerHTML =
    mode === "file"
      ? '<label>Pfad zur Sammlungs-JSON auf dem Controller<input id="libraryPath" placeholder="…/collection.json"></label><p>Der Controller packt die angegebenen Spielordner und Startdateien. Separate Pakete sind für Windows, Linux und macOS möglich.</p>'
      : mode === "native"
        ? '<p>Einmaliger Download der offiziellen Windows-x64-ZIPs von <a href="https://github.com/teeworlds/teeworlds/releases/tag/0.7.5" target="_blank" rel="noopener">Teeworlds 0.7.5</a> und <a href="https://github.com/SimonN/LixD/releases/tag/v0.10.36" target="_blank" rel="noopener">Lix 0.10.36</a> (zusammen ca. 36 MB). Windows startet die EXE direkt, Linux nutzt vorhandenes Proton. Für macOS eigene native Pakete importieren.</p>'
        : "<p>Signaljagd und Codeknacker sind im Client enthalten und testen den Ablauf ohne Internet.</p>";
}
document.addEventListener("change", (e) => {
  const el = e.target;
  if (el.id === "libraryMode") libraryHelp();
  if (el.id === "editGame") {
    editedGame = el.value;
    showDesk(v);
  }
  if (el.id === "deskScheme") safe(() => act("scheme", { Scheme: el.value }));
  if (el.id === "lateJoin")
    safe(() => act("joinPolicy", { Enabled: el.checked }));
  if (el.dataset.seat)
    safe(() => act("seat", { ID: el.dataset.seat, Team: Number(el.value) }));
});
document.addEventListener("click", async (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  if (b.id === "prepareCollection") {
    const mode = $("libraryMode").value,
      path = $("libraryPath")?.value || "";
    if (mode === "file" && !path.trim()) {
      note("Bitte den Pfad zur Sammlungs-JSON eingeben.");
      return;
    }
    if (
      local.Desk.Games?.length &&
      !(await ask("Sammlung dieser leeren Lobby ersetzen?"))
    )
      return;
    safe(() => request("/collection", { Mode: mode, Path: path }));
  }
  if (b.dataset.score) {
    const p = v.Players.find((x) => x.ID === b.dataset.score),
      value = await ask("Gesamtpunkte für " + p.Name, p.Points);
    if (value === null) return;
    if (!/^-?\d+$/.test(value)) {
      note("Bitte eine ganze Punktzahl eingeben.");
      return;
    }
    safe(() => act("points", { ID: p.ID, Value: Number(value) }));
  }
  if (["prize", "demoSeconds"].includes(b.dataset.edit))
    safe(() => act(b.dataset.edit, { Value: Number($(b.dataset.edit).value) }));
  if (b.dataset.edit === "round")
    safe(() => act("round", { Value: Number($("roundValue").value) }));
  if (b.dataset.edit === "server")
    safe(() => act("server", { Text: $("serverText").value }));
  if (b.dataset.edit === "settings")
    safe(() =>
      act("gameSettings", {
        Alias: editedGame,
        Text: $("editRules").value,
        Teams: Number($("editTeams").value),
        MinPerTeam: Number($("minTeam").value),
        MaxPerTeam: Number($("maxTeam").value),
      }),
    );
});
