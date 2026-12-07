// Test de fumée de l'interface : sert cmd/relais/ui avec un faux moteur Wails et pilote Chromium.
// Lancement : npm i playwright && npx playwright install chromium && node tests/ui/smoke.mjs
import { createRequire } from "node:module";
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");
const ui = path.join(path.dirname(fileURLToPath(import.meta.url)), "../../cmd/relais/ui");
const types = { ".js": "text/javascript", ".html": "text/html", ".css": "text/css", ".png": "image/png", ".svg": "image/svg+xml", ".ttf": "font/ttf" };

const runtime = `
export const Window = { Close() { window.__closed = true; } };
export const Call = { ByName(name, ...args) {
  const method = name.split(".").pop();
  (window.__calls ||= []).push([method, args]);
  const handler = window.__handlers?.[method];
  return Promise.resolve(handler ? handler(...args) : null);
} };`;

const server = http.createServer((req, res) => {
  const url = new URL(req.url, "http://x");
  if (url.pathname === "/wails/runtime.js") { res.setHeader("content-type", "text/javascript"); return res.end(runtime); }
  const file = path.join(ui, decodeURIComponent(url.pathname === "/" ? "/index.html" : url.pathname));
  if (!file.startsWith(ui) || !fs.existsSync(file)) { res.statusCode = 404; return res.end(); }
  res.setHeader("content-type", types[path.extname(file)] || "application/octet-stream");
  res.end(fs.readFileSync(file));
});
await new Promise(r => server.listen(0, r));
const base = `http://127.0.0.1:${server.address().port}/`;
const browser = await chromium.launch();

// Faux moteur : deux comptes Epic (l'un actif), un compte Steam.
function setup(view = {}) {
  window.__saved = [];
  window.__log = "journal masqué";
  const rows = {
    "Epic Games": [{ id: "a1", name: "Alice", active: true }, { id: "b2", name: "Bastien", active: false, lastUsed: new Date(Date.now() - 3 * 864e5).toISOString() }],
    "Steam": [{ id: "s1", name: "Sam", active: false }],
  };
  window.__handlers = {
    Preferences: () => ({ theme: "dark", language: "fr", size: "normal", view: { expanded: false, platforms: [], readNotes: "3.7.4", avatars: {}, sort: "alpha", tutorialDone: true, ...view } }),
    SavePreferences: p => { window.__saved.push(JSON.parse(JSON.stringify(p))); },
    Messages: () => ({}), Locked: () => false, ListLauncher: key => rows[key] || [],
    Versions: () => ({ relais: "3.7.4", engine: "4.0.9", discord: "" }),
    CheckUpdate: () => ({ configured: false }), SwitchPhase: () => "", Storage: () => ({ total: 0, cache: 0, freed: 0 }),
    Autostart: () => false, StartupWarning: () => "", HiddenSteamAccounts: () => ({}), AutoBackupStatus: () => "2026-12-01T10:00:00Z",
    ExportBackup: () => "C:\\x.relais-backup", ImportBackup: () => 0, SupportLog: () => window.__log, Lock: () => null,
    ConnectedAccount: () => null,
  };
}

async function open(view, { clock = false } = {}) {
  const context = await browser.newContext({ viewport: { width: 1050, height: 696 } });
  const page = await context.newPage();
  const problems = [];
  page.on("pageerror", e => problems.push(String(e)));
  page.on("console", m => { if (m.type() === "error") problems.push(m.text()); });
  await page.addInitScript(`(${setup.toString()})(${JSON.stringify(view || {})})`);
  if (clock) await page.clock.install();
  await page.goto(base);
  await page.waitForSelector("#active-name:not(:empty)");
  return { page, problems, calls: name => page.evaluate(n => window.__calls.filter(c => c[0] === n).map(c => c[1]), name) };
}

const tests = [];
const test = (name, fn) => tests.push([name, fn]);

test("affichage des comptes sans erreur", async () => {
  const { page, problems } = await open();
  assert.equal(await page.textContent("#active-name"), "Alice");
  assert.equal(await page.locator("#others .row-action").count(), 1);
  assert.deepEqual(problems, []);
});

test("dernière utilisation affichée sous le nom", async () => {
  const { page } = await open();
  assert.match(await page.textContent("#others .last-used"), /Dernière utilisation : il y a 3 jours/);
});

test("changement de compte direct sans confirmation", async () => {
  const { page, calls } = await open();
  await page.locator("#others .row-action").click();
  await page.waitForFunction(() => window.__calls.some(c => c[0] === "Switch"));
  assert.deepEqual((await calls("Switch"))[0], ["b2"]);
});

test("confirmation avant changement de compte", async () => {
  const { page, calls } = await open({ confirmSwitch: true });
  await page.locator("#others .row-action").click();
  await page.waitForSelector("#dialog[open]");
  assert.equal(await page.textContent("#heading"), "Changer de compte ?");
  assert.match(await page.textContent("#hint"), /Bastien/);
  assert.equal((await calls("Switch")).length, 0);
  await page.click("#accept");
  await page.waitForFunction(() => window.__calls.some(c => c[0] === "Switch"));
  assert.deepEqual((await calls("Switch"))[0], ["b2"]);
});

test("réglages : les nouvelles options sont enregistrées", async () => {
  const { page } = await open();
  await page.click("#options");
  await page.check("#confirm-switch");
  await page.check("#auto-backup");
  await page.selectOption("#auto-lock", "15");
  const saved = await page.evaluate(() => window.__saved.at(-1).view);
  assert.equal(saved.confirmSwitch, true);
  assert.equal(saved.autoBackup, true);
  assert.equal(saved.autoLockMinutes, 15);
  assert.match(await page.textContent("#auto-backup-hint"), /Dernière copie/);
});

test("export chiffré : le mot de passe part avec l'appel puis le champ est vidé", async () => {
  const { page, calls } = await open();
  await page.click("#options");
  await page.fill("#backup-password", "s3cret");
  await page.click("#backup-export");
  await page.waitForFunction(() => window.__calls.some(c => c[0] === "ExportBackup"));
  assert.deepEqual((await calls("ExportBackup"))[0], ["s3cret"]);
  assert.equal(await page.inputValue("#backup-password"), "");
});

test("import : champ mot de passe facultatif transmis au moteur", async () => {
  const { page, calls } = await open();
  await page.click("#options");
  await page.click("#backup-import");
  assert.equal(await page.getAttribute("#field", "type"), "password");
  assert.equal(await page.evaluate(() => document.getElementById("field").required), false);
  await page.fill("#field", "pw");
  await page.click("#accept");
  await page.waitForFunction(() => window.__calls.some(c => c[0] === "ImportBackup"));
  assert.deepEqual((await calls("ImportBackup"))[0], ["pw"]);
});

test("copie du journal de support", async () => {
  const { page } = await open();
  await page.evaluate(() => { window.__copied = ""; Object.defineProperty(navigator, "clipboard", { value: { writeText: async t => { window.__copied = t; } }, configurable: true }); });
  await page.click("#options");
  await page.click("#copy-log");
  await page.waitForFunction(() => window.__copied);
  assert.equal(await page.evaluate(() => window.__copied), "journal masqué");
});

test("verrouillage automatique après inactivité", async () => {
  const { page, calls } = await open({ autoLockMinutes: 5 }, { clock: true });
  await page.clock.runFor(4 * 60000);
  assert.equal((await calls("Lock")).length, 0);
  await page.clock.runFor(2 * 60000);
  assert.equal((await calls("Lock")).length, 1);
});

test("détection suspendue quand la fenêtre est cachée", async () => {
  const { page, calls } = await open({}, { clock: true });
  await page.clock.runFor(20000);
  const visible = (await calls("ConnectedAccount")).length;
  assert.ok(visible >= 2, "la détection doit tourner fenêtre visible");
  await page.evaluate(() => { Object.defineProperty(document, "hidden", { value: true, configurable: true }); document.dispatchEvent(new Event("visibilitychange")); });
  await page.clock.runFor(60000);
  assert.equal((await calls("ConnectedAccount")).length, visible);
});

test("les erreurs sont annoncées comme alertes", async () => {
  const { page } = await open();
  await page.evaluate(() => { window.__handlers.Switch = () => { throw new Error("Échec"); }; });
  await page.locator("#others .row-action").click();
  await page.waitForSelector("#status.error");
  assert.equal(await page.getAttribute("#status", "role"), "alert");
});

let failed = 0;
for (const [name, fn] of tests) {
  try { await fn(); console.log("ok   -", name); }
  catch (e) { failed++; console.log("ÉCHEC -", name, "\n       ", e.message.split("\n")[0]); }
}
await browser.close(); server.close();
process.exit(failed ? 1 : 0);
