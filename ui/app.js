"use strict";
const $ = (id) => document.getElementById(id);
const stage = location.pathname === "/stage";
document.body.classList.toggle("stage", stage);
const esc = (value) =>
  String(value ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
let local = {},
  v = null,
  tab = "live",
  offset = 0,
  previous = "",
  lastView = "",
  wheelLabels = [],
  wheelAngle = 0,
  wheelFrame = "",
  notified = 0;
function changed(id, html) {
  const node = $(id);
  if (node.dataset.html !== html) {
    node.innerHTML = html;
    node.dataset.html = html;
  }
}
function note(text) {
  $("notice").textContent = text;
  notified = Date.now();
}
async function request(path, data) {
  const options =
    data === undefined
      ? {}
      : {
          method: "POST",
          headers: { "X-WOZ": "1", "Content-Type": "application/json" },
          body: JSON.stringify(data),
        };
  const r = await fetch(path, options),
    j = await r.json();
  if (!r.ok) throw Error(j.error || r.statusText);
  return j;
}
function act(op, extra = {}) {
  return request("/action", { Op: op, ...extra });
}
const labels = {
  lobby: "Lobby geöffnet",
  spin: "Das Rad dreht",
  brief: "Spiel enthüllt",
  practice: "Taktikpause",
  ready: "Teams bereit",
  match: "Match läuft",
  winner: "Siegerehrung",
  finished: "Event beendet",
};
let previousSpin = 0,
  announcementKey = "",
  announceTimer,
  hideTimer;
function scheduleAnnouncement(phase, game) {
  if (phase !== "brief" && v.Phase !== "winner") return;
  const victory = v.Phase === "winner",
    start = v.Start + (victory ? 0 : 5450),
    key = v.ID + v.Round + (victory ? "winner" : "brief");
  if (announcementKey === key || Date.now() + offset > start + 2600) return;
  announcementKey = key;
  clearTimeout(announceTimer);
  clearTimeout(hideTimer);
  const show = () => {
    const elapsed = Math.max(0, Date.now() + offset - start);
    if (elapsed >= 2600) return;
    $("announceLabel").textContent = victory
      ? "RUNDE " + v.Round + " / SIEG"
      : "SPIEL ENTHÜLLT";
    $("announceTitle").textContent = victory ? "Team " + v.Winner : game.Name;
    $("announcement").hidden = false;
    $("announcement").style.setProperty("--elapsed", -elapsed + "ms");
    hideTimer = setTimeout(() => {
      $("announcement").hidden = true;
    }, 2600 - elapsed);
  };
  announceTimer = setTimeout(show, Math.max(0, start - Date.now() - offset));
}
function formatBytes(n) {
  const units = ["B", "KiB", "MiB", "GiB", "TiB"];
  let i = 0;
  while (n >= 1024 && i < units.length - 1) {
    n /= 1024;
    i++;
  }
  return (
    n.toLocaleString("de-DE", { maximumFractionDigits: 1 }) + " " + units[i]
  );
}
const fitLabels = {
  pass: "Erfüllt",
  fail: "Nicht erfüllt",
  unknown: "Manuell prüfen",
};
function hardwareCard(result) {
  if (!result) return "";
  return (
    '<div class="hardware"><strong class="fit ' +
    result.State +
    '">' +
    fitLabels[result.State] +
    "</strong><ul>" +
    result.Checks.map(
      (c) =>
        "<li><b>" +
        esc(c.Label) +
        "</b> · " +
        esc(c.Detail) +
        " <small>(" +
        fitLabels[c.State] +
        ")</small></li>",
    ).join("") +
    "</ul></div>"
  );
}
function render() {
  v = local.View;
  const players = v?.Players || [],
    games = v?.Games || [],
    g = games.find((x) => x.Alias === v.Selected),
    phase = v?.Phase;
  const clock = Date.now() + offset,
    win = phase === "winner" && clock >= v.Start,
    display = phase === "winner" && !win ? "match" : phase;
  if (display !== previous) {
    document.body.classList.toggle("win", display === "winner");
    previous = display;
  }
  $("nav").hidden = !v || stage;
  $("live").hidden = tab !== "live" && !stage;
  $("games").hidden = tab !== "games" || stage;
  $("players").hidden = (!stage && tab !== "players") || (stage && !v);
  document
    .querySelectorAll("nav button")
    .forEach((b) => b.classList.toggle("selected", b.dataset.tab === tab));
  $("mode").textContent = stage
    ? "BEAMER / LIVE"
    : local.Host
      ? "CONTROLLER"
      : v
        ? "SPIELER / LIVE"
        : "LAN CLIENT";
  const join =
    !stage && (!v || (!local.Player && local.Host && phase === "lobby"));
  $("below").hidden = !join;
  $("hostBox").hidden = !!v;
  $("session").hidden = !v;
  if (local.Host && join) {
    $("discovered").hidden = true;
    $("manual").hidden = true;
    $("address").value = "127.0.0.1";
    $("find").hidden = true;
  }
  if (!v) {
    wheelLabels = [
      "VICIOUS-RABBIT",
      "VELVET-VIPER",
      "WHEEL OF ZOCKEN",
      "LAN PARTY",
    ];
    return;
  }
  $("eyebrow").textContent =
    "RUNDE " +
    String(v.Round).padStart(2, "0") +
    " / " +
    labels[display].toUpperCase();
  let title = {
    lobby: "Die Lobby",
    spin: "Das Los",
    brief: g?.Name,
    practice: "Taktikpause",
    ready: "Bereit?",
    match: g?.Name,
    winner: "Team " + v.Winner,
    finished: "Endstand",
  }[display];
  changed("title", esc(title) + "<em>.</em>");
  $("subtitle").textContent =
    {
      lobby:
        "Versammelt eure Crew. Die Spiele bleiben bis zur Auslosung verdeckt.",
      spin: "Ein Alias fällt. Ein neues Match beginnt.",
      brief: g?.Rules,
      practice: g?.Rules,
      match: "Das Match läuft. Viel Erfolg an alle Teams!",
      ready: "Die Taktikpause ist vorbei. Die Regie startet das Match.",
      winner:
        "gewinnt Runde " +
        v.Round +
        " · +" +
        (v.Scheme === "rising" ? v.Round : 1) +
        " Punkt(e) pro Spieler",
      finished: "Alle Spiele sind gespielt. Die Rangliste steht fest.",
    }[display] || "";
  const time =
    phase === "practice"
      ? Math.max(0, Math.ceil((v.Until - clock) / 1000))
      : null;
  const showWheel = ["lobby", "spin"].includes(phase);
  $("wheel").hidden = !showWheel;
  $("pointer").hidden = !showWheel;
  $("feature").hidden = showWheel;
  if (!showWheel) {
    if (time !== null)
      changed(
        "feature",
        '<span class="bigTime">' +
          Math.floor(time / 60) +
          ":" +
          String(time % 60).padStart(2, "0") +
          "</span>",
      );
    else if (phase === "finished") {
      const best = Math.max(...players.map((p) => p.Points));
      changed(
        "feature",
        '<div class="podium"><small>EVENTSIEG</small><b>' +
          players
            .filter((p) => p.Points === best)
            .map((p) => esc(p.Name))
            .join(" · ") +
          "</b><span>" +
          best +
          " PUNKTE</span></div>",
      );
    } else if (g?.Cover)
      changed(
        "feature",
        '<img alt="' + esc(g.Name) + '" src="' + esc(g.Cover) + '">',
      );
  }
  document.body.classList.toggle("endstand", phase === "finished" || win);
  if (phase === "spin" && previousSpin !== v.Start) {
    tab = "live";
    previousSpin = v.Start;
    render();
    return;
  }
  scheduleAnnouncement(display, g);
  changed(
    "heroInfo",
    '<span class="tag">' +
      players.length +
      ' SPIELER</span><span class="tag">' +
      (time === null
        ? games.length + " SPIELE"
        : Math.floor(time / 60) +
          ":" +
          String(time % 60).padStart(2, "0") +
          " MIN") +
      "</span>",
  );
  wheelLabels = games
    .filter((x) => !x.Name || x.Alias === v.Selected)
    .map((x) => x.Alias);
  if (!wheelLabels.length) wheelLabels = games.map((x) => x.Alias);
  const s = local.Status?.[g?.Alias],
    launch =
      g?.Name && local.Player
        ? '<button data-launch="' +
          esc(g.Alias) +
          '" ' +
          (s?.Ready ? "" : "disabled") +
          ">" +
          (s?.Ready
            ? "Spiel starten ↗"
            : esc(s?.Error || "Spiel wird vorbereitet …")) +
          "</button>"
        : "";
  let controls = "";
  if (local.Host && !stage) {
    if (phase === "lobby") {
      if (v.Round === 1)
        controls +=
          '<label>Punktesystem<select id="scheme"><option value="flat" ' +
          (v.Scheme === "flat" ? "selected" : "") +
          '>1 Sieg · 1 Punkt</option><option value="rising" ' +
          (v.Scheme === "rising" ? "selected" : "") +
          ">Schlag den Star · steigende Punkte</option></select></label>";
      controls +=
        '<button class="primary" data-op="spin">Rad drehen ↗</button>';
    }
    if (phase === "brief")
      controls +=
        '<label>Taktikpause in Sekunden<input type="number" id="seconds" value="60" min="1" max="3600"></label><button class="primary" data-op="practice">Countdown starten</button>';
    if (phase === "ready")
      controls +=
        '<button class="primary" data-op="match">Match starten</button>';
    if (phase === "match")
      controls +=
        "<p>Welches Team hat gewonnen?</p>" +
        Array.from(
          { length: g.Teams },
          (_, i) =>
            '<button data-team="' +
            (i + 1) +
            '">Team ' +
            (i + 1) +
            "</button> ",
        ).join("");
    if (win)
      controls +=
        '<button class="primary" data-op="next">' +
        (games.every((x) => x.Name) ? "Endstand anzeigen" : "Nächste Runde") +
        "</button>";
    controls +=
      "<p>LAN-Adresse <b>" +
      esc(local.LAN) +
      '</b></p><a class="button" target="woz-projector" rel="noopener" href="http://' +
      esc(local.LAN) +
      '/stage">Beamer öffnen ↗</a>';
  }
  $("leftLabel").textContent = stage
    ? "BÜHNE / SPIEL"
    : local.Host
      ? "REGIE / STEUERUNG"
      : "CLIENT / SPIEL";
  changed(
    "controls",
    (g?.Cover
      ? '<img class="poster" alt="Cover ' +
        esc(g.Name) +
        '" src="' +
        esc(g.Cover) +
        '">'
      : "") +
      "<h2>" +
      esc(labels[display]) +
      "</h2>" +
      controls +
      (launch ? '<div class="actions">' + launch + "</div>" : ""),
  );
  const groups = new Map();
  for (const p of players) {
    const t = p.Team || 0;
    if (!groups.has(t)) groups.set(t, []);
    groups.get(t).push(p);
  }
  changed(
    "teams",
    "<h2>" +
      players.length +
      " Spieler</h2>" +
      ([...groups]
        .sort(([a], [b]) => a - b)
        .map(
          ([t, list]) =>
            '<div class="team"><b>' +
            (t ? "Team " + t : "In der Lobby") +
            "</b><p>" +
            list
              .map((p) => esc(p.Name) + (p.ID === local.Player ? " (du)" : ""))
              .join(" · ") +
            "</p></div>",
        )
        .join("") ||
        "<p>Die Spieler können jetzt über die LAN-Adresse beitreten.</p>"),
  );
  const hw = local.Hardware,
    checks = local.Compatibility || {};
  const passed = games.filter((g) => checks[g.Alias]?.State === "pass").length;
  const failed = games.filter((g) => checks[g.Alias]?.State === "fail").length;
  const summary =
    passed +
    " von " +
    games.length +
    " passend · " +
    failed +
    " zu niedrig / inkompatibel · " +
    (games.length - passed - failed) +
    " offen";
  $("rig").textContent = hw
    ? [
        summary,
        local.Platform + " / " + hw.Arch,
        hw.CPU || "CPU unbekannt",
        hw.MHz ? hw.MHz + " MHz" : null,
        hw.RAMMiB
          ? hw.RAMMiB + " MiB " + (hw.RAMLowerBound ? "nutzbarer RAM" : "RAM")
          : "RAM unbekannt",
        ...(hw.GPUs?.length
          ? hw.GPUs.map(
              (g) =>
                g.Name + (g.VRAMMiB ? " · " + g.VRAMMiB + " MiB VRAM" : ""),
            )
          : ["GPU unbekannt"]),
      ]
        .filter(Boolean)
        .join("  |  ")
    : "Hardware wird ermittelt …";
  if (!stage)
    document.querySelector('[data-tab="games"]').textContent = hw
      ? "Spielarchiv · " + passed + "/" + games.length + " passend"
      : "Spielarchiv";
  changed(
    "cards",
    games
      .map((x) => {
        const s = local.Status?.[x.Alias];
        return (
          '<article class="card">' +
          (x.Cover
            ? '<img alt="Spielcover" src="' + esc(x.Cover) + '">'
            : '<div class="sectionLabel">VERSIEGELT</div>') +
          "<h2>" +
          esc(x.Name || x.Alias) +
          "</h2><p>" +
          esc(x.Requirements) +
          "</p>" +
          hardwareCard(checks[x.Alias]) +
          (x.Name && /^https:\/\//i.test(x.SourceURL || "")
            ? '<a rel="noopener noreferrer" target="_blank" href="' +
              esc(x.SourceURL) +
              '">Herstellerangaben ↗</a>'
            : "") +
          (x.Name
            ? "<p>" +
              esc(x.Rules) +
              '</p><div class="meta">' +
              x.Teams +
              " Teams · " +
              x.MinPerTeam +
              "–" +
              x.MaxPerTeam +
              " Spieler je Team</div>"
            : "") +
          (s
            ? '<progress max="' +
              (s.Total || 1) +
              '" value="' +
              s.Have +
              '"></progress><div class="meta">' +
              esc(
                s.Error ||
                  (s.Ready
                    ? "STARTBEREIT"
                    : s.Have === s.Total
                      ? x.Name
                        ? "WIRD ENTPACKT"
                        : "VERSCHLÜSSELT IM CACHE"
                      : "LÄDT"),
              ) +
              (s.Total
                ? " · " +
                  Math.floor((100 * s.Have) / s.Total) +
                  " % · " +
                  formatBytes(s.Have) +
                  " / " +
                  formatBytes(s.Total)
                : "") +
              "</div>"
            : "") +
          "</article>"
        );
      })
      .join(""),
  );
  if (phase === "winner" && !win) return;
  changed(
    "scores",
    [...players]
      .sort((a, b) => b.Points - a.Points || a.Name.localeCompare(b.Name))
      .map(
        (p, i) =>
          '<div class="row"><small>' +
          String(i + 1).padStart(2, "0") +
          "</small><b>" +
          esc(p.Name) +
          "</b><strong>" +
          p.Points +
          " P</strong>" +
          (local.Host && !stage
            ? '<button data-rename="' + esc(p.ID) + '">Umbenennen</button>'
            : "") +
          "</div>",
      )
      .join("") || "<p>Noch keine Spieler.</p>",
  );
}
function wheel() {
  if (!$("wheel")) return;
  const ctx = $("wheel").getContext("2d"),
    names = wheelLabels.length ? wheelLabels : ["WHEEL OF ZOCKEN"],
    n = names.length,
    tau = 2 * Math.PI;
  const i = names.indexOf(v?.Selected),
    end = i < 0 ? 0 : tau * 6 - ((i + 0.5) * tau) / n;
  let progress = 1;
  if (v?.Phase === "spin")
    progress = Math.min(
      1,
      Math.max(0, (Date.now() + offset - v.Start) / (v.Until - v.Start)),
    );
  wheelAngle = end * (1 - Math.pow(1 - progress, 3));
  const key = names.join("|") + ":" + wheelAngle.toFixed(5);
  if (wheelFrame !== key) {
    wheelFrame = key;
    ctx.clearRect(0, 0, 640, 640);
    ctx.save();
    ctx.translate(320, 320);
    ctx.rotate(-Math.PI / 2);
    function ring(r, color, width) {
      ctx.beginPath();
      ctx.arc(0, 0, r, 0, tau);
      ctx.strokeStyle = color;
      ctx.lineWidth = width;
      ctx.stroke();
    }
    ring(295, "#88957b", 2);
    ring(278, "#151a13", 19);
    for (let j = 0; j < 90; j++) {
      ctx.save();
      ctx.rotate((j * tau) / 90);
      ctx.fillStyle = j % 5 === 0 ? "#b9cb9f" : "#69765e";
      ctx.fillRect(282, -1, j % 5 === 0 ? 10 : 4, 2);
      ctx.restore();
    }
    ctx.rotate(wheelAngle);
    for (let j = 0; j < n; j++) {
      const a = (j * tau) / n,
        b = ((j + 1) * tau) / n;
      ctx.beginPath();
      ctx.moveTo(0, 0);
      ctx.arc(0, 0, 269, a, b);
      ctx.closePath();
      ctx.fillStyle = ["#d4fd55", "#353f30", "#819268", "#222b20", "#a6b981"][
        j % 5
      ];
      ctx.fill();
      ctx.strokeStyle = "#161b14";
      ctx.lineWidth = 3;
      ctx.stroke();
      ctx.save();
      ctx.rotate((a + b) / 2);
      ctx.fillStyle = [0, 2, 4].includes(j % 5) ? "#1c2419" : "#d9e3cb";
      ctx.font = "bold 16px monospace";
      ctx.textAlign = "right";
      ctx.fillText(names[j].toUpperCase(), 249, 5, 162);
      ctx.restore();
    }
    ring(237, "#0e160d33", 1);
    ctx.restore();
    ctx.beginPath();
    ctx.arc(320, 320, 58, 0, tau);
    ctx.fillStyle = "#192017";
    ctx.fill();
    ctx.lineWidth = 4;
    ctx.strokeStyle = "#8c9a76";
    ctx.stroke();
    ctx.fillStyle = "#d4fd55";
    ctx.font = "italic 900 48px system-ui";
    ctx.textAlign = "center";
    ctx.fillText("W", 317, 337);
  }
  if ($("wheel")) requestAnimationFrame(wheel);
}
async function refresh() {
  const before = Date.now();
  try {
    local = stage ? { View: await request("/event") } : await request("/local");
    if (local.View) offset = local.View.Now - (before + Date.now()) / 2;
    render();
    if (local.Error) note(local.Error);
    else if (Date.now() - notified > 6500) note("");
  } catch (e) {
    note("Verbindung unterbrochen · " + e.message);
  }
}
async function poll() {
  if (!$("notice")) return;
  await refresh();
  setTimeout(poll, 450);
}
async function safe(fn) {
  try {
    await fn();
    await refresh();
  } catch (e) {
    note(e.message);
  }
}
$("joinForm").onsubmit = (e) => {
  e.preventDefault();
  safe(() =>
    request("/join", { Host: $("address").value, Name: $("name").value }),
  );
};
$("hostBtn").onclick = () => safe(() => request("/host", {}));
let searching = false,
  manual = false;
function manualAddress() {
  manual = true;
  $("manual").hidden = false;
  $("discovered").hidden = true;
  $("address").focus();
}

$("address").oninput = () => {
  manual = true;
};
async function scan(explicit = false) {
  if (searching || local.View) return;
  searching = true;
  try {
    const events = await request("/find");
    if (local.View) return;
    $("address").placeholder = "z. B. 192.168.1.20";
    $("addresses").replaceChildren(
      ...events.map((e) => new Option(e.Name, e.Address)),
    );
    if (events.length && (!manual || explicit)) {
      const previous = $("address").value,
        options = events.map(
          (e) => new Option(e.Name + " · " + e.Address, e.Address),
        );
      if (events.length > 1) options.unshift(new Option("Event auswählen", ""));
      options.push(new Option("Adresse manuell eingeben", "manual"));
      $("events").replaceChildren(...options);
      if (events.some((e) => e.Address === previous))
        $("events").value = previous;
      $("address").value = $("events").value;
      $("manual").hidden = true;
      $("discovered").hidden = false;
      manual = false;
    }
    if (!events.length && !manual) {
      $("manual").hidden = false;
      $("discovered").hidden = true;
      $("address").value = "";
    }
    if (explicit)
      note(
        events.length
          ? "Controller gefunden."
          : "Keine Antwort. Gib die LAN-Adresse des Controllers ein.",
      );
  } catch (e) {
    if (explicit) note(e.message);
  } finally {
    searching = false;
  }
}
$("events").onchange = () => {
  if ($("events").value === "manual") {
    manualAddress();
    $("address").value = "";
  } else $("address").value = $("events").value;
};
$("find").onclick = () => scan(true);
document.addEventListener("change", (e) => {
  if (e.target.id === "scheme")
    safe(() => act("scheme", { Scheme: e.target.value }));
});
document.addEventListener("click", (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  const d = b.dataset;
  if (d.tab) {
    tab = d.tab;
    render();
  }
  if (d.op)
    safe(() =>
      act(
        d.op,
        d.op === "practice" ? { Seconds: Number($("seconds").value) } : {},
      ),
    );
  if (d.team) safe(() => act("win", { Team: Number(d.team) }));
  if (d.launch) safe(() => request("/launch", { Alias: d.launch }));
  if (d.rename) {
    const name = prompt("Neuer Spielername");
    if (name) safe(() => act("rename", { ID: d.rename, Name: name }));
  }
});
$("quit").hidden = stage;
$("quit").onclick = async () => {
  if (
    !confirm(
      local.Host
        ? "Controller beenden? Der Eventstand wird beim nächsten Start fortgesetzt."
        : "Client beenden?",
    )
  )
    return;
  await request("/quit", {});
  document.body.replaceChildren(
    Object.assign(document.createElement("h2"), {
      textContent: "Client beendet. Dieses Fenster kann geschlossen werden.",
    }),
  );
};
poll();
wheel();
if (!stage) {
  scan();
  setInterval(() => {
    if (!local.View && !manual) scan();
  }, 5000);
}
