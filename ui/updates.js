(() => {
  const button = $("aboutBtn"),
    dialog = $("updates"),
    action = $("updateAction");
  if (!desktop || stage) {
    button.disabled = true;
    button.removeAttribute("title");
    return;
  }
  let timer,
    pending = false;
  async function refresh(Op) {
    if (pending) return;
    pending = true;
    clearTimeout(timer);
    action.disabled = $("autoCheck").disabled = true;
    let delay = 60000;
    try {
      const s = await request("/updates", Op ? { Op } : undefined);
      $("buildInfo").textContent = [
        s.Version,
        s.Method,
        s.Channel === "alpha"
          ? "Snapshot"
          : s.Channel === "stable"
            ? t("Stabil")
            : "",
      ]
        .filter(Boolean)
        .join(" · ");
      button.classList.toggle("available", !!s.Latest);
      button.title = s.Latest
        ? t("Update verfügbar · ") + s.Latest
        : t("Über Zockrad und Updates");
      $("updatePreference").hidden = action.hidden = !s.Enabled;
      $("autoCheck").checked = s.Mode === "notify";
      $("updateInfo").textContent = s.Enabled
        ? s.Error ||
          t(s.Status || "") ||
          (s.Latest ? t("Neue Version verfügbar.") : "")
        : t("Updates über die Installationsquelle beziehen.");
      action.dataset.op = s.Ready ? "install" : s.Latest ? "download" : "check";
      action.textContent = s.Ready
        ? t("Jetzt installieren und neu starten")
        : s.Latest
          ? s.Latest + t(" herunterladen")
          : t("Nach Updates suchen");
      $("autoCheck").disabled = !!s.Busy;
      action.disabled = false;
      if (s.Busy) {
        action.dataset.op = "cancel";
        action.textContent = t("Abbrechen");
      }
      if (s.Busy) delay = 700;
    } catch (e) {
      $("updateInfo").textContent = e.message;
      action.disabled = $("autoCheck").disabled = false;
    } finally {
      pending = false;
      timer = setTimeout(() => refresh(), delay);
    }
  }
  button.onclick = () => {
    dialog.showModal();
    refresh();
  };
  $("autoCheck").onchange = (e) => refresh(e.target.checked ? "notify" : "off");
  action.onclick = () => refresh(action.dataset.op);
  refresh();
})();
