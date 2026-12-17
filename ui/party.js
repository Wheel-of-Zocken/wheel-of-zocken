"use strict";
(() => {
  const bytes = (n) => (n < 0 ? "–" : formatBytes(n));
  const eta = (n, s) =>
    n <= 0 || s <= 0 ? "" : t(" · ca. ") + Math.ceil(n / s / 60) + " Min.";
  const pct = (s) => (s?.Total ? Math.floor((s.Have / s.Total) * 100) : 0);
  let loaded = "",
    last = "",
    audio;
  function roster() {
    const rows = (v.Players || []).map((p) => {
      const r = local.Desk?.Reports?.[p.ID];
      if (!r || v.Now - r.At > 15000)
        return "<div class=offline><b>" + esc(p.Name) + "</b> · Offline</div>";
      let missing = 0,
        issues = [];
      for (const g of v.Games || []) {
        const s = r.Games?.[g.Alias],
          fit = r.Fit?.[g.Alias];
        missing += Math.max(0, (s?.Total || 0) - (s?.Have || 0));
        const trouble = [
          ...(s?.Missing || []).map((d) => t("Fehlt: ") + esc(d)),
          !s?.Ready && r.Free >= 0 && s?.Unpacked > r.Free
            ? t("Zu wenig Speicherplatz")
            : "",
          r.CacheFree >= 0 && s?.Total - s?.Have > r.CacheFree
            ? t("Cache zu klein")
            : "",
          fit !== "pass"
            ? fit === "fail"
              ? "Hardware"
              : t("Hardware prüfen")
            : "",
          s?.Error
            ? t("Paketfehler")
            : pct(s) !== 100
              ? pct(s) + t(" % geladen")
              : g.Name && !s.Ready
                ? t("Entpacken …")
                : "",
        ].filter(Boolean);
        if (trouble.length)
          issues.push(esc(g.Alias) + " · " + trouble.join(" · "));
      }
      const state = p.Benched
        ? t("Bank")
        : issues.length || r.Free === 0 || r.CacheFree === 0
          ? t("Prüfen")
          : t("Bereit");
      const total = (v.Games || []).length;
      const have = (v.Games || []).filter(
        (g) => pct(r.Games?.[g.Alias]) === 100,
      ).length;
      return (
        '<div class="report"><b>' +
        esc(p.Name) +
        '</b><span class="' +
        (state === t("Bereit") ? "good" : "review") +
        '">' +
        state +
        "</span><span>" +
        have +
        " / " +
        total +
        t(" geladen · ") +
        bytes(r.Speed) +
        "/s" +
        eta(missing, r.Speed) +
        "</span><span>" +
        (r.Remote
          ? routeName(r.Route)
          : r.Virtual
            ? t("Virtuelles LAN")
            : "LAN") +
        " · " +
        r.Latency +
        " ms</span><span>" +
        esc(r.Platform) +
        " · " +
        esc(r.Version) +
        t("</span><small>Frei ") +
        bytes(r.Free) +
        " / Cache " +
        bytes(r.CacheFree) +
        "</small>" +
        (issues.length
          ? "<small>" + issues.join(" &nbsp; / &nbsp; ") + "</small>"
          : "") +
        "</div>"
      );
    });
    changed("roster", rows.join("") || t("<p>Noch keine Teilnehmer.</p>"));
    $("strict").checked = !!local.Desk?.Strict;
  }
  $("strict").onchange = (e) =>
    safe(() => act("strict", { Enabled: e.target.checked }));
  $("undoDecision").onclick = () => safe(() => act("undo"));
  function show(stop) {
    safe(() =>
      act("show", {
        Name: $("theme").value,
        Text: $("breakTitle").value,
        Seconds: stop ? 0 : 60 * Number($("breakMin").value),
        Value: 60 * Number($("delayMin").value),
        Enabled: $("sounds").checked,
      }),
    );
  }
  $("applyShow").onclick = () => show(false);
  $("endBreak").onclick = () => show(true);
  for (const [id, Op] of [
    ["saveEvent", "export"],
    ["loadEvent", "restore"],
  ]) {
    $(id).onclick = async () => {
      if (
        Op === "restore" &&
        !(await ask(
          t(
            "Nur Sicherungen aus vertrauenswürdiger Quelle übernehmen. Alte Regie beendet?",
          ),
        ))
      )
        return;
      const msg = $("backupNote");
      msg.textContent = t("Blöcke werden geprüft und kopiert …");
      $("saveEvent").disabled = $("loadEvent").disabled = true;
      try {
        msg.textContent = await request("/backup", {
          Path: $("backupPath").value,
          Op,
        });
      } catch (e) {
        msg.textContent = e.message;
      } finally {
        $("saveEvent").disabled = $("loadEvent").disabled = false;
      }
    };
  }
  function chime(win) {
    if (!window.AudioContext) return;
    audio ??= new AudioContext();
    (win ? [392, 494, 587, 784] : [330, 440, 554]).forEach((hz, i) => {
      const osc = audio.createOscillator(),
        gain = audio.createGain(),
        t = audio.currentTime + i * 0.14;
      osc.frequency.value = hz;
      osc.connect(gain);
      gain.connect(audio.destination);
      gain.gain.setValueAtTime(0.08, t);
      gain.gain.exponentialRampToValueAtTime(0.001, t + 0.45);
      osc.start(t);
      osc.stop(t + 0.46);
    });
  }
  function recap() {
    const history = v.History || [],
      rank = [...(v.Players || [])].sort((a, b) => b.Points - a.Points);
    const names = (ids) =>
      ids.map((id) => esc(rank.find((p) => p.ID === id)?.Name)).join(", ");
    let place = 1;
    changed(
      "recap",
      t('<h2>Das Finale</h2><div class="podium">') +
        rank
          .map((p, i) => {
            if (i && p.Points !== rank[i - 1].Points) place = i + 1;
            const wins = history.filter((h) => h.Players.includes(p.ID));
            return (
              "<div><strong>" +
              place +
              ". " +
              esc(p.Name) +
              "</strong><p>" +
              p.Points +
              t(" Pkt. · ") +
              wins.length +
              t(" Siege</p>") +
              (place === 1
                ? t("🏆 Spitzenplatz")
                : wins.length >= 3
                  ? t("✨ Dreifacher Sieg")
                  : wins.length && wins.length === history.length
                    ? t("Unbesiegt")
                    : "") +
              "</div>"
            );
          })
          .join("") +
        "</div>" +
        history
          .map(
            (h) =>
              t("<p>Runde ") +
              h.Round +
              " · " +
              esc(v.Games?.find((g) => g.Alias === h.Alias)?.Name || h.Alias) +
              " · " +
              names(h.Players) +
              " · +" +
              h.Points +
              t(" Pkt. · ") +
              Math.round(h.Duration / 1000) +
              " s</p>",
          )
          .join(""),
    );
  }
  window.renderParty = (phase, clock) => {
    $("downloadsBtn").hidden = stage;
    const config = v?.Show || {};
    if (local.Host && v) {
      if (loaded !== v.ID) {
        loaded = v.ID;
        $("theme").value = config.Theme || "";
        $("sounds").checked = !!config.Sound;
      }
      if (tab === "desk") roster();
    }
    const pause = stage && clock >= config.From && clock < config.Until;
    $("breakScreen").hidden = !pause;
    if (pause)
      changed(
        "breakScreen",
        t("<small>PAUSE</small><strong>") +
          esc(config.Break || t("Gleich geht’s weiter")) +
          "</strong>" +
          new Date(Math.ceil((config.Until - clock) / 1000) * 1000)
            .toISOString()
            .slice(11, 19),
      );
    $("recap").hidden = phase !== "finished" || (!stage && tab === "desk");
    if (!$("recap").hidden) recap();
    const key = [v?.ID, v?.Round, phase].join(":");
    if (key !== last) {
      if (
        last &&
        config.Sound &&
        ["spin", "brief", "winner", "finished"].includes(phase)
      )
        chime(["winner", "finished"].includes(phase));
      if (phase === "brief")
        requestAnimationFrame(() => {
          document.querySelectorAll("#teams > *,#feature img").forEach((n, i) =>
            n.animate?.(
              [
                { opacity: 0, transform: "translateY(25px)" },
                { opacity: 1, transform: "none" },
              ],
              { delay: i * 120, duration: 600, fill: "backwards" },
            ),
          );
        });
      last = key;
    }
  };
  let settings,
    busy = false;

  async function downloads(change, init = false) {
    if (busy) return;
    busy = true;
    try {
      const d = await request(
        "/downloads",
        change ? { Set: { ...settings, ...change } } : {},
      );
      settings = d.Settings;
      if (init) {
        $("down").value = settings.Down;
        $("up").value = settings.Up;
        $("throttle").checked = settings.Auto;
      }
      $("pauseDownloads").textContent = settings.Paused
        ? t("Fortsetzen")
        : t("Downloads pausieren");
      $("rates").textContent =
        "↓ " +
        bytes(d.Network) +
        "/s · ↑ " +
        bytes(d.Upload ?? 0) +
        "/s · " +
        t("Cache & Entpacken") +
        " " +
        bytes(d.Disk) +
        "/s · " +
        bytes(d.Saved) +
        t(" gemeinsam genutzt") +
        (d.Match && settings.Auto ? t(" · Matchlimit aktiv") : "");
      if (d.Extraction) {
        const x = d.Extraction;
        $("rates").textContent +=
          " · " +
          x.Step +
          " " +
          pct({ Have: x.Done, Total: x.Total }) +
          " %" +
          eta(x.Total - x.Done, d.Disk);
      }
      for (const row of d.Preload || [])
        $("rates").textContent +=
          t(" · Vorab ") +
          bytes(row.Have) +
          " / " +
          bytes(row.Total) +
          " · " +
          row.State;
      const samples = d.Samples || [[d.Network, d.Disk]];
      if (samples.length === 1) samples.push(samples[0]);
      const ctx = $("speeds").getContext("2d"),
        max = Math.max(1, ...samples.flat());
      ctx.clearRect(0, 0, 680, 90);
      ["#e5ff66", "#bba5ff"].forEach((color, i) => {
        ctx.beginPath();
        ctx.strokeStyle = color;
        ctx.lineWidth = 2;
        samples.forEach((s, j) =>
          ctx.lineTo((680 * j) / (samples.length - 1), 88 - (s[i] * 85) / max),
        );
        ctx.stroke();
      });
      changed(
        "queue",
        Object.entries(d.Status || {})
          .sort(
            ([a], [b]) =>
              Number(b === settings.Priority) - Number(a === settings.Priority),
          )
          .map(
            ([k, s]) =>
              '<div><button data-first="' +
              esc(k) +
              '">' +
              (settings.Priority === k
                ? t("Priorität entfernen")
                : t("Bevorzugt laden")) +
              "</button><b>" +
              esc(v?.Games?.find((g) => g.Alias === k)?.Name || k) +
              "</b><small>" +
              bytes(s.Have) +
              " / " +
              bytes(s.Total) +
              eta(s.Total - s.Have, d.Network) +
              " · " +
              esc(s.Error || (s.Ready ? t("Spielbereit") : pct(s) + " %")) +
              '</small><progress max="100" value="' +
              pct(s) +
              '"></progress></div>',
          )
          .join("") || t("<p>Keine Event-Downloads.</p>"),
      );
      changed(
        "peers",
        Object.entries(d.Peers || {})
          .map(
            ([k, n]) =>
              "<p>Peer " +
              esc(k.slice(0, 14)) +
              " · " +
              bytes(n) +
              " empfangen</p>",
          )
          .join(""),
      );
      $("dlMsg").textContent = change ? t("Gespeichert") : "";
    } catch (e) {
      $("dlMsg").textContent = e.message;
    } finally {
      busy = false;
    }
  }
  $("downloadsBtn").onclick = () => {
    $("downloads").showModal();
    downloads(null, true);
  };
  $("limits").onsubmit = (e) => {
    e.preventDefault();
    downloads({
      Down: +$("down").value,
      Up: +$("up").value,
      Auto: $("throttle").checked,
    });
  };
  $("pauseDownloads").onclick = () => downloads({ Paused: !settings.Paused });
  $("queue").onclick = (e) => {
    const key = e.target.dataset.first;
    if (key) downloads({ Priority: key === settings.Priority ? "" : key });
  };
  setInterval(() => {
    if ($("downloads").open) downloads();
  }, 2000);
})();

window.setupStudio = (status) => {
  const form = $("addGameForm"),
    fields = form.elements;
  fields.Entry.setAttribute("list", "candidates");
  async function scan() {
    const files = await request("/studio", { Path: fields.Directory.value });
    $("candidates").replaceChildren(
      ...(files || []).map((name) => new Option(name, name)),
    );
    if (files?.length) fields.Entry.value = files[0];
    status.textContent =
      (files?.length || 0) + t(" mögliche Startdateien. Auswahl prüfen.");
  }
  const guard = (fn) => async (e) => {
    try {
      await fn(e);
    } catch (err) {
      status.textContent = err.message;
    }
  };
  $("scanEntry").onclick = guard(scan);
  $("shopLookup").onclick = guard(async () => {
    const AppID = $("steamID").value.trim();
    if (!AppID) throw Error(t("Steam-App-ID eingeben"));
    status.textContent = t("Shopdaten werden geladen …");
    const result = await request("/studio", { AppID });
    for (const [key, value] of Object.entries(result))
      if (value) fields[key].value = value;
    const ram = result.Requirements.match(
      /(\d+)\s*(GB|MB)\s*(?:RAM|Arbeitsspeicher)/i,
    );
    if (ram)
      fields.RAMMiB.value =
        Number(ram[1]) * (ram[2].toUpperCase() === "GB" ? 1024 : 1);
    status.textContent = t(
      "Shopdaten prüfen. Fehlende Bilder und Hardwarewerte ergänzen.",
    );
  });
  const zone = $("dropZone");
  zone.ondragover = (e) => e.preventDefault();
  zone.ondrop = guard(async (e) => {
    e.preventDefault();
    const folder = e.dataTransfer.items[0]?.webkitGetAsEntry?.();
    if (!folder?.isDirectory)
      throw Error(t("Bitte einen Ordner ablegen oder den Pfad eintragen."));
    const dir = await request("/drop?begin=1", {});
    const button = form.querySelector("button.primary");
    button.disabled = true;
    async function walk(entry, path) {
      if (entry.isDirectory) {
        const reader = entry.createReader();
        while (true) {
          const items = await new Promise((ok, no) =>
            reader.readEntries(ok, no),
          );
          if (!items.length) break;
          for (const item of items)
            await walk(item, path + item.name + (item.isDirectory ? "/" : ""));
        }
      } else {
        status.textContent = t("Kopiere ") + path;
        const file = await new Promise((ok, no) => entry.file(ok, no));
        const res = await fetch(
          "/drop?" + new URLSearchParams({ dir, name: path }),
          { method: "POST", headers: { "X-WOZ": "1" }, body: file },
        );
        if (!res.ok) throw Error(t("Kopieren fehlgeschlagen · ") + path);
      }
    }
    try {
      await walk(folder, "");
      fields.Directory.value = dir;
      if (!fields.Name.value) fields.Name.value = folder.name;
      await scan();
    } finally {
      button.disabled = false;
    }
  });
};
