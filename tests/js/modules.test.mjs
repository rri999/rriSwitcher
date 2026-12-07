// Tests des modules purs de l'interface : node --test "tests/js/*.test.mjs"
import test from "node:test";
import assert from "node:assert/strict";

globalThis.document = { addEventListener() {} }; // sort.js s'abonne au clic à l'import

const { lastUsedText } = await import("../../cmd/relais/ui/time.js");
const { hslOf, hexOf, bannerTone } = await import("../../cmd/relais/ui/banner.js");
const { moveItem } = await import("../../cmd/relais/ui/sort.js");
const { t, setCatalog, dateLabel } = await import("../../cmd/relais/ui/i18n.js");

const now = Date.UTC(2026, 11, 7, 12, 0, 0);
const ago = ms => new Date(now - ms).toISOString();
const identity = (s, v = {}) => s.replace(/\{(\w+)\}/g, (_, k) => v[k]);

test("lastUsedText : durées relatives en français", () => {
  assert.equal(lastUsedText("", "fr", identity, now), "");
  assert.equal(lastUsedText("n'importe quoi", "fr", identity, now), "");
  assert.match(lastUsedText(ago(5 * 60000), "fr", identity, now), /5 minutes/);
  assert.match(lastUsedText(ago(3 * 864e5), "fr", identity, now), /3 jours/);
  assert.match(lastUsedText(ago(14 * 864e5), "fr", identity, now), /2 semaines/);
  assert.match(lastUsedText(ago(400 * 864e5), "fr", identity, now), /année dernière/);
});

test("lastUsedText : langue anglaise", () => {
  assert.match(lastUsedText(ago(3 * 864e5), "en", identity, now), /3 days ago/);
});

test("couleurs : aller-retour HSL et teinte lisible sous du texte blanc", () => {
  assert.equal(hexOf(...hslOf(255, 0, 0)), "#ff0000");
  assert.equal(hexOf(...hslOf(20, 120, 200)), "#1478c8");
  const tone = bannerTone(hslOf(255, 255, 255)); // blanc → foncé
  const light = parseInt(tone.slice(1, 3), 16);
  assert.ok(light < 120, `la bannière doit rester sombre (${tone})`);
});

test("moveItem déplace un élément sans en perdre", () => {
  const list = ["a", "b", "c", "d"];
  moveItem(list, 0, 2);
  assert.deepEqual(list, ["b", "c", "a", "d"]);
  moveItem(list, 3, 0);
  assert.deepEqual(list, ["d", "b", "c", "a"]);
});

test("i18n : clé absente, variables et dates", () => {
  setCatalog("en", { Bonjour: "Hello {name}" });
  assert.equal(t("Bonjour", { name: "Elouan" }), "Hello Elouan");
  assert.equal(t("Inconnu {x}"), "Inconnu {x}");
  assert.equal(dateLabel("7 décembre 2026"), "December 7, 2026");
  assert.equal(dateLabel("novembre 2026"), "November 2026");
  setCatalog("fr", {});
  assert.equal(dateLabel("7 décembre 2026"), "7 décembre 2026");
});
