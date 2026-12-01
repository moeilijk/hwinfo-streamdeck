#!/usr/bin/env node
// Writes scripts/product-texts.json: the product texts of the Property
// Inspectors as they render, per page and per element. Run on the html of a
// commit to record what the user sees there; test-product-texts-pi.js then
// holds every later version to it.
//
// Usage: node scripts/product-texts-baseline.js [<dir with the *_pi.html>]
"use strict";
const fs = require("node:fs");
const path = require("node:path");
const PRODUCT = require("./product-env");
const { loadPage, productElements, settingsElements } = require("./product-texts-lib");

const dir = process.argv[2] || path.join(__dirname, "..", PRODUCT.pluginDir);
const out = {};
for (const page of ["index_pi.html", "composite_pi.html", "derived_pi.html", "dial_pi.html"]) {
  out[page] = productElements(loadPage(dir, page));
}
out["settings_pi.html"] = settingsElements(loadPage(dir, "settings_pi.html"));
fs.writeFileSync(path.join(__dirname, "product-texts.json"), JSON.stringify(out, null, 2) + "\n");
console.log("wrote scripts/product-texts.json");
