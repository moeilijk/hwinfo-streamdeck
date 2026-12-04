'use strict';
// The inspector of a Reading tile while the source of the tile is out.
//
// A tile on the local machine gets the error and nothing else. A tile on a
// remote source gets the error together with the sources it can be moved to,
// so "Tile source" on the error screen can point it at a source that is
// there. In both cases the error is the first thing the inspector is sent:
// it does not get the sensor lists first and the error a moment later.
//
// Key indices 27 and 31.

const {
  pass, fail, summary, sleep,
  waitForDeckBridge, connectPI, waitForMessage, sendToPlugin, sdpi,
  createSlot, deleteSlot, getSlotSettings,
} = require('./helpers');
const { mockReset, mockSource, mockRemoteSource } = require('./product');
const PRODUCT = require("../../scripts/product-env");

const READING_ACTION = PRODUCT.action("reading");
const KEY_REMOTE = 27;
const KEY_LOCAL = 31;
const REMOTE_SENSOR = 'remote0::/remotecpu/0';
const LOCAL_SENSOR = '/mockcpu/0';

async function configureTile(wsPort, ctx, sensorUid, readingLabel) {
  const { ws, payload } = await connectPI(wsPort, ctx, READING_ACTION);
  const sensor = (payload.sensors || []).find(s => s.uid === sensorUid);
  if (!sensor) { ws.close(); throw new Error(`sensor ${sensorUid} not in PI payload`); }
  const readingsP = waitForMessage(ws, msg => {
    if (msg.event !== 'sendToPropertyInspector') return undefined;
    const pl = msg.payload || {};
    if (pl.readings && Array.isArray(pl.readings)) return pl.readings;
  });
  sdpi(ws, ctx, READING_ACTION, 'sensorSelect', sensorUid);
  const readings = await readingsP;
  const reading = readings.find(r => r.label === readingLabel);
  if (!reading) { ws.close(); throw new Error(`reading ${readingLabel} not found for ${sensorUid}`); }
  sdpi(ws, ctx, READING_ACTION, 'readingSelect', String(reading.id));
  await sleep(800);
  ws.close();
  return reading;
}

// Opens the inspector and returns what it is sent in the first second.
async function openInspector(wsPort, ctx) {
  const { ws } = await connectPI(wsPort, ctx, READING_ACTION, { acceptError: true });
  await sleep(1000);
  return { ws, payloads: ws.piPayloads.slice() };
}

function sourceState(payload, id) {
  const src = (payload.sources || []).find(s => s.id === id);
  return src ? (src.available ? 'available' : 'unavailable') : 'missing';
}

async function run() {
  console.log('── source error screen tests ──');

  await mockReset();
  const { wsPort, piPort } = await waitForDeckBridge(20000);
  for (const k of [KEY_REMOTE, KEY_LOCAL]) await deleteSlot(piPort, k);
  await sleep(300);
  const ctxRemote = await createSlot(piPort, KEY_REMOTE, READING_ACTION);
  const ctxLocal = await createSlot(piPort, KEY_LOCAL, READING_ACTION);
  await mockRemoteSource(true, true);
  await sleep(2000);
  await configureTile(wsPort, ctxRemote, REMOTE_SENSOR, 'CPU Package');
  await configureTile(wsPort, ctxLocal, LOCAL_SENSOR, 'CPU Package');
  await sleep(1500);

  // ── TEST 1: remote tile, remote source out, local machine there ──
  console.log('\n[test 1] remote tile, remote source unavailable');
  await mockRemoteSource(true, false);
  await sleep(8000);
  {
    const { ws, payloads } = await openInspector(wsPort, ctxRemote);
    const first = payloads[0] || {};
    if (first.error === true) pass('test 1a — the error is the first thing the inspector is sent');
    else fail(`test 1a — first payload has keys ${JSON.stringify(Object.keys(first))}`);
    if (!payloads.some(pl => pl.sensors || pl.catalog)) pass('test 1b — no sensor lists while the source of the tile is out');
    else fail('test 1b — the inspector was sent sensor lists next to the error');
    if (first.sensorUid === REMOTE_SENSOR && sourceState(first, '') === 'available' && sourceState(first, 'remote0') === 'unavailable') pass('test 1c — the error carries the sources: Local available, Remote 1 unavailable');
    else fail(`test 1c — sensorUid ${first.sensorUid}, sources ${JSON.stringify(first.sources)}`);

    // ── TEST 2: "Tile source" on the error screen moves the tile ──
    console.log('\n[test 2] tile source from the error screen');
    const listsP = waitForMessage(ws, msg => {
      if (msg.event !== 'sendToPropertyInspector') return undefined;
      const pl = msg.payload || {};
      if (pl.sensors) return pl;
      if (pl.error === true) return { error: true };
    });
    // What chooseTileSource in the inspector sends.
    sendToPlugin(ws, ctxRemote, READING_ACTION, { setTileSource: '' });
    sendToPlugin(ws, ctxRemote, READING_ACTION, { property_inspector: 'propertyInspectorConnected' });
    const lists = await listsP;
    const moved = getSlotSettings(ctxRemote) || {};
    if (moved.sensorUid === '/remotecpu/0') pass('test 2a — the tile is on the local source');
    else fail(`test 2a — sensorUid ${moved.sensorUid}`);
    if (lists.sensors) pass('test 2b — the inspector gets the sensor lists and leaves the error');
    else fail('test 2b — the inspector was sent the error again');
    sendToPlugin(ws, ctxRemote, READING_ACTION, { setTileSource: 'remote0' });
    await sleep(500);
    ws.close();
  }

  // ── TEST 3: remote tile, every source out (the remote one not listed) ──
  console.log('\n[test 3] remote tile, remote source gone and local source out');
  await mockRemoteSource(false, false);
  await mockSource(false);
  await sleep(8000);
  {
    const { ws, payloads } = await openInspector(wsPort, ctxRemote);
    const first = payloads[0] || {};
    if (first.error === true && !payloads.some(pl => pl.sensors || pl.catalog)) pass('test 3a — the error first, and no sensor lists');
    else fail(`test 3a — payload keys ${JSON.stringify(payloads.map(pl => Object.keys(pl)))}`);
    if (sourceState(first, 'remote0') === 'unavailable' && sourceState(first, '') === 'unavailable') pass('test 3b — both sources are offered, as unavailable');
    else fail(`test 3b — sources ${JSON.stringify(first.sources)}`);
    ws.close();
  }

  // ── TEST 4: local tile, local source out ──
  console.log('\n[test 4] local tile, local source out');
  {
    const { ws, payloads } = await openInspector(wsPort, ctxLocal);
    const first = payloads[0] || {};
    if (first.error === true && !payloads.some(pl => pl.sensors || pl.catalog)) pass('test 4a — the error first, and no sensor lists');
    else fail(`test 4a — payload keys ${JSON.stringify(payloads.map(pl => Object.keys(pl)))}`);
    if (first.sensorUid === LOCAL_SENSOR) pass('test 4b — the error names the local sensor, so the inspector offers no Tile source');
    else fail(`test 4b — sensorUid ${first.sensorUid}`);
    ws.close();
  }

  // ── TEST 5: the source comes back ──
  console.log('\n[test 5] local source back');
  await mockSource(true);
  await sleep(8000);
  {
    const { ws, payloads } = await openInspector(wsPort, ctxLocal);
    if (payloads.some(pl => pl.sensors) && !payloads.some(pl => pl.error === true)) pass('test 5 — the inspector opens on the sensor lists again');
    else fail(`test 5 — payload keys ${JSON.stringify(payloads.map(pl => Object.keys(pl)))}`);
    ws.close();
  }

  await mockReset();
  for (const k of [KEY_REMOTE, KEY_LOCAL]) await deleteSlot(piPort, k);
  process.exit(summary());
}

run().catch(e => { console.error(e); process.exit(1); });
