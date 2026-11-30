// Clock Property Inspector
var websocket = null,
  uuid = null,
  settings = {};

// The languages the clock offers: those whose weekday and month names the
// plugin's font (DejaVu Sans Bold) can draw from left to right.
var clockLanguages = [
  "en", "bg", "ca", "cs", "da", "de", "el", "es", "et", "fi", "fr", "hr", "hu",
  "id", "is", "it", "lt", "lv", "nb", "nl", "pl", "pt", "ro", "ru", "sk", "sl",
  "sr", "sv", "tr", "uk", "vi"
];

function intlNames(language, options, dates) {
  var format = new Intl.DateTimeFormat(language, Object.assign({ timeZone: "UTC" }, options));
  return dates.map(function (date) {
    // "ven." and "нояб." carry a dot that has no place on a key.
    return format.format(date).replace(/\.+$/, "");
  });
}

// clockNames gives the weekdays (Sunday first) and the months of a language
// as the browser knows them.
function clockNames(language) {
  var weekdays = [], months = [];
  for (var day = 0; day < 7; day++) {
    weekdays.push(new Date(Date.UTC(2023, 0, 1 + day))); // 1 January 2023 is a Sunday
  }
  for (var month = 0; month < 12; month++) {
    months.push(new Date(Date.UTC(2023, month, 15)));
  }
  return {
    weekdays: intlNames(language, { weekday: "short" }, weekdays),
    months: intlNames(language, { month: "short" }, months)
  };
}

function languageLabel(language) {
  var name = language;
  try {
    name = new Intl.DisplayNames([language], { type: "language" }).of(language) || language;
  } catch (_err) {}
  return name.charAt(0).toUpperCase() + name.slice(1);
}

function supportedClockLanguages() {
  try {
    var supported = Intl.DateTimeFormat.supportedLocalesOf(clockLanguages);
    return clockLanguages.filter(function (language) {
      return supported.indexOf(language) !== -1;
    });
  } catch (_err) {
    return ["en"];
  }
}

function renderLanguages() {
  var el = byId("language");
  if (!el) return;
  while (el.options.length) {
    el.remove(0);
  }
  supportedClockLanguages().forEach(function (language) {
    var option = document.createElement("option");
    option.value = language;
    option.text = languageLabel(language);
    el.add(option);
  });
}

function showSettings() {
  setSelectValue("language", settings.language || "en");
  setSelectValue("twelveHour", String(settings.twelveHour === true));
  setSelectValue("staticColon", String(settings.staticColon === true));
}

function saveSettings() {
  if (websocket && websocket.readyState === 1) {
    websocket.send(JSON.stringify({ event: "setSettings", context: uuid, payload: settings }));
  }
}

function bindClockControls() {
  bindValueChange("language", "onchange", function (value) {
    var names = clockNames(value);
    settings.language = value;
    settings.weekdays = names.weekdays;
    settings.months = names.months;
    saveSettings();
  });
  bindValueChange("twelveHour", "onchange", function (value) {
    settings.twelveHour = value === "true";
    saveSettings();
  });
  bindValueChange("staticColon", "onchange", function (value) {
    settings.staticColon = value === "true";
    saveSettings();
  });
}

function connectElgatoStreamDeckSocket(inPort, inUUID, inRegisterEvent, inInfo, inActionInfo) {
  uuid = inUUID;
  var actionInfo = JSON.parse(inActionInfo);
  settings = (actionInfo.payload && actionInfo.payload.settings) || {};
  renderLanguages();
  showSettings();
  bindClockControls();
  websocket = new WebSocket("ws://127.0.0.1:" + inPort);
  websocket.onopen = function () {
    websocket.send(JSON.stringify({ event: inRegisterEvent, uuid: inUUID }));
    websocket.send(JSON.stringify({ event: "getSettings", context: inUUID }));
  };
  websocket.onmessage = function (evt) {
    var data = JSON.parse(evt.data);
    if (data.event === "didReceiveSettings") {
      settings = (data.payload && data.payload.settings) || {};
      showSettings();
    }
  };
}
