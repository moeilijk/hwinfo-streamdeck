'use strict';
// Remote source tests (issue #101): a second sensor source appears in the
// catalog, its readings render on a key, the tile shows a clear (frozen
// placeholder) state when the source goes away, and local tiles keep
// updating throughout. Also: the catalog carries the readings of one source,
// and "Tile source" moves a tile to another source.
//
// Composite and Derived tiles (issue #141): availability follows the sources
// of the tile's own slots, and an open Property Inspector is told when HWiNFO
// itself is gone while the remote source polls. The part of the source-gone
// tests that both plugins share is in test-source-gone.js.
//
// Key indices 9-10 and 17-19.

const {
  pass, fail, summary, sleep,
  waitForDeckBridge, connectPI, waitForMessage, sendToPlugin, sdpi,
  createSlot, deleteSlot, getSlotSettings,
} = require('./helpers');
const { mockSet, mockReset, mockSource, mockRemoteSource } = require('./product');
const PRODUCT = require("../../scripts/product-env");

const READING_ACTION = PRODUCT.action("reading");
const DIAL_ACTION = PRODUCT.action("dial");
const KEY_REMOTE = 9;
const KEY_LOCAL = 10;
const COMPOSITE_ACTION = PRODUCT.action("composite");
const DERIVED_ACTION   = PRODUCT.action("derived");
const KEY_COMPOSITE_REMOTE = 17;  // every slot on the remote source
const KEY_DERIVED_MIXED    = 18;  // one local slot, one remote slot
const KEY_COMPOSITE_LOCAL  = 19;  // every slot on the local source
const REMOTE_SENSOR = 'remote0::/remotecpu/0';
const STATE_BASE = process.env.DECKBRIDGE_URL || 'http://127.0.0.1:34075';

async function tileImage(context) {
  const res = await fetch(`${STATE_BASE}/api/state`);
  if (!res.ok) throw new Error('state ' + res.status);
  const state = await res.json();
  const slot = (state.slots || []).find(s => s.context === context);
  return slot ? (slot.imageDataUrl || '') : '';
}

// Poll until the tile image differs from `from` (the poll interval may have
// been raised to 2s by earlier tests, so allow a generous window).
async function waitForImageChange(context, from, timeoutMs = 12000) {
  const deadline = Date.now() + timeoutMs;
  let img = from;
  while (Date.now() < deadline) {
    await sleep(500);
    img = await tileImage(context);
    if (img && img !== from) return img;
  }
  return img;
}

// Poll until the tile image equals (want=true) or differs from (want=false)
// `ref`; the poll interval may have been raised by earlier tests.
async function waitForImage(context, ref, want, timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs;
  let img = '';
  while (Date.now() < deadline) {
    await sleep(500);
    img = await tileImage(context);
    if (img && (img === ref) === want) return img;
  }
  return img;
}

async function configureSlot(wsPort, ctx, action, selectPrefix, slotIdx, sensorUID, readingLabel) {
  const { ws } = await connectPI(wsPort, ctx, action);
  const readingsP = waitForMessage(ws, msg => {
    if (msg.event !== 'sendToPropertyInspector') return undefined;
    const pl = msg.payload || {};
    if (!pl.readings || !Array.isArray(pl.readings)) return undefined;
    if (pl.slotIndex === slotIdx) return pl.readings;
  });
  sdpi(ws, ctx, action, `${selectPrefix}sensorSelect`, sensorUID);
  const readings = await readingsP;
  const r = readings.find(x => x.label === readingLabel);
  if (!r) { ws.close(); throw new Error(`reading "${readingLabel}" not found on ${sensorUID}`); }
  sdpi(ws, ctx, action, `${selectPrefix}readingSelect`, String(r.id));
  await sleep(800);
  ws.close();
}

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

// connectCatalog returns the catalog the plugin sends an inspector when it
// connects. connectPI has already sent the connect message, so the catalog is
// either buffered on the socket or still on its way.
function connectCatalog(ws) {
  const buffered = (ws.piPayloads || []).find(pl => pl.catalog);
  if (buffered) return Promise.resolve(buffered.catalog);
  return waitForMessage(ws, msg => {
    if (msg.event !== 'sendToPropertyInspector') return undefined;
    const pl = msg.payload || {};
    if (pl.catalog) return pl.catalog;
  });
}

async function run() {
  console.log('── remote source tests ──');

  await mockReset();
  const { wsPort, piPort } = await waitForDeckBridge(20000);
  console.log(`DeckBridge: wsPort=${wsPort} piPort=${piPort}`);

  const ALL_KEYS = [KEY_REMOTE, KEY_LOCAL, KEY_COMPOSITE_REMOTE, KEY_DERIVED_MIXED, KEY_COMPOSITE_LOCAL];
  for (const k of ALL_KEYS) await deleteSlot(piPort, k);
  await sleep(300);
  const ctxRemote = await createSlot(piPort, KEY_REMOTE, READING_ACTION);
  const ctxLocal = await createSlot(piPort, KEY_LOCAL, READING_ACTION);
  await sleep(1500);

  // ── TEST 1: without remote source, no remote sensors in the PI payload ──
  console.log('\n[test 1] no remote source by default');
  {
    const { ws, payload } = await connectPI(wsPort, ctxRemote, READING_ACTION);
    const remoteSensors = (payload.sensors || []).filter(s => String(s.uid).startsWith('remote0::'));
    if (remoteSensors.length === 0) pass('test 1a — no remote sensors without remote source');
    else fail(`test 1a — unexpected remote sensors: ${remoteSensors.length}`);
    ws.close();
  }

  // ── TEST 2: remote source appears with its sensors and source list ──
  console.log('\n[test 2] remote source appears');
  await mockRemoteSource(true, true);
  await sleep(2000);
  {
    const { ws, payload } = await connectPI(wsPort, ctxRemote, READING_ACTION);
    const remoteSensor = (payload.sensors || []).find(s => s.uid === 'remote0::/remotecpu/0');
    if (remoteSensor && remoteSensor.source === 'remote0') pass('test 2a — remote sensor listed with source id');
    else fail('test 2a — remote sensor missing or without source id');
    const catalog = await connectCatalog(ws);
    const names = (catalog.sources || []).map(s => s.name);
    if (names.includes('Local') && names.includes('Remote 1')) pass('test 2b — catalog lists Local and Remote 1');
    else fail(`test 2b — catalog sources: ${JSON.stringify(names)}`);
    ws.close();
  }

  // ── TEST 3: remote reading renders and updates on the key ──
  console.log('\n[test 3] remote reading renders');
  await configureTile(wsPort, ctxRemote, 'remote0::/remotecpu/0', 'CPU Package');
  await configureTile(wsPort, ctxLocal, '/mockcpu/0', 'CPU Package');
  await sleep(1500);
  const imgA = await tileImage(ctxRemote);
  if (imgA.length > 0) pass('test 3a — remote tile rendered an image');
  else fail('test 3a — remote tile has no image');
  await mockSet('/remotecpu/0/temperature/0', 85);
  await sleep(2000);
  const imgB = await tileImage(ctxRemote);
  if (imgB && imgB !== imgA) pass('test 3b — remote tile re-renders on value change');
  else fail('test 3b — remote tile image did not change');

  // ── TEST 4: source unavailable → clear frozen state; local unaffected ──
  console.log('\n[test 4] remote source unavailable');
  const localBefore = await tileImage(ctxLocal);
  await mockRemoteSource(true, false);
  await sleep(3000);
  const imgDown = await tileImage(ctxRemote);
  if (imgDown && imgDown !== imgB) pass('test 4a — tile leaves live rendering when source is unavailable');
  else fail('test 4a — tile image unchanged after source went unavailable');
  await mockSet('/remotecpu/0/temperature/0', 60);
  await sleep(2000);
  const imgDown2 = await tileImage(ctxRemote);
  if (imgDown2 === imgDown) pass('test 4b — unavailable tile no longer follows values');
  else fail('test 4b — unavailable tile still re-renders on value changes');
  await mockSet('/mockcpu/0/temperature/0', 90);
  await sleep(2000);
  const localAfter = await tileImage(ctxLocal);
  if (localAfter && localAfter !== localBefore) pass('test 4c — local tile keeps updating');
  else fail('test 4c — local tile stopped updating');

  // ── TEST 5: source recovers ──
  console.log('\n[test 5] remote source recovers');
  await mockRemoteSource(true, true);
  await mockSet('/remotecpu/0/temperature/0', 42);
  const imgUp = await waitForImageChange(ctxRemote, imgDown);
  if (imgUp && imgUp !== imgDown) pass('test 5 — tile resumes rendering after recovery');
  else fail('test 5 — tile did not recover');

  // ── TEST 6: the catalog carries the readings of one source ──
  // A Reading inspector reads the sensors and the sources of the catalog. The
  // readings of a whole source are for the dial inspector, which lists them
  // for its pages.
  console.log('\n[test 6] catalog per source');
  {
    const { ws } = await connectPI(wsPort, ctxRemote, READING_ACTION);
    const own = await connectCatalog(ws);
    const uids = (own.sensors || []).map(s => s.uid);
    if (own.source === 'remote0') pass('test 6a — catalog of a remote tile names its source');
    else fail(`test 6a — catalog source ${JSON.stringify(own.source)}`);
    if (uids.includes('/mockcpu/0') && uids.includes('remote0::/remotecpu/0')) pass('test 6b — catalog still lists the sensors of every source');
    else fail('test 6b — sensors of a source are missing from the catalog');
    ws.close();

    const sourcesOf = catalog => [...new Set((catalog.readings || []).map(r => {
      const i = String(r.sensorUid).indexOf('::');
      return i >= 0 ? r.sensorUid.slice(0, i) : '';
    }))];
    const state = await (await fetch(`http://127.0.0.1:${piPort}/api/state`)).json();
    const dial = (state.slots || []).find(x => x && x.actionId === DIAL_ACTION);
    if (!dial) throw new Error('no dial in the emulator');
    const { ws: dws } = await connectPI(wsPort, dial.context, DIAL_ACTION);
    const nextCatalog = () => waitForMessage(dws, msg => {
      if (msg.event !== 'sendToPropertyInspector') return undefined;
      const pl = msg.payload || {};
      if (pl.catalog) return pl.catalog;
    });
    for (const [source, name] of [['remote0', 'the remote source'], ['', 'the local source']]) {
      const catalogP = nextCatalog();
      sendToPlugin(dws, dial.context, DIAL_ACTION, { requestCatalogSource: source });
      const catalog = await catalogP;
      const of = sourcesOf(catalog);
      if (catalog.source === source && of.length === 1 && of[0] === source) pass(`test 6c — the catalog of the dial inspector carries the readings of ${name} only`);
      else fail(`test 6c — dial catalog source ${JSON.stringify(catalog.source)}, readings of ${JSON.stringify(of)}`);
    }
    dws.close();
  }

  // ── TEST 7: "Tile source" moves the tile to another source ──
  console.log('\n[test 7] tile source');
  {
    const { ws } = await connectPI(wsPort, ctxRemote, READING_ACTION);
    const before = getSlotSettings(ctxRemote) || {};
    sendToPlugin(ws, ctxRemote, READING_ACTION, { setTileSource: '' });
    await sleep(1000);
    const moved = getSlotSettings(ctxRemote) || {};
    if (before.sensorUid === 'remote0::/remotecpu/0' && moved.sensorUid === '/remotecpu/0' && String(moved.readingId) === String(before.readingId)) pass('test 7a — the sensor moves to the local source, the reading stays');
    else fail(`test 7a — sensorUid ${before.sensorUid} -> ${moved.sensorUid}, readingId ${before.readingId} -> ${moved.readingId}`);
    const imgLocal = await tileImage(ctxRemote);
    sendToPlugin(ws, ctxRemote, READING_ACTION, { setTileSource: 'remote0' });
    await sleep(1000);
    const back = getSlotSettings(ctxRemote) || {};
    if (back.sensorUid === 'remote0::/remotecpu/0') pass('test 7b — the sensor moves back to the remote source');
    else fail(`test 7b — sensorUid ${back.sensorUid}`);
    await mockSet('/remotecpu/0/temperature/0', 77);
    const imgBack = await waitForImageChange(ctxRemote, imgLocal);
    if (imgBack && imgBack !== imgLocal) pass('test 7c — the tile renders the remote reading again');
    else fail('test 7c — tile image unchanged after moving back');
    ws.close();
  }

  // ── Composite and Derived tiles follow the sources of their own slots (#141) ──
  // The placeholder is the image of the Reading tile without its source (test 4).
  const placeholder = imgDown;
  const ctxCompositeRemote = await createSlot(piPort, KEY_COMPOSITE_REMOTE, COMPOSITE_ACTION);
  const ctxDerivedMixed    = await createSlot(piPort, KEY_DERIVED_MIXED,    DERIVED_ACTION);
  const ctxCompositeLocal  = await createSlot(piPort, KEY_COMPOSITE_LOCAL,  COMPOSITE_ACTION);
  await sleep(1500);
  await configureSlot(wsPort, ctxCompositeRemote, COMPOSITE_ACTION, 'slot0_', 0, REMOTE_SENSOR, 'CPU Package');
  await configureSlot(wsPort, ctxCompositeLocal, COMPOSITE_ACTION, 'slot0_', 0, '/mockcpu/0', 'CPU Package');
  {
    const { ws } = await connectPI(wsPort, ctxDerivedMixed, DERIVED_ACTION);
    sdpi(ws, ctxDerivedMixed, DERIVED_ACTION, 'derived_slotCount', '2');
    await sleep(300);
    sdpi(ws, ctxDerivedMixed, DERIVED_ACTION, 'derived_formula', 'average');
    await sleep(600);
    ws.close();
  }
  await configureSlot(wsPort, ctxDerivedMixed, DERIVED_ACTION, 'slot0_', 0, '/mockcpu/0', 'CPU Package');
  await configureSlot(wsPort, ctxDerivedMixed, DERIVED_ACTION, 'slot1_', 1, REMOTE_SENSOR, 'CPU Package');

  // ── TEST 8: remote tiles render live ──
  console.log('\n[test 8] composite and derived tiles on a remote source render');
  const remoteLive = await waitForImage(ctxCompositeRemote, placeholder, false);
  if (remoteLive && remoteLive !== placeholder) pass('test 8a — remote-only composite tile renders');
  else fail('test 8a — remote-only composite tile has no live image');
  const mixedLive = await waitForImage(ctxDerivedMixed, placeholder, false);
  if (mixedLive && mixedLive !== placeholder) pass('test 8b — derived tile with a local and a remote slot renders');
  else fail('test 8b — derived tile with a local and a remote slot has no live image');

  // ── TEST 9: remote source gone, HWiNFO itself still polling ──
  console.log('\n[test 9] remote source stops polling');
  await mockRemoteSource(true, false);
  const mixedDown = await waitForImage(ctxDerivedMixed, placeholder, true);
  if (mixedDown === placeholder) pass('test 9a — derived tile with one live slot left shows the placeholder');
  else fail('test 9a — derived tile kept an image while only one slot had live data');
  const remoteDown = await waitForImage(ctxCompositeRemote, placeholder, true);
  if (remoteDown === placeholder) pass('test 9b — remote-only composite tile shows the placeholder');
  else fail('test 9b — remote-only composite tile does not show the placeholder');
  const localStill = await tileImage(ctxCompositeLocal);
  if (localStill && localStill !== placeholder) pass('test 9c — local composite tile is unaffected');
  else fail('test 9c — local composite tile went to the placeholder');

  // ── TEST 10: remote source back ──
  console.log('\n[test 10] remote source polls again');
  await mockRemoteSource(true, true);
  const mixedUp = await waitForImage(ctxDerivedMixed, placeholder, false);
  if (mixedUp && mixedUp !== placeholder) pass('test 10a — derived tile resumes rendering');
  else fail('test 10a — derived tile stayed on the placeholder');
  const remoteUp = await waitForImage(ctxCompositeRemote, placeholder, false);
  if (remoteUp && remoteUp !== placeholder) pass('test 10b — remote-only composite tile resumes rendering');
  else fail('test 10b — remote-only composite tile stayed on the placeholder');

  // ── TEST 11: local source gone, remote still polling; open inspector is told ──
  console.log('\n[test 11] local source stops polling while the remote source polls');
  {
    const { ws } = await connectPI(wsPort, ctxCompositeLocal, COMPOSITE_ACTION);
    const statusP = want => waitForMessage(ws, msg => {
      if (msg.event !== 'sendToPropertyInspector') return undefined;
      const pl = msg.payload || {};
      if (typeof pl.error === 'boolean' && pl.error === want) return pl;
    }, 15000).catch(() => null);

    const errorP = statusP(true);
    await mockSource(false);
    const errorMsg = await errorP;
    if (errorMsg && errorMsg.message === PRODUCT.name + ' Unavailable') pass('test 11a — open composite inspector is told HWiNFO is unavailable');
    else fail('test 11a — open composite inspector got no unavailable status');

    const localDown = await waitForImage(ctxCompositeLocal, placeholder, true);
    if (localDown === placeholder) pass('test 11b — local composite tile shows the placeholder');
    else fail('test 11b — local composite tile does not show the placeholder');

    const before = await tileImage(ctxCompositeRemote);
    await mockSet('/remotecpu/0/temperature/0', 66);
    const after = await waitForImage(ctxCompositeRemote, before, false);
    if (after && after !== before && after !== placeholder) pass('test 11c — remote-only composite tile keeps following its source');
    else fail('test 11c — remote-only composite tile stopped updating when the local source went away');

    const showP = statusP(false);
    await mockSource(true);
    const showMsg = await showP;
    if (showMsg && showMsg.message === 'show_ui') pass('test 11d — open composite inspector gets its UI back');
    else fail('test 11d — open composite inspector got no show_ui status');
    ws.close();
  }

  // cleanup: remove remote source again
  await mockSource(true);
  await mockRemoteSource(false, false);
  await mockReset();
  for (const k of ALL_KEYS) await deleteSlot(piPort, k);

  summary();
}

run().catch(err => { console.error(err); process.exit(1); });
