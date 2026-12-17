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
    t('<label>Punktesystem<select id="') +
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
      return t(
        '<p>Wähle eine Spielsammlung in der Regie.</p><button data-tab="desk">Eventspiele vorbereiten</button>',
      );
    html += scoringSelect("scheme", v.Scheme);
    html += t('<button class="primary" data-op="spin">Rad drehen ↗</button>');
  }
  if (phase === "spin")
    html += opButton("cancelRound", t("Auslosung abbrechen"));
  if (["brief", "practice", "paused", "ready"].includes(phase)) {
    html +=
      numberInput(
        "seconds",
        t("Taktikpause in Sekunden"),
        v.PracticeSeconds || 60,
        1,
        3600,
      ) +
      opButton(
        "practice",
        phase === "brief" ? t("Countdown starten") : t("Countdown neu starten"),
      );
    if (phase === "practice") html += opButton("pause", t("Pausieren"));
    if (phase === "paused") html += opButton("resume", t("Fortsetzen"));
    if (["practice", "paused"].includes(phase))
      html += opButton("cancelTimer", t("Countdown abbrechen"));
    if (phase !== "ready")
      html += opButton("skipTimer", t("Taktikpause überspringen"));
    if (phase === "ready")
      html += t(
        '<button class="primary" data-op="match">Match starten</button>',
      );
  }
  if (phase === "match") {
    html +=
      t("<p>Welches Team hat gewonnen?</p>") +
      Array.from(
        { length: g.Teams },
        (_, i) =>
          '<button data-team="' + (i + 1) + '">Team ' + (i + 1) + "</button> ",
      ).join("");
    html +=
      '<div class="actions">' +
      opButton(
        "restartMatch",
        t("Match neu starten"),
        t("Match neu starten?"),
      ) +
      opButton(
        "abortMatch",
        t("Match abbrechen"),
        t("Match ohne Wertung abbrechen und zur Startfreigabe zurückkehren?"),
      ) +
      "</div>";
  }
  if (win)
    html +=
      '<button class="primary" data-op="next">' +
      (games.every((x) => x.Name)
        ? t("Endstand anzeigen")
        : t("Nächste Runde")) +
      "</button>" +
      opButton(
        "undoWin",
        t("Ergebnis zurücknehmen"),
        t(
          "Siegpunkte dieser Runde zurücknehmen und das Ergebnis neu erfassen?",
        ),
      );
  if (phase === "finished") html += opButton("reopen", t("Event fortsetzen"));
  return html;
}
function playerControls(player, g, phase) {
  let html =
    '<button data-rename="' +
    esc(player.ID) +
    t('">Umbenennen</button><button data-score="') +
    esc(player.ID) +
    t('">Punkte setzen</button>');
  if (!["spin", "winner", "finished"].includes(phase)) {
    const opts = [[-1, t("Ersatzbank")]];
    if (g) for (let t = 1; t <= g.Teams; t++) opts.push([t, "Team " + t]);
    else opts.push([0, t("Aktiv")]);
    const selected = player.Benched ? -1 : player.Team;
    html +=
      t('<label>Aufstellung<select data-seat="') +
      esc(player.ID) +
      '">' +
      (!opts.some(([n]) => n === selected)
        ? t("<option selected disabled>Ohne Team</option>")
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
      (games.length === 1 ? t(" Spiel") : t(" Spiele")) +
      t(" für dieses Event ausgewählt.</p>") +
      t(
        '<button class="primary" data-lib="catalog">Event-Auswahl öffnen</button>',
      ) +
      (desk.Preparing
        ? t('<p role="status">Die Regie bereitet Spiele vor …</p>')
        : t(
            "<p>Füge deiner Bibliothek Spiele hinzu und wähle vor dem ersten Beitritt die Titel für das Glücksrad.</p>",
          )),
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
    numberInput("roundValue", t("Rundennummer"), view.Round, 1, 10000) +
    (phase === "winner"
      ? ""
      : t('<button data-edit="round">Rundennummer setzen</button>')) +
    scoringSelect("deskScheme", view.Scheme) +
    '<label><input class="inlineCheck" type="checkbox" id="lateJoin" ' +
    (view.LateJoin ? "checked" : "") +
    t("> Beitritt während der Runde auf die Ersatzbank erlauben</label>");
  if (phase !== "winner")
    html +=
      numberInput(
        "prize",
        t("Siegpunkte dieser Runde (0 = Punktesystem)"),
        view.Prize || 0,
        0,
        10000,
      ) + t('<button data-edit="prize">Rundenwert setzen</button>');
  if (phase === "lobby" && choice)
    html +=
      t(
        '<label>Spiel gezielt auswählen oder wiederholen<select id="pickAlias">',
      ) +
      choice +
      t(
        '</select></label><button data-op="spin" data-choose="yes">Gewähltes Spiel auslosen</button>',
      );
  if (!["finished", "winner", "lobby"].includes(phase))
    html += opButton(
      "cancelRound",
      t("Runde ohne Wertung beenden"),
      t(
        "Ohne Punkte zur Lobby zurückkehren? Bereits enthüllte Spiele bleiben sichtbar.",
      ),
    );
  if (["lobby", "winner"].includes(phase))
    html += opButton(
      "finish",
      t("Endstand anzeigen"),
      t("Event jetzt beenden und Endstand anzeigen?"),
    );
  if (phase === "finished") html += opButton("reopen", t("Event fortsetzen"));
  if (view.Selected && !["spin", "winner"].includes(phase))
    html += opButton(
      "shuffle",
      t("Teams neu auslosen"),
      t("Aktive Spieler neu auf die Teams verteilen?"),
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
      t('<label>Spiel<select id="editGame">') +
        opts +
        t(
          '</select></label><label>Regeln<textarea id="editRules" maxlength="2000">',
        ) +
        esc(game.Rules) +
        "</textarea></label>" +
        numberInput("editTeams", t("Anzahl Teams"), game.Teams, 1, 32) +
        numberInput(
          "minTeam",
          t("Mindestens je Team"),
          game.MinPerTeam,
          1,
          256,
        ) +
        numberInput(
          "maxTeam",
          t("Höchstens je Team"),
          game.MaxPerTeam,
          1,
          256,
        ) +
        t('<button data-edit="settings">Spielregeln speichern</button>'),
    );
  } else changed("gameEditor", t("<p>Bereite zuerst eine Sammlung vor.</p>"));
  $("hostStatus").innerHTML = launchStatus(
    desk.MatchProgress,
    desk.MatchStatus,
  );
  $("hostLog").hidden = !desk.MatchStatus;
  changed(
    "hostEditor",
    desk.Managed
      ? t('<button data-edit="hostStop">Server beenden</button>')
      : desk.Server
        ? serverControls(desk.Server, true) +
          t(
            '<button class="primary" data-edit="hostStart">Matchserver starten</button>',
          )
        : "",
  );
  $("serverEditor").hidden = !!desk.Managed;
  changed(
    "serverEditor",
    view.Selected && phase !== "spin"
      ? t(
          '<label>Adresse oder Verbindungsanleitung<input id="serverText" maxlength="500" value="',
        ) +
          esc(view.Server) +
          t(
            '"></label><button data-edit="server">Für alle anzeigen</button><p>Für externe Server kannst du hier die Adresse eintragen.</p>',
          )
      : t(
          "<p>Nach der Enthüllung kannst du die Serveradresse an alle Spieler senden.</p>",
        ),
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
      value = await ask(t("Gesamtpunkte für ") + p.Name, p.Points);
    if (value === null) return;
    if (!/^-?\d+$/.test(value)) {
      note(t("Bitte eine ganze Punktzahl eingeben."));
      return;
    }
    safe(() => act("points", { ID: p.ID, Value: Number(value) }));
  }
  if (b.dataset.edit === "prize")
    safe(() => act(b.dataset.edit, { Value: Number($(b.dataset.edit).value) }));
  if (b.dataset.edit === "round")
    safe(() => act("round", { Value: Number($("roundValue").value) }));
  if (b.dataset.edit === "hostStart")
    safe(() =>
      request("/matchserver", {
        Op: "start",
        Choice: $("hostChoice")?.value || "",
      }),
    );
  if (
    b.dataset.edit === "hostStop" &&
    (await ask(t("Matchserver für alle beenden?")))
  )
    safe(() => request("/matchserver", { Op: "stop" }));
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
    '" data-server="' +
    esc(JSON.stringify(g.Server || null)) +
    '"></div>'
  );
}
function serverControls(server, match = false) {
  const select = server.Choices?.length
    ? "<label>" +
      esc(server.OptionLabel || t("Auswahl")) +
      "<select " +
      (match ? 'id="hostChoice"' : "") +
      ">" +
      server.Choices.map((s) => "<option>" + esc(s) + "</option>").join("") +
      "</select></label>"
    : "";
  return (
    select +
    "<p>" +
    esc((server.Protocol || "udp").toUpperCase()) +
    " · Port " +
    esc(server.Port) +
    "</p>"
  );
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
    if (pause) html = t("<p>Aktiv · ") + esc(state.Name) + "</p>";
    if (!busy) {
      if (catalog)
        html +=
          button("play", t("Spiel starten ↗"), true) +
          button("clean", t("Frisch entpackt testen"));
      const server = JSON.parse(panel.dataset.server);
      if (server) {
        html +=
          serverControls(server) +
          button("server", t("LAN-Server starten"), !catalog);
        if (catalog)
          html += t(
            "<p>Auch bei der Generalprobe ist der Server im LAN sichtbar.</p>",
          );
      }
    }
    if (same || pause) {
      html += '<div class="sessionStatus"></div>';
      if (state.ServerStatus)
        html += t('<button data-log="server">Serverprotokoll</button>');
      if (state.ClientStatus)
        html += t('<button data-log="client">Spielprotokoll</button>');
      if (same && state.Ready && !state.Client)
        html += button("join", t("Server beitreten ↗"), true);
      if (busy)
        html += button(
          "stop",
          state.Client ? t("Sitzung beenden") : t("Server beenden"),
        );
    }
    if (panel.dataset.html !== html) {
      panel.innerHTML = html;
      panel.dataset.html = html;
    }
    const status = panel.querySelector(".sessionStatus");
    if (status) {
      const current =
        launchStatus(state.ServerProgress, state.ServerStatus) +
        launchStatus(state.ClientProgress, state.ClientStatus);
      if (status.dataset.value !== current) {
        status.innerHTML = current;
        status.dataset.value = current;
      }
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
    t('<label>Spiel<select id="trialGame">') +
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
  const body = { Op, Choice: area.querySelector("select")?.value };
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

function launchStatus(progress, status) {
  if (
    !progress ||
    progress.Step === "Spiel läuft" ||
    status?.includes("wird beendet")
  )
    return status ? "<p>" + esc(t(status)) + "</p>" : "";
  const { Step, Seconds, File, Done, Total } = progress;
  const time =
    Math.floor(Seconds / 60) + ":" + String(Seconds % 60).padStart(2, "0");
  return (
    '<div class="launchStatus"><strong>' +
    esc(t(Step)) +
    "</strong> · " +
    time +
    (Total
      ? '<progress max="' +
        Total +
        '" value="' +
        Done +
        '"></progress>' +
        Math.floor((100 * Done) / Total) +
        " % · " +
        formatBytes(Done) +
        " / " +
        formatBytes(Total)
      : "<progress></progress>") +
    (File ? "<small>" + esc(File) + "</small>" : "") +
    "</div>"
  );
}

let logKind = "",
  logTimer;
async function readLaunchLog() {
  const panel = $("launchLog"),
    kind = logKind,
    output = $("logOutput");
  if (!panel.open) return;
  try {
    const text = await request("/launchlog", { Kind: kind });
    if (!panel.open || logKind !== kind) return;
    const follow =
      output.scrollHeight - output.scrollTop - output.clientHeight < 24;
    if (output.textContent !== text) {
      output.textContent = text;
      if (follow) output.scrollTop = output.scrollHeight;
    }
    const progress =
      kind === "match"
        ? local.Desk?.MatchProgress
        : kind === "server"
          ? local.Free?.ServerProgress
          : local.Free?.ClientProgress;
    $("logStep").innerHTML = launchStatus(progress, "");
    $("logFolder").hidden =
      kind === "client" ||
      !(kind === "server"
        ? local.Free?.ServerLog
        : local.Desk?.Server?.ReadyLog);
  } catch (err) {
    output.textContent = err.message;
  }
  if (panel.open && logKind === kind)
    logTimer = setTimeout(readLaunchLog, 1000);
}
document.addEventListener("click", (e) => {
  const button = e.target.closest("[data-log]");
  if (!button || stage) return;
  logKind = button.dataset.log;
  $("logTitle").textContent = button.textContent;
  $("logStep").textContent = "";
  $("logOutput").textContent = t("Protokoll wird geladen …");
  $("logFolder").hidden = true;
  $("launchLog").showModal();
  readLaunchLog();
});
document.getElementById("launchLog").addEventListener("close", () => {
  clearTimeout(logTimer);
  logKind = "";
});
document.getElementById("logFolder").onclick = () =>
  safe(() => request("/launchlog", { Kind: logKind, Folder: true }));
