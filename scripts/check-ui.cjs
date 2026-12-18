// Optional browser smoke test. Run with playwright-core available to Node:
// CHROMIUM=/path/to/chromium node scripts/check-ui.cjs
const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
const path = require("node:path");

async function check(browser) {
  const page = await browser.newPage({ locale: "de-DE" });
  page.setDefaultTimeout(6000);
  const errors = [];
  page.on("pageerror", (error) => errors.push(error));
  const game = { Alias: "neon-fox", Requirements: "8 GB RAM" };
  const status = { Have: 40, Total: 100 };
  const view = {
    ID: "party",
    Phase: "lobby",
    Connections: {
      p1: { Route: "lan", Latency: 0 },
      p2: { Route: "public", Latency: 38 },
    },
    Round: 3,
    Scheme: "rising",
    RemainingRounds: 1,
    RemainingPoints: 3,
    Games: [game],
    Players: [
      { ID: "p1", Name: "Nova", Points: 1, Team: 0 },
      { ID: "p2", Name: "Echo", Points: 0, Benched: true },
    ],
  };
  const state = {
    Host: true,
    Hardware: { RAMMiB: 8192 },
    Compatibility: {
      "neon-fox": {
        State: "pass",
        Checks: [{ Label: "RAM", Detail: "8 GB", State: "pass" }],
      },
    },
    Player: "p1",
    Desk: {
      Catalog: [
        {
          ...game,
          Name: "Secret game",
          Playable: true,
          Server: {
            Port: 4567,
            Choices: ["north", "south"],
            OptionLabel: "Region",
          },
        },
      ],
      Games: [{ ...game, Name: "Secret game" }],
    },
    View: view,
    Status: { [game.Alias]: status },
  };
  const library = { Items: [] };
  let prefs = { Language: "en" },
    fresh = true;
  await page.route("**/*", (route) => {
    const url = new URL(route.request().url());
    if (url.origin !== "http://desktop.test") return route.abort();
    const p = url.pathname;
    if (p === "/" || p === "/stage" || p.startsWith("/ui/")) {
      const file = p.startsWith("/ui/") ? p.slice(4) : "index.html";
      return route.fulfill({ path: path.join(__dirname, "..", "ui", file) });
    }
    view.Now = Date.now();
    return route.fulfill({
      json:
        {
          "/local": fresh ? {} : state,
          "/find": [],
          "/invite-event": "zockrad-event2.example.1900000000.192.0.2.1:19000",
          "/events": [
            {
              Key: "main",
              Name: "Friday < LAN",
              Current: true,
              Phase: "lobby",
              Scheme: "rising",
              Players: 2,
              Round: 3,
              Games: 1,
            },
          ],
          "/preferences":
            route.request().method() === "POST"
              ? (prefs = route.request().postDataJSON())
              : prefs,
          "/desktop":
            route.request().postDataJSON()?.Op === "folder"
              ? "/tmp/picked"
              : false,
          "/overlay": {
            Active: true,
            Running: true,
            Hosting: true,
            Internet: true,
            Checks: {
              System: "nixos",
              UDP: "missing",
              TCP: "rule",
              Event: true,
              Public: false,
            },
            Address: "10.1.1.1",
            MTU: 1360,
            Port: 19777,
            Peers: [
              {
                IP: "10.1.1.2",
                Direct: true,
                Protocol: "udp",
                MS: 2,
                Loss: 0,
                RX: 1024,
                TX: 512,
              },
            ],
          },
          "/downloads": {
            Settings: { Auto: true, Paused: false, Down: 550, Up: 0 },
            Network: 2048,
            Upload: 4096,
            Disk: 1024,
            Saved: 2048,
            Status: state.Status,
          },
          "/catalog": { Editable: true },
          "/studio": ["bin/play.exe"],
          "/updates": {
            Version: "0.0.0-alpha.2",
            Method: "Portabel",
            Channel: "alpha",
            Enabled: true,
            Latest: "0.0.0-alpha.3",
          },
          "/event": view,
          "/library": library,
          "/launchlog": "Starting <test>",
        }[p] || {},
    });
  });
  await page.goto("http://desktop.test/?desktop=1");
  await page.waitForSelector("#welcomeDialog[open]");
  assert.match(
    await page.innerText("#welcomeDialog"),
    /Welcome to the LAN party/,
  );
  await page.click('[data-start="join"]');
  await page.waitForFunction(() => document.activeElement.id === "name");
  assert(await page.isVisible("#eventCode"));
  assert.match(await page.innerText("#joinRoute"), /Use event code/);
  await page.click("#viaLAN");
  assert(await page.isVisible("#address"));
  assert(!(await page.isVisible("#eventCode")));
  await page.click("#viaCode");
  await page.click("#settingsBtn");
  await page.click("[data-section=support]");
  assert.match(await page.innerText("#checks"), /No active event/);
  await page.click("[data-section=general]");
  await Promise.all([
    page.waitForResponse(
      (r) =>
        r.url().endsWith("/preferences") && r.request().method() === "POST",
    ),
    page.click("#alerts"),
  ]);
  assert(prefs.Seen && prefs.Notifications);
  await page.click("#settings form button");
  await page.click("#libraryBtn");
  await page.click("#railToggle");
  assert(!(await page.isVisible(".libRail")));
  await page.click("#railToggle");
  await page.click("#eventBtn");
  await page.click("#settingsBtn");
  fresh = false;
  await Promise.all([
    page.waitForNavigation(),
    page.selectOption("#settings .language", "de"),
  ]);
  await page.waitForSelector("#teams .team");
  assert.match(await page.innerText("#teams"), /Nova \(du\)/);
  assert.match(await page.innerText("#teams"), /Ersatzbank/);
  assert.match(await page.innerText('#teams [data-route="lan"]'), /LAN · 0 ms/);
  assert.match(
    await page.innerText('#teams [data-route="public"]'),
    /Öffentliches Relay · 38 ms/,
  );
  state.Host = false;
  view.Connections.p2 = { Route: "participant", Latency: 27 };
  await page.waitForSelector('#teams [data-route="participant"]');
  assert.match(
    await page.innerText('#teams [data-route="participant"]'),
    /Über Mitspieler · 27 ms/,
  );
  delete view.Connections.p2;
  await page.waitForSelector('#teams [data-route="offline"]');
  assert(!/27 ms/.test(await page.innerText("#teams")));
  state.Host = true;
  await page.click("#inviteEvent");
  assert(await page.isChecked("#hostPublic"));
  await page.click("#generateEvent");
  await page.waitForSelector("#eventShare");
  assert.match(await page.inputValue("#eventShare"), /^zockrad-event2/);
  await page.click("#eventInvitation form button");
  await page.click("#hostBtn");
  await page.waitForSelector("#manager [data-event-op=stop]");
  assert.match(await page.innerText("#eventRows"), /Friday < LAN/);
  assert(!(await page.isVisible("#manager [data-event-op=start]")));
  await page.click("#manager .managerClose button");
  await page.click("#aboutBtn.available");
  assert.match(await page.innerText("#buildInfo"), /Portabel.*Snapshot/);
  assert.match(await page.innerText("#updateAction"), /alpha.3 herunterladen/);
  await page.click("#updates form button");
  await page.click('[data-tab="players"]');
  assert.match(await page.innerText("#pool"), /3 Punkte.*pro Spieler/);
  view.Scheme = "flat";
  view.RemainingPoints = 1;
  await page
    .locator("#pool strong")
    .getByText("1 Punkt", { exact: true })
    .waitFor();
  await page.click("#deskTab");
  await page.waitForSelector("#roster");
  await page.click("#downloadsBtn");
  await page.waitForSelector("#queue button");
  assert.equal(await page.inputValue("#down"), "550");
  assert.match(await page.innerText("#queue"), /40 %/);
  assert.match(await page.innerText("#rates"), /↓ 2 KiB\/s · ↑ 4 KiB\/s/);
  await page.click("#downloads form[method=dialog] button");
  await page.click("#lanBtn");
  await page
    .locator("#lanStats")
    .getByText(/UDP.*↓ 0 B\/s ↑ 0 B\/s/)
    .waitFor();
  await page.click("#lanHelp summary");
  assert.match(
    await page.innerText("#lanSteps"),
    /allowedUDPPorts = \[ 19777 \]/,
  );
  assert.match(await page.innerText("#lanMap"), /neuen Code/);
  await page.click("#lanClose");
  await page.click("#libraryBtn");
  await page.waitForSelector(".pending");
  assert.equal(await page.locator("[data-tab=games]").count(), 0);
  assert.equal(await page.locator("#libFit").count(), 0);
  assert(await page.isVisible(".pending .tileFit.pass"));
  assert.match(await page.innerText("#library"), /Secret game/);
  await page.click(".pending");
  await page.waitForSelector("#library [data-free=server]");
  state.Free = {
    Key: "catalog:neon-fox",
    Server: true,
    ServerStatus: "Start",
    ServerProgress: {
      Step: "Entpacken",
      Seconds: 64,
      Done: 42,
      Total: 100,
      File: "data/path.bin",
    },
  };
  await page.waitForSelector("#library .launchStatus progress");
  assert.match(await page.innerText("#library .launchStatus"), /42 %/);
  await page.click("#library [data-log=server]");
  await page.getByText("Starting <test>", { exact: true }).waitFor();
  await page.click("#launchLog button:first-of-type");
  await page.click("#libAdd");
  await page.click("input[name=Directory] + .picker");
  await page.waitForFunction(
    () =>
      document.querySelector("input[name=Directory]").value === "/tmp/picked",
  );
  await page.fill("input[name=Directory]", "/tmp/fixture");
  await page.click("#scanEntry");
  await page.waitForFunction(
    () => document.querySelector("input[name=Entry]").value === "bin/play.exe",
  );
  delete state.Free;
  await page.click("#eventBtn");
  assert(await page.isVisible("#desk"));
  state.Host = false;
  delete state.Desk;
  await page.reload();
  await page.click("#libraryBtn");
  await page.waitForSelector(".pending");
  assert(!(await page.innerText("#library")).includes("Secret game"));
  assert.equal(
    await page.locator(".pending progress").evaluate((e) => e.value),
    40,
  );
  await page.click("[data-lib=installed]");
  assert.equal(await page.locator(".pending").count(), 0);
  await page.click("[data-lib=all]");
  await page.fill("#libSearch", "NEON");
  await page.click(".pending");
  assert(await page.isVisible("#library"));
  assert(await page.isVisible("#libChecks"));
  assert.match(await page.innerText("#cards"), /8 GB RAM/);
  await page.click("[data-lib=reload]");
  state.Compatibility[game.Alias].State = "unknown";
  await page.waitForSelector(".pending .tileFit.unknown");
  state.Compatibility[game.Alias].State = "fail";
  await page.waitForSelector(".pending .tileFit.fail");
  status.Have = 100;
  await page.getByText("Vollständig · verschlüsselt").waitFor();
  game.Name = "Secret game";
  status.Ready = true;
  library.Items.push({
    ...game,
    ID: "fixture",
    Current: true,
    Installed: true,
  });
  await page.waitForSelector(".libTile[data-lib=item]");
  assert.equal(await page.locator(".libTile").count(), 1);
  assert(await page.isVisible(".libTile[data-lib=item] .tileFit.fail"));
  await page.click(".libTile[data-lib=item]", { button: "right" });
  await page.getByText("Eigenschaften", { exact: true }).click();
  await page.waitForSelector("#posterFile");
  view.Show = {
    Break: "Pause",
    From: Date.now() - 1000,
    Until: Date.now() + 60000,
  };
  await page.goto("http://desktop.test/stage");
  await page.waitForSelector("#breakScreen");
  assert(!(await page.isVisible("#downloadsBtn")));
  view.Show = {};
  await page.waitForSelector("#breakScreen", { state: "hidden" });
  await page.waitForSelector("#session");
  assert.match(await page.innerText("#pool"), /1 Punkt pro Sieg/);
  assert(!(await page.isVisible("#workspace")));
  assert.equal(await page.locator(".lobbyPlayer").count(), 0);
  assert(!(await page.isVisible("#arrival")));
  assert(!(await page.isVisible("#desk")));
  assert(!(await page.isVisible("#hostBtn")));
  assert(!(await page.isVisible("#manager")));
  assert.deepEqual(errors, []);
}
(async () => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM,
  });
  try {
    await check(browser);
  } finally {
    await browser.close();
  }
})();
