"use strict";
if (!stage) {
  const panel = $("internet");
  let enabled = false;
  async function syncAction(Op, Code) {
    return request("/preshare", { Op, Code });
  }
  async function refreshShares() {
    if (!panel.open || panel.hidden) return;
    try {
      const status = await syncAction("status");
      enabled = status.Enabled;
      $("toggleShare").hidden = !status.Shares.length && !status.InternetNodes;
      $("toggleShare").textContent = enabled
        ? t("Internet pausieren")
        : t("Internet fortsetzen");
      $("shareStatus").replaceChildren(
        ...status.Shares.map((s) => {
          const row = document.createElement("p");
          const role =
            s.Mode === "sendonly" ? t("Freigegeben") : t("Vorabdownload");
          row.textContent = role + " · " + s.State;
          if (status.Enabled)
            row.textContent +=
              " · " + formatBytes(s.Have) + " / " + formatBytes(s.Total);
          return row;
        }),
      );
    } catch (e) {
      $("shareFeedback").textContent = e.message;
    }
  }
  $("copyShare").onclick = async () => {
    $("shareCode").select();
    try {
      await navigator.clipboard.writeText($("shareCode").value);
      $("shareFeedback").textContent = t("Code kopiert.");
    } catch {
      $("shareFeedback").textContent = t("Markierten Code kopieren.");
    }
  };
  for (const [id, op] of [
    ["deviceCode", "device"],
    ["makeOffer", "offer"],
    ["takeOffer", "accept"],
    ["toggleShare", "toggle"],
  ]) {
    $(id).onclick = async () => {
      $(id).disabled = true;
      if (op === "offer")
        $("shareFeedback").textContent = t(
          "Archiv und Internetverbindung werden vorbereitet …",
        );
      try {
        const value = await syncAction(
          op === "toggle" ? (enabled ? "pause" : "resume") : op,
          $("remoteCode").value.trim(),
        );
        if (typeof value === "string") {
          $("codeLabel").hidden = false;
          $("shareCode").value = value;
          $("shareCode").select();
        }
        $("shareFeedback").textContent =
          {
            device: t("Sende den Gerätecode an die Moderation."),
            offer: t("Sende diese Einladung an den Spieler."),
            accept: t("Einladung angenommen."),
          }[op] || "";
        await refreshShares();
      } catch (e) {
        $("shareFeedback").textContent = e.message;
      } finally {
        $(id).disabled = false;
      }
    };
  }
  panel.ontoggle = refreshShares;
  setInterval(refreshShares, 4000);
}

if (!stage) {
  const panel = $("nodePanel"),
    form = $("nodeForm");
  let busy = false;
  async function updateNodes(Op = "status", fields = {}) {
    if (!panel.open || $("desk").hidden || busy) return;
    busy = true;
    const submit = form.querySelector("button");
    submit.disabled = true;
    try {
      const status = await request("/distribution", { Op, ...fields });
      $("nodeController").value = status.Controller;
      changed(
        "nodeRows",
        (status.Rows || [])
          .map(
            (n) => `<hr>
 <h3>${esc(n.Platform === "darwin" ? "macOS" : n.Platform)} · ${esc(n.State)}</h3>
 ${!n.Current ? t("<strong>Alte Auswahl · neue Freigabe erstellen</strong>") : ""}
 <p>${esc(n.Address)} ${n.Internet ? "Internet" : ""} · ${formatBytes(n.Share.Bytes)}</p>
 <label>${t("Verteiler-ID")}<input readonly value="${esc(n.Device)}"></label>
 <label>${t("Ordner-ID")}<input readonly value="${esc(n.Share.ID)}"></label>
 ${n.Invite && n.Current ? `<label>${t("Verteiler-Einladung für Spieler")}<input readonly value="${esc(n.Invite)}"></label><button data-copy>${t("Einladung kopieren")}</button>` : ""}
 <button data-folder="${esc(n.Share.ID)}" data-device="${esc(n.Device)}">${t("Regie trennen")}</button>`,
          )
          .join(""),
      );
      if (Op !== "status")
        $("nodeFeedback").textContent =
          Op === "add"
            ? t("Freigabe gespeichert. Ordner auf dem Verteiler bestätigen.")
            : t(
                "Regie getrennt. Spielerfreigaben direkt am Verteiler entfernen.",
              );
    } catch (e) {
      $("nodeFeedback").textContent = e.message;
    } finally {
      busy = false;
      submit.disabled = false;
    }
  }
  panel.ontoggle = () => updateNodes();
  form.onsubmit = (e) => {
    e.preventDefault();
    updateNodes("add", {
      Device: $("nodeID").value,
      Platform: $("nodePlatform").value,
      Address: $("nodeAddress").value,
      Internet: $("nodeInternet").checked,
      Relay: $("nodeInternet").checked ? $("nodeRelay").value : "",
    });
  };
  panel.onclick = async (e) => {
    const b = e.target;
    if (b.readOnly) b.select();
    if (b.hasAttribute("data-copy")) {
      const input = b.previousElementSibling.querySelector("input");
      input.select();
      try {
        await navigator.clipboard.writeText(input.value);
        $("nodeFeedback").textContent = t("Einladung kopiert.");
      } catch {
        $("nodeFeedback").textContent = t("Markierte Einladung kopieren.");
      }
    }
    if (b.dataset.folder)
      updateNodes("remove", {
        Device: b.dataset.device,
        Folder: b.dataset.folder,
      });
  };
  setInterval(() => updateNodes(), 4000);
}
