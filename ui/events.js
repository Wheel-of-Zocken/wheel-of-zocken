"use strict";
if (!stage) {
  const dialog = $("manager"),
    feedback = $("managerFeedback"),
    rows = $("eventRows");
  const api = (Op, Key, Name) => request("/events", { Op, Key, Name });
  let entries = [],
    busy = false;
  function draw() {
    const live = local.Host && !local.Planning;
    $("eventFolder").hidden = live;
    $("managerHelp").textContent = live
      ? t(
          "Ein Event ist live. Zum Wechseln die Übertragung im LAN stoppen. Der Spielstand bleibt gespeichert.",
        )
      : t(
          "Privat vorbereiten, Spiele auswählen und erst zum Start im LAN sichtbar machen.",
        );
    $("archivedToggle").hidden = !entries.some((e) => e.Archived);
    rows.replaceChildren();
    for (const entry of entries
      .filter((e) => !e.Archived || $("archived").checked)
      .sort(
        (a, b) =>
          Number(b.Current) - Number(a.Current) || a.Name.localeCompare(b.Name),
      )) {
      const row = document.createElement("section");
      row.className = "eventRow" + (entry.Current ? " selectedEvent" : "");
      const title = document.createElement("h3"),
        summary = document.createElement("p"),
        actions = document.createElement("div");
      title.textContent = entry.Name;
      if (entry.Current) {
        const badge = document.createElement("small");
        badge.textContent = live ? "LIVE" : t("Privat");
        title.append(badge);
      }
      summary.textContent = [
        entry.Games + " " + (entry.Games === 1 ? t("Spiel") : t("Spiele")),
        scoringNames[entry.Scheme],
        t("Runde") + " " + entry.Round,
        entry.Players + " " + t("Spieler"),
        labels[entry.Phase],
      ].join("  ·  ");
      function button(label, op, primary = false) {
        const b = document.createElement("button");
        b.textContent = t(label);
        b.dataset.eventOp = op;
        b.classList.toggle("primary", primary);
        b.onclick = () => run(op, entry);
        actions.append(b);
      }
      if (entry.Archived) button("Wiederherstellen", "archive");
      else {
        if (entry.Current && live) button("LAN-Event stoppen", "stop");
        if (!live) {
          if (!entry.Current) button("Vorbereiten", "open", !entry.Games);
          if (entry.Games) button("LAN-Event starten", "start", true);
        }
        if (entry.Current) button("Event-Auswahl", "catalog", !entry.Games);
        if (entry.Current && !live) button("Schließen", "close");
        button("Duplizieren", "copy");
        button("Umbenennen", "rename");
        if (!entry.Current) button("Archivieren", "archive");
      }
      row.append(title, summary, actions);
      rows.append(row);
    }
    if (!rows.childElementCount)
      rows.textContent = t("Keine Events vorhanden. Gib oben einen Namen ein.");
  }
  async function run(op, entry = {}) {
    if (busy) return;
    busy = true;
    feedback.textContent = "";
    try {
      if (op === "catalog") {
        dialog.close();
        window.showLibrarySection("catalog");
        return;
      }
      if (
        op === "stop" &&
        !(await ask(
          t(
            "LAN-Event stoppen? Alle Spieler werden getrennt. Der Spielstand bleibt gespeichert.",
          ),
        ))
      )
        return;
      let name = $("eventName").value.trim();
      if (["copy", "rename"].includes(op)) {
        name = await ask(
          t("Neuer Eventname"),
          entry.Name + (op === "copy" ? " · " + t("Kopie") : ""),
        );
        if (!name) return;
        name = name.trim();
      }
      if (op !== "list") await api(op, entry.Key, name);
      if (op === "new" || op === "copy") {
        $("eventName").value = "";
        if (!local.Host || local.Planning) {
          const created = (await api("list")).find((e) => e.Name === name);
          await api("open", created.Key);
          op = "open";
        }
      }
      if (["start", "open", "stop", "close"].includes(op)) {
        await savePreference({
          Seen: true,
          Library: false,
          Tab: op === "start" || op === "close" ? "live" : "desk",
        });
        location.reload();
        return;
      }
      entries = await api("list");
      draw();
    } catch (e) {
      feedback.textContent = e.message;
    } finally {
      busy = false;
    }
  }
  $("newEvent").onsubmit = (e) => {
    e.preventDefault();
    run("new");
  };
  $("archived").onchange = draw;
  $("eventPath").oninput = () => {
    $("eventStorage").value = "";
  };
  $("eventFolder").ontoggle = async () => {
    if (!$("eventFolder").open) return;
    try {
      const f = await api("location");
      $("eventPath").value = f.Path;
      $("eventStorage").value = f.Storage;
    } catch (e) {
      feedback.textContent = e.message;
    }
  };
  $("folderForm").onsubmit = async (e) => {
    e.preventDefault();
    try {
      await request("/events", {
        Op: "folder",
        Folder: {
          Path: $("eventPath").value,
          Storage: $("eventStorage").value,
        },
      });
      await savePreference({ Library: false, Seen: true });
      location.reload();
    } catch (err) {
      feedback.textContent = err.message;
    }
  };
  $("hostBtn").onclick = () => {
    $("eventFolder").open = false;
    dialog.showModal();
    rows.textContent = t("Bitte warten …");
    run("list");
  };
  document.addEventListener("click", (e) => {
    if (e.target.closest("[data-manager]")) $("hostBtn").click();
  });
}
