#!/usr/bin/env node
// Test for the product texts of the Property Inspectors. The four pages take
// them from product.js; what the user reads has to be exactly what the pages
// held before the texts moved there, recorded per page and per element in
// scripts/product-texts.json (product-texts-baseline.js writes it).
//
// The pages are loaded in jsdom without a Stream Deck connection: the
// message checked here is the one shown when the plugin does not answer, so
// it has to be in place without one.
"use strict";
const fs = require("node:fs");
const path = require("node:path");
const assert = require("node:assert");
const PRODUCT = require("./product-env");
const { loadPage, productElements, settingsElements } = require("./product-texts-lib");

const dir = path.join(__dirname, "..", PRODUCT.pluginDir);
const baseline = JSON.parse(fs.readFileSync(path.join(__dirname, "product-texts.json"), "utf8"));
const pages = ["index_pi.html", "composite_pi.html", "derived_pi.html", "dial_pi.html"];
assert.deepStrictEqual(Object.keys(baseline).sort(), pages.concat("settings_pi.html").sort(), "product-texts.json covers the five pages");

for (const page of pages) {
  const document = loadPage(dir, page);
  const got = productElements(document);
  assert.deepStrictEqual(got, baseline[page], `${page}: the product texts differ from the recorded ones`);
  assert(got.unavailableHtml.length > 20, `${page}: the unavailable message is empty`);

  // The page itself names no product: its texts come from product.js.
  const html = fs.readFileSync(path.join(dir, page), "utf8");
  for (const name of [PRODUCT.name, PRODUCT.short + " "]) {
    assert(!html.includes(name), `${page} still names the product (${JSON.stringify(name)})`);
  }
  // Every element that asks for a product text got one.
  for (const el of document.querySelectorAll("[data-product-text], [data-product-html]")) {
    assert(el.textContent.trim() !== "", `${page}: an element with ${el.getAttributeNames().join(" ")} stayed empty`);
  }
  console.log("ok: " + page);
}

// The Settings inspector holds controls that only some products have. They
// come from product.js, and the page shows exactly what it showed when they
// stood in settings_pi.html itself.
{
  const page = "settings_pi.html";
  const document = loadPage(dir, page);
  assert.deepStrictEqual(settingsElements(document), baseline[page], `${page}: the page differs from the recorded one`);
  assert.strictEqual(document.querySelectorAll("[data-product-replace]").length, 0, `${page}: a place for a product block was left in the page`);
  const html = fs.readFileSync(path.join(dir, page), "utf8");
  for (const name of [PRODUCT.name, PRODUCT.short + " ", PRODUCT.bin + "Host"]) {
    assert(!html.includes(name), `${page} still names the product (${JSON.stringify(name)})`);
  }
  console.log("ok: " + page);
}

// A block the product does not have leaves nothing behind, and the product's
// styles are added once.
{
  const { JSDOM } = (() => { for (const p of ["jsdom", path.join(__dirname, "..", "..", "DeckBridge", "node_modules", "jsdom")]) { try { return require(p); } catch (_) { /* next */ } } })();
  const dom = new JSDOM('<html><head></head><body><div id="w"><p>a</p><div data-product-replace="settings.none"></div><p data-product-replace="block"></p><p>z</p></div></body></html>', { runScripts: "outside-only" });
  const utils = fs.readFileSync(path.join(dir, "pi_utils.js"), "utf8");
  dom.window.eval('var PRODUCT = { block: "<b>one</b><i>two</i>", css: "#x { color: red; }" };' + utils);
  assert.strictEqual(dom.window.document.getElementById("w").innerHTML, "<p>a</p><b>one</b><i>two</i><p>z</p>");
  dom.window.applyProductTexts(dom.window.document);
  const styles = dom.window.document.querySelectorAll("style#product-css");
  assert.strictEqual(styles.length, 1, "the product styles are added once");
  assert.strictEqual(styles[0].textContent, "#x { color: red; }");
  console.log("ok: a product block takes its place, a missing one leaves nothing");
}

// A page keeps what it has when product.js lacks a text, instead of showing
// "undefined".
{
  const { JSDOM } = (() => { for (const p of ["jsdom", path.join(__dirname, "..", "..", "DeckBridge", "node_modules", "jsdom")]) { try { return require(p); } catch (_) { /* next */ } } })();
  const dom = new JSDOM('<div id="a" data-product-text="nothing.here">kept</div><div id="b" data-product-html="name"></div>', { runScripts: "outside-only" });
  dom.window.eval('var PRODUCT = { name: "<b>X</b>" };' + fs.readFileSync(path.join(dir, "pi_utils.js"), "utf8"));
  assert.strictEqual(dom.window.document.getElementById("a").textContent, "kept");
  assert.strictEqual(dom.window.document.getElementById("b").innerHTML, "<b>X</b>");
  console.log("ok: a missing text leaves the element as it is");
}
console.log("ALL PRODUCT TEXT PI TESTS PASSED");
