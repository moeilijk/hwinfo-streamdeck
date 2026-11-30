'use strict';
// Clock tile (PR #116): the key shows the local time without a sensor source,
// follows the settings its inspector stores and keeps running while the
// source is gone.
//
// Key index 17.

const http = require('http');
const path = require('path');
const WebSocket = require('ws');
const {
  pass, fail, summary, sleep,
  waitForDeckBridge, createSlot, deleteSlot, getSlotSettings,
  MOCK_PORT,
} = require('./helpers');
const sharp = require(path.resolve(__dirname, '../../../DeckBridge/node_modules/sharp'));
const PRODUCT = require("../../scripts/product-env");

const CLOCK_ACTION = PRODUCT.action("clock");
const KEY_CLOCK = 17;
const STATE_BASE = process.env.DECKBRIDGE_URL || 'http://127.0.0.1:34075';

async function tileImage(context) {
  const res = await fetch(`${STATE_BASE}/api/state`);
  if (!res.ok) throw new Error('state ' + res.status);
  const state = await res.json();
  const slot = (state.slots || []).find(s => s.context === context);
  return slot ? (slot.imageDataUrl || '') : '';
}

// The images of the key over `ms`, sampled every 100 ms.
async function sampleImages(context, ms) {
  const seen = [];
  const deadline = Date.now() + ms;
  while (Date.now() < deadline) {
    seen.push(await tileImage(context));
    await sleep(100);
  }
  return seen;
}

// Lit pixels per horizontal band of the key: weekday, time, date.
async function litPerBand(dataUrl) {
  const png = Buffer.from(dataUrl.split(',')[1], 'base64');
  const { data, info } = await sharp(png).removeAlpha().raw().toBuffer({ resolveWithObject: true });
  // Rows of the 72 px image the plugin draws. The emulator hands the key out
  // scaled, so the rows scale along.
  const bands = { weekday: [6, 20], time: [26, 46], date: [54, 66] };
  const scale = info.height / 72;
  const lit = { width: info.width, height: info.height };
  for (const [name, [from72, to72]] of Object.entries(bands)) {
    const from = Math.round(from72 * scale), to = Math.round(to72 * scale);
    let n = 0;
    for (let y = from; y < to; y++) {
      for (let x = 0; x < info.width; x++) {
        if (data[(y * info.width + x) * 3] > 128) n++;
      }
    }
    lit[name] = n;
  }
  return lit;
}

// The inspector of a clock stores its settings itself (clock_pi.js).
function openInspector(wsPort, context) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(`ws://localhost:${wsPort}`);
    ws.on('error', reject);
    ws.on('open', () => {
      ws.send(JSON.stringify({ event: 'registerPropertyInspector', uuid: context }));
      resolve(ws);
    });
  });
}

async function store(ws, context, settings) {
  ws.send(JSON.stringify({ event: 'setSettings', context, payload: settings }));
  // The plugin draws on its next 50 ms tick.
  await sleep(600);
}

function mockSource(available) {
  return new Promise((resolve, reject) => {
    const data = JSON.stringify({ id: 'local', available });
    const req = http.request({ host: '127.0.0.1', port: MOCK_PORT, path: '/source', method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(data) }
    }, res => {
      res.resume();
      res.on('end', () => res.statusCode === 200 ? resolve() : reject(new Error('mock /source ' + res.statusCode)));
    });
    req.on('error', reject);
    req.write(data);
    req.end();
  });
}

const DUTCH = {
  language: 'nl',
  weekdays: ['zo', 'ma', 'di', 'wo', 'do', 'vr', 'za'],
  months: ['jan', 'feb', 'mrt', 'apr', 'mei', 'jun', 'jul', 'aug', 'sep', 'okt', 'nov', 'dec'],
};

(async () => {
  const { wsPort, piPort } = await waitForDeckBridge();
  await deleteSlot(piPort, KEY_CLOCK);
  const ctx = await createSlot(piPort, KEY_CLOCK, CLOCK_ACTION);
  let ws;
  try {
    // 1. A new key shows a clock within a second, with no settings at all.
    await sleep(1000);
    const first = await tileImage(ctx);
    if (!first.startsWith('data:image/png;base64,')) {
      fail('a new clock key has an image, got ' + JSON.stringify(first.slice(0, 40)));
      return;
    }
    const lit = await litPerBand(first);
    if (lit.width === lit.height && lit.weekday > 20 && lit.time > 100 && lit.date > 15) {
      pass(`a new clock key shows weekday, time and date (${lit.weekday}/${lit.time}/${lit.date} lit pixels)`);
    } else {
      fail('a new clock key shows weekday, time and date: ' + JSON.stringify(lit));
    }

    // 2. The colon fades: the image changes, a few times a second at most.
    const fading = await sampleImages(ctx, 4000);
    const fadeFrames = new Set(fading).size;
    if (fadeFrames >= 8 && fadeFrames <= 17) {
      pass(`the colon fades: ${fadeFrames} different images in 4 s`);
    } else {
      fail(`the colon fades in sixteen levels, 15 images in 4 s: got ${fadeFrames}`);
    }

    // 3. A static colon holds the image still.
    ws = await openInspector(wsPort, ctx);
    await store(ws, ctx, { staticColon: true });
    const still = new Set(await sampleImages(ctx, 2000));
    // A minute may turn inside the two seconds.
    if (still.size <= 2) {
      pass('a static colon holds the image still');
    } else {
      fail(`a static colon holds the image still: ${still.size} different images in 2 s`);
    }
    const stored = getSlotSettings(ctx) || {};
    if (stored.staticColon === true) {
      pass('the settings of the inspector are stored on the key');
    } else {
      fail('the settings of the inspector are stored on the key: ' + JSON.stringify(stored));
    }

    // 4. The names of another language change weekday and date, not the time.
    const english = await litPerBand(await tileImage(ctx));
    await store(ws, ctx, Object.assign({ staticColon: true }, DUTCH));
    const dutch = await litPerBand(await tileImage(ctx));
    if (dutch.weekday !== english.weekday && dutch.weekday > 10) {
      pass(`the weekday follows the language (${english.weekday} -> ${dutch.weekday} lit pixels)`);
    } else {
      fail(`the weekday follows the language: ${english.weekday} -> ${dutch.weekday} lit pixels`);
    }

    // 5. 12 hour puts AM or PM next to the date.
    await store(ws, ctx, Object.assign({ staticColon: true, twelveHour: true }, DUTCH));
    const twelve = await litPerBand(await tileImage(ctx));
    if (twelve.date > dutch.date) {
      pass(`12 hour adds AM/PM to the date line (${dutch.date} -> ${twelve.date} lit pixels)`);
    } else {
      fail(`12 hour adds AM/PM to the date line: ${dutch.date} -> ${twelve.date} lit pixels`);
    }

    // 6. The clock keeps running while the sensor source is gone.
    await mockSource(false);
    await store(ws, ctx, {});
    await sleep(3000);
    const offline = new Set(await sampleImages(ctx, 3000)).size;
    if (offline >= 6) {
      pass(`the clock keeps running without a sensor source: ${offline} different images in 3 s`);
    } else {
      fail(`the clock keeps running without a sensor source: ${offline} different images in 3 s`);
    }
  } catch (err) {
    fail('clock test threw: ' + (err && err.stack || err));
  } finally {
    await mockSource(true).catch(() => {});
    if (ws) ws.close();
    await deleteSlot(piPort, KEY_CLOCK);
    summary();
  }
})();
