#!/usr/bin/env node
"use strict";

// Clock PI: the inspector supplies the names of the weekdays and the months
// in the chosen language, and the plugin draws them. This checks what the
// inspector stores on the key, and that the plugin's font has a glyph for
// every character of every language on offer.

const fs = require("fs");
const vm = require("vm");
const PRODUCT = require("./product-env");

function assert(condition, msg) {
  if (!condition) {
    throw new Error(msg);
  }
}

function newSelect(values) {
  const el = {
    options: (values || []).map((value) => ({ value })),
    selectedIndex: 0,
    add(option) { this.options.push(option); },
    remove(i) { this.options.splice(i, 1); },
  };
  Object.defineProperty(el, "value", {
    get() { return this.options[this.selectedIndex] ? this.options[this.selectedIndex].value : ""; },
    set(v) { const i = this.options.findIndex((o) => o.value === v); if (i >= 0) this.selectedIndex = i; },
  });
  return el;
}

function loadInspector(storedSettings) {
  const sent = [];
  const elements = {
    language: newSelect(),
    twelveHour: newSelect(["false", "true"]),
    staticColon: newSelect(["false", "true"]),
  };
  const sockets = [];
  const sandbox = {
    console, JSON, Intl, Date, Object, String,
    document: {
      getElementById(id) { return elements[id] || null; },
      createElement() { return {}; },
    },
    WebSocket: function (url) {
      this.url = url;
      this.readyState = 1;
      this.send = (m) => sent.push(JSON.parse(m));
      sockets.push(this);
    },
  };
  sandbox.window = sandbox;
  vm.createContext(sandbox);
  // Same order as clock_pi.html: pi_utils.js first. It fills in the product
  // texts when it loads, which this page has none of.
  sandbox.document.querySelectorAll = () => [];
  vm.runInContext(fs.readFileSync(PRODUCT.pluginDir + "/pi_utils.js", "utf8"), sandbox);
  vm.runInContext(fs.readFileSync(PRODUCT.pluginDir + "/clock_pi.js", "utf8"), sandbox);
  sandbox.connectElgatoStreamDeckSocket(
    "28196", "pi-uuid", "registerPropertyInspector", "{}",
    JSON.stringify({ action: PRODUCT.action("clock"), context: "ctx", payload: { settings: storedSettings || {} } })
  );
  sockets[0].onopen();
  return { sandbox, sent, elements, socket: sockets[0] };
}

function choose(pi, id, value) {
  pi.elements[id].value = value;
  pi.elements[id].onchange();
}

function lastSettings(pi) {
  const msgs = pi.sent.filter((m) => m.event === "setSettings");
  assert(msgs.length > 0, "the inspector sent no setSettings");
  const last = msgs[msgs.length - 1];
  assert(last.context === "pi-uuid", "setSettings goes out under the inspector's own uuid, got " + last.context);
  return last.payload;
}

function testRegistersAndAsksForSettings() {
  const pi = loadInspector();
  assert(pi.sent[0].event === "registerPropertyInspector" && pi.sent[0].uuid === "pi-uuid", "registers first");
  assert(pi.sent[1].event === "getSettings" && pi.sent[1].context === "pi-uuid", "then asks for the settings");
}

function testOffersTheLanguagesWithTheirOwnNames() {
  const pi = loadInspector();
  const options = pi.elements.language.options;
  const languages = vm.runInContext("clockLanguages", pi.sandbox);
  assert(options.length === languages.length, "one option per language, got " + options.length);
  assert(options[0].value === "en" && options[0].text === "English", "English comes first");
  const byValue = Object.fromEntries(options.map((o) => [o.value, o.text]));
  assert(byValue.nl === "Nederlands", "Dutch under its own name, got " + byValue.nl);
  assert(byValue.fr === "Français", "French capitalised, got " + byValue.fr);
  assert(byValue.ru === "Русский", "Russian under its own name, got " + byValue.ru);
}

function testANewKeyShowsTheDefaults() {
  const pi = loadInspector();
  assert(pi.elements.language.value === "en", "language defaults to English");
  assert(pi.elements.twelveHour.value === "false", "24 hour by default");
  assert(pi.elements.staticColon.value === "false", "slow fade by default");
}

function testChoosingALanguageStoresItsNames() {
  const pi = loadInspector();
  choose(pi, "language", "nl");
  let stored = lastSettings(pi);
  assert(stored.language === "nl", "language stored");
  assert(stored.weekdays.join(" ") === "zo ma di wo do vr za", "Dutch weekdays, Sunday first: " + stored.weekdays);
  assert(stored.months.join(" ") === "jan feb mrt apr mei jun jul aug sep okt nov dec", "Dutch months: " + stored.months);

  choose(pi, "language", "ru");
  stored = lastSettings(pi);
  assert(stored.weekdays.join(" ") === "вс пн вт ср чт пт сб", "Russian weekdays: " + stored.weekdays);
  assert(stored.months[10] === "нояб", "the dot of the abbreviation is dropped: " + stored.months[10]);

  choose(pi, "language", "fr");
  stored = lastSettings(pi);
  assert(stored.weekdays[5] === "ven" && stored.months[1] === "févr", "French without dots: " + stored.weekdays[5] + " " + stored.months[1]);
}

function testTheOtherSettingsKeepTheLanguage() {
  const pi = loadInspector();
  choose(pi, "language", "de");
  choose(pi, "twelveHour", "true");
  choose(pi, "staticColon", "true");
  const stored = lastSettings(pi);
  assert(stored.twelveHour === true && stored.staticColon === true, "booleans stored as booleans");
  assert(stored.language === "de" && stored.weekdays.length === 7 && stored.months.length === 12, "the names stay on the key");
}

function testStoredSettingsShowInTheControls() {
  const pi = loadInspector({ language: "sv", twelveHour: true, staticColon: true });
  assert(pi.elements.language.value === "sv", "stored language selected");
  assert(pi.elements.twelveHour.value === "true" && pi.elements.staticColon.value === "true", "stored options selected");
  pi.socket.onmessage({ data: JSON.stringify({ event: "didReceiveSettings", payload: { settings: { language: "it" } } }) });
  assert(pi.elements.language.value === "it", "didReceiveSettings updates the controls");
  assert(pi.elements.twelveHour.value === "false", "a missing option shows its default");
}

// The code points the font maps, from its cmap table (formats 4 and 12).
function fontCodePoints(file) {
  const buf = fs.readFileSync(file);
  const numTables = buf.readUInt16BE(4);
  let cmap = -1;
  for (let i = 0; i < numTables; i++) {
    const rec = 12 + i * 16;
    if (buf.toString("ascii", rec, rec + 4) === "cmap") cmap = buf.readUInt32BE(rec + 8);
  }
  assert(cmap >= 0, "font has a cmap table");
  const points = new Set();
  const subtables = buf.readUInt16BE(cmap + 2);
  for (let i = 0; i < subtables; i++) {
    const off = cmap + buf.readUInt32BE(cmap + 4 + i * 8 + 4);
    const format = buf.readUInt16BE(off);
    if (format === 4) {
      const segs = buf.readUInt16BE(off + 6) / 2;
      const ends = off + 14, starts = ends + segs * 2 + 2, deltas = starts + segs * 2, ranges = deltas + segs * 2;
      for (let s = 0; s < segs; s++) {
        const end = buf.readUInt16BE(ends + s * 2), start = buf.readUInt16BE(starts + s * 2);
        const delta = buf.readUInt16BE(deltas + s * 2), range = buf.readUInt16BE(ranges + s * 2);
        for (let c = start; c <= end && c !== 0xffff; c++) {
          let glyph;
          if (range === 0) {
            glyph = (c + delta) & 0xffff;
          } else {
            const at = ranges + s * 2 + range + (c - start) * 2;
            glyph = buf.readUInt16BE(at);
            if (glyph !== 0) glyph = (glyph + delta) & 0xffff;
          }
          if (glyph !== 0) points.add(c);
        }
      }
    } else if (format === 12) {
      const groups = buf.readUInt32BE(off + 12);
      for (let g = 0; g < groups; g++) {
        const at = off + 16 + g * 12;
        for (let c = buf.readUInt32BE(at); c <= buf.readUInt32BE(at + 4); c++) points.add(c);
      }
    }
  }
  return points;
}

function testTheFontDrawsEveryLanguage() {
  const pi = loadInspector();
  const points = fontCodePoints(PRODUCT.pluginDir + "/DejaVuSans-Bold.ttf");
  assert(points.has(0x41) && !points.has(0x65e5), "the cmap reader finds A and has no 日");
  const languages = vm.runInContext("clockLanguages", pi.sandbox);
  const missing = [];
  languages.forEach((language) => {
    const names = pi.sandbox.clockNames(language);
    assert(names.weekdays.length === 7 && names.months.length === 12, language + ": 7 weekdays and 12 months");
    names.weekdays.concat(names.months).forEach((name) => {
      assert(name !== "", language + ": an empty name");
      // The plugin draws the names in capitals.
      Array.from(name + name.toUpperCase()).forEach((ch) => {
        if (!points.has(ch.codePointAt(0))) missing.push(language + " " + name + " U+" + ch.codePointAt(0).toString(16));
      });
    });
  });
  assert(missing.length === 0, "the font has no glyph for: " + missing.join(", "));
}

function testFollowsTheInspectorLayout() {
  const html = fs.readFileSync(PRODUCT.pluginDir + "/clock_pi.html", "utf8");
  assert(html.includes('<link rel="stylesheet" href="css/local.css" />'), "uses local.css like the other inspectors");
  assert(html.includes('<div id="ui" class="sdpi-wrapper localbody">'), "the usual wrapper");
  ["language", "twelveHour", "staticColon"].forEach((id) => {
    assert(html.includes('<select class="sdpi-item-value select" id="' + id + '">'), id + " is a select in the usual style");
  });
  assert(/<!--[^>]*Build: V5-prep\.3/.test(html), "build ref present as a comment");
  assert(html.includes("pi_utils.js?v=V5-prep.3") && html.includes("clock_pi.js?v=V5-prep.3"), "scripts are cache-busted with the build ref");
}

const tests = [
  ["registers and asks for its settings", testRegistersAndAsksForSettings],
  ["offers the languages under their own names", testOffersTheLanguagesWithTheirOwnNames],
  ["a new key shows the defaults", testANewKeyShowsTheDefaults],
  ["choosing a language stores its names", testChoosingALanguageStoresItsNames],
  ["the other settings keep the language", testTheOtherSettingsKeepTheLanguage],
  ["stored settings show in the controls", testStoredSettingsShowInTheControls],
  ["the font draws every language on offer", testTheFontDrawsEveryLanguage],
  ["follows the layout of the other inspectors", testFollowsTheInspectorLayout],
];

let failed = 0;
for (const [name, fn] of tests) {
  try {
    fn();
    console.log("ok   " + name);
  } catch (err) {
    failed++;
    console.log("FAIL " + name + ": " + err.message);
  }
}
if (failed) {
  process.exit(1);
}
console.log("\nall clock PI tests passed");
