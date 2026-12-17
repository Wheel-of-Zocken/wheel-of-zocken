"use strict";
let preferences = {},
  saved = Promise.resolve(),
  initialized = false,
  lastProgress,
  historyLog = [];
const nativeAction = (Op, extra = {}) => request("/desktop", { Op, ...extra });
async function trackedFetch(path, options) {
  const Time = Date.now();
  let response;
  try {
    return (response = await fetch(path, options));
  } finally {
    if (!stage && path !== "/desktop") {
      const Action =
        [
          "/local",
          "/library",
          "/action",
          "/downloads",
          "/overlay",
          "/host",
          "/join",
          "/catalog",
          "/updates",
          "/preferences",
          "/studio",
          "/collection",
          "/freeplay",
          "/launch",
        ].indexOf(path) + 1;
      const event = {
        Time,
        Action,
        Millis: Date.now() - Time,
        Status: response?.status || 0,
      };
      const last = historyLog.at(-1);
      if (Action === 1 && last?.Action === 1 && last.Status === event.Status)
        historyLog.pop();
      historyLog.push(event);
      if (historyLog.length > 80) historyLog.shift();
    }
  }
}
function savePreference(changes) {
  Object.assign(preferences, changes);
  saved = saved
    .then(() => request("/preferences", preferences))
    .catch((e) => {
      note(e.message);
      $("settingsMsg").textContent = e.message;
    });
  return saved;
}
function showRecovery(retry) {
  const box = $("recovery");
  box.hidden = false;
  box.querySelector("span").textContent = t("Verbindung unterbrochen");
  box.querySelector("button").onclick = () => {
    box.hidden = true;
    retry();
  };
}
function quickMenu(e, actions) {
  e.preventDefault();
  const menu = $("quick");
  menu.replaceChildren();
  for (const [text, fn] of actions) {
    const button = document.createElement("button");
    button.textContent = text;
    button.onclick = () => {
      menu.close();
      fn();
    };
    menu.append(button);
  }
  menu.showModal();
  menu.style.left =
    Math.max(0, Math.min(e.clientX, innerWidth - menu.offsetWidth)) + "px";
  menu.style.top =
    Math.max(0, Math.min(e.clientY, innerHeight - menu.offsetHeight)) + "px";
  menu.onclick = (e) => {
    if (e.target === menu) menu.close();
  };
}
function notifyPhase(Phase) {
  if (desktop && preferences.Notifications && !document.hasFocus())
    nativeAction("notify", { Phase }).catch((e) => note(e.message));
}
function shellUpdate() {
  $("recovery").hidden = !local.Error;
  if (local.Error) showRecovery(refresh);
  if (!initialized) {
    initialized = true;
    if (!local.Host && !local.View && !preferences.Seen)
      $("welcomeDialog").showModal();
    else if (preferences.Library) $("libraryBtn").click();
  }
  if (local.Tray && !document.querySelector("dialog[open]"))
    $(local.Tray === "settings" ? "settingsBtn" : "downloadsBtn").click();
  if (!desktop) return;
  const progress = Object.values(local.Status || {}),
    total = progress.reduce((n, p) => n + p.Total, 0);
  const Percent = total
    ? Math.min(
        100,
        Math.floor((progress.reduce((n, p) => n + p.Have, 0) * 100) / total),
      )
    : -1;
  if (lastProgress === Percent) return;
  if (lastProgress >= 0 && Percent === 100) notifyPhase("ready");
  lastProgress = Percent;
  nativeAction("status", { Percent, English: english }).catch((e) =>
    note(e.message),
  );
}
function pickerButtons(root) {
  for (const input of root.querySelectorAll(
    "input[name],#libPath,#backupPath",
  )) {
    const key = input.name || input.id;
    const folder =
      /^(Directory|Common|ServerDirectory|windowsDir|darwinDir|linuxDir|libPath|backupPath)$/.test(
        key,
      );
    const relative =
      /^(Entry|ServerEntry|ReadyLog|windowsExe|linuxExe|darwinExe)$/.test(key);
    if (
      input.dataset.picker ||
      (!folder && !relative && !["Path", "Cover", "Poster"].includes(key))
    )
      continue;
    input.dataset.picker = "1";
    const pick = document.createElement("button");
    pick.type = "button";
    pick.className = "picker";
    pick.textContent = t("Auswählen …");
    input.after(pick);
    pick.onclick = () =>
      safe(async () => {
        let value = await nativeAction(folder ? "folder" : "file");
        if (!value) return;
        if (relative) {
          const fields = input.form.elements;
          const roots = key.endsWith("Exe")
            ? [key.slice(0, -3) + "Dir", "Common"]
            : ["Directory", "Common"];
          if (key === "ServerEntry") roots.unshift("ServerDirectory");
          value = value.replaceAll("\\", "/");
          const prefix = roots
            .map((name) => fields[name]?.value)
            .filter(Boolean)
            .map((base) => base.replaceAll("\\", "/").replace(/\/+$/, "") + "/")
            .find((path) => value.startsWith(path));
          if (!prefix) {
            input.setCustomValidity(
              t("Bitte eine Datei im gewählten Spielordner auswählen."),
            );
            input.reportValidity();
            input.oninput = () => input.setCustomValidity("");
            return;
          }
          value = value.slice(prefix.length);
        }
        input.setCustomValidity("");
        input.value = value;
        input.dispatchEvent(new Event("input", { bubbles: true }));
        if (key === "libPath") input.form.requestSubmit();
      });
  }
}
async function bootShell() {
  if (!stage)
    try {
      preferences = await request("/preferences");
    } catch (e) {
      note(e.message);
    }
  applyLanguage(
    stage
      ? new URLSearchParams(location.search).get("lang")
      : preferences.Language,
  );
  for (const table of [labels, fitLabels, scoringNames])
    for (const key in table) table[key] = t(table[key]);
  if (stage) {
    poll();
    return;
  }
  scan();
  const settings = $("settings"),
    welcome = $("welcomeDialog");
  for (const select of document.querySelectorAll(".language")) {
    select.replaceChildren(
      new Option(t("Systemsprache"), ""),
      new Option("Deutsch", "de"),
      new Option("English", "en"),
    );
    select.value = preferences.Language || "";
    select.onchange = async () => {
      await savePreference({ Language: select.value });
      location.reload();
    };
  }
  const collapse = () => {
    $("library").classList.toggle("collapsed", !!preferences.Collapsed);
    $("railToggle").setAttribute(
      "aria-expanded",
      String(!preferences.Collapsed),
    );
  };
  collapse();
  $("railToggle").onclick = () => {
    savePreference({ Collapsed: !preferences.Collapsed });
    collapse();
  };
  settings.querySelector("[data-go=aboutBtn]").hidden = !desktop;
  $("nativePrefs").hidden = $("exportLog").hidden = !desktop;
  $("alerts").checked = !!preferences.Notifications;
  $("alerts").onchange = (e) =>
    savePreference({ Notifications: e.target.checked });
  const login = $("loginItem");
  login.onchange = async () => {
    login.disabled = true;
    try {
      login.checked = await nativeAction("setStartup", {
        Enabled: login.checked,
      });
    } catch (e) {
      login.checked = !login.checked;
      $("settingsMsg").textContent = e.message;
    } finally {
      login.disabled = false;
    }
  };
  $("settingsBtn").onclick = async () => {
    $("settingsMsg").textContent = "";
    settings.showModal();
    $("checks").textContent = [
      local.Platform,
      local.Hardware ? t("Hardware erkannt") : t("Hardware wird geprüft …"),
      local.View ? t("Event verbunden") : t("Kein aktives Event"),
      local.Error ? t("Verbindung unterbrochen") : "",
    ]
      .filter(Boolean)
      .join(" · ");
    if (desktop)
      try {
        login.checked = await nativeAction("startup");
      } catch (e) {
        $("settingsMsg").textContent = e.message;
      }
  };
  $("diagnose").onclick = async () => {
    const output = $("diagnosis");
    output.textContent = t("Bitte warten …");
    try {
      const { Games, Downloads } = await request("/library", { Op: "storage" });
      const free = (info) =>
        info?.Free >= 0
          ? formatBytes(info.Free) + " " + t("frei")
          : t("Freier Speicher unbekannt");
      output.textContent = [
        t("Spiele") + " · " + free(Games),
        t("Download-Cache") + " · " + free(Downloads),
        local.View
          ? t("Event verbunden")
          : (await request("/find")).length
            ? t("Controller gefunden.")
            : t(
                "Kein Controller gefunden. LAN-Adresse beim Beitreten eingeben.",
              ),
      ].join("\n");
    } catch (e) {
      output.textContent = e.message;
    }
  };
  $("exportLog").onclick = async () => {
    try {
      $("settingsMsg").textContent = await nativeAction("export", {
        Log: historyLog,
      });
    } catch (e) {
      $("settingsMsg").textContent = e.message;
    }
  };
  settings.onclick = (e) => {
    const { section, go } = e.target.dataset;
    if (section) {
      settings
        .querySelectorAll("section")
        .forEach((s) => (s.hidden = s.id !== section));
      settings
        .querySelectorAll("[data-section]")
        .forEach((b) => b.setAttribute("aria-pressed", String(b === e.target)));
    }
    if (go) {
      settings.close();
      $(go).click();
    }
  };
  settings.querySelector("[data-section]").click();
  $("storageLink").onclick = () => {
    settings.close();
    window.showLibrarySection("storage");
  };
  $("intro").onclick = () => {
    settings.close();
    welcome.showModal();
  };
  welcome.oncancel = () => savePreference({ Seen: true });
  welcome.onclick = async (e) => {
    const action = e.target.closest("[data-start]")?.dataset.start;
    if (!action) return;
    if (action === "host" && !local.Host) {
      if (local.View) {
        $("discoveryCheck").textContent = t(
          "Bereits mit einem Event verbunden.",
        );
        return;
      }
      try {
        await request("/host", {});
        await refresh();
      } catch (e) {
        $("discoveryCheck").textContent = e.message;
        return;
      }
    }
    welcome.close();
    savePreference({ Seen: true });
    if (action === "host") window.showLibrarySection("catalog");
    else if (action === "browse") $("libraryBtn").click();
    else {
      $("eventBtn").click();
      $("name").focus();
    }
  };
  document.addEventListener("contextmenu", (e) => {
    const row = e.target.closest(".row");
    if (row?.querySelector("[data-rename]"))
      quickMenu(
        e,
        [...row.querySelectorAll("button")].map((b) => [
          b.textContent,
          () => b.click(),
        ]),
      );
  });
  if (desktop) {
    pickerButtons(document);
    new MutationObserver(() => pickerButtons($("libContent"))).observe(
      $("libContent"),
      { childList: true, subtree: true },
    );
  }
  poll();
}
