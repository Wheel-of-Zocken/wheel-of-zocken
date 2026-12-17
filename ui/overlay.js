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
  $("lanCheck").onclick = () => action("diagnose");
  $("lanRestart").onclick = async () => {
    if (await ask(t("LAN-Dienst mit Administratorrechten neu starten?")))
      action("serviceRestart");
  };
  function showHealth(s, peers) {
    const checks = s.Checks,
      lines = [],
      steps = [];
    if (s.Service)
      lines.push(s.ServiceIssue ? t(s.ServiceIssue) : t("Dienst erreichbar"));
    if (s.ServiceIssue)
      steps.push(
        t(
          "Dienst neu starten. Bei abweichender Version den Dienst entfernen und neu einrichten.",
        ),
      );
    if (s.Error) lines.push(t(s.Error));
    if (s.Active && s.Running && !s.Error) lines.push(t("Adapter aktiv"));
    if (s.Hosting && checks) {
      const label = (value) =>
        ({
          rule: t("Regel gefunden"),
          missing: t("keine passende Regel gefunden"),
          blocked: t("blockiert"),
        })[value] || t("Regel nicht prüfbar");
      lines.push(
        "UDP " + s.Port + " · " + label(checks.UDP),
        "TCP 47831 · " + label(checks.TCP),
      );
      if (s.UDPListening === false)
        steps.push(
          t(
            "UDP-Listener fehlt. Einen freien Port wählen und das LAN neu erstellen.",
          ),
        );
      if (!checks.Event)
        steps.push(
          t(
            "Event über den Adapter nicht erreichbar. LAN-Event starten und TCP 47831 prüfen.",
          ),
        );
      if (checks.UDP !== "rule" || checks.TCP !== "rule") {
        steps.push(
          t("Eingehend erlauben: UDP ") +
            s.Port +
            t(
              " für EasyTier und TCP 47831 nur am virtuellen Adapter. Keine TCP-Freigabe am Router.",
            ),
        );
        if (checks.System === "nixos")
          steps.push(
            "networking.firewall.allowedUDPPorts = [ " +
              s.Port +
              ' ];\nnetworking.firewall.interfaces."woz+".allowedTCPPorts = [ 47831 ];\n' +
              t("NixOS-Konfiguration aktivieren und erneut prüfen."),
          );
        else if (checks.System === "windows")
          steps.push(
            t(
              "Windows Defender Firewall → Erweiterte Einstellungen → Eingehende Regeln. Aktives Profil und den Bereich der virtuellen LAN-Adressen prüfen.",
            ),
          );
        else if (checks.System === "darwin")
          steps.push(
            t(
              "Systemeinstellungen → Netzwerk → Firewall → Optionen. Eingehende Verbindungen für Zockrad und zockrad-lan erlauben.",
            ),
          );
        else
          steps.push(
            t(
              "Firewall-Regeln der physischen und virtuellen Schnittstelle getrennt prüfen.",
            ) +
              " " +
              (s.Device || ""),
          );
      }
      if (s.Internet && !checks.Public) {
        steps.push(
          t("Keine öffentliche Router-Adresse. UDP ") +
            s.Port +
            t(
              " am Router an diesen PC weiterleiten. Unter „Eigene Internetadresse der Regie“ öffentliche IPv4 oder DNS-Namen mit Port eintragen und einen neuen Code senden. Bei CGNAT ist eine erreichbare Gegenstelle nötig.",
            ),
        );
      }
    } else if (s.Active && !s.Hosting) {
      if (!peers.some((p) => p.IP === s.Controller)) {
        steps.push(
          s.LocalOnly
            ? t(
                "Die Einladung enthält nur lokale Adressen. Für Internet-Spiel einen neuen Code mit öffentlicher Adresse anfordern.",
              )
            : t(
                "Keine Verbindung zur Regie. Adresse und UDP-Port der Einladung, Routerfreigabe und Firewall auf dem Host prüfen.",
              ),
        );
      } else if (checks && !checks.Event)
        steps.push(
          t(
            "Adapter verbunden, aber das Event antwortet nicht. Die Regie muss das LAN-Event starten und TCP 47831 am virtuellen Adapter erlauben.",
          ),
        );
      else if (checks?.Event) lines.push(t("Event erreichbar"));
    }
    $("lanRestart").hidden = !!s.Active || !s.ServiceIssue;
    $("lanHealthText").textContent = lines.join(" · ");
    $("lanHealthText").hidden = !lines.length;
    $("lanHealth").classList.toggle("warning", !!steps.length || !!s.Error);
    $("lanHelp").hidden = !steps.length;
    changed("lanSteps", steps.map((x) => "<p>" + esc(x) + "</p>").join(""));
    return !!steps.length || !!s.Error;
  }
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
    const warning = showHealth(s, s.Peers || []);
    if (!current?.Error && s.Error) note(t(s.Error));
    if (!current?.ServiceIssue && s.ServiceIssue) note(t(s.ServiceIssue));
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
    $("lanBtn").textContent = warning
      ? t("⚠ Virtuelles LAN")
      : active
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
    $("lanUse").disabled = !connected || s.Checks?.Event === false;
    $("lanLocalLabel").hidden = !s.Internet;
    $("lanUse").hidden = host || !!local.Player;
    if (
      connected &&
      !$("lanUse").disabled &&
      !host &&
      autoJoin &&
      !local.Player
    ) {
      autoJoin = false;
      setTimeout(() => $("lanUse").click(), 0);
    }
    $("lanInvite").disabled = !s.Running;
    $("lanMap").textContent =
      s.Mapped && s.Checks?.Public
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
      if (s.Error) feedback.textContent = "";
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
      LocalOnly: $("lanLocal").checked,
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
  let ticks = 0;
  setInterval(() => {
    updateOffer();
    if (panel.open || current?.Active || ticks++ % 5 === 0) action("status");
  }, 2500);
}
