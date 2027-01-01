"use strict";
// Hermetic contract self-test for the browser harness. No Chromium, Playwright
// install, browser profile or network access is required.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const http = require("node:http");
const os = require("node:os");
const path = require("node:path");
const crypto = require("node:crypto");
const test = require("node:test");
const { spawnSync } = require("node:child_process");

const harness = require(path.join(__dirname, "proof.cjs"));

function tmpFile(dir, name, content, mode) {
  const file = path.join(dir, name);
  fs.writeFileSync(file, content, { mode: mode || 0o600 });
  return file;
}

test("occupied port fails even when another listener answers 200 and leaves no child", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
  const occupied = http.createServer((_, res) => { res.writeHead(200); res.end("ok"); });
  await new Promise((resolve) => occupied.listen(0, "127.0.0.1", resolve));
  const port = occupied.address().port;
  const pidFile = path.join(dir, "child.pid");
  const fake = path.join(dir, "fake-vibe");
  tmpFile(dir, "fake-vibe", `#!${process.execPath}
const fs = require("node:fs");
const net = require("node:net");
fs.writeFileSync(${JSON.stringify(pidFile)}, String(process.pid));
const port = Number(process.argv[process.argv.indexOf("--port") + 1]);
const srv = net.createServer();
srv.once("error", () => process.exit(7));
srv.listen(port, "127.0.0.1", () => { console.log("vibe dashboard on http://127.0.0.1:" + port); });
`, 0o700);
  const log = path.join(dir, "server.log");
  try {
    await assert.rejects(
      harness.startServer(fake, dir, log, { port, startTimeoutMs: 2000 }),
      (err) => /exited before confirming bind/.test(err.message),
    );
    // The occupied listener itself still responds 200; it must never be accepted as our child.
    const body = await new Promise((resolve, reject) => {
      http.get(`http://127.0.0.1:${port}/healthz`, (res) => { res.resume(); res.on("end", () => resolve(res.statusCode)); }).on("error", reject);
    });
    assert.equal(body, 200);
    const pid = Number(fs.readFileSync(pidFile, "utf8"));
    assert.ok(Number.isInteger(pid) && pid > 0, "fake child did not record its pid");
    assert.throws(() => process.kill(pid, 0), /ESRCH/, "child process was left running");
  } finally {
    await new Promise((resolve) => occupied.close(resolve));
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test("spawn failure and bind timeout both clean up", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
  try {
    await assert.rejects(
      harness.startServer(path.join(dir, "missing"), dir, path.join(dir, "missing.log"), { startTimeoutMs: 500 }),
      /cannot spawn server/,
    );
    const slowPid = path.join(dir, "slow.pid");
    const slow = path.join(dir, "slow-vibe");
    tmpFile(dir, "slow-vibe", `#!${process.execPath}
const fs = require("node:fs");
fs.writeFileSync(${JSON.stringify(slowPid)}, String(process.pid));
setInterval(() => {}, 1000);
`, 0o700);
    await assert.rejects(
      harness.startServer(slow, dir, path.join(dir, "slow.log"), { port: 1, startTimeoutMs: 1200 }),
      /did not confirm bind/,
    );
    const pid = Number(fs.readFileSync(slowPid, "utf8"));
    assert.throws(() => process.kill(pid, 0), /ESRCH/, "timed-out child was left running");
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});


function makeStoredZip(name, data) {
  let table = makeStoredZip.table;
  if (!table) {
    table = new Uint32Array(256);
    for (let n = 0; n < 256; n += 1) {
      let c = n;
      for (let k = 0; k < 8; k += 1) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
      table[n] = c >>> 0;
    }
    makeStoredZip.table = table;
  }
  const crc32 = (buf) => {
    let c = 0xffffffff;
    for (const byte of buf) c = table[(c ^ byte) & 0xff] ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const nameBuf = Buffer.from(name);
  const crc = crc32(data);
  const local = Buffer.alloc(30);
  local.writeUInt32LE(0x04034b50, 0); local.writeUInt16LE(20, 4); local.writeUInt16LE(0, 6);
  local.writeUInt16LE(0, 8); local.writeUInt16LE(0, 10); local.writeUInt32LE(crc, 14);
  local.writeUInt32LE(data.length, 18); local.writeUInt32LE(data.length, 22);
  local.writeUInt16LE(nameBuf.length, 26); local.writeUInt16LE(0, 28);
  const central = Buffer.alloc(46);
  central.writeUInt32LE(0x02014b50, 0); central.writeUInt16LE(20, 4); central.writeUInt16LE(20, 6);
  central.writeUInt16LE(0, 8); central.writeUInt16LE(0, 10); central.writeUInt16LE(0, 12);
  central.writeUInt16LE(0, 14); central.writeUInt32LE(crc, 16); central.writeUInt32LE(data.length, 20);
  central.writeUInt32LE(data.length, 24); central.writeUInt16LE(nameBuf.length, 28);
  central.writeUInt32LE(0, 42);
  const centralOffset = local.length + nameBuf.length + data.length;
  const eocd = Buffer.alloc(22);
  eocd.writeUInt32LE(0x06054b50, 0); eocd.writeUInt16LE(1, 8); eocd.writeUInt16LE(1, 10);
  eocd.writeUInt32LE(central.length + nameBuf.length, 12); eocd.writeUInt32LE(centralOffset, 16);
  return Buffer.concat([local, nameBuf, data, central, nameBuf, eocd]);
}

function negativeFixture(dir, overrides) {
  const digest = "f".repeat(64);
  const resultPath = path.join(dir, "result.json");
  fs.writeFileSync(resultPath, JSON.stringify({
    verdict: "failed",
    assertions: [
      { assertion: "run status", ok: true, detail: "" },
      { assertion: "verification manifest digest", ok: false, detail: `shown=aaa expected=${digest}` },
    ],
    ...(overrides || {}),
  }));
  const tracePath = path.join(dir, "trace.zip");
  fs.writeFileSync(tracePath, makeStoredZip("trace.json", crypto.randomBytes(2048)));
  return { resultPath, tracePath, digest };
}

function runNegativeCase(name, mutate) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
  try {
    const f = negativeFixture(dir, mutate && mutate.result);
    const input = {
      status: 1, signal: null, error: undefined,
      stdout: "", stderr: `BROWSER_ASSERTION_FAILED: verification manifest digest: shown=aaa expected=${f.digest}\n`,
      resultPath: f.resultPath, tracePath: f.tracePath, expectedDigest: f.digest,
      ...(mutate && mutate.input ? mutate.input : {}),
    };
    const outcome = harness.validateNegativeOutcome(input);
    assert.equal(outcome.verdict, "rejected_as_expected");
    assert.equal(outcome.actual_exit, 1);
    assert.equal(outcome.failed_assertions.length, 1);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

test("negative accepts only exit 1 with exactly the digest assertion failed", () => {
  runNegativeCase("valid", null);
  assert.throws(() => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
    const f = negativeFixture(dir);
    harness.validateNegativeOutcome({ status: 2, signal: null, error: undefined, stdout: "", stderr: "", resultPath: f.resultPath, tracePath: f.tracePath, expectedDigest: f.digest });
  }, /expected exit 1/);
  assert.throws(() => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
    const f = negativeFixture(dir);
    harness.validateNegativeOutcome({ status: null, signal: "SIGTERM", error: undefined, stdout: "", stderr: "", resultPath: f.resultPath, tracePath: f.tracePath, expectedDigest: f.digest });
  }, /without exit code/);
  assert.throws(() => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
    const f = negativeFixture(dir);
    harness.validateNegativeOutcome({ status: null, signal: null, error: Object.assign(new Error("timeout"), { code: "ETIMEDOUT" }), stdout: "", stderr: "", resultPath: f.resultPath, tracePath: f.tracePath, expectedDigest: f.digest });
  }, /spawn error/);
});

test("negative rejects another failed assertion, multiple failures or invalid trace", () => {
  for (const bad of [
    { assertions: [{ assertion: "candidate commit", ok: false, detail: `shown=x expected=${"f".repeat(64)}` }] },
    { assertions: [
      { assertion: "verification manifest digest", ok: false, detail: `shown=aaa expected=${"f".repeat(64)}` },
      { assertion: "candidate commit", ok: false, detail: "shown=x expected=y" },
    ] },
  ]) {
    assert.throws(() => {
      const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
      const f = negativeFixture(dir);
      const r = { verdict: "failed", ...bad };
      fs.writeFileSync(f.resultPath, JSON.stringify(r));
      harness.validateNegativeOutcome({ status: 1, signal: null, error: undefined, stdout: "", stderr: `BROWSER_ASSERTION_FAILED: verification manifest digest: shown=aaa expected=${f.digest}\n`, resultPath: f.resultPath, tracePath: f.tracePath, expectedDigest: f.digest });
    }, /exactly one failed assertion|failed assertion was/);
  }
  assert.throws(() => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-selftest-"));
    const f = negativeFixture(dir);
    fs.writeFileSync(f.tracePath, Buffer.concat([Buffer.from("xxxx"), Buffer.alloc(2048, 0)]));
    harness.validateNegativeOutcome({ status: 1, signal: null, error: undefined, stdout: "", stderr: `BROWSER_ASSERTION_FAILED: verification manifest digest: shown=aaa expected=${f.digest}\n`, resultPath: f.resultPath, tracePath: f.tracePath, expectedDigest: f.digest });
  }, /not a ZIP/);
});
