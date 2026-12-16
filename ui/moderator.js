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
const scoringNames = { rising: "Steigende Punkte", flat: "1 Punkt pro Sieg" };
function scoringSelect(id, scheme) {
  return (
    '<label>Punktesystem<select id="' +
    id +
    '">' +
    Object.entries(scoringNames)
      .map(
        ([key, label]) =>
          '<option value="' +
          key +
          '"' +
          (key === scheme ? " selected" : "") +
          ">" +
          label +
          "</option>",
      )
      .join("") +
    "</select></label>"
  );
}
function liveControls(phase, g, games, win) {
  let html = "";
  if (phase === "lobby") {
    if (!games.length)
      return '<p>Wähle eine Spielsammlung in der Regie.</p><button data-tab="desk">Spielarchiv vorbereiten</button>';
    html += scoringSelect("scheme", v.Scheme);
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
  showTrials(local.Desk);
  const desk = local.Desk,
    games = desk.Games || [],
    phase = view.Phase;
  changed(
    "libraryEditor",
    "<p>" +
      games.length +
      (games.length === 1 ? " Spiel" : " Spiele") +
      " für dieses Event ausgewählt.</p>" +
      '<button class="primary" data-lib="catalog">Event-Auswahl öffnen</button>' +
      (desk.Preparing
        ? '<p role="status">Die Regie bereitet Spiele vor …</p>'
        : "<p>Füge deiner Bibliothek Spiele hinzu und wähle vor dem ersten Beitritt die Titel für das Glücksrad.</p>"),
  );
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
    scoringSelect("deskScheme", view.Scheme) +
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
  $("propStatus").textContent = desk.MatchStatus || "";
  changed(
    "propEditor",
    desk.Managed
      ? '<button data-edit="propStop">Server beenden</button>'
      : desk.SourceMode
        ? "<h3>" +
          esc(desk.SourceMode) +
          ' · CS:S</h3><label>Karte<select id="propMap">' +
          mapOptions() +
          '</select></label><button class="primary" data-edit="propStart">Matchserver starten</button><p>UDP 27015 · Das erste Entpacken kann einige Minuten dauern. Das Spiel verbindet sich beim Start automatisch.</p>'
        : "",
  );
  $("serverEditor").hidden = !!desk.Managed;
  changed(
    "serverEditor",
    view.Selected && phase !== "spin"
      ? '<label>Adresse oder Verbindungsanleitung<input id="serverText" maxlength="500" value="' +
          esc(view.Server) +
          '"></label><button data-edit="server">Für alle anzeigen</button><p>Für externe Server kannst du hier die Adresse eintragen.</p>'
      : "<p>Nach der Enthüllung kannst du die Serveradresse an alle Spieler senden.</p>",
  );
}
document.addEventListener("change", (e) => {
  const el = e.target;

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
  if (b.dataset.edit === "propStart")
    safe(() => request("/prop", { Op: "start", Map: $("propMap").value }));
  if (
    b.dataset.edit === "propStop" &&
    (await ask("Prop-Hunt-Server für alle beenden?"))
  )
    safe(() => request("/prop", { Op: "stop" }));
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

// Free play is local to this desktop. The public wheel, countdown and
// stage always use the event view, never the controller catalog.
function playPanel(g, fromCatalog) {
  const key = fromCatalog ? "catalog:" + g.Alias : g.ID;
  return (
    '<div class="freePlay" data-session="' +
    esc(key) +
    '" data-prop="' +
    !!g.SourceServer +
    '"></div>'
  );
}
function mapOptions() {
  return ["de_dust2", "cs_office", "cs_italy", "de_inferno", "de_nuke"]
    .map((s) => "<option>" + s + "</option>")
    .join("");
}
function updateFreePlay() {
  if (stage) return;
  const state = local.Free || {},
    busy = state.Server || state.Client;
  document.querySelectorAll(".freePlay").forEach((panel) => {
    const key = panel.dataset.session,
      catalog = key.startsWith("catalog:"),
      same = state.Key === key;
    const pause = busy && !same;
    const button = (op, label, primary = false) =>
      '<button data-free="' +
      op +
      '" class="' +
      (primary ? "primary" : "") +
      '">' +
      label +
      "</button>";
    let html = "";
    if (pause) html = "<p>Aktiv · " + esc(state.Name) + "</p>";
    if (!busy) {
      if (catalog) html += button("play", "Spiel starten ↗", true);
      if (panel.dataset.prop === "true") {
        html += "<label>Karte<select>" + mapOptions() + "</select></label>";

        html += button("server", "LAN-Server starten", !catalog);
        html +=
          "<p>" +
          (catalog
            ? "Auch bei der Generalprobe ist der Server im LAN sichtbar. "
            : "") +
          "LAN-Server nutzen UDP 27015. Beim ersten Start werden die Dateien entpackt.</p>";
      }
    }
    if (same || pause) {
      html +=
        '<div role="status">' +
        [state.ServerStatus, state.ClientStatus]
          .filter(Boolean)
          .map((s) => "<p>" + esc(s) + "</p>")
          .join("") +
        "</div>";
      if (same && state.Ready && !state.Client)
        html += button("join", "Server beitreten ↗", true);
      if (busy)
        html += button(
          "stop",
          state.Client ? "Sitzung beenden" : "Server beenden",
        );
    }
    if (panel.dataset.html !== html) {
      panel.innerHTML = html;
      panel.dataset.html = html;
    }
  });
}
let trialAlias = "";
function showTrials(desk) {
  const games = (desk.Catalog || []).filter((g) => g.Playable);
  $("trials").hidden = !games.length;
  if (!games.length) return;
  const selected = games.find((g) => g.Alias === trialAlias) || games[0];
  changed(
    "trialPicker",
    '<label>Spiel<select id="trialGame">' +
      games
        .map(
          (g) =>
            '<option value="' +
            esc(g.Alias) +
            '" ' +
            (g === selected ? "selected" : "") +
            ">" +
            esc(g.Name) +
            "</option>",
        )
        .join("") +
      "</select></label>" +
      playPanel(selected, true),
  );
}
document.addEventListener("change", (e) => {
  if (e.target.id !== "trialGame") return;
  trialAlias = e.target.value;
  showTrials(local.Desk);
  updateFreePlay();
});
document.addEventListener("click", async (e) => {
  const b = e.target.closest("[data-free]");
  if (!b) return;
  const area = b.closest(".freePlay"),
    key = area.dataset.session,
    Op = b.dataset.free;
  const body = { Op, Map: area.querySelector("select")?.value };
  if (key.startsWith("catalog:")) body.Alias = key.slice(8);
  else body.ID = key;
  b.disabled = true;
  try {
    await request("/freeplay", body);
    await refresh();
  } catch (err) {
    const msg = document.createElement("p");
    msg.role = "alert";
    msg.textContent = err.message;
    area.append(msg);
  } finally {
    b.disabled = false;
  }
});
