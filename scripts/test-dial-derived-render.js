#!/usr/bin/env node
"use strict";

// Real-DOM render test for derived pages in the dial Property Inspector.
//
// A dial page can show a formula over several readings. The inspector makes
// such a page from a preset saved in the Derived inspector: the Derived block
// lists the presets the plugin sends, and Add puts a copy of the chosen one on
// a new page. This test loads the actual dial_pi.html into jsdom, runs the
// actual pi_utils.js and dial_pi.js, feeds it the plugin's messages over the
// socket and drives the real <select> and <button>.

const fs = require("fs");
const path = require("path");
const assert = require("assert");
const PRODUCT = require("./product-env");

const repoRoot = path.resolve(__dirname, "..");

function loadJsdom() {
  for (const c of ["jsdom", path.resolve(repoRoot, "node_modules/jsdom"), path.resolve(repoRoot, "../DeckBridge/node_modules/jsdom")]) {
    try {
      return require(c).JSDOM;
    } catch (e) {
      /* next */
    }
  }
  throw new Error("jsdom not found (keep the sibling DeckBridge/node_modules/jsdom reachable).");
}

const JSDOM = loadJsdom();
const html = fs.readFileSync(path.join(repoRoot, PRODUCT.pluginDir + "/dial_pi.html"), "utf8");
const piUtils = fs.readFileSync(path.join(repoRoot, PRODUCT.pluginDir + "/pi_utils.js"), "utf8");
const dialPi = fs.readFileSync(path.join(repoRoot, PRODUCT.pluginDir + "/dial_pi.js"), "utf8");

// bootPi connects the inspector to a socket the test holds: receive() is a
// message from the plugin, sent holds what the inspector sends.
function bootPi() {
  const dom = new JSDOM(html, { runScripts: "dangerously", pretendToBeVisual: true });
  const win = dom.window;
  const sent = [];
  let socket = null;
  win.WebSocket = function () {
    socket = { readyState: 1, send(payload) { sent.push(JSON.parse(payload)); } };
    return socket;
  };
  win.eval(piUtils);
  win.eval(dialPi);
  win.document.dispatchEvent(new win.Event("DOMContentLoaded"));
  win.connectElgatoStreamDeckSocket(1, "ctx", "register", "{}", JSON.stringify({ action: PRODUCT.action("dial") }));
  const receive = (payload) => socket.onmessage({ data: JSON.stringify({ event: "sendToPropertyInspector", payload }) });
  return { win, sent, receive };
}

const $ = (win, id) => win.document.getElementById(id);
const fire = (win, el, type) => el.dispatchEvent(new win.Event(type, { bubbles: true }));
const lastSettings = (sent) => {
  const msgs = sent.filter((m) => m.payload && m.payload.dialSetSettings);
  return msgs.length ? msgs[msgs.length - 1].payload.dialSetSettings : null;
};

const catalog = {
  sensors: [{ uid: "/cpu", name: "CPU", category: "cpu" }],
  readings: [
    { id: "1", sensorUid: "/cpu", label: "CPU Core #1", type: "Load", unit: "%", category: "cpu" },
    { id: "2", sensorUid: "/cpu", label: "CPU Core #2", type: "Load", unit: "%", category: "cpu" },
  ],
};

function slot(readingId, extra) {
  return Object.assign({ sensorUid: "/cpu", readingId: readingId, readingLabel: "CPU Core #" + readingId, isValid: true, divisor: "", graphUnit: "" }, extra || {});
}
function emptySlots(n) {
  return Array.from({ length: n }, () => ({ sensorUid: "", readingId: 0, readingLabel: "", isValid: false, divisor: "", graphUnit: "" }));
}
const presets = () => [
  { name: "Core average", formula: "average", slotCount: 2, slots: [slot(1), slot(2)].concat(emptySlots(6)) },
  { name: "Core spread", formula: "delta", slotCount: 2, slots: [slot(1), slot(2, { divisor: "2" })].concat(emptySlots(6)) },
];

let checks = 0;
function check(condition, message) {
  assert.ok(condition, message);
  checks += 1;
  console.log("ok - " + message);
}

// The block follows the pattern of Bulk Add: a <details> with a select and a
// button, both off while there is nothing to choose.
{
  const { win, receive } = bootPi();
  const sel = $(win, "derivedPresetSelect");
  const btn = $(win, "addDerivedPageBtn");
  const block = sel && sel.closest("details");
  check(!!block && block.querySelector("summary").textContent === "Derived", "the Derived block is a <details> named Derived");
  check(!block.open, "the Derived block starts closed, as Bulk Add does");
  check(sel.classList.contains("sdpi-item-value") && sel.classList.contains("select"), "the preset select uses the sdpi select pattern");
  check(sel.disabled && btn.disabled && sel.options.length === 0, "without presets the select is empty and Add is off");

  receive({ catalog: catalog });
  receive({ derivedPresets: [], dialSettings: { activeIndex: 0, pages: [] } });
  check(sel.disabled && btn.disabled, "an empty preset list keeps Add off");
}

// The presets the plugin sends are listed, and Add puts the chosen one on a
// new page under the name of the preset.
{
  const { win, sent, receive } = bootPi();
  receive({ catalog: catalog });
  receive({ derivedPresets: presets(), dialSettings: { activeIndex: 0, pages: [] } });
  const sel = $(win, "derivedPresetSelect");
  const btn = $(win, "addDerivedPageBtn");
  const names = Array.from(sel.options).map((o) => o.text).join(",");
  check(names === "Core average,Core spread", "the select lists the presets by name, got " + names);
  check(!sel.disabled && !btn.disabled, "with presets the select and Add are on");

  sel.value = "Core spread";
  fire(win, sel, "change");
  btn.click();

  const stored = lastSettings(sent);
  check(!!stored && stored.pages.length === 1, "Add stores one page");
  const page = stored.pages[0];
  check(page.title === "Core spread", "the page has the name of the preset as its title");
  check(page.isValid === true && page.sensorUid === "", "the page is valid and has no reading of its own");
  check(page.derived && page.derived.formula === "delta" && page.derived.slotCount === 2, "the page carries the formula and the slot count");
  check(page.derived.slots.length === 8 && page.derived.slots[0].sensorUid === "/cpu" && page.derived.slots[1].readingId === "2", "the page carries the slots of the preset");
  check(page.derived.slots[1].divisor === "2", "a slot keeps its divisor");
  check(page.min === 0 && page.max === 0, "the page asks the plugin for a default scale");
  check(stored.activeIndex === 0, "the new page is the active one");

  const list = $(win, "pageList");
  check(list.options.length === 1 && list.options[0].textContent === "Core spread", "the page list shows the derived page under its title");

  // The page holds a copy: the preset can change or go without touching it.
  receive({ derivedPresets: [{ name: "Core spread", formula: "sum", slotCount: 2, slots: [slot(1), slot(1)].concat(emptySlots(6)) }] });
  check(win.currentSettings.pages[0].derived.formula === "delta", "a preset that changes later leaves the page as it is");
  check(sel.options.length === 1, "the select follows the new preset list");
}

// A reading page is stored as before: no derived field.
{
  const { win, sent, receive } = bootPi();
  receive({ catalog: catalog });
  receive({ derivedPresets: presets(), dialSettings: { activeIndex: 0, pages: [] } });
  win.pageSelectionDraft = { sensorUid: "/cpu", readingId: "" };
  win.renderSelectedPageSelection();
  $(win, "pageSensorSelect").value = "/cpu";
  fire(win, $(win, "pageSensorSelect"), "change");
  $(win, "pageReadingSelect").value = "1";
  fire(win, $(win, "pageReadingSelect"), "change");
  $(win, "addPageBtn").click();
  const stored = lastSettings(sent);
  check(!!stored && stored.pages.length === 1 && !("derived" in stored.pages[0]), "a reading page has no derived field");

  // Both kinds on one dial.
  $(win, "addDerivedPageBtn").click();
  const both = lastSettings(sent);
  check(both.pages.length === 2 && !both.pages[0].derived && !!both.pages[1].derived, "a dial holds reading pages and derived pages together");
  check(both.pages[0].foregroundColor !== both.pages[1].foregroundColor, "the derived page takes the next colour of the palette");
}

// With more than one source the slots read the source in the Source filter,
// and "Tile source" moves them along with the reading pages.
{
  const { win, sent, receive } = bootPi();
  const twoSources = Object.assign({}, catalog, { sources: [{ id: "", name: "Default" }, { id: "pc2", name: "PC 2" }], source: "" });
  receive({ catalog: twoSources });
  receive({ derivedPresets: presets(), dialSettings: { activeIndex: 0, pages: [{ sensorUid: "/cpu", readingId: "1", isValid: true }] } });

  const filter = $(win, "pageSourceFilter");
  filter.value = "pc2";
  fire(win, filter, "change");
  $(win, "addDerivedPageBtn").click();
  let stored = lastSettings(sent);
  const slots = stored.pages[1].derived.slots;
  check(slots[0].sensorUid === "pc2::/cpu" && slots[1].sensorUid === "pc2::/cpu", "the slots read the source of the Source filter");
  check(slots[2].sensorUid === "", "an unused slot stays empty");

  win.chooseTileSource("");
  stored = lastSettings(sent);
  check(stored.pages[0].sensorUid === "/cpu" && stored.pages[1].derived.slots[0].sensorUid === "/cpu", "Tile source moves the slots of a derived page");
  win.chooseTileSource("pc2");
  stored = lastSettings(sent);
  check(stored.pages[0].sensorUid === "pc2::/cpu" && stored.pages[1].derived.slots[1].sensorUid === "pc2::/cpu", "Tile source moves reading pages and derived pages alike");
  check(stored.pages[1].sensorUid === "", "the derived page itself keeps no sensor");
}

// The global thresholds of a derived page go by the reading type of its first
// slot, as the plugin evaluates them.
{
  const { win, receive } = bootPi();
  receive({ catalog: catalog });
  receive({
    derivedPresets: presets(),
    globalThresholds: [
      { id: "load", name: "High load", readingType: "Usage", operator: ">=", value: 90 },
      { id: "temp", name: "Hot", readingType: "Temp", operator: ">=", value: 80 },
    ],
    dialSettings: { activeIndex: 0, pages: [] },
  });
  $(win, "addDerivedPageBtn").click();
  const rows = Array.from(win.document.querySelectorAll("#globalRefsContainer .sdpi-item-label")).map((el) => el.textContent).join(",");
  check(rows === "High load", "a derived page over Load readings lists the Load thresholds only, got " + rows);
  check(!$(win, "globalThresholdsSection").hidden, "the Global Thresholds section shows for a derived page");
}

// A reading page lists the global thresholds of its type. The catalog names
// the type as the source does ("Temperature"), a threshold in the short form
// the Settings inspector stores ("Temp").
{
  const { win, receive } = bootPi();
  receive({ catalog: { sensors: catalog.sensors, readings: [{ id: "1", sensorUid: "/cpu", label: "CPU Package", type: "Temperature", unit: "°C", category: "cpu" }] } });
  receive({
    globalThresholds: [
      { id: "temp", name: "Hot", readingType: "Temp", operator: ">=", value: 80 },
      { id: "fan", name: "Fan stalled", readingType: "Fan", operator: "<=", value: 100 },
      { id: "any", name: "Any", readingType: "", operator: ">=", value: 1 },
    ],
    dialSettings: { activeIndex: 0, pages: [{ sensorUid: "/cpu", readingId: "1", isValid: true }] },
  });
  const rows = Array.from(win.document.querySelectorAll("#globalRefsContainer .sdpi-item-label")).map((el) => el.textContent).join(",");
  check(rows === "Hot,Any", "a Temperature page lists the Temp thresholds and those of all types, got " + rows);
}

console.log("test-dial-derived-render: ok (" + checks + " checks)");
