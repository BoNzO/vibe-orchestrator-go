#!/usr/bin/env node
// Optional Mission Control browser proof harness (Phase 2B).
// It is intentionally outside `make check` and CI: it needs Node 22,
// Playwright 1.66.1, its matching Chromium and the video/trace support.
"use strict";

const assert = require("node:assert/strict");
const crypto = require("node:crypto");
const fs = require("node:fs");
const http = require("node:http");
const net = require("node:net");
const os = require("node:os");
const path = require("node:path");
const { spawn, spawnSync } = require("node:child_process");

const REPO = path.resolve(__dirname, "..", "..");
const HARNESS_VERSION = 1;
const PINNED_PLAYWRIGHT = "1.66.1";
const PINNED_NODE_MAJOR = 22;
const PINNED_GO = "1.27.5";
const SCENARIO_RUN_ID = "run-e2e";
const TIMEOUTS = { buildMs: 180000, fixtureMs: 120000, serverStartMs: 15000, navMs: 15000, assertionMs: 10000, shutdownMs: 5000 };

function diag(code, message) {
  const err = new Error(message);
  err.code = code;
  return err;
}

function prerequisite(message) {
  return diag("BROWSER_PREREQUISITE_MISSING", message);
}

function sha256File(file) {
  const h = crypto.createHash("sha256");
  h.update(fs.readFileSync(file));
  return h.digest("hex");
}

function writeJSON(file, value) {
  fs.writeFileSync(file, JSON.stringify(value, null, 2) + "\n", { mode: 0o600 });
}

function ensurePrivateDir(dir) {
  fs.mkdirSync(dir, { recursive: false, mode: 0o700 });
  fs.chmodSync(dir, 0o700);
}

function isInside(parent, candidate) {
  const rel = path.relative(parent, candidate);
  return rel === "" || (!rel.startsWith("..") && !path.isAbsolute(rel));
}

function runCommand(command, args, options) {
  const result = spawnSync(command, args, { encoding: "utf8", timeout: TIMEOUTS.buildMs, ...options });
  if (result.error) throw result.error;
  return result;
}

function checkPrerequisites() {
  const nodeMajor = Number(process.versions.node.split(".")[0]);
  if (nodeMajor !== PINNED_NODE_MAJOR) {
    throw prerequisite(`Node 22 is required (found ${process.version})`);
  }
  let playwright;
  try {
    playwright = require(path.join(__dirname, "node_modules", "playwright"));
  } catch (err) {
    throw prerequisite(`Playwright is not installed in tests/browser; run: cd tests/browser && npm ci && npx playwright install chromium (${err.message})`);
  }
  const pwPkg = JSON.parse(fs.readFileSync(path.join(__dirname, "node_modules", "playwright", "package.json"), "utf8"));
  if (pwPkg.version !== PINNED_PLAYWRIGHT) {
    throw prerequisite(`Playwright ${PINNED_PLAYWRIGHT} is required (found ${pwPkg.version}); run npm ci in tests/browser`);
  }
  const chromiumPath = playwright.chromium.executablePath();
  if (!chromiumPath || !fs.existsSync(chromiumPath)) {
    throw prerequisite(`Playwright Chromium ${PINNED_PLAYWRIGHT} is missing; run: cd tests/browser && npx playwright install chromium`);
  }
  const go = runCommand("go", ["version"], { cwd: REPO });
  if (go.status !== 0 || !new RegExp(`go${PINNED_GO.replaceAll(".", "\\.")}\\b`).test(go.stdout)) {
    throw prerequisite(`Go ${PINNED_GO} is required on PATH (found: ${(go.stdout || go.stderr || "go not found").trim()}); prepend $HOME/sdk/go1.27.5/bin`);
  }
  return { playwright, chromiumPath, goVersion: go.stdout.trim().replace(/^go version /, "") };
}

function gitRevision() {
  const rev = runCommand("git", ["rev-parse", "HEAD"], { cwd: REPO });
  if (rev.status !== 0) throw prerequisite(`cannot read git revision: ${rev.stderr.trim()}`);
  const status = runCommand("git", ["status", "--porcelain"], { cwd: REPO });
  return { revision: rev.stdout.trim(), dirty: status.stdout.trim().length > 0 };
}

function prepareOutDir(requested) {
  let out;
  if (requested) {
    if (!path.isAbsolute(requested)) throw new Error("--out must be absolute");
    const parent = fs.realpathSync(path.dirname(requested));
    out = path.join(parent, path.basename(requested));
    const tmpReal = fs.realpathSync(os.tmpdir());
    if (isInside(REPO, out)) throw new Error("refusing browser evidence directory inside the checkout");
    if (!isInside(tmpReal, out)) throw new Error("browser evidence directory must be under the system temporary directory");
    ensurePrivateDir(out);
  } else {
    out = fs.mkdtempSync(path.join(os.tmpdir(), "vibe-browser-proof-"));
    fs.chmodSync(out, 0o700);
  }
  if (fs.existsSync(path.join(out, "result.json"))) throw new Error("refusing to overwrite an existing browser proof result");
  return out;
}

function buildCandidate(out) {
  const binary = path.join(out, "vibe");
  const env = { ...process.env, GOTOOLCHAIN: "local", GOPROXY: "off", GOWORK: "off" };
  const res = runCommand("go", ["build", "-trimpath", "-buildvcs=false", "-o", binary, "./cmd/vibe"], { cwd: REPO, env });
  if (res.status !== 0) throw new Error(`candidate build failed: ${res.stderr || res.stdout}`);
  fs.chmodSync(binary, 0o700);
  return { binary, sha256: sha256File(binary) };
}

function exportFixtures(scenarioDir, kind) {
  const fixtures = path.join(scenarioDir, "fixtures");
  const logPath = path.join(scenarioDir, "fixtures.log");
  const env = { ...process.env, GOTOOLCHAIN: "local", GOPROXY: "off", GOWORK: "off", VIBE_BROWSER_FIXTURE_OUT: fixtures };
  const res = runCommand("go", ["test", "./internal/web", "-run", "^TestBrowserEvidenceFixtures$", "-count=1", "-v"], {
    cwd: REPO, env, timeout: TIMEOUTS.fixtureMs, maxBuffer: 16 * 1024 * 1024,
  });
  fs.writeFileSync(logPath, (res.stdout || "") + (res.stderr || ""), { mode: 0o600 });
  if (res.status !== 0) throw new Error(`fixture export failed (see ${logPath})`);
  const dir = path.join(fixtures, kind);
  const scenario = JSON.parse(fs.readFileSync(path.join(dir, "scenario.json"), "utf8"));
  if (scenario.run_id !== SCENARIO_RUN_ID) throw new Error(`unexpected fixture run id ${scenario.run_id}`);
  return { dir, scenario, logPath, fixtures };
}

function freePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.once("error", reject);
    srv.listen(0, "127.0.0.1", () => {
      const { port } = srv.address();
      srv.close((err) => (err ? reject(err) : resolve(port)));
    });
  });
}

function httpGet(url, timeoutMs = 2000) {
  return new Promise((resolve) => {
    const req = http.get(url, { timeout: timeoutMs }, (res) => {
      res.resume();
      res.on("end", () => resolve(res.statusCode));
    });
    req.on("error", () => resolve(0));
    req.on("timeout", () => { req.destroy(); resolve(0); });
  });
}

async function startServer(binary, fixtureDir, serverLog, options = {}) {
  const port = options.port || await freePort();
  const startTimeoutMs = options.startTimeoutMs || TIMEOUTS.serverStartMs;
  const token = crypto.randomBytes(32).toString("hex");
  const logFd = fs.openSync(serverLog, "a", 0o600);
  const env = {
    PATH: process.env.PATH || "/usr/bin:/bin",
    HOME: process.env.HOME || os.homedir(),
    TMPDIR: process.env.TMPDIR || os.tmpdir(),
    LANG: "C",
    VIBE_AUTH_TOKEN: token,
  };
  const proc = spawn(binary, ["serve", "--config", "vibe.yaml", "--bind", "127.0.0.1", "--port", String(port)], {
    cwd: fixtureDir, env, stdio: ["ignore", "pipe", "pipe"],
  });
  const origin = `http://127.0.0.1:${port}`;
  let exited = false;
  let exitResult = null;
  const exitPromise = new Promise((resolve) => {
    let settled = false;
    const finish = (value) => {
      if (settled) return;
      settled = true;
      exited = true;
      exitResult = value;
      resolve(value);
    };
    proc.once("exit", (code, signal) => finish({ code, signal }));
    proc.once("error", (err) => finish({ code: null, signal: null, error: err }));
  });
  const capture = (stream, chunk) => {
    try { fs.writeSync(logFd, chunk); } catch { /* log closed */ }
  };
  let stdout = "";
  let stderr = "";
  proc.stdout.on("data", (chunk) => { stdout += chunk.toString("utf8"); capture(proc.stdout, chunk); });
  proc.stderr.on("data", (chunk) => { stderr += chunk.toString("utf8"); capture(proc.stderr, chunk); });
  const bindLine = new RegExp(`^vibe dashboard on http://127\\.0\\.0\\.1:${port}(?:\\s|$)`);
  const stopChild = async () => {
    if (!exited) {
      try { proc.kill("SIGTERM"); } catch { /* already gone */ }
      let timer;
      const timeout = new Promise((resolve) => { timer = setTimeout(() => resolve("timeout"), TIMEOUTS.shutdownMs); });
      const stopped = await Promise.race([exitPromise, timeout]);
      clearTimeout(timer);
      if (stopped === "timeout") {
        try { proc.kill("SIGKILL"); } catch { /* already gone */ }
        await exitPromise;
      }
    }
    try { fs.closeSync(logFd); } catch { /* already closed */ }
  };
  let bindTimer;
  const bound = await new Promise((resolve, reject) => {
    let settled = false;
    const finish = (fn, value) => {
      if (settled) return;
      settled = true;
      clearTimeout(bindTimer);
      fn(value);
    };
    proc.once("error", (err) => finish(reject, new Error(`cannot spawn server: ${err.message}`)));
    proc.once("exit", (code, signal) => finish(reject, new Error(`server exited before confirming bind (code=${code}, signal=${signal}): ${stderr.trim()}`)));
    proc.stdout.on("data", () => {
      for (const line of stdout.split(/\r?\n/)) {
        if (bindLine.test(line.trim())) finish(resolve, line.trim());
      }
    });
    bindTimer = setTimeout(() => finish(reject, new Error(`server did not confirm bind on ${origin} within ${startTimeoutMs} ms: ${stderr.trim()}`)), startTimeoutMs);
  }).catch(async (err) => {
    await stopChild();
    throw err;
  });
  if (!bound) {
    await stopChild();
    throw new Error("server bind confirmation was empty");
  }
  let ready = false;
  const deadline = Date.now() + startTimeoutMs;
  while (Date.now() < deadline && !exited) {
    if (await httpGet(`${origin}/healthz`) === 200) { ready = true; break; }
    await new Promise((r) => setTimeout(r, 100));
  }
  if (!ready) {
    await stopChild();
    throw new Error(`vibe serve did not answer healthz after bind on ${origin}; see ${serverLog}`);
  }
  return {
    origin, token, proc, exitPromise, logFd, port,
    async stop() { await stopChild(); },
  };
}

function cardByTitle(cards, title) {
  const card = cards.find((c) => c.title.toLowerCase() === title.toLowerCase());
  assert.ok(card, `running assertion failed: missing Evidence card "${title}"`);
  return card;
}

async function readEvidenceDom(page) {
  return page.evaluate(() => {
    const cards = [...document.querySelectorAll("#evidence-body .evidence-card")].map((card) => {
      const kv = {};
      card.querySelectorAll(".kv > div").forEach((row) => {
        const dt = row.querySelector("dt");
        const dd = row.querySelector("dd");
        if (dt && dd) kv[dt.textContent.trim()] = dd.textContent.trim();
      });
      return {
        title: (card.querySelector("h3") || {}).textContent?.trim() || "",
        kv,
        pills: [...card.querySelectorAll(".pill")].map((p) => ({ text: p.textContent.trim(), state: p.dataset.state || "" })),
        hints: [...card.querySelectorAll(".hint")].map((h) => h.textContent.trim()),
        text: card.innerText,
      };
    });
    return { status: (document.querySelector("#run-status") || {}).textContent?.trim() || "", cards };
  });
}

function verifyDeliveryManifest(runnerDir, scenario, kind) {
  const manifestPath = path.join(runnerDir, "delivery-manifest.json");
  if (kind === "historical") {
    assert.ok(!fs.existsSync(manifestPath), "historical fixture unexpectedly has a delivery manifest");
    return { present: false };
  }
  assert.ok(fs.existsSync(manifestPath), "current fixture is missing delivery-manifest.json");
  const raw = fs.readFileSync(manifestPath);
  const sha = crypto.createHash("sha256").update(raw).digest("hex");
  assert.equal(sha, scenario.delivery_sha256, "delivery manifest SHA-256 does not match scenario.json");
  const delivery = JSON.parse(raw.toString("utf8"));
  assert.equal(delivery.candidate, scenario.candidate_commit, "delivery candidate does not match scenario.json");
  assert.equal(delivery.completion, scenario.run_status, "delivery completion does not match scenario.json");
  const coverage = (delivery.functional_coverage || []).find((row) => row.requirement_id === scenario.criterion);
  assert.ok(coverage, `delivery manifest lacks functional coverage for ${scenario.criterion}`);
  assert.equal(coverage.satisfied, true, "delivery coverage is not satisfied");
  assert.equal(coverage.status, "VERIFIED", "delivery coverage is not VERIFIED");
  const proof = (coverage.proofs || []).find((p) => p.evidence_digest === scenario.verification_manifest_hash);
  assert.ok(proof, "delivery proof does not link the verification manifest hash in scenario.json");
  assert.equal(proof.candidate_commit, scenario.candidate_commit, "delivery proof candidate does not match scenario.json");
  return {
    present: true, sha256: sha, candidate: delivery.candidate, completion: delivery.completion,
    criterion: coverage.requirement_id, status: coverage.status,
    proof: { test_name: proof.test_name, test_file: proof.test_file, manifest_id: proof.manifest_id, evidence_digest: proof.evidence_digest, candidate_commit: proof.candidate_commit },
  };
}

function validateVideo(file) {
  assert.ok(fs.existsSync(file), `positive video was not saved: ${file}`);
  const size = fs.statSync(file).size;
  assert.ok(size > 1024, `positive video is unexpectedly small (${size} bytes)`);
  const head = fs.readFileSync(file).subarray(0, 4).toString("hex");
  assert.equal(head, "1a45dfa3", "positive video is not a WebM/EBML file");
  return { path: file, bytes: size, sha256: sha256File(file), magic: head };
}

function validateTrace(file) {
  assert.ok(fs.existsSync(file), `negative trace was not saved: ${file}`);
  const size = fs.statSync(file).size;
  assert.ok(size > 1024, `negative trace is unexpectedly small (${size} bytes)`);
  const head = fs.readFileSync(file).subarray(0, 4).toString("hex");
  assert.equal(head, "504b0304", "negative trace is not a ZIP archive");
  const test = spawnSync("unzip", ["-t", file], { encoding: "utf8" });
  if (!test.error && test.status !== 0) throw new Error(`negative trace failed unzip integrity check: ${test.stderr || test.stdout}`);
  return { path: file, bytes: size, sha256: sha256File(file), zipIntegrity: test.error ? "unzip unavailable" : "ok" };
}

async function runScenario({ kind, name, scenarioDir, binary, expectedDigest, recordVideo, recordTrace }) {
  const { playwright } = checkPrerequisites();
  fs.mkdirSync(path.dirname(scenarioDir), { recursive: true, mode: 0o700 });
  if (fs.existsSync(scenarioDir)) {
    if (!fs.statSync(scenarioDir).isDirectory() || fs.readdirSync(scenarioDir).length !== 0) {
      throw new Error(`scenario directory must be new or empty: ${scenarioDir}`);
    }
    fs.chmodSync(scenarioDir, 0o700);
  } else {
    ensurePrivateDir(scenarioDir);
  }
  const fixture = exportFixtures(scenarioDir, kind);
  const scenario = fixture.scenario;
  const assertions = [];
  const check = (assertion, condition, detail) => {
    assertions.push({ assertion, ok: Boolean(condition), detail: detail || "" });
    if (!condition) throw new Error(`BROWSER_ASSERTION_FAILED: ${assertion}${detail ? `: ${detail}` : ""}`);
  };
  const runnerDelivery = verifyDeliveryManifest(fixture.dir, scenario, kind);
  const serverLog = path.join(scenarioDir, "server.log");
  const server = await startServer(binary, fixture.dir, serverLog);
  let browser;
  let context;
  let tracing = false;
  const tracePath = recordTrace ? path.join(scenarioDir, "trace.zip") : null;
  const videoPath = recordVideo ? path.join(scenarioDir, "video.webm") : null;
  const blockedRequests = [];
  try {
    browser = await playwright.chromium.launch({ headless: true });
    const videoDir = recordVideo ? path.join(scenarioDir, "video-raw") : null;
    if (videoDir) ensurePrivateDir(videoDir);
    context = await browser.newContext({
      viewport: { width: 1280, height: 720 },
      serviceWorkers: "block",
      ...(videoDir ? { recordVideo: { dir: videoDir, size: { width: 1280, height: 720 } } } : {}),
    });
    await context.route("**/*", (route) => {
      const url = route.request().url();
      if (url === server.origin || url.startsWith(server.origin + "/")) return route.continue();
      blockedRequests.push(url);
      return route.abort();
    });
    if (recordTrace) {
      await context.tracing.start({ screenshots: true, snapshots: true, sources: false });
      tracing = true;
    }
    const page = await context.newPage();
    page.setDefaultTimeout(TIMEOUTS.assertionMs);
    await page.goto(server.origin + "/v2", { waitUntil: "domcontentloaded", timeout: TIMEOUTS.navMs });
    const runButton = page.locator("#runs-list .run-button", { hasText: SCENARIO_RUN_ID }).first();
    await runButton.waitFor({ state: "visible", timeout: TIMEOUTS.navMs });
    await runButton.click();
    await page.waitForFunction((expected) => (document.querySelector("#run-status") || {}).textContent?.trim() === expected, scenario.run_status, { timeout: TIMEOUTS.navMs });
    await page.locator("#tab-evidence").click();
    await page.locator("#panel-evidence").waitFor({ state: "visible" });
    await page.waitForFunction((hash) => (document.querySelector("#evidence-body") || {}).innerText?.includes(hash), scenario.verification_manifest_hash, { timeout: TIMEOUTS.navMs });
    const dom = await readEvidenceDom(page);
    const candidateCard = cardByTitle(dom.cards, "Candidate");
    const verificationCard = cardByTitle(dom.cards, "Verification");
    const manifestCard = cardByTitle(dom.cards, "Manifest");
    const expected = expectedDigest || scenario.verification_manifest_hash;

    check("run status", dom.status === scenario.run_status, `shown=${dom.status} expected=${scenario.run_status}`);
    check("candidate commit", candidateCard.kv.commit === scenario.candidate_commit, `shown=${candidateCard.kv.commit} expected=${scenario.candidate_commit}`);
    check("verification manifest digest", verificationCard.kv.manifest === expected, `shown=${verificationCard.kv.manifest} expected=${expected}`);
    check("historical delivery manifest store unavailable", manifestCard.text.includes("unavailable") && manifestCard.text.includes("evidence store not configured for the dashboard"), manifestCard.text);
    if (kind === "current") {
      check("full applicability", verificationCard.kv.applicability === "full", `shown=${verificationCard.kv.applicability}`);
      check("applicable evidence", verificationCard.kv.applicable === "yes", `shown=${verificationCard.kv.applicable}`);
      const badge = verificationCard.pills.find((p) => p.text === scenario.criterion && p.state === "clean");
      check("fulfilled criterion", Boolean(badge), `pills=${JSON.stringify(verificationCard.pills)}`);
      check("no historical notice", !verificationCard.hints.some((h) => h.includes("Historical passed manifest")), JSON.stringify(verificationCard.hints));
    } else {
      check("historical evidence notice", verificationCard.hints.some((h) => h.includes("Historical passed manifest: it is not current fulfillment for this candidate.")), JSON.stringify(verificationCard.hints));
      check("not applicable with reason", verificationCard.kv.applicable === `no (${scenario.invalidation_reason})`, `shown=${verificationCard.kv.applicable}`);
      const historicalBadge = verificationCard.pills.some((p) => p.text === scenario.criterion && p.state === "clean");
      assertions.push({ assertion: "historical badge observation", ok: true, detail: historicalBadge ? "historical FR-01 badge present" : "no historical badge" });
    }
    // Leave the evidence panel rendered long enough for a visible video frame.
    await page.waitForTimeout(250);
    const video = recordVideo && page.video() ? page.video() : null;
    await context.close();
    context = null;
    if (recordVideo) {
      assert.ok(video, "Playwright did not provide a video handle");
      await video.saveAs(videoPath);
      const validated = validateVideo(videoPath);
      assertions.push({ assertion: "positive video saved and closed", ok: true, detail: JSON.stringify(validated) });
    }
    const result = {
      name, kind, verdict: "passed", scenario, runner_delivery: runnerDelivery,
      dom: { status: dom.status, candidate: candidateCard.kv, verification: verificationCard.kv, pills: verificationCard.pills, hints: verificationCard.hints, manifest: manifestCard.kv },
      assertions, artifacts: { video: videoPath, trace: null }, blocked_requests: blockedRequests,
    };
    return result;
  } catch (err) {
    // Stop tracing before closing the context so the trace file is flushed.
    let traceArtifact = null;
    if (tracing && recordTrace && context) {
      try {
        await context.tracing.stop({ path: tracePath });
        tracing = false;
        traceArtifact = validateTrace(tracePath);
      } catch (traceErr) {
        err.message += `; trace save failed: ${traceErr.message}`;
      }
    }
    if (context) {
      try { await context.close(); } catch { /* best effort */ }
      context = null;
    }
    err.assertions = assertions;
    err.traceArtifact = traceArtifact;
    throw err;
  } finally {
    if (tracing && recordTrace && context) {
      try { await context.tracing.stop({ path: tracePath }); } catch { /* best effort */ }
    }
    if (context) { try { await context.close(); } catch { /* best effort */ } }
    if (browser) { try { await browser.close(); } catch { /* best effort */ } }
    await server.stop();
  }
}

function validateNegativeOutcome({ status, signal, error, stdout, stderr, resultPath, tracePath, expectedDigest }) {
  const output = `${stdout || ""}${stderr || ""}`;
  const failure = (message) => { throw new Error(`intentional wrong-digest scenario invalid: ${message}`); };
  if (error) failure(`spawn error ${error.code || error.message}`);
  if (status === null) failure(`child terminated without exit code (signal=${signal || "none"})`);
  if (status !== 1) failure(`expected exit 1, got ${status}${signal ? ` signal=${signal}` : ""}`);
  if (signal) failure(`unexpected signal ${signal}`);
  if (!output.includes("BROWSER_ASSERTION_FAILED: verification manifest digest")) failure("expected digest assertion diagnostic missing");
  if (!output.includes(expectedDigest)) failure("wrong expected digest missing from diagnostic");
  let result;
  try { result = JSON.parse(fs.readFileSync(resultPath, "utf8")); } catch (err) { failure(`cannot read structured result: ${err.message}`); }
  if (result.verdict !== "failed") failure(`expected structured verdict failed, got ${result.verdict}`);
  const assertions = Array.isArray(result.assertions) ? result.assertions : [];
  const failed = assertions.filter((a) => !a.ok);
  if (failed.length !== 1) failure(`expected exactly one failed assertion, got ${failed.length}`);
  if (failed[0].assertion !== "verification manifest digest") failure(`failed assertion was ${failed[0].assertion}`);
  if (!failed[0].detail || !failed[0].detail.includes(expectedDigest)) failure("failed assertion detail lacks the wrong expected digest");
  if (!failed[0].detail.includes("shown=") || !failed[0].detail.includes("expected=")) failure("failed assertion detail lacks shown/expected comparison");
  const trace = validateTrace(tracePath);
  return {
    name: "bad-digest", kind: "negative", verdict: "rejected_as_expected",
    expected_exit: 1, actual_exit: 1, expected_assertion: "verification manifest digest",
    expected_digest: expectedDigest, structured_result: resultPath,
    failed_assertions: failed, artifacts: { trace: tracePath }, trace,
  };
}


function publicScenarioSummary(scenario) {
  return {
    run_id: scenario.run_id, run_status: scenario.run_status, candidate_commit: scenario.candidate_commit,
    verified_candidate_commit: scenario.verified_candidate_commit, verification_manifest_hash: scenario.verification_manifest_hash,
    criterion: scenario.criterion, applicable: scenario.applicable, historical: scenario.historical,
    invalidation_reason: scenario.invalidation_reason || "", delivery_sha256: scenario.delivery_sha256 || "",
  };
}

async function runChildScenario(args) {
  const prereqs = checkPrerequisites();
  const out = prepareOutDir(args.out);
  const git = gitRevision();
  const expectedDigest = args.expectedDigest;
  if (!/^[0-9a-f]{64}$/.test(expectedDigest || "")) throw new Error("--expected-digest must be a 64-hex digest");
  let result = {
    schema_version: 1, harness_version: HARNESS_VERSION, generated_at: new Date().toISOString(),
    mode: "single", scenario_kind: args.scenario, vibe_revision: git.revision, vibe_worktree_dirty: git.dirty,
    vibe_binary_path: args.binary, vibe_binary_sha256: sha256File(args.binary),
    node_version: process.version, playwright_version: PINNED_PLAYWRIGHT, go_version: prereqs.goVersion,
    expected_verification_manifest_digest: expectedDigest, verdict: "failed",
  };
  try {
    const scenario = await runScenario({
      kind: args.scenario, name: args.scenario, scenarioDir: out, binary: args.binary,
      expectedDigest, recordVideo: false, recordTrace: true,
    });
    result = { ...result, verdict: "passed", scenario_result: scenario };
    writeJSON(path.join(out, "result.json"), result);
    return 0;
  } catch (err) {
    result.error = err.message;
    result.assertions = err.assertions || [];
        result.artifacts = { trace: path.join(out, "trace.zip") };
    writeJSON(path.join(out, "result.json"), result);
    const line = err.message.startsWith("BROWSER_ASSERTION_FAILED:") ? err.message : `BROWSER_ASSERTION_FAILED: ${err.message}`;
    process.stderr.write(`${line}\n`);
    return 1;
  }
}

async function runMain(args) {
  const prereqs = checkPrerequisites();
  const out = prepareOutDir(args.out || process.env.VIBE_BROWSER_PROOF_OUT || "");
  const git = gitRevision();
  const built = buildCandidate(out);
  const result = {
    schema_version: 1, harness_version: HARNESS_VERSION, generated_at: new Date().toISOString(),
    mode: "full", vibe_revision: git.revision, vibe_worktree_dirty: git.dirty,
    vibe_binary_sha256: built.sha256, node_version: process.version,
    playwright_version: PINNED_PLAYWRIGHT, go_version: prereqs.goVersion,
    chromium_executable: prereqs.chromiumPath, scenarios: [], artifacts: {}, verdict: "failed",
  };
  let exitCode = 0;
  try {
    // Three consecutive positive runs, each with a fresh journal and browser profile.
    for (let i = 1; i <= 3; i += 1) {
      const dir = path.join(out, "scenarios", `current-${i}`);
      const scenarioResult = await runScenario({
        kind: "current", name: `current-${i}`, scenarioDir: dir, binary: built.binary,
        expectedDigest: null, recordVideo: true, recordTrace: false,
      });
      result.scenarios.push(scenarioResult);
      if (!result.artifacts.positive_video) result.artifacts.positive_video = scenarioResult.artifacts.video;
    }
    const historicalDir = path.join(out, "scenarios", "historical");
    const historical = await runScenario({
      kind: "historical", name: "historical", scenarioDir: historicalDir, binary: built.binary,
      expectedDigest: null, recordVideo: false, recordTrace: false,
    });
    result.scenarios.push(historical);

    // Intentional negative: wrong expected digest must exit 1 with only the digest assertion failed.
    const negativeDir = path.join(out, "scenarios", "bad-digest");
    const wrongDigest = "f".repeat(64);
    const negRun = spawnSync(process.execPath, [
      __filename, "--scenario", "current", "--out", negativeDir, "--binary", built.binary,
      "--expected-digest", wrongDigest,
    ], { encoding: "utf8", timeout: TIMEOUTS.fixtureMs + TIMEOUTS.serverStartMs + 60000 });
    const negOutput = `${negRun.stdout || ""}${negRun.stderr || ""}`;
    fs.writeFileSync(path.join(out, "scenarios", "bad-digest.log"), negOutput, { mode: 0o600 });
    const tracePath = path.join(negativeDir, "trace.zip");
    const negative = validateNegativeOutcome({
      status: negRun.status, signal: negRun.signal, error: negRun.error,
      stdout: negRun.stdout, stderr: negRun.stderr,
      resultPath: path.join(negativeDir, "result.json"), tracePath, expectedDigest: wrongDigest,
    });
    result.scenarios.push(negative);
    result.artifacts.negative_trace = tracePath;
    result.verdict = "passed";
  } catch (err) {
    exitCode = 1;
    result.error = err.message;
    process.stderr.write(`BROWSER_PROOF_FAILED: ${err.message}\n`);
  } finally {
    result.finished_at = new Date().toISOString();
    writeJSON(path.join(out, "result.json"), result);
    process.stdout.write(`${JSON.stringify({ verdict: result.verdict, result: path.join(out, "result.json"), output: out, error: result.error || null }, null, 2)}\n`);
  }
  return exitCode;
}

function parseArgs(argv) {
  const args = { scenario: "", out: "", binary: "", expectedDigest: "" };
  for (let i = 0; i < argv.length; i += 1) {
    const flag = argv[i];
    const value = argv[i + 1];
    if (!["--scenario", "--out", "--binary", "--expected-digest"].includes(flag)) throw new Error(`unknown argument ${flag}`);
    if (value === undefined) throw new Error(`missing value for ${flag}`);
    i += 1;
    if (flag === "--scenario") args.scenario = value;
    if (flag === "--out") args.out = value;
    if (flag === "--binary") args.binary = value;
    if (flag === "--expected-digest") args.expectedDigest = value;
  }
  return args;
}

async function main() {
  const args = parseArgs(process.argv.slice(2));
  if (args.scenario) {
    if (!["current", "historical"].includes(args.scenario) || !args.out || !args.binary || !args.expectedDigest) {
      throw diag("BROWSER_PREREQUISITE_MISSING", "single-scenario mode requires --scenario current|historical, --out, --binary and --expected-digest");
    }
    process.exit(await runChildScenario(args));
  }
  if (args.out === "" && process.argv.slice(2).length && process.argv.slice(2)[0] === "--out") throw new Error("missing --out");
  process.exit(await runMain(args));
}

if (require.main === module) {
  main().catch((err) => {
    const prefix = err.code === "BROWSER_PREREQUISITE_MISSING" ? "BROWSER_PREREQUISITE_MISSING" : "BROWSER_PROOF_FAILED";
    process.stderr.write(`${prefix}: ${err.message}\n`);
    process.exit(2);
  });
}

module.exports = { startServer, validateNegativeOutcome, validateTrace, validateVideo, TIMEOUTS };
