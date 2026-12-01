/** Normalize a reading type string to its canonical short form ("Temp") */
function normalizeReadingType(t) {
  switch ((t || "").toLowerCase()) {
    case "temp": case "temperature": return "Temp";
    case "volt": case "voltage":     return "Volt";
    case "fan":                      return "Fan";
    case "current":                  return "Current";
    case "power":                    return "Power";
    case "clock":                    return "Clock";
    case "usage": case "load": case "control": case "level": return "Usage";
    case "none":                     return "None";
    default:                         return t ? "Other" : "";
  }
}

// uniqueName returns name when no item in taken carries it yet, and otherwise
// the name with the first free number behind it: "New", "New 2", "New 3".
// Everything the user adds by name goes through it, as in the plugin.
function uniqueName(name, taken) {
  var inUse = {};
  (taken || []).forEach(function (t) { inUse["=" + t] = true; });
  if (!inUse["=" + name]) return name;
  for (var n = 2; ; n++) {
    if (!inUse["=" + name + " " + n]) return name + " " + n;
  }
}

function naturalCompare(left, right) {
  var a = String(left || "");
  var b = String(right || "");
  var partsA = a.match(/(\d+|\D+)/g) || [];
  var partsB = b.match(/(\d+|\D+)/g) || [];
  var maxLen = Math.max(partsA.length, partsB.length);

  for (var i = 0; i < maxLen; i++) {
    var partA = partsA[i];
    var partB = partsB[i];
    if (partA === undefined) return -1;
    if (partB === undefined) return 1;

    var numA = /^\d+$/.test(partA);
    var numB = /^\d+$/.test(partB);
    if (numA && numB) {
      var diff = parseInt(partA, 10) - parseInt(partB, 10);
      if (diff !== 0) return diff;
      continue;
    }

    var textA = partA.toLowerCase();
    var textB = partB.toLowerCase();
    if (textA > textB) return 1;
    if (textB > textA) return -1;
  }

  return 0;
}

function compareReadings(a, b) {
  var prefixDiff = naturalCompare(a.prefix || a.unit || "", b.prefix || b.unit || "");
  if (prefixDiff !== 0) return prefixDiff;

  var labelDiff = naturalCompare(a.label || "", b.label || "");
  if (labelDiff !== 0) return labelDiff;

  var typeDiff = naturalCompare(a.type || "", b.type || "");
  if (typeDiff !== 0) return typeDiff;

  return naturalCompare(String(a.id || ""), String(b.id || ""));
}

// readingOptionLabel is the single source of truth for how a reading is shown in
// every sensor/reading dropdown (key, dial, derived, composite). Keeping it here
// means the actions can never drift apart again (e.g. "Memory (%)" vs "% Memory").
function readingOptionLabel(reading) {
  if (!reading) return "";
  var label = reading.label || "";
  return reading.unit ? label + " (" + reading.unit + ")" : label;
}

function byId(id) {
  return document.getElementById(id);
}

function normalizeHexColor(hex) {
  if (typeof hex !== "string" || !hex) return hex;
  if (hex.length === 4 && hex.charAt(0) === "#") {
    return "#" + hex[1] + hex[1] + hex[2] + hex[2] + hex[3] + hex[3];
  }
  return hex;
}

function setInputValue(id, val) {
  var el = byId(id);
  if (el) {
    el.value = val == null ? "" : val;
  }
  return el;
}

function setColorValue(id, hex) {
  var el = byId(id);
  if (!el || !hex) return el;
  el.value = normalizeHexColor(hex);
  return el;
}

function setSelectValue(id, val) {
  var el = byId(id);
  if (!el || val == null) return el;
  var target = String(val);
  for (var i = 0; i < el.options.length; i++) {
    if (el.options[i].value === target) {
      el.selectedIndex = i;
      break;
    }
  }
  return el;
}

function bindValueChange(id, eventName, handler) {
  var el = byId(id);
  if (!el) return null;
  el[eventName || "onchange"] = function () {
    handler(el.value, el);
  };
  return el;
}

function positionRangeVal(inp) {
  var wrap = inp.parentElement;
  var span = wrap && wrap.querySelector(".range-val");
  if (!span) return;
  span.textContent = inp.value;
  requestAnimationFrame(function() {
    var pct = (parseFloat(inp.value) - parseFloat(inp.min)) / (parseFloat(inp.max) - parseFloat(inp.min));
    span.style.left = (pct * (inp.offsetWidth - 14) + 7) + "px";
  });
}

function bindSdpiValue(id, sendSdpi, eventName, extra) {
  return bindValueChange(id, eventName, function (value, el) {
    sendSdpi(id, value);
    if (extra) {
      extra(value, el);
    }
  });
}

// "Tile source": the source every sensor of a tile reads. sources is the
// plugin's source list, uids the sensor UIDs of the tile. With sensors on
// more than one source the choice shows "Mixed" until one is chosen.
// Choosing a source calls onChoose with its id; the plugin then moves every
// sensor of the tile to that source.
function renderTileSourceSelect(sources, uids, onChoose) {
  var row = byId("tileSourceRow");
  var el = byId("tileSource");
  if (!row || !el) return;
  var multi = sources && sources.length > 1;
  row.style.display = multi ? "" : "none";
  if (!multi) return;

  var used = [];
  (uids || []).forEach(function (uid) {
    if (!uid) return;
    var i = uid.indexOf("::");
    var id = i >= 0 ? uid.slice(0, i) : "";
    if (used.indexOf(id) < 0) used.push(id);
  });

  while (el.options.length) el.remove(0);
  if (used.length > 1) {
    var mixed = document.createElement("option");
    mixed.value = "";
    mixed.text = "Mixed";
    mixed.disabled = true;
    mixed.selected = true;
    mixed.dataset.mixed = "1";
    el.add(mixed);
  }
  sources.forEach(function (src) {
    var opt = document.createElement("option");
    opt.value = src.id;
    opt.text = src.name;
    if (used.length === 1 && used[0] === src.id) opt.selected = true;
    el.add(opt);
  });

  el.onchange = function () {
    var chosen = el.options[el.selectedIndex];
    if (!chosen || chosen.dataset.mixed) return;
    onChoose(chosen.value);
  };
}

// The texts that differ per product come from product.js (PRODUCT). An
// element names its text with data-product-text, or its html with
// data-product-html, as a dotted path into PRODUCT. This runs when the script
// loads, at the end of the page, so the texts are there without a connection
// to the plugin: the "unable to communicate" message is shown exactly then.
function applyProductTexts(root) {
  if (typeof PRODUCT === "undefined" || !root || !root.querySelectorAll) return;
  var lookup = function (path) {
    return String(path || "").split(".").reduce(function (value, key) {
      return value == null ? undefined : value[key];
    }, PRODUCT);
  };
  Array.prototype.forEach.call(root.querySelectorAll("[data-product-text]"), function (el) {
    var text = lookup(el.getAttribute("data-product-text"));
    if (typeof text === "string") el.textContent = text;
  });
  Array.prototype.forEach.call(root.querySelectorAll("[data-product-html]"), function (el) {
    var html = lookup(el.getAttribute("data-product-html"));
    if (typeof html === "string") el.innerHTML = html;
  });
  // data-product-replace marks the place of a block that only some products
  // have: the element makes way for the product's html, or goes when the
  // product has none.
  Array.prototype.forEach.call(root.querySelectorAll("[data-product-replace]"), function (el) {
    var html = lookup(el.getAttribute("data-product-replace"));
    if (typeof html === "string") el.outerHTML = html;
    else if (el.parentNode) el.parentNode.removeChild(el);
  });
  // The product's own styles.
  if (typeof PRODUCT.css === "string" && root.head && !root.getElementById("product-css")) {
    var style = root.createElement("style");
    style.id = "product-css";
    style.textContent = PRODUCT.css;
    root.head.appendChild(style);
  }
}
if (typeof document !== "undefined") applyProductTexts(document);
