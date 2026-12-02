'use strict';
// The product's side of the integration tests: the mock sensor source of
// this plugin and how a test points the plugin at it. This is the one file in
// tests/integration that differs between lhm-streamdeck and hwinfo-streamdeck
// by design; the suites use these names and know nothing else of the source.
//
//   MOCK_PORT, MOCK_HOST          where the mock listens
//   prepareSource(wsPort, ctx)    makes the mock the source the plugin reads
//   mockSet(path, value)          sets one reading
//   mockReset()                   puts every reading back
//   mockSource(available)         takes the source away or brings it back
//   mockReadings()                min, value and max of every reading, by path
//   settingsStatusProblem(payload) what is wrong with the product's part of the
//                                 status a Settings inspector gets, or ''
//   productGlobalSettings(gs)     { settings, summary, problem }: what the
//                                 product stores in the global settings, in
//                                 a few words, and why it is no starting
//                                 point for a test ('' when it is)
//   mockRecordRange(path, min, max, pollMs)  the source reports this recorded range
//   resetOnPressTests(t)          the tests of "Reset on press" for this source
//
// Only here, because only the mock-bridge has them:
//   mockMinMax(path, min, max)            sets the range the source recorded
//   mockRemoteSource(present, available)  the remote machine HWiNFO monitors
const http = require('http');

// ── mock-bridge ──────────────────────────────────────────────────────────────
// The plugin starts the mock-bridge itself; it serves the sensors over gRPC
// and this control API over HTTP.
const MOCK_PORT = process.env.MOCK_CONTROL_PORT || 9999;
const MOCK_HOST = '127.0.0.1';

function post(path, body) {
  return new Promise((resolve, reject) => {
    const data = body === undefined ? '' : JSON.stringify(body);
    const req = http.request({ host: MOCK_HOST, port: MOCK_PORT, path, method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(data) }
    }, res => {
      let out = '';
      res.on('data', c => out += c);
      res.on('end', () => res.statusCode === 200 ? resolve(out) : reject(new Error('mock ' + path + ' ' + res.statusCode)));
    });
    req.on('error', reject);
    req.write(data);
    req.end();
  });
}

function mockSet(path, value) {
  return post('/set', { path, value });
}

function mockReset() {
  return post('/reset');
}

// Takes the local source away or brings it back: the mock-bridge stops or
// resumes its polling, as when HWiNFO is closed.
function mockSource(available) {
  return post('/source', { id: 'local', available });
}

// The remote machine HWiNFO monitors, as a second source in the same bridge.
function mockRemoteSource(present, available) {
  return post('/source', { id: 'remote0', present, available });
}

// Min/Value/Max of every local mock reading, straight from the mock-bridge.
function mockReadings() {
  return new Promise((resolve, reject) => {
    http.get({ host: MOCK_HOST, port: MOCK_PORT, path: '/list' }, res => {
      let out = '';
      res.on('data', c => out += c);
      res.on('end', () => {
        const found = {};
        JSON.parse(out).forEach(r => { found[r.path] = { min: r.min, value: r.current, max: r.max }; });
        resolve(found);
      });
    }).on('error', reject);
  });
}

// Sets the MIN/MAX the mock-bridge reports for a reading.
function mockMinMax(path, min, max) {
  return post('/minmax', { path, min, max });
}

// ── Setup: the mock is the source the plugin reads ────────────────────────────
// Nothing to do: the plugin reads the bridge it started, and there is no
// source to choose.
async function prepareSource(wsPort, settingsContext) {}

// ── The status of a settings tile ─────────────────────────────────────────────
// HWiNFO adds nothing to the status: there are no source profiles.
function settingsStatusProblem(payload) {
  if (payload.sourceProfiles !== undefined) {
    return `unexpected sourceProfiles in payload: ${JSON.stringify(payload.sourceProfiles)}`;
  }
  return '';
}

// ── The global settings ───────────────────────────────────────────────────────
// The product stores nothing of its own in the global settings.
function productGlobalSettings(gs) {
  return { settings: {}, summary: 'no product settings', problem: '' };
}

// ── The recorded range of a reading ───────────────────────────────────────────
// mockRecordRange makes the source report min..max as the recorded range of
// a reading: the mock-bridge takes the range as it is given.
function mockRecordRange(path, min, max, pollMs) {
  return mockMinMax(path, min, max);
}

// ── Reset on press ────────────────────────────────────────────────────────────
// The plugin reads HWiNFO through its shared memory and cannot reset the
// MIN/MAX of a sensor, so "Reset on press" is not offered and a key press
// never resets. t holds the tile and the helpers of test-reading-options.js.
async function resetOnPressTests(t) {
  const { wsPort, piPort, ctx, keyIndex, action, pollMs, resetPath,
    pass, fail, sleep, connectPI, getTileSettings, setOption, graphLevels, pressKey } = t;

  // ── TEST 1: the source cannot reset, and the inspector is told so ───────────
  console.log('\n[test 1] Reset on press is not offered');
  {
    const { ws, payload } = await connectPI(wsPort, ctx, action);
    ws.close();
    if (payload.resetSupported === false) pass('test 1 — the inspector payload says the source cannot reset MIN/MAX');
    else fail(`test 1 — resetSupported is ${JSON.stringify(payload.resetSupported)}, expected false`);
  }
  const s = await getTileSettings(wsPort, ctx, action);
  if (!s.resetMinMaxOnPress) pass('test 1 — resetMinMaxOnPress is off for a new tile');
  else fail('test 1 — resetMinMaxOnPress is on for a new tile');

  // ── TEST 2: a stored option does nothing without a source that can reset ────
  console.log('\n[test 2] a key press never resets, even with the option stored');
  await setOption(wsPort, ctx, 'resetMinMaxOnPress', true);
  const before = await mockReadings();
  const histBefore = await graphLevels(piPort, keyIndex);
  await pressKey(piPort, keyIndex);
  await sleep(pollMs * 3);
  const now = await mockReadings();
  if (now[resetPath].min === before[resetPath].min && now[resetPath].max === before[resetPath].max) {
    pass(`test 2 — the source keeps its range ${before[resetPath].min}..${before[resetPath].max}`);
  } else {
    fail(`test 2 — source range changed: ${JSON.stringify(now[resetPath])}`);
  }
  const histStill = await graphLevels(piPort, keyIndex);
  if (histBefore.levels >= 2 && histStill.levels >= 2) {
    pass(`test 2 — the key keeps its graph history (${histStill.levels} levels)`);
  } else {
    fail(`test 2 — expected a graph with history before and after the press, got ${histBefore.levels} and ${histStill.levels} levels`);
  }
}

module.exports = {
  MOCK_PORT, MOCK_HOST,
  prepareSource, settingsStatusProblem, productGlobalSettings,
  mockRecordRange, resetOnPressTests,
  mockSet, mockReset, mockSource, mockReadings,
  mockMinMax, mockRemoteSource,
};
