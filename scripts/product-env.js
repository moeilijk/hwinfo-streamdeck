// Product data for the node scripts and tests, read from scripts/product.env.
//   id         "com.moeilijk.<product>", the plugin UUID
//   bin        name of the plugin binary
//   name       the product name as the user sees it
//   short      its short form
//   repo       the GitHub repository
//   pluginDir  "<id>.sdPlugin", relative to the repository root
//   action(s)  the UUID of an action, e.g. action("reading")
"use strict";
const fs = require("node:fs");
const path = require("node:path");

const env = {};
for (const line of fs.readFileSync(path.join(__dirname, "product.env"), "utf8").split("\n")) {
  const m = /^([A-Z_]+)=(.*)$/.exec(line.trim());
  if (m) env[m[1]] = m[2].replace(/^"(.*)"$/, "$1");
}
for (const key of ["PRODUCT_ID", "PRODUCT_BIN", "PRODUCT_NAME", "PRODUCT_SHORT", "PRODUCT_REPO"]) {
  if (!env[key]) throw new Error(`scripts/product.env: ${key} is missing`);
}

module.exports = {
  id: env.PRODUCT_ID,
  bin: env.PRODUCT_BIN,
  name: env.PRODUCT_NAME,
  short: env.PRODUCT_SHORT,
  repo: env.PRODUCT_REPO,
  pluginDir: env.PRODUCT_ID + ".sdPlugin",
  action: (suffix) => env.PRODUCT_ID + "." + suffix,
};
