// Shared by product-texts-baseline.js and test-product-texts-pi.js: loads a
// Property Inspector page in jsdom without a Stream Deck connection, runs
// product.js and pi_utils.js as the page does, and reads the elements whose
// text differs per product.
"use strict";
const fs = require("node:fs");
const path = require("node:path");

function requireJsdom() {
  for (const p of ["jsdom", path.join(__dirname, "..", "..", "DeckBridge", "node_modules", "jsdom")]) {
    try { return require(p); } catch (_) { /* next */ }
  }
  throw new Error("jsdom not found (npm install, or a DeckBridge checkout next to this repository)");
}

// loadPage returns the document of one page after its product texts are in
// place. No websocket exists: the texts have to be there without the plugin.
function loadPage(dir, page) {
  const { JSDOM } = requireJsdom();
  const dom = new JSDOM(fs.readFileSync(path.join(dir, page), "utf8"), { runScripts: "outside-only" });
  for (const script of ["product.js", "pi_utils.js"]) {
    const file = path.join(dir, script);
    // A page from before the texts moved has no product.js; pi_utils.js
    // alone leaves its html as it is.
    if (fs.existsSync(file) && dom.window.document.querySelector(`script[src^="${script}"]`)) {
      dom.window.eval(fs.readFileSync(file, "utf8"));
    }
  }
  return dom.window.document;
}

const squeeze = (s) => s.replace(/\s+/g, " ").trim();

// productElements returns the message shown when the sensor source does not
// answer (as html, so a lost link or emphasis shows) and the heading above
// the sensor list, when the page has one.
function productElements(document) {
  const out = {};
  const message = document.querySelector("#error details");
  if (message) {
    out.unavailableHtml = squeeze(message.innerHTML).replace(/> </g, "><");
  }
  const heading = Array.from(document.querySelectorAll(".sdpi-heading"))
    .map((el) => squeeze(el.textContent)).find((t) => /Sensors$/.test(t));
  if (heading !== undefined) out.sensorsHeading = heading;
  return out;
}

// settingsElements returns everything the Settings inspector shows, as html:
// its controls differ per product (the source profiles of one product, none
// for another), so the whole page is held to what was recorded.
function settingsElements(document) {
  const wrapper = document.querySelector(".sdpi-wrapper");
  return { wrapperHtml: squeeze(wrapper ? wrapper.innerHTML : "").replace(/> </g, "><") };
}

module.exports = { loadPage, productElements, settingsElements };
