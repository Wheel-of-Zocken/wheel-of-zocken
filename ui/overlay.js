"use strict";
if (!stage) {
  const panel = $("lanPanel"),
    feedback = $("lanNote");
  let autoJoin = false,
    current = null,
    busy = false;
  $("lanBtn").hidden = false;
  const time = (seconds) =>
    new Date(seconds * 1000).toLocaleTimeString("de-DE", {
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
        $("lanPort").value = s.Port;
        $("lanCode").value = "";
      }
    }
    current = s;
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
    $("lanBtn").textContent = active ? "● Virtuelles LAN" : "Virtuelles LAN";
    $("lanSetup").hidden = $("lanStart").hidden = active;
    $("lanReinstall").hidden =
      $("lanSession").hidden =
      $("lanStop").hidden =
        !active;
    $("lanCodeLabel").hidden = $("lanUse").hidden = !!host;
    $("lanInternetLabel").hidden = $("lanGuests").hidden = !host;
    $("lanStart").textContent = host
      ? "Privates LAN erstellen"
      : "Mit Code verbinden";
    $("lanPort").disabled = active;
    if (!active) return;
    $("lanStop").textContent = host ? "Netzwerk schließen" : "LAN verlassen";
    const peers = s.Peers || [],
      grants = s.Guests || [],
      connected = host || peers.some((p) => p.IP === s.Controller);
    const route =
      {
        pending: "Adapter wird vorbereitet …",
        off: "LAN-Suche manuell",
        route: "LAN-Suche automatisch",
        relay: "Broadcast-Weiterleitung aktiv",
      }[s.Routing] ||
      s.Routing ||
      "Wird vorbereitet …";
    changed(
      "lanSummary",
      '<div class="lanCard"><small>' +
        (!s.Running
          ? "STARTET"
          : host
            ? "REGIE"
            : connected
              ? "VERBUNDEN"
              : "WARTE AUF REGIE") +
        "</small><b>" +
        esc(s.Address) +
        "</b><span>" +
        esc(route) +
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
      ? "Router hat " + s.Mapped + " gemeldet."
      : s.Internet
        ? "Keine öffentliche Adresse bestätigt. Für Internet-Gäste ggf. eigene erreichbare Adresse eintragen."
        : "Lokale Adressen werden in der Einladung mitgesendet.";
    const rows = [
      ...grants,
      ...peers
        .filter((p) => !grants.some((g) => g.Address === p.IP))
        .map((p) => ({
          Address: p.IP,
          Name: p.IP === s.Controller ? "Regie" : "Mitspieler",
        })),
    ];
    changed(
      "lanStats",
      rows
        .map((g) => {
          const p = peers.find((x) => x.IP === g.Address);
          const detail = p
            ? (p.Direct ? "Direkt" : "Über Zwischenstation") +
              (p.MS == null ? "" : " · " + p.MS.toFixed(1) + " ms") +
              (p.Loss == null ? "" : " · " + p.Loss.toFixed(1) + " % Verlust") +
              (p.RX == null
                ? ""
                : " · ↓ " + formatBytes(p.RX) + " ↑ " + formatBytes(p.TX))
            : g.Expires * 1000 < Date.now()
              ? "Abgelaufen"
              : "Offline";
          return (
            '<div class="lanPeer"><div><strong>' +
            esc(g.Name) +
            "</strong> · " +
            esc(g.Address) +
            (g.Expires ? " · bis " + time(g.Expires) : "") +
            "<br>" +
            esc(detail) +
            "</div>" +
            (g.ID
              ? '<button data-revoke="' + esc(g.ID) + '">Entziehen</button>'
              : "") +
            "</div>"
          );
        })
        .join("") || "<p>Noch keine Gegenstelle verbunden.</p>",
    );
  }
  async function action(Op, fields = {}) {
    if (busy) return;
    busy = true;
    const polling = Op === "status";
    if (!polling) {
      feedback.textContent = ["join", "accept", "create"].includes(Op)
        ? "Bitte den Netzwerkhelfer freigeben …"
        : "Bitte warten …";
      panel.inert = true;
    }
    try {
      const s = await request("/overlay", { Op, ...fields });
      if (Op === "join") autoJoin = !local.Player;
      if (Op === "stop") autoJoin = false;
      showLAN(s);
      if (!polling) feedback.textContent = "";
      if (Op === "offer")
        feedback.textContent = "Einladung direkt an das Gerät gesendet.";
      if (s.Invite) {
        $("lanOutput").hidden = false;
        $("lanShare").value = s.Invite;
        $("lanName").value = "";
      }
      if (["revoke", "reinstall"].includes(Op)) {
        $("lanShare").value = "";
        $("lanOutput").hidden = true;
      }
      if (Op === "stop") feedback.textContent = "Virtueller Adapter entfernt.";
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
          ? "Netzwerk für alle schließen? Alle Einladungen verfallen."
          : "Virtuelles LAN verlassen?",
      )
    )
      action("stop");
  };
  $("lanReinstall").onclick = async () => {
    if (
      await ask(
        current.Hosting
          ? "Adapter neu einrichten? Alle benötigen neue Einladungen."
          : "Adapter mit diesen Einstellungen neu einrichten?",
      )
    )
      action("reinstall", options());
  };
  $("lanStats").onclick = async (e) => {
    const ID = e.target.dataset.revoke;
    if (ID && (await ask("Zugang für diese Person entziehen?")))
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
      feedback.textContent = "Kopiert.";
    } catch {
      feedback.textContent = "Zum Kopieren markieren.";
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
