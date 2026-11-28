#!/usr/bin/env node
// Test for the request function of scripts/av-online-check.js: a transient
// failure (a network error, or 429/5xx from the service) is retried and is
// never reported as the service's answer, while any other status is returned
// at once. Runs the real function in a sandbox with a scripted fetch and a
// sleep that records its delays instead of waiting.
"use strict";
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const assert = require("node:assert");

const src = fs.readFileSync(path.join(__dirname, "av-online-check.js"), "utf8");
const start = src.indexOf("const RETRY_STATUS");
const end = src.indexOf("async function saveJson");
assert(start > 0 && end > start, "request() not found in av-online-check.js");

function load(script) {
  const calls = { fetch: 0, sleeps: [] };
  const sandbox = {
    Set, Error, JSON,
    sleep: async (ms) => { calls.sleeps.push(ms); },
    fetch: async () => {
      const step = script[Math.min(calls.fetch, script.length - 1)];
      calls.fetch++;
      if (step instanceof Error) throw step;
      return { status: step.status, text: async () => step.body || "" };
    },
  };
  vm.createContext(sandbox);
  vm.runInContext(src.slice(start, end) + "\nthis.request = request;", sandbox);
  return { request: sandbox.request, calls };
}

async function run() {
  // 503 twice, then the answer.
  let t = load([{ status: 503 }, { status: 503 }, { status: 200, body: '{"ok":true}' }]);
  let res = await t.request("https://example.invalid/x");
  assert.strictEqual(res.status, 200);
  assert.deepStrictEqual(JSON.parse(JSON.stringify(res.json)), { ok: true });
  assert.strictEqual(t.calls.fetch, 3);
  assert.deepStrictEqual(t.calls.sleeps, [2000, 5000]);

  // 429 counts as transient too.
  t = load([{ status: 429 }, { status: 200, body: "{}" }]);
  res = await t.request("https://example.invalid/x");
  assert.strictEqual(res.status, 200);
  assert.strictEqual(t.calls.fetch, 2);

  // A service that keeps failing: its last status is returned after the retries.
  t = load([{ status: 503 }]);
  res = await t.request("https://example.invalid/x");
  assert.strictEqual(res.status, 503);
  assert.strictEqual(t.calls.fetch, 4);
  assert.deepStrictEqual(t.calls.sleeps, [2000, 5000, 10000]);

  // A network error is retried and then thrown, with the number of attempts.
  t = load([new Error("connect ECONNRESET")]);
  await assert.rejects(t.request("https://example.invalid/x"), /ECONNRESET \(after 4 attempts\)/);
  assert.strictEqual(t.calls.fetch, 4);

  // Any other status is the service's own answer: no retry.
  t = load([{ status: 404, body: '{"error":"not found"}' }]);
  res = await t.request("https://example.invalid/x");
  assert.strictEqual(res.status, 404);
  assert.strictEqual(t.calls.fetch, 1);
  assert.deepStrictEqual(t.calls.sleeps, []);

  // A body that is not JSON does not throw.
  t = load([{ status: 200, body: "<html>" }]);
  res = await t.request("https://example.invalid/x");
  assert.strictEqual(res.json, null);
  assert.strictEqual(res.text, "<html>");

  console.log("test-av-online-check: ok");
}
run().catch((err) => { console.error(err); process.exit(1); });
