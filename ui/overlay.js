"use strict";
if (!stage) {
  const panel = $("lanPanel"),
    feedback = $("lanNote");
  const samples = new Map();
  function performanceDetails(p) {
    const now = performance.now();
    const prev = samples.get(p.IP);
    const elapsed = prev ? (now - prev.time) / 1000 : 0;
    let avg = null,
      rate = "";
    if (elapsed > 0 && elapsed < 10) {
      if (p.MS != null && prev.ms != null) {
        const delta = Math.abs(p.MS - prev.ms);
        avg = prev.avg == null ? delta : 0.8 * prev.avg + 0.2 * delta;
      }
      if (
        elapsed >= 0.5 &&
        prev.rx != null &&
        prev.tx != null &&
        p.RX != null &&
        p.TX != null &&
        p.RX >= prev.rx &&
        p.TX >= prev.tx
      ) {
        rate =
          " · ↓ " +
          formatBytes((p.RX - prev.rx) / elapsed) +
          "/s ↑ " +
          formatBytes((p.TX - prev.tx) / elapsed) +
          "/s";
      }
    }
    samples.set(p.IP, { time: now, ms: p.MS, avg, rx: p.RX, tx: p.TX });
    return (avg == null ? "" : " · Jitter ≈ " + avg.toFixed(1) + " ms") + rate;
  }
  $("lanTest").onclick = async () => {
    const out = $("lanDiagnosis");
    out.textContent = t("Suche über mDNS und UDP …");
    try {
      const list = (await request("/find")) || [];
      out.textContent = list.length
        ? list.map((c) => c.Name + " · " + c.Address).join(" / ")
        : t(
            "Keine Regie gefunden. Netzwerk, Firewall und UDP-Broadcast prüfen.",
          );
    } catch (e) {
      out.textContent = e.message;
    }
  };
  $("lanService").onclick = async () => {
    const remove = current?.Service;
    if (
      await ask(
        remove
          ? t("Systemdienst entfernen?")
          : t(
              "Optionalen Systemdienst für dieses Benutzerprofil installieren? Er startet beim Systemstart und benötigt einmalig Administratorrechte.",
            ),
      )
    )
      action(remove ? "serviceRemove" : "serviceInstall");
  };
  let autoJoin = false,
    current = null,
    busy = false;
  $("lanBtn").hidden = false;
  const time = (seconds) =>
    new Date(seconds * 1000).toLocaleTimeString(document.documentElement.lang, {
      hour: "2-digit",
      minute: "2-digit",
    });
  function showLAN(s) {
    const active = s.Active,
      host = active ? s.Hosting : local.Host;
    if (active !== current?.Active) {
      $("lanOptions").open = false;
      $("lanOutput").hidden = true;
      $("lanShare").value = "";
      if (active) {
        $("lanAuto").checked = s.Broadcast;
        $("lanFast").checked = s.Latency;
        $("lanMTU").value = s.MTU;
        $("lanTransport").value = s.Transport || "";
        $("lanPort").value = s.Port;
        $("lanCode").value = "";
      }
    }
    current = s;
    $("lanService").disabled = !!active;
    $("lanService").textContent = s.Service
      ? t("Dienst entfernen")
      : t("Dienst einrichten");
    if (!active) samples.clear();
    updateOffer();
    changed(
      "lanPeople",
      (s.Eligible || [])
        .filter((p) => p.ID !== local.Player)
        .map(
          (p) =>
            '<button data-offer="' +
            esc(p.ID) +
            '">' +
            esc(p.Name) +
            " einladen</button>",
        )
        .join(""),
    );
    $("lanBtn").textContent = active
      ? t("● Virtuelles LAN")
      : t("Virtuelles LAN");
    $("lanSetup").hidden = $("lanStart").hidden = active;
    $("lanReinstall").hidden =
      $("lanSession").hidden =
      $("lanStop").hidden =
        !active;
    $("lanCodeLabel").hidden = $("lanUse").hidden = !!host;
    $("lanInternetLabel").hidden = $("lanGuests").hidden = !host;
    $("lanStart").textContent = host
      ? t("Privates LAN erstellen")
      : t("Mit Code verbinden");
    $("lanTransportLabel").hidden = !!host;
    $("lanPort").disabled = active;
    if (!active) return;
    $("lanStop").textContent = host
      ? t("Netzwerk schließen")
      : t("LAN verlassen");
    const peers = s.Peers || [],
      grants = s.Guests || [],
      connected = host || peers.some((p) => p.IP === s.Controller);
    const route =
      {
        pending: t("Adapter wird vorbereitet …"),
        off: t("LAN-Suche manuell"),
        route: t("LAN-Suche automatisch"),
        relay: t("Broadcast-Weiterleitung aktiv"),
      }[s.Routing] ||
      s.Routing ||
      t("Wird vorbereitet …");
    changed(
      "lanSummary",
      '<div class="lanCard"><small>' +
        (!s.Running
          ? t("STARTET")
          : host
            ? t("REGIE")
            : connected
              ? t("VERBUNDEN")
              : t("WARTE AUF REGIE")) +
        "</small><b>" +
        esc(s.Address) +
        "</b><span>" +
        esc(route) +
        (!connected
          ? t(" · Keine Verbindung zur Regie")
          : peers.some((p) => p.Loss > 2)
            ? t(" · Paketverlust erhöht. Netzwerk prüfen.")
            : peers.some((p) => !p.Direct)
              ? t(" · Indirekte Verbindung. UDP-Erreichbarkeit prüfen.")
              : "") +
        "</span></div>",
    );
    $("lanUse").disabled = !connected;
    $("lanUse").hidden = host || !!local.Player;
    if (connected && !host && autoJoin && !local.Player) {
      autoJoin = false;
      setTimeout(() => $("lanUse").click(), 0);
    }
    $("lanInvite").disabled = !s.Running;
    $("lanMap").textContent = s.Mapped
      ? t("Router hat ") + s.Mapped + t(" gemeldet.")
      : s.Internet
        ? t(
            "Keine öffentliche Adresse bestätigt. Für Internet-Gäste ggf. eigene erreichbare Adresse eintragen.",
          )
        : t("Lokale Adressen werden in der Einladung mitgesendet.");
    for (const ip of samples.keys())
      if (!peers.some((p) => p.IP === ip)) samples.delete(ip);
    const rows = [
      ...grants,
      ...peers
        .filter((p) => !grants.some((g) => g.Address === p.IP))
        .map((p) => ({
          Address: p.IP,
          Name: p.IP === s.Controller ? t("Regie") : t("Mitspieler"),
        })),
    ];
    changed(
      "lanStats",
      rows
        .map((g) => {
          const p = peers.find((x) => x.IP === g.Address);
          const detail = p
            ? (p.Direct ? t("Direkt") : t("Über Zwischenstation")) +
              (p.Protocol ? " · " + p.Protocol.toUpperCase() : "") +
              (p.MS == null ? "" : " · " + p.MS.toFixed(1) + " ms") +
              performanceDetails(p) +
              (p.Loss == null
                ? ""
                : " · " + p.Loss.toFixed(1) + t(" % Verlust")) +
              (p.RX == null
                ? ""
                : " · ↓ " + formatBytes(p.RX) + " ↑ " + formatBytes(p.TX))
            : g.Expires * 1000 < Date.now()
              ? t("Abgelaufen")
              : "Offline";
          return (
            '<div class="lanPeer"><div><strong>' +
            esc(g.Name) +
            "</strong> · " +
            esc(g.Address) +
            (g.Expires ? t(" · bis ") + time(g.Expires) : "") +
            "<br>" +
            esc(detail) +
            "</div>" +
            (g.ID
              ? '<button data-revoke="' + esc(g.ID) + t('">Entziehen</button>')
              : "") +
            "</div>"
          );
        })
        .join("") || t("<p>Noch keine Gegenstelle verbunden.</p>"),
    );
  }
  async function action(Op, fields = {}) {
    if (busy) return;
    busy = true;
    const polling = Op === "status";
    if (!polling) {
      feedback.textContent = ["join", "accept", "create"].includes(Op)
        ? t("Bitte den Netzwerkhelfer freigeben …")
        : t("Bitte warten …");
      panel.inert = true;
    }
    try {
      const s = await request("/overlay", { Op, ...fields });
      if (Op === "join") autoJoin = !local.Player;
      if (Op === "stop") autoJoin = false;
      showLAN(s);
      if (!polling) feedback.textContent = "";
      if (Op === "offer")
        feedback.textContent = t("Einladung direkt an das Gerät gesendet.");
      if (s.Invite) {
        $("lanOutput").hidden = false;
        $("lanShare").value = s.Invite;
        $("lanName").value = "";
      }
      if (["revoke", "reinstall"].includes(Op)) {
        $("lanShare").value = "";
        $("lanOutput").hidden = true;
      }
      if (Op === "stop")
        feedback.textContent = t("Virtueller Adapter entfernt.");
      if (s.Error) feedback.textContent = s.Error;
    } catch (e) {
      feedback.textContent = e.message;
    } finally {
      busy = false;
      panel.inert = false;
    }
  }
  function options() {
    return {
      Port: Number($("lanPort").value),
      MTU: Number($("lanMTU").value),
      Transport: $("lanTransport").value,
      Broadcast: $("lanAuto").checked,
      Latency: $("lanFast").checked,
      Internet: !!local.Host && $("lanInternet").checked,
    };
  }
  function updateOffer() {
    $("lanOffer").hidden =
      !local.LANOffered || !!current?.Active || !!local.Host;
  }
  $("lanPeople").onclick = (e) => {
    const ID = e.target.dataset.offer;
    if (ID) action("offer", { ID, Hours: Number($("lanHours").value) });
  };
  $("lanAccept").onclick = () => {
    if (busy) return;
    panel.showModal();
    action("accept", options());
  };
  $("lanBtn").onclick = () => {
    feedback.textContent = "";
    panel.showModal();
    action("status");
  };
  $("lanClose").onclick = () => panel.close();
  $("lanStart").onclick = () =>
    action(local.Host ? "create" : "join", {
      ...options(),
      Code: $("lanCode").value,
    });
  $("lanGrant").onsubmit = (e) => {
    e.preventDefault();
    action("invite", {
      Name: $("lanName").value,
      Hours: Number($("lanHours").value),
      Endpoint: $("lanEndpoint").value,
    });
  };
  $("lanStop").onclick = async () => {
    if (
      await ask(
        current.Hosting
          ? t("Netzwerk für alle schließen? Alle Einladungen verfallen.")
          : t("Virtuelles LAN verlassen?"),
      )
    )
      action("stop");
  };
  $("lanReinstall").onclick = async () => {
    if (
      await ask(
        current.Hosting
          ? t("Adapter neu einrichten? Alle benötigen neue Einladungen.")
          : t("Adapter mit diesen Einstellungen neu einrichten?"),
      )
    )
      action("reinstall", options());
  };
  $("lanStats").onclick = async (e) => {
    const ID = e.target.dataset.revoke;
    if (ID && (await ask(t("Zugang für diese Person entziehen?"))))
      action("revoke", { ID });
  };
  $("lanUse").onclick = () => {
    panel.close();
    manualAddress();
    $("address").value = current.Controller;
    $("name").focus();
  };
  async function copy(value) {
    try {
      await navigator.clipboard.writeText(value);
      feedback.textContent = t("Kopiert.");
    } catch {
      feedback.textContent = t("Zum Kopieren markieren.");
    }
  }
  $("lanShare").onclick = () => $("lanShare").select();
  $("lanCopy").onclick = () => {
    $("lanShare").select();
    copy($("lanShare").value);
  };
  $("lanCopyIP").onclick = () => copy(current.Address);
  setInterval(() => {
    updateOffer();
    if (panel.open || current?.Active) action("status");
  }, 2500);
}
