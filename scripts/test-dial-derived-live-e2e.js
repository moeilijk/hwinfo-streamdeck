#!/usr/bin/env node
"use strict";

// End-to-end test for derived dial pages against a RUNNING DeckBridge + plugin.
// It goes from the real inspector DOM to the pixels of the dial:
//   the plugin sends its Derived presets to the dial inspector -> the Derived
//   block lists presets -> Add makes a page -> the plugin stores the page ->
//   the dial image shows the outcome of the formula.
//
// The outcome has to be known without knowing the live values, so the two
// pages compute a reading against itself: its share of itself is always 100 %
// and its difference with itself always 0. On the default scale of 0-100 the
// first fills the graph to the top and the second leaves it empty.
//
// Non-destructive: it snapshots the settings of the dial and restores them.
// The presets are given to the inspector by the test; the global settings of
// the emulator are not written.

const fs = require("fs");
const path = require("path");

const { noData } = require("./live-e2e-guard");
const PRODUCT = require("./product-env");

const repoRoot = path.resolve(__dirname, "..");
const BASE = process.env.DECKBRIDGE_URL || "http://127.0.0.1:34075";
const PLUGIN_ID = PRODUCT.id;
const LABEL = "dial derived page live e2e";

function loadDep(name) {
  for (const c of [name, path.resolve(repoRoot, "node_modules", name), path.resolve(repoRoot, "../DeckBridge/node_modules", name)]) {
    try { return require(c); } catch (e) { /* next */ }
  }
  return null;
}

const jsdomMod = loadDep("jsdom");
const WebSocket = loadDep("ws");
const sharp = loadDep("sharp");
const piHtml = fs.readFileSync(path.join(repoRoot, PRODUCT.pluginDir + "/dial_pi.html"), "utf8");
const piUtils = fs.readFileSync(path.join(repoRoot, PRODUCT.pluginDir + "/pi_utils.js"), "utf8");
const dialPi = fs.readFileSync(path.join(repoRoot, PRODUCT.pluginDir + "/dial_pi.js"), "utf8");

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const getState = async () => (await fetch(`${BASE}/api/state`)).json();
const dialSlots = (s) => (s.slots || []).filter((x) => x && String(x.actionId || x.action || "") === PRODUCT.action("dial"));
const slotByContext = async (ctx) => (await getState()).slots.find((s) => s.context === ctx);

async function bootLivePi(slot) {
  const { JSDOM } = jsdomMod;
  const url = `${BASE}/${PLUGIN_ID}/dial_pi.html?context=${slot.context}&wsPort=34075`;
  const dom = new JSDOM(piHtml, { runScripts: "dangerously", pretendToBeVisual: true, url });
  const win = dom.window;
  // The socket of the inspector, with a listener of the test next to it that
  // notes whether the plugin sends its Derived presets.
  win.presetsFromPlugin = false;
  win.WebSocket = function (address) {
    const ws = new WebSocket(address);
    ws.addEventListener("message", (ev) => {
      try {
        const payload = JSON.parse(ev.data).payload || {};
        if (Array.isArray(payload.derivedPresets)) { win.presetsFromPlugin = true; win.presetMessages = (win.presetMessages || 0) + 1; }
      } catch (e) { /* not a message for the inspector */ }
    });
    return ws;
  };
  win.eval(piUtils);
  win.eval(dialPi);
  win.document.dispatchEvent(new win.Event("DOMContentLoaded"));
  const actionInfo = { action: slot.actionId, context: slot.context, device: slot.deviceId || "deckbridge-plus-0", payload: { settings: {} } };
  // Stream Deck hands every opening of an inspector a uuid of its own.
  const { uuid } = await (await fetch(`${BASE}/api/inspectors?context=${slot.context}`, { method: "POST" })).json();
  win.connectElgatoStreamDeckSocket("34075", uuid, "registerPropertyInspector", "{}", JSON.stringify(actionInfo));
  for (let i = 0; i < 50; i++) {
    if (((win.currentCatalog || {}).readings || []).length > 0 && win.presetsFromPlugin) return win;
    await sleep(100);
  }
  if (((win.currentCatalog || {}).readings || []).length === 0) throw new Error("catalog never arrived from the live plugin");
  return win;
}

// The dial image as raw pixels.
async function captureImage(ctx) {
  const slot = await slotByContext(ctx);
  const b64 = (((slot || {}).feedback || {}).imageDataUrl || "").replace(/^data:image\/png;base64,/, "");
  if (!b64) return null;
  const { data, info } = await sharp(Buffer.from(b64, "base64")).ensureAlpha().raw().toBuffer({ resolveWithObject: true });
  return { data, W: info.width, H: info.height, ch: info.channels };
}

// tallestColumn is the largest share of one pixel column that has the colour
// of the graph, and whiteText the number of bright text pixels.
function measure(im, isGraph) {
  let tallest = 0, white = 0;
  for (let x = 0; x < im.W; x++) {
    let n = 0;
    for (let y = 0; y < im.H; y++) {
      const i = (y * im.W + x) * im.ch;
      const p = [im.data[i], im.data[i + 1], im.data[i + 2]];
      if (isGraph(p)) n++;
      if (p[0] > 200 && p[1] > 200 && p[2] > 200) white++;
    }
    if (n > tallest) tallest = n;
  }
  return { tallest: tallest / im.H, white };
}

// The first two pages of a dial get these colours from the palette of the
// inspector: green (#005128 / #009e00) and blue (#003f73 / #00a2ff).
const isGreen = (p) => p[1] > 60 && p[1] > p[0] + 30 && p[1] > p[2] + 30;
const isBlue = (p) => p[2] > 90 && p[2] > p[0] + 40 && p[2] > p[1] + 20;

async function main() {
  if (!jsdomMod || !WebSocket || !sharp) return noData(LABEL, "jsdom/ws/sharp not installed");
  let state;
  try { state = await getState(); } catch (e) {
    return noData(LABEL, "DeckBridge not reachable at " + BASE);
  }
  const dials = dialSlots(state).sort((a, b) => (((a.settings || {}).pages || []).length - ((b.settings || {}).pages || []).length));
  const target = dials[0];
  if (!target) return noData(LABEL, "no dial on the deck");
  const ctx = target.context;
  const original = JSON.parse(JSON.stringify(target.settings || {}));
  const originalPages = (original.pages || []).length;

  const win = await bootLivePi(target);
  const doc = win.document;
  let failures = 0;
  const ok = (name, cond) => { console.log((cond ? "ok   - " : "FAIL - ") + name); if (!cond) failures++; };

  try {
    ok("the plugin sends its Derived presets to the dial inspector", win.presetsFromPlugin === true);

    const seed = (win.currentCatalog.readings || [])[0];
    const slot = { sensorUid: seed.sensorUid.replace(/^.*::/, ""), readingId: String(seed.id), readingLabel: seed.label, isValid: true, divisor: "", graphUnit: "" };
    const empty = { sensorUid: "", readingId: "0", readingLabel: "", isValid: false, divisor: "", graphUnit: "" };
    const slots = [slot, slot, empty, empty, empty, empty, empty, empty];
    // An empty dial in fullscreen. The view is set twice so that a dial that
    // was left in the overview goes back to fullscreen.
    win.currentSettings = Object.assign({}, win.currentSettings, { pages: [], activeIndex: 0, defaultView: "overview", indicatorFullscreen: false });
    win.saveSettings();
    await sleep(400);
    win.currentSettings.defaultView = "fullscreen";
    win.saveSettings();
    await sleep(400);

    // The presets of this test go in last: a list the plugin sends replaces
    // the one in the inspector.
    win.derivedPresets = [
      { name: "E2E share", formula: "pct", slotCount: 2, slots: slots },
      { name: "E2E difference", formula: "delta", slotCount: 2, slots: slots },
    ];
    win.renderDerivedPresets();

    const sel = doc.getElementById("derivedPresetSelect");
    const btn = doc.getElementById("addDerivedPageBtn");
    ok("the Derived block lists the presets and Add is on", sel.options.length === 2 && !btn.disabled);
    ok("the plugin answered the inspector once (" + (win.presetMessages || 0) + " time(s))", win.presetMessages === 1);
    for (const name of ["E2E share", "E2E difference"]) {
      sel.value = name;
      sel.dispatchEvent(new win.Event("change", { bubbles: true }));
      btn.click();
      await sleep(500);
    }

    const stored = ((await slotByContext(ctx)).settings || {}).pages || [];
    ok("the plugin stored two pages", stored.length === 2);
    ok("both stored pages carry their formula and slots",
      stored.length === 2 && stored[0].derived && stored[0].derived.formula === "pct" && stored[1].derived && stored[1].derived.formula === "delta" &&
      stored[0].derived.slots[0].readingId === String(seed.id));
    ok("the plugin gave both pages the default scale of 0-100", stored.length === 2 && stored.every((p) => p.min === 0 && p.max === 100));

    // Page 1: the share of a reading in itself is 100 %, the top of the scale.
    win.currentSettings.activeIndex = 0;
    win.saveSettings();
    let share = null;
    for (let i = 0; i < 40; i++) {
      await sleep(500);
      const im = await captureImage(ctx);
      share = im ? measure(im, isGreen) : null;
      if (share && share.tallest > 0.9) break;
    }
    ok(`the share page fills the graph to the top (tallest column ${share ? (share.tallest * 100).toFixed(0) : "?"} % of the dial)`, !!share && share.tallest > 0.9);
    ok(`the share page shows its value as text (${share ? share.white : 0} bright pixels)`, !!share && share.white > 40);

    // Page 2: the difference of a reading with itself is 0, the bottom.
    win.currentSettings.activeIndex = 1;
    win.saveSettings();
    let diff = null;
    for (let i = 0; i < 12; i++) {
      await sleep(500);
      const im = await captureImage(ctx);
      diff = im ? measure(im, isBlue) : null;
    }
    ok(`the difference page leaves the graph empty (tallest column ${diff ? (diff.tallest * 100).toFixed(0) : "?"} % of the dial)`, !!diff && diff.tallest < 0.1);
    ok(`the difference page shows its value as text (${diff ? diff.white : 0} bright pixels)`, !!diff && diff.white > 20);
  } finally {
    win.currentSettings = JSON.parse(JSON.stringify(original));
    win.saveSettings();
    await sleep(500);
    const n = ((((await slotByContext(ctx)) || {}).settings || {}).pages || []).length;
    console.log(n === originalPages ? `cleanup: dial restored to original (${originalPages} pages)` : `cleanup WARNING: ${n} pages, expected ${originalPages}`);
    if (n !== originalPages) failures++;
  }
  return failures > 0 ? 1 : 0;
}

main().then((code) => process.exit(code)).catch((e) => {
  console.error(LABEL + " error: " + (e && e.stack ? e.stack : e));
  process.exit(1);
});
