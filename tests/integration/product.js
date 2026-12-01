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

module.exports = {
  MOCK_PORT, MOCK_HOST,
  prepareSource,
  mockSet, mockReset, mockSource, mockReadings,
  mockMinMax, mockRemoteSource,
};
