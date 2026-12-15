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
      $("toggleShare").hidden = !status.Shares.length;
      $("toggleShare").textContent = enabled ? "Übertragung pausieren" : "Übertragung fortsetzen";
      $("shareStatus").replaceChildren(...status.Shares.map(s => {
        const row = document.createElement("p");
        const role = s.Mode === "sendonly" ? "Freigegeben" : "Vorabdownload";
        row.textContent = role + " · " + s.State;
        if (status.Enabled) row.textContent += " · " + formatBytes(s.Have) + " / " + formatBytes(s.Total);
        return row;
      }));
    } catch (e) { $("shareFeedback").textContent = e.message; }
  }
  $("copyShare").onclick = async () => {
    $("shareCode").select();
    try {
      await navigator.clipboard.writeText($("shareCode").value);
      $("shareFeedback").textContent = "Code kopiert.";
    } catch { $("shareFeedback").textContent = "Markierten Code kopieren."; }
  };
  for (const [id, op] of [["deviceCode","device"],["makeOffer","offer"],["takeOffer","accept"],["toggleShare","toggle"]]) {
    $(id).onclick = async () => {
      $(id).disabled = true;
      if (op === "offer") $("shareFeedback").textContent = "Archiv und Internetverbindung werden vorbereitet …";
      try {
        const value = await syncAction(op === "toggle" ? (enabled ? "pause" : "resume") : op, $("remoteCode").value.trim());
        if (typeof value === "string") {
          $("codeLabel").hidden = false;
          $("shareCode").value = value;
          $("shareCode").select();
        }
        $("shareFeedback").textContent = {device:"Sende den Gerätecode an die Moderation.",offer:"Sende diese Einladung an den Spieler.",accept:"Einladung angenommen."}[op] || "";
        await refreshShares();
      } catch (e) { $("shareFeedback").textContent = e.message; }
      finally { $(id).disabled = false; }
    };
  }
  panel.ontoggle = refreshShares;
  setInterval(refreshShares, 4000);
}
