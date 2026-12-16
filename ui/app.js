"use strict";
const $ = (id) => document.getElementById(id);
const desktop = new URLSearchParams(location.search).has("desktop");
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
  return request("/action", { Op: op, Revision: v?.Revision, ...extra });
}
const labels = {
  lobby: "Lobby geöffnet",
  spin: "Das Rad dreht",
  brief: "Spiel enthüllt",
  practice: "Taktikpause",
  paused: "Countdown pausiert",
  ready: "Teams bereit",
  match: "Match läuft",
  winner: "Siegerehrung",
  finished: "Event beendet",
};
let previousSpin = 0,
  announcementKey = "",
  announceTimer,
  hideTimer;
function scheduleAnnouncement(game) {
  const kind = v.Phase;
  if (!["brief", "match", "winner"].includes(kind)) return;
  const victory = kind === "winner",
    start = kind === "match" ? v.MatchStart : v.Start + (victory ? 0 : 5450),
    key = [v.ID, v.Round, start, kind].join("/");
  if (announcementKey === key || Date.now() + offset > start + 2600) return;
  announcementKey = key;
  clearTimeout(announceTimer);
  clearTimeout(hideTimer);
  const show = () => {
    const elapsed = Math.max(0, Date.now() + offset - start);
    if (elapsed >= 2600) return;
    if (!v || v.Selected !== game?.Alias || v.Phase !== kind) return;
    $("announceLabel").textContent = victory
      ? "RUNDE " + v.Round + " / SIEG"
      : kind === "match"
        ? "MATCHSTART"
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
  unknown: "Prüfung offen",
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
        (c.State === "unknown" && result.Checks.length === 1
          ? ""
          : ' <small class="' +
            esc(c.State) +
            '">(' +
            (c.State === "unknown" ? "Manuell prüfen" : fitLabels[c.State]) +
            ")</small>") +
        "</li>",
    ).join("") +
    "</ul></div>"
  );
}
function renderCompatibility(games) {
  const hw = local.Hardware,
    checks = local.Compatibility || {};
  const passed = games.filter((g) => checks[g.Alias]?.State === "pass").length;
  const failed = games.filter((g) => checks[g.Alias]?.State === "fail").length;
  const open = games.length - passed - failed;
  const badge = $("libFit");
  badge.hidden = !games.length && $("libChecks").hidden;
  badge.dataset.fit = failed ? "fail" : open || !hw ? "unknown" : "pass";
  badge.textContent = !games.length
    ? "Keine Eventspiele"
    : !hw
      ? "Hardware wird geprüft …"
      : "Eventspiele · " +
        passed +
        "/" +
        games.length +
        " kompatibel" +
        (failed ? " · " + failed + " inkompatibel" : "") +
        (open ? " · " + open + " offen" : "");
  badge.title = "Hardware-Check für alle Eventspiele";
  if ($("libChecks").hidden) return;
  const summary = !games.length
    ? "Noch keine Spiele ausgewählt"
    : !hw
      ? "Hardware wird ermittelt …"
      : open === 0 && failed === 0
        ? games.length === 1
          ? "Dein PC erfüllt die Mindestanforderungen."
          : "Dein PC erfüllt die Mindestanforderungen aller " +
            games.length +
            " Spiele."
        : [
            [failed, "fail", "nicht kompatibel"],
            [open, "unknown", "noch zu prüfen"],
            [passed, "pass", "kompatibel"],
          ]
            .filter(([count]) => count)
            .map(
              ([count, state, label]) =>
                '<span class="fit ' +
                state +
                '">' +
                count +
                (count === 1 ? " Spiel " : " Spiele ") +
                label +
                "</span>",
            )
            .join("");
  changed("compatSummary", summary);
  $("rig").hidden = !hw;
  if (hw) {
    const memory = (n) =>
      n
        ? (n / 1024).toLocaleString("de-DE", { maximumFractionDigits: 1 }) +
          " GB"
        : "";
    const field = (title, value) =>
      "<div><dt>" +
      esc(title) +
      "</dt><dd>" +
      esc(value || "Nicht erkannt") +
      "</dd></div>";
    const system =
      { linux: "Linux", darwin: "macOS", windows: "Windows" }[local.Platform] ||
      local.Platform;
    const arch = { amd64: "x64", arm64: "ARM64" }[hw.Arch] || hw.Arch;
    changed(
      "rigSpecs",
      field("System", [system, arch].filter(Boolean).join(" ")) +
        field("Prozessor", hw.CPU?.replace(/\s+\d+-Core Processor$/, "")) +
        field(
          hw.RAMLowerBound ? "Nutzbarer RAM" : "Arbeitsspeicher",
          memory(hw.RAMMiB),
        ) +
        (hw.GPUs?.map((g) =>
          field(
            "Grafikkarte",
            g.Name + (g.VRAMMiB ? " · " + memory(g.VRAMMiB) + " VRAM" : ""),
          ),
        ).join("") || field("Grafikkarte", hw.VulkanGPU)),
    );
  }
  changed(
    "cards",
    games
      .map((card) => {
        const privateGame =
          local.Host &&
          local.Desk?.Catalog?.find((g) => g.Alias === card.Alias);
        const x = privateGame
          ? {
              ...card,
              ...local.Desk.Games.find((g) => g.Alias === card.Alias),
              ...privateGame,
            }
          : card;
        const s = local.Status?.[x.Alias];
        return (
          '<article class="card"><div class="checkHeading">' +
          (x.Cover
            ? '<img alt="Spielcover" src="' + esc(x.Cover) + '">'
            : '<div class="sealedArt" aria-label="Versiegeltes Spiel">?</div>') +
          "<div><h2>" +
          esc(x.Name || x.Alias) +
          "</h2>" +
          (privateGame
            ? '<div class="meta">' +
              esc(card.Alias) +
              (card.Name ? " · Enthüllt" : " · Nur für die Regie") +
              "</div>"
            : "") +
          "</div></div><p>" +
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
                      ? card.Name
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
          (privateGame?.Playable ? playPanel(privateGame, true) : "") +
          (card.Name && s
            ? '<button class="manageGame" data-library="' +
              esc(x.Alias) +
              '">Spiel verwalten</button>'
            : "") +
          "</article>"
        );
      })
      .join(""),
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
  showDesk(v);
  $("internet").hidden =
    stage || (local.Host && tab !== "desk") || (!local.Host && tab !== "live");
  $("makeOffer").hidden = !local.Host;
  $("nav").hidden = !v || stage;
  $("live").hidden = tab !== "live" && !stage;
  if (!stage) renderCompatibility(games);
  $("players").hidden = (!stage && tab !== "players") || (stage && !v);
  document
    .querySelectorAll("#nav button")
    .forEach((b) => b.classList.toggle("selected", b.dataset.tab === tab));
  $("mode").textContent = stage
    ? "BEAMER / LIVE"
    : local.Host
      ? "CONTROLLER"
      : v
        ? "SPIELER / LIVE"
        : "LAN CLIENT";
  const join =
    !stage &&
    (!v ||
      (!local.Player &&
        local.Host &&
        (phase === "lobby" || (v.LateJoin && phase !== "finished")) &&
        games.length > 0 &&
        !local.Desk?.Preparing));
  $("below").hidden = !join;
  document.body.classList.toggle("welcome", !v && !stage);
  $("hostBtn").hidden = !!v || stage;
  $("session").hidden = !v;
  if (local.Host && join) {
    $("discovered").hidden = true;
    $("manual").hidden = true;
    $("address").value = "127.0.0.1";
    $("find").hidden = true;
  }
  if (!v) {
    wheelLabels = [
      "Magic Mango",
      "Party Cat",
      "Funky Fox",
      "Pizza Boss",
      "Turbo Tofu",
      "Ninja Kiwi",
      "Disco Duck",
      "Pixel Panda",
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
    paused: "Pause",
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
      paused: "Die Regie hat den Countdown angehalten.",
      ready: "Die Taktikpause ist vorbei. Die Regie startet das Match.",
      winner:
        "gewinnt Runde " +
        v.Round +
        " · +" +
        (v.Award || (v.Scheme === "rising" ? v.Round : 1)) +
        " Punkt(e) pro Spieler",
      finished: "Alle Spiele sind gespielt. Die Rangliste steht fest.",
    }[display] || "";
  const time =
    phase === "paused"
      ? Math.ceil(v.PausedMS / 1000)
      : phase === "practice"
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
  scheduleAnnouncement(g);
  changed(
    "heroInfo",
    '<span class="tag">' +
      players.length +
      ' SPIELER</span><span class="tag">' +
      (time === null
        ? games.length + (games.length === 1 ? " SPIEL" : " SPIELE")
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
            ? v.ManagedServer
              ? "Server beitreten ↗"
              : "Spiel starten ↗"
            : esc(s?.Error || "Spiel wird vorbereitet …")) +
          "</button>"
        : "";
  let controls = "";
  if (local.Host && !stage) {
    controls = liveControls(phase, g, games, win);
    controls +=
      "<p>LAN-Adresse <b>" +
      esc(local.LAN) +
      "</b></p>" +
      (desktop
        ? '<button data-projector="1">Beamer öffnen ↗</button>'
        : '<a class="button" target="woz-projector" rel="noopener" href="http://' +
          esc(local.LAN) +
          '/stage">Beamer öffnen ↗</a>');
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
      (v.Server ? "<p>Matchserver · <b>" + esc(v.Server) + "</b></p>" : "") +
      controls +
      (launch ? '<div class="actions">' + launch + "</div>" : ""),
  );
  const groups = new Map();
  for (const p of players) {
    const t = p.Benched ? -1 : p.Team || 0;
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
            (t < 0 ? "Ersatzbank" : t ? "Team " + t : "Ohne Team") +
            "</b><p>" +
            list
              .map((p) => esc(p.Name) + (p.ID === local.Player ? " (du)" : ""))
              .join(" · ") +
            "</p></div>",
        )
        .join("") ||
        "<p>Die Spieler können jetzt über die LAN-Adresse beitreten.</p>"),
  );
  if (phase === "winner" && !win) return;
  changed(
    "pool",
    v.RemainingPoints == null
      ? ""
      : "<strong>" +
          v.RemainingPoints +
          (v.RemainingPoints === 1 ? " Punkt" : " Punkte") +
          "</strong> noch pro Spieler zu gewinnen<small>" +
          scoringNames[v.Scheme] +
          " · " +
          v.RemainingRounds +
          (v.RemainingRounds === 1 ? " offene Runde" : " offene Runden") +
          "</small>",
  );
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
          (local.Host && !stage ? playerControls(p, g, phase) : "") +
          "</div>",
      )
      .join("") || "<p>Noch keine Spieler.</p>",
  );
}
function wheel() {
  if (!$("wheel")) return;
  const ctx = $("wheel").getContext("2d"),
    names = wheelLabels.length ? wheelLabels : Array(8).fill("✦"),
    n = names.length,
    tau = 2 * Math.PI;
  const i = names.indexOf(v?.Selected),
    end = i < 0 ? Math.PI / n : tau * 6 - ((i + 0.5) * tau) / n;
  let progress = 1;
  if (v?.Phase === "spin")
    progress = Math.min(
      1,
      Math.max(0, (Date.now() + offset - v.Start) / (v.Until - v.Start)),
    );
  wheelAngle = end * (1 - Math.pow(1 - progress, 3));
  const labels = names.map(
    (name) =>
      (!stage &&
        local.Host &&
        local.Desk?.Catalog?.find((g) => g.Alias === name)?.Name) ||
      name,
  );
  const key = labels.join("|") + ":" + wheelAngle.toFixed(5);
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
    ring(283, "#231634", 36);
    ring(283, "#473457", 23);
    for (let j = 0; j < 32; j++) {
      ctx.rotate(tau / 32);
      ctx.beginPath();
      ctx.arc(283, 0, 5, 0, tau);
      ctx.fillStyle = j % 2 ? "#ffa9d5" : "#e5ff66";
      ctx.fill();
    }
    ctx.rotate(wheelAngle);
    for (let j = 0; j < n; j++) {
      const a = (j * tau) / n,
        b = ((j + 1) * tau) / n;
      ctx.beginPath();
      if (n > 1) ctx.moveTo(0, 0);
      ctx.arc(0, 0, 269, a, b);
      ctx.closePath();
      ctx.fillStyle = ["#e5ff66", "#ffa9d5", "#bba5ff", "#fff5e3"][j % 4];
      ctx.fill();
      ctx.strokeStyle = "#231634";
      ctx.lineWidth = 4;
      ctx.stroke();
      ctx.save();
      const mid = (a + b) / 2;
      ctx.rotate(mid);
      ctx.translate(176, 0);
      if (n === 1) ctx.rotate(Math.PI / 2);
      else if (Math.sin(mid + wheelAngle) < 0) ctx.rotate(Math.PI);
      ctx.fillStyle = "#231634";
      ctx.font =
        n === 1 ? "800 32px DM, sans-serif" : "800 22px DM, sans-serif";
      ctx.textAlign = "center";
      ctx.fillText(labels[j], 0, 7, n === 1 ? 290 : 159);
      ctx.restore();
    }
    ctx.restore();
    ctx.save();
    ctx.translate(320, 320);
    ctx.rotate(-0.2);
    ctx.beginPath();
    ctx.arc(0, 0, 82, 0, tau);
    ctx.fillStyle = "#fff5e3";
    ctx.fill();
    ctx.strokeStyle = "#231634";
    ctx.lineWidth = 7;
    ctx.stroke();
    ctx.lineCap = "round";
    ctx.lineWidth = 13;
    ctx.beginPath();
    for (const x of [-27, 27]) {
      ctx.moveTo(x, -35);
      ctx.lineTo(x, -9);
    }
    ctx.moveTo(-44, 13);
    ctx.quadraticCurveTo(0, 73, 44, 13);
    ctx.stroke();
    ctx.restore();
  }
  if ($("wheel")) requestAnimationFrame(wheel);
}
async function refresh() {
  const before = Date.now();
  try {
    local = stage ? { View: await request("/event") } : await request("/local");
    if (local.View) offset = local.View.Now - (before + Date.now()) / 2;
    render();
    updateFreePlay();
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
document.addEventListener("click", async (e) => {
  const link = e.target.closest('a[target="_blank"]');
  if (desktop && link) {
    e.preventDefault();
    return safe(() => request("/external", { URL: link.href }));
  }
  const b = e.target.closest("button");
  if (!b) return;
  const d = b.dataset;
  if (d.projector) return safe(() => request("/projector", {}));
  if (d.tab) {
    tab = d.tab;
    render();
    updateFreePlay();
  }
  if (d.ask && !(await ask(d.ask))) return;
  if (d.op)
    safe(() =>
      act(
        d.op,
        d.op === "practice"
          ? { Seconds: Number($("seconds").value) }
          : d.op === "spin" && d.choose
            ? { Alias: $("pickAlias").value }
            : {},
      ),
    );
  if (d.team) safe(() => act("win", { Team: Number(d.team) }));
  if (d.launch) safe(() => request("/launch", { Alias: d.launch }));
  if (d.rename) {
    const name = await ask("Neuer Spielername", "");
    if (name) safe(() => act("rename", { ID: d.rename, Name: name }));
  }
});
// WKWebView does not supply JavaScript prompt panels by default.
function ask(message, value) {
  return new Promise((resolve) => {
    const dialog = document.createElement("dialog");
    dialog.innerHTML =
      '<form method="dialog"><h3></h3><input><div class="actions"><button value="ok" class="primary">OK</button><button value="cancel">Abbrechen</button></div></form>';
    dialog.querySelector("h3").textContent = message;
    const input = dialog.querySelector("input");
    input.hidden = value === undefined;
    input.value = value ?? "";
    dialog.onclose = () => {
      dialog.remove();
      resolve(
        dialog.returnValue === "ok"
          ? input.hidden
            ? true
            : input.value
          : null,
      );
    };
    document.body.append(dialog);
    dialog.showModal();
    if (!input.hidden) input.select();
  });
}
document.fonts.ready.then(() => {
  wheelFrame = "";
});
poll();
wheel();
if (!stage) {
  scan();
  setInterval(() => {
    if (!local.View && !manual) scan();
  }, 5000);
}
