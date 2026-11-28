#!/usr/bin/env node
"use strict";

// Derived PI: saving a preset goes through the plugin. Stream Deck replaces
// the stored global settings on every setGlobalSettings, so a PI write of
// only derivedPresets would erase the favorites, the global thresholds and
// the refresh rate. The plugin merges the presets in and writes the whole
// object.

const fs = require("fs");
const vm = require("vm");
const PRODUCT = require("./product-env");

function assert(condition, msg) {
  if (!condition) {
    throw new Error(msg);
  }
}

function loadSandbox() {
  const sent = [];
  const newSelect = () => ({ options: [], style: {}, dataset: {}, value: "", selectedIndex: 0,
    remove(i) { this.options.splice(i, 1); }, add(o) { this.options.push(o); } });
  const select = newSelect();
  const elements = { preset_load: select, sourceFilter: newSelect(), tileSourceRow: { style: {} }, tileSource: newSelect() };
  const sandbox = {
    console,
    JSON,
    setTimeout: (fn) => { fn(); return 1; },
    document: {
      addEventListener() {},
      getElementById(id) { return elements[id] || null; },
      querySelector() { return null; },
      querySelectorAll() { return []; },
      createElement() { return { dataset: {} }; },
    },
  };
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  // Same order as derived_pi.html: pi_utils.js first.
  vm.runInContext(fs.readFileSync(PRODUCT.pluginDir + "/pi_utils.js", "utf8"), sandbox);
  vm.runInContext(fs.readFileSync(PRODUCT.pluginDir + "/derived_pi.js", "utf8"), sandbox);
  vm.runInContext("websocket = { readyState: 1, send: function (m) { __sent.push(JSON.parse(m)); } }; uuid = 'ctx-derived'; actionInfo = { action: " + JSON.stringify(PRODUCT.action("derived")) + " };", Object.assign(sandbox, { __sent: sent }));
  return { sandbox, sent, select, elements };
}

function testSavePresetGoesThroughPlugin() {
  const { sandbox, sent, select } = loadSandbox();
  vm.runInContext(
    "allPresets = [{ name: 'old', formula: 'max', slotCount: 2, slots: [] }];" +
      "currentSettings = { formula: 'sum', slotCount: 2, slots: [{ sensorUid: '/cpu', readingId: 3, readingLabel: 'Core' }] };",
    sandbox
  );
  sandbox.saveCurrentAsPreset("new");

  assert(!sent.some((m) => m.event === "setGlobalSettings"), "PI must not write global settings itself");
  const msgs = sent.filter((m) => m.event === "sendToPlugin" && m.payload && Array.isArray(m.payload.saveDerivedPresets));
  assert(msgs.length === 1, "expected one saveDerivedPresets message");
  const names = msgs[0].payload.saveDerivedPresets.map((p) => p.name);
  assert(names.join(",") === "old,new", "preset list should keep the old preset and add the new one, got " + names);
  assert(msgs[0].payload.saveDerivedPresets[1].slots[0].sensorUid === "/cpu", "new preset carries the slots");
  assert(select.options.some((o) => o.text === "new"), "preset select shows the new preset");
}

function testSavePresetReplacesSameName() {
  const { sandbox, sent } = loadSandbox();
  vm.runInContext("allPresets = [{ name: 'a', formula: 'max', slotCount: 2, slots: [] }]; currentSettings = { formula: 'sum', slotCount: 3, slots: [] };", sandbox);
  sandbox.saveCurrentAsPreset("a");
  const msg = sent.find((m) => m.event === "sendToPlugin" && m.payload && m.payload.saveDerivedPresets);
  assert(msg.payload.saveDerivedPresets.length === 1, "same name replaces, not duplicates");
  assert(msg.payload.saveDerivedPresets[0].formula === "sum", "replaced preset has the new formula");
}

// A preset carries no source: saving drops it from every sensor UID.
function testSavePresetDropsTheSource() {
  const { sandbox, sent } = loadSandbox();
  vm.runInContext("allPresets = []; currentSettings = { formula: 'sum', slotCount: 2, slots: [{ sensorUid: 'pc2::/cpu' }, { sensorUid: '/gpu' }] };", sandbox);
  sandbox.saveCurrentAsPreset("p");
  const msg = sent.find((m) => m.event === "sendToPlugin" && m.payload && m.payload.saveDerivedPresets);
  const uids = msg.payload.saveDerivedPresets[0].slots.slice(0, 2).map((x) => x.sensorUid).join(",");
  assert(uids === "/cpu,/gpu", "saved preset UIDs should be plain, got " + uids);
}

function loadedUids(sent) {
  const msg = sent.find((m) => m.event === "sendToPlugin" && m.payload && m.payload.loadDerivedPreset);
  return msg.payload.loadDerivedPreset.slots.map((x) => x.sensorUid).join(",");
}

// Loading a preset gives its slots the source the tile reads now.
function testLoadPresetTakesTheTileSource() {
  const { sandbox, sent } = loadSandbox();
  vm.runInContext("allPresets = [{ name: 'p', formula: 'sum', slotCount: 2, slots: [{ sensorUid: '/cpu' }, { sensorUid: '' }] }];" +
    "currentSettings = { slotCount: 2, slots: [{ sensorUid: 'pc2::/a' }, { sensorUid: 'pc2::/b' }] };", sandbox);
  sandbox.loadPresetByName("p");
  assert(loadedUids(sent) === "pc2::/cpu,", "preset on a tile of pc2 should read pc2, got " + loadedUids(sent));
}

// A tile on more than one source, or an empty one, takes the Source filter.
function testLoadPresetOnAMixedTileTakesTheFilter() {
  const { sandbox, sent, elements } = loadSandbox();
  elements.sourceFilter.value = "pc3";
  vm.runInContext("allSources = [{ id: '', name: 'Default' }, { id: 'pc2', name: 'PC 2' }, { id: 'pc3', name: 'PC 3' }];" +
    "allPresets = [{ name: 'p', formula: 'sum', slotCount: 2, slots: [{ sensorUid: '/cpu' }, { sensorUid: 'old::/gpu' }] }];" +
    "currentSettings = { slotCount: 2, slots: [{ sensorUid: 'pc2::/a' }, { sensorUid: '/b' }] };", sandbox);
  sandbox.loadPresetByName("p");
  assert(loadedUids(sent) === "pc3::/cpu,pc3::/gpu", "preset on a mixed tile should take the filter, got " + loadedUids(sent));
}

// "Tile source": Mixed while the slots read more than one source, and a
// choice moves the tile through the plugin.
function testTileSourceChoice() {
  const { sandbox, sent, elements } = loadSandbox();
  vm.runInContext("allSources = [{ id: '', name: 'Default' }, { id: 'pc2', name: 'PC 2' }];" +
    "currentSettings = { slotCount: 2, slots: [{ sensorUid: 'pc2::/a' }, { sensorUid: '/b' }] };", sandbox);
  sandbox.renderSourceFilter();
  const el = elements.tileSource;
  assert(elements.tileSourceRow.style.display === "", "tile source row is shown with two sources");
  assert(el.options[0].text === "Mixed" && el.options[0].disabled && el.options[0].selected, "first option is a selected, disabled Mixed");
  assert(el.options.slice(1).map((o) => o.value).join(",") === ",pc2", "then every source");
  el.selectedIndex = 2;
  el.onchange();
  const move = sent.find((m) => m.event === "sendToPlugin" && m.payload && m.payload.setTileSource !== undefined);
  assert(move && move.payload.setTileSource === "pc2", "choosing PC 2 sends setTileSource pc2");

  vm.runInContext("currentSettings = { slotCount: 2, slots: [{ sensorUid: 'pc2::/a' }, { sensorUid: 'pc2::/b' }] };", sandbox);
  sandbox.renderSourceFilter();
  assert(!el.options.some((o) => o.text === "Mixed"), "no Mixed when all slots read one source");
  assert(el.options.find((o) => o.selected).value === "pc2", "the tile's source is selected");
}

testSavePresetGoesThroughPlugin();
testSavePresetDropsTheSource();
testLoadPresetTakesTheTileSource();
testLoadPresetOnAMixedTileTakesTheFilter();
testTileSourceChoice();
testSavePresetReplacesSameName();
console.log("derived-pi tests ok (6 cases)");
