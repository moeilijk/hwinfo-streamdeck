#!/usr/bin/env node
"use strict";

// Real-DOM test for what the inspectors do after the user adds or deletes
// something. Two rules hold everywhere:
//
//   - after an add the inspector shows the new item, and after a delete it
//     follows to what is left;
//   - an added item gets a name of its own in its list ("New", "New 2").
//
// The Settings inspector's source profiles are in test-settings-pi.js and the
// plugin's side in the Go tests. This file covers the favorites of the reading
// inspector and the pages and thresholds of the dial inspector, on the real
// pages in jsdom.

const fs = require("fs");
const path = require("path");
const PRODUCT = require("./product-env");

const repoRoot = path.resolve(__dirname, "..");
const dir = path.join(repoRoot, PRODUCT.pluginDir);

function loadJsdom() {
  for (const c of ["jsdom", path.resolve(repoRoot, "node_modules/jsdom"), path.resolve(repoRoot, "../DeckBridge/node_modules/jsdom")]) {
    try { return require(c).JSDOM; } catch (e) { /* next */ }
  }
  throw new Error("jsdom not found (keep the sibling DeckBridge/node_modules/jsdom reachable).");
}
const JSDOM = loadJsdom();
const read = (f) => fs.readFileSync(path.join(dir, f), "utf8");

let checks = 0, failures = 0;
function check(cond, msg) {
  checks++;
  if (cond) console.log("ok - " + msg);
  else { failures++; console.error("FAIL - " + msg); }
}

// ── uniqueName, as every inspector uses it ───────────────────────────────────
{
  const dom = new JSDOM("<html><head></head><body></body></html>", { runScripts: "outside-only" });
  dom.window.eval(read("pi_utils.js"));
  const u = dom.window.uniqueName;
  check(u("New", []) === "New", "a free name stays as it is");
  check(u("New", ["New"]) === "New 2", "a taken name gets 2 behind it");
  check(u("New", ["New", "New 2"]) === "New 3", "and then 3");
  check(u("New", ["New", "New 3"]) === "New 2", "the first free number is taken");
  check(u("constructor", []) === "constructor", "a name that an object already has is still free");
}

// ── reading inspector: the Favorite select ───────────────────────────────────
{
  const dom = new JSDOM(read("index_pi.html"), { pretendToBeVisual: true, runScripts: "outside-only" });
  const win = dom.window;
  win.eval(read("pi_utils.js"));
  win.eval(read("index_pi.js"));
  const sent = [];
  win.__sent = sent;
  win.eval("uuid = 'ctx-reading'; actionInfo = { action: " + JSON.stringify(PRODUCT.action("reading")) + " };");
  win.eval("websocket = { readyState: 1, send: function (m) { window.__sent.push(JSON.parse(m)); } };");
  win.setupCatalogControls();

  const fav = (id, uid, rid, label) => ({ id, sensorUid: uid, sensorName: "CPU", readingId: rid, readingLabel: label, category: "cpu" });
  const A = fav("a", "/cpu", "1", "Core 1");
  const B = fav("b", "/cpu", "2", "Core 2");
  const C = fav("c", "/cpu", "3", "Core 3");
  const state = (favorites, readingId) => {
    win.currentCatalog = { sensors: [], readings: [], favorites: favorites };
    win.currentSensorSettings = { sensorUid: "/cpu", readingId: readingId, isValid: true };
    win.renderFavoriteControls();
  };
  const select = win.document.getElementById("favoriteSelect");
  const toggle = win.document.getElementById("favoriteToggleBtn");
  const remove = win.document.getElementById("removeFavoriteBtn");

  // The tile reads Core 3, which is no favorite yet; the select is on Core 1.
  state([A, B], "3");
  select.value = "a";
  check(toggle.textContent === "Save Current", "a reading that is no favorite offers Save Current");

  toggle.click();
  check(sent.some((m) => JSON.stringify(m).includes("toggleFavoriteCurrent")), "Save Current asks the plugin to store the favorite");
  state([A, B, C], "3"); // the plugin answers with the new list
  check(select.value === "c", "after Save Current the select is on the saved favorite, got " + select.value);
  check(!remove.disabled, "and Delete is on for it");

  // A later answer of the plugin leaves a choice of the user alone.
  select.value = "b";
  state([A, B, C], "3");
  check(select.value === "b", "the select stays where the user put it");

  // Delete of the favorite the select is on: it falls back to the favorite of
  // the tile's reading.
  remove.click();
  check(sent.some((m) => JSON.stringify(m).includes("removeFavorite") && JSON.stringify(m).includes('"b"')), "Delete asks the plugin to remove the selected favorite");
  state([A, C], "3");
  check(select.value === "c", "after Delete the select follows to the favorite of the tile's reading, got " + select.value);

  // When the tile's reading is no favorite either, the select has no choice
  // and the buttons are off.
  select.value = "a";
  state([C], "2");
  check(select.value === "" && remove.disabled, "without a favorite to fall back to the select has no choice and Delete is off");

  // Remove Current takes the favorite of the tile's reading away.
  state([A, C], "3");
  check(toggle.textContent === "Remove Current", "a reading that is a favorite offers Remove Current");
  toggle.click();
  state([A], "3");
  check(select.value === "", "after Remove Current the select does not jump to another favorite, got " + select.value);
}

// ── dial inspector: pages and thresholds ─────────────────────────────────────
{
  const dom = new JSDOM(read("dial_pi.html"), { runScripts: "dangerously", pretendToBeVisual: true });
  const win = dom.window;
  const sent = [];
  let socket = null;
  win.WebSocket = function () {
    socket = { readyState: 1, send(payload) { sent.push(JSON.parse(payload)); } };
    return socket;
  };
  win.eval(read("pi_utils.js"));
  win.eval(read("dial_pi.js"));
  win.document.dispatchEvent(new win.Event("DOMContentLoaded"));
  win.connectElgatoStreamDeckSocket(1, "ctx", "register", "{}", JSON.stringify({ action: PRODUCT.action("dial") }));
  const receive = (payload) => socket.onmessage({ data: JSON.stringify({ event: "sendToPropertyInspector", payload }) });
  const stored = () => {
    const msgs = sent.filter((m) => m.payload && m.payload.dialSetSettings);
    return msgs[msgs.length - 1].payload.dialSetSettings;
  };
  const $ = (id) => win.document.getElementById(id);

  const slot = (id) => ({ sensorUid: "/cpu", readingId: id, readingLabel: "Core " + id, isValid: true, divisor: "", graphUnit: "" });
  const empty = Array.from({ length: 6 }, () => ({ sensorUid: "", readingId: 0, readingLabel: "", isValid: false, divisor: "", graphUnit: "" }));
  receive({ catalog: { sensors: [{ uid: "/cpu", name: "CPU", category: "cpu" }], readings: [
    { id: "1", sensorUid: "/cpu", label: "Core 1", type: "Load", unit: "%", category: "cpu" },
    { id: "2", sensorUid: "/cpu", label: "Core 2", type: "Load", unit: "%", category: "cpu" },
  ] } });
  receive({ derivedPresets: [{ name: "Core average", formula: "average", slotCount: 2, slots: [slot(1), slot(2)].concat(empty) }], dialSettings: { activeIndex: 0, pages: [] } });

  // Three pages from the same preset.
  for (let i = 0; i < 3; i++) $("addDerivedPageBtn").click();
  let s = stored();
  check(s.pages.map((p) => p.title).join(",") === "Core average,Core average 2,Core average 3", "pages from one preset get a title of their own, got " + s.pages.map((p) => p.title).join(","));
  check(s.activeIndex === 2 && $("pageList").selectedIndex === 2, "after Add the page list is on the new page");

  // Thresholds of one page.
  win.addThresholdToSelectedPage("Hot");
  win.addThresholdToSelectedPage("Hot");
  win.addThresholdToSelectedPage("New Threshold");
  win.addThresholdToSelectedPage("New Threshold");
  s = stored();
  check(s.pages[2].thresholds.map((t) => t.name).join(",") === "Hot,Hot 2,New Threshold,New Threshold 2", "thresholds of a page get a name of their own, got " + s.pages[2].thresholds.map((t) => t.name).join(","));
  const shown = Array.from(win.document.querySelectorAll("#thresholdsContainer .threshold-item .threshold-name")).map((el) => el.value).join(",");
  check(shown === "Hot,Hot 2,New Threshold,New Threshold 2", "and the inspector shows all four, got " + shown);

  // Another page is another list.
  $("pageList").selectedIndex = 0;
  $("pageList").dispatchEvent(new win.Event("change", { bubbles: true }));
  win.addThresholdToSelectedPage("Hot");
  s = stored();
  check(s.pages[0].thresholds.map((t) => t.name).join(",") === "Hot", "a threshold name is unique per page, not across pages");

  // Delete of the last page: the list follows to the page before it.
  $("pageList").selectedIndex = 2;
  $("pageList").dispatchEvent(new win.Event("change", { bubbles: true }));
  $("removePageBtn").click();
  s = stored();
  check(s.pages.length === 2 && s.activeIndex === 1 && $("pageList").selectedIndex === 1, "after Delete of the last page the list is on the page before it");
  // Delete of the first page: the list stays on the first of what is left.
  $("pageList").selectedIndex = 0;
  $("pageList").dispatchEvent(new win.Event("change", { bubbles: true }));
  $("removePageBtn").click();
  s = stored();
  check(s.pages.length === 1 && s.activeIndex === 0 && s.pages[0].title === "Core average 2", "after Delete of the first page the list is on the page that took its place");
}

if (failures > 0) {
  console.error("test-add-delete-render: " + failures + " of " + checks + " checks failed");
  process.exit(1);
}
console.log("test-add-delete-render: ok (" + checks + " checks)");
