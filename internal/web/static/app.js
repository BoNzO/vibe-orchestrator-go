"use strict";
// Same-origin dashboard: no CDN, no external requests. Mutations send
// the bearer token from session storage; reads need no auth.
const $ = (id) => document.getElementById(id);
const state = { run: null, routeVersion: 0, lastEvent: 0, source: null, pollTimer: null, pendingId: null, creating: null, refreshing: false, refreshAgain: false };

function token() { return sessionStorage.getItem("vibe-token") || ""; }
$("toggle-token").addEventListener("click", () => {
  const input = $("token");
  const show = input.type === "password";
  input.type = show ? "text" : "password";
  $("toggle-token").textContent = show ? "Hide" : "Show";
});
$("save-token").addEventListener("click", async () => {
  const value = $("token").value;
  const status = $("token-status");
  if (!value) { status.textContent = "paste a token first"; return; }
  try {
    const res = await fetch("/api/v1/auth", { headers: { Authorization: "Bearer " + value } });
    if (!res.ok) {
      status.textContent = "token non valido";
      return;
    }
    sessionStorage.setItem("vibe-token", value);
    $("token").value = "";
    status.textContent = "token valido";
  } catch (e) { status.textContent = "auth check failed: " + e.message; }
});

async function api(path, opts) {
  const res = await fetch(path, opts);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    const err = new Error(body.error || ("HTTP " + res.status));
    err.status = res.status;
    throw err;
  }
  return res.json();
}

function authed(body) {
  return {
    method: "POST",
    headers: { "Content-Type": "application/json", "Authorization": "Bearer " + token() },
    body: JSON.stringify(body || {}),
  };
}

async function loadRuns() {
  const runs = await api("/api/v1/runs");
  const tb = $("runs");
  tb.textContent = "";
  for (const r of runs) {
    const tr = document.createElement("tr");
    const link = document.createElement("a");
    link.href = "#/runs/" + encodeURIComponent(r.id);
    link.textContent = r.id;
    const td0 = document.createElement("td"); td0.appendChild(link);
    const td1 = document.createElement("td"); td1.textContent = r.status;
    const td2 = document.createElement("td"); td2.textContent = r.plan_version_id || "—";
    const td3 = document.createElement("td"); td3.textContent = r.updated_at || "";
    tr.append(td0, td1, td2, td3);
    tb.appendChild(tr);
  }
}

function esc(s) { return String(s); }

async function loadRun(id, version) {
  const rep = await api("/api/v1/runs/" + encodeURIComponent(id));
  if (version !== state.routeVersion) return;
  renderRun(rep);
  state.lastEvent = 0;
  $("events").textContent = "";
  $("btn-pause").disabled = false;
  $("btn-hold").disabled = false;
  $("btn-resume").disabled = false;
  startStream(id);
}

// refreshRun re-renders the report without touching the event log or
// the stream. The live-create page loads during planning (no tasks,
// no approvals yet); state-changing events then refresh the panels
// instead of leaving them empty forever.
async function refreshRun() {
  if (state.refreshing) { state.refreshAgain = true; return; }
  state.refreshing = true;
  try {
    do {
      state.refreshAgain = false;
      const m = location.hash.match(/^#\/runs\/(.+)$/);
      if (!m) return;
      let id;
      try { id = decodeURIComponent(m[1]); } catch (e) { return; }
      const version = state.routeVersion;
      const rep = await api("/api/v1/runs/" + encodeURIComponent(id));
      if (version !== state.routeVersion) return;
      if (state.run && state.run.run_id !== rep.run_id) return;
      renderRun(rep);
    } while (state.refreshAgain);
  } catch (e) { /* keep tailing; the stream will retry */ }
  finally { state.refreshing = false; }
}

function renderRun(rep) {
  state.run = rep;
  $("btn-run").disabled = rep.status !== "ready";
  $("run-title").textContent = "Run " + rep.run_id;
  $("run-meta").textContent = rep.status + " · plan v" + rep.plan_version + " · PRD " + rep.prd_hash + " · events " + rep.events;
  $("log-status").textContent = rep.status;
  const tb = $("tasks");
  tb.textContent = "";
  for (const t of rep.tasks) {
    const tr = document.createElement("tr");
    for (const v of [t.id, t.status, String(t.attempts), t.last_verdict || "—", t.gate_green === true ? "green" : (t.gate_green === false ? "red" : "—")]) {
      const td = document.createElement("td"); td.textContent = v; tr.appendChild(td);
    }
    tb.appendChild(tr);
  }
  const rq = $("reqs");
  rq.textContent = "";
  for (const r of rep.requirements) {
    const li = document.createElement("li");
    li.textContent = r.id + ": " + (r.covered_by.length ? r.covered_by.join(", ") : "UNCOVERED");
    rq.appendChild(li);
  }
  // Requirement evidence is what the reviewers recorded per task: the
  // report carries it, but the table has no room for it.
  const ev = $("evidence");
  ev.textContent = "";
  let anyEvidence = false;
  for (const t of rep.tasks) {
    for (const line of (t.requirement_evidence || [])) {
      const li = document.createElement("li");
      li.textContent = t.id + ": " + line;
      ev.appendChild(li);
      anyEvidence = true;
    }
  }
  if (!anyEvidence) ev.textContent = "No requirement evidence recorded.";
  const ap = $("approvals");
  ap.textContent = "";
  for (const a of rep.pending_approvals) {
    const div = document.createElement("div");
    div.className = "approval";
    div.textContent = a.id + " (" + a.kind + ", risk " + a.risk + ", expires " + a.expires_at + ") ";
    for (const d of ["approve", "reject"]) {
      const b = document.createElement("button");
      b.type = "button";
      b.textContent = d;
      b.addEventListener("click", () => decide(a.id, d, rep.run_id));
      div.appendChild(b);
      div.appendChild(document.createTextNode(" "));
    }
    ap.appendChild(div);
  }
  if (!rep.pending_approvals.length) ap.textContent = "No pending approvals.";
  const st = $("skip-task");
  st.textContent = "";
  for (const t of rep.tasks) {
    if (t.status !== "pending" && t.status !== "ready" && t.status !== "blocked") continue;
    const opt = document.createElement("option");
    opt.value = t.id;
    opt.textContent = t.id + " [" + t.status + "]";
    st.appendChild(opt);
  }
  const b = rep.budget;
  $("budget").textContent = b
    ? "attempts " + b.used_attempts + "/" + b.max_attempts +
      " · replans " + b.used_replans + "/" + b.max_replans +
      " · wall " + b.wall_secs + "s/" + b.max_wall_seconds + "s" +
      " · tokens in/out " + b.input_tokens + "/" + b.output_tokens +
      " · cost " + b.cost
    : "No budget row yet.";
  $("settings").textContent = "Loopback-only dashboard. Mutations require the API token and a same-origin request. No data leaves this host.";
}

function activeRunID() {
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  if (!m || !state.run) return "";
  try { return decodeURIComponent(m[1]) === state.run.run_id ? state.run.run_id : ""; }
  catch (e) { return ""; }
}

async function decide(id, decision, runID) {
  if (activeRunID() !== runID) return;
  try {
    await api("/api/v1/approvals/" + encodeURIComponent(id) + "/decision",
      authed({ decision: decision, reason: $("reason").value || ("dashboard " + decision), actor: "web" }));
    await route();
  } catch (e) { alert("decision failed: " + e.message); }
}

$("btn-pause").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/pause",
      authed({ reason: $("reason").value || "dashboard pause" }));
    await route();
  } catch (e) { alert("pause failed: " + e.message); }
});
$("btn-resume").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/resume", authed({}));
    await refreshRun();
  } catch (e) { alert("resume failed: " + e.message); }
});
$("btn-run").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  $("btn-run").disabled = true;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/run", authed({}));
    await refreshRun();
  } catch (e) { alert("run failed: " + e.message); $("btn-run").disabled = false; }
});
$("btn-hold").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/hold",
      authed({ reason: $("reason").value || "dashboard hold" }));
    await route();
  } catch (e) { alert("hold failed: " + e.message); }
});

$("btn-skip").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  const taskID = $("skip-task").value;
  if (!taskID) { alert("request skip failed: pick a task"); return; }
  try {
    const res = await api("/api/v1/runs/" + encodeURIComponent(runID) + "/skip",
      authed({ task_id: taskID, risk: $("skip-risk").value || "scope", reason: $("skip-reason").value || "", actor: "web" }));
    await route();
    $("skip-status").textContent = "skip requested: " + res.approval + " — decide it in Approvals above";
  } catch (e) { alert("request skip failed: " + e.message); }
});

const LOG_MAX_ROWS = 500;

function logLine(e) {
  let payload = {};
  try { payload = JSON.parse(e.payload_json || "{}"); } catch (_) { /* keep raw below */ }
  switch (e.type) {
    case "agent.tool":
      return "🔧 " + (payload.tool || "?") + " " + (payload.target || "") + " — " + (payload.status || "?") + (payload.error ? " — " + payload.error : "");
    case "agent.text":
      return "💬 " + (payload.text || e.payload_json);
    case "agent.error":
      return "⚠ " + (payload.name || "") + ": " + (payload.message || "");
    case "agent.truncated":
      return "… log truncated (" + (payload.dropped || "?") + " events dropped by the cap)";
    case "run.prompt":
      return "📄 prompt " + (payload.path || "") + " (" + (payload.bytes || "?") + " bytes)";
    case "run.agent_started":
      return "▶ agent " + (payload.agent || "") + " (" + (payload.model || "") + ")";
    case "run.agent_finished":
      return "■ agent " + (payload.agent || "") + " " + (payload.terminal || "") + " " + (payload.duration_ms || "?") + "ms";
    case "run.plan_ready":
      return "✔ plan ready — decide the pending approval in Approvals below";
    case "run.start_failed":
      return "■ run failed to start — " + (payload.reason || e.payload_json);
    case "run.blocked":
      return "■ blocked — " + (payload.reason || e.payload_json);
    default:
      return "#" + e.id + " " + e.type + " " + (e.task_id || "") + " " + e.payload_json;
  }
}

function logClass(e) {
  if (e.type === "agent.tool") {
    try {
      const p = JSON.parse(e.payload_json || "{}");
      return p.status === "completed" ? "tool-ok" : "tool-fail";
    } catch (_) { return ""; }
  }
  if (e.type === "agent.error" || e.type === "run.blocked") return "agent-err";
  return "";
}

// isStateEvent decides whether an event carries a run-state change that
// the report must reflect. High-frequency agent activity (tool calls,
// model text, errors, truncation) and informational markers (prompt,
// agent lifecycle) never trigger a refetch: the state event that follows
// them always does.
function isStateEvent(type) {
  return !type.startsWith("agent.") && type !== "run.prompt" &&
    type !== "run.agent_started" && type !== "run.agent_finished";
}

function appendLogLine(list, e) {
  const li = document.createElement("li");
  li.textContent = logLine(e);
  li.className = logClass(e);
  li.title = e.type + " #" + e.id;
  list.appendChild(li);
  while (list.children.length > LOG_MAX_ROWS) {
    list.removeChild(list.firstChild);
  }
}

function addEvent(e) {
  appendLogLine($("events"), e);
  state.lastEvent = Number(e.id);
  if ($("log-autoscroll").checked) {
    $("events").scrollTop = $("events").scrollHeight;
  }
  // The detail page can open before the run row exists (live create):
  // the first delivered event proves it does, so load it once.
  // Afterwards, state-changing events refresh the report in place so
  // tasks and approvals appear without wiping the log; high-frequency
  // agent activity never triggers a refetch.
  if (state.pendingId) {
    const id = state.pendingId;
    state.pendingId = null;
    loadRun(id, state.routeVersion).catch(() => { /* the run vanished; the events tell the story */ });
  } else if (isStateEvent(e.type)) {
    refreshRun();
  }
}

// Artifact labels are what the buttons actually show: "result" is the
// raw text of a REJECTED plan, not the outcome of a successful run.
const artifactLabels = { plan: "plan prompt", prd: "PRD", result: "rejected plan" };

async function loadArtifact(name) {
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  const id = state.run ? state.run.run_id : (m ? decodeURIComponent(m[1]) : "");
  if (!id) { alert("open a run first"); return; }
  const label = artifactLabels[name] || name;
  try {
    const a = await api("/api/v1/runs/" + encodeURIComponent(id) + "/artifact?name=" + encodeURIComponent(name));
    const panel = $("prompt-panel");
    panel.textContent = "--- " + a.path + " (" + a.bytes + " bytes" + (a.truncated ? ", truncated" : "") + ") ---\n" + a.content;
    panel.hidden = false;
    $("log-status").textContent = label + " loaded";
  } catch (e) {
    // A missing artifact is a normal state (nothing produced it yet):
    // say so inline instead of raising an alert.
    if (e.status === 404) {
      const panel = $("prompt-panel");
      panel.textContent = "No " + label + " for this run.";
      panel.hidden = false;
      $("log-status").textContent = label + " unavailable";
      return;
    }
    alert("artifact failed: " + e.message);
  }
}

// loadFiles shows what the run actually produced: the active plan's
// expected files that exist in the worktree, with their content.
async function loadFiles() {
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  const id = state.run ? state.run.run_id : (m ? decodeURIComponent(m[1]) : "");
  if (!id) { alert("open a run first"); return; }
  const panel = $("prompt-panel");
  try {
    const res = await api("/api/v1/runs/" + encodeURIComponent(id) + "/files");
    if (!res.files || res.files.length === 0) {
      panel.textContent = "No produced files for this run yet.";
      panel.hidden = false;
      $("log-status").textContent = "files: none";
      return;
    }
    let text = "";
    for (const f of res.files) {
      text += "--- " + f.path + " (" + f.bytes + " bytes" + (f.truncated ? ", truncated" : "") + ") ---\n";
      text += f.binary ? "(binary file, not shown)\n\n" : f.content + "\n";
    }
    if (res.truncated) text += "… file list truncated by the server.\n";
    panel.textContent = text;
    panel.hidden = false;
    $("log-status").textContent = res.files.length + " file(s)";
  } catch (e) {
    if (e.status === 404) {
      panel.textContent = "No produced files for this run yet.";
      panel.hidden = false;
      $("log-status").textContent = "files: unavailable";
      return;
    }
    alert("files failed: " + e.message);
  }
}
$("btn-files").addEventListener("click", () => { loadFiles(); });
$("btn-prompt").addEventListener("click", () => { loadArtifact("plan"); });
$("btn-prd-view").addEventListener("click", () => { loadArtifact("prd"); });
$("btn-result").addEventListener("click", () => { loadArtifact("result"); });

function startStream(id) {
  stopStream();
  if (!("EventSource" in window)) { startPoll(id); return; }
  const version = state.routeVersion;
  const src = new EventSource("/api/v1/runs/" + encodeURIComponent(id) + "/events/stream?after=" + state.lastEvent);
  state.source = src;
  src.onmessage = (m) => {
    if (version !== state.routeVersion) return;
    try { addEvent(JSON.parse(m.data)); } catch (e) { /* keep tailing */ }
  };
  src.onerror = () => {
    if (version !== state.routeVersion || state.source !== src) return;
    stopStream(); startPoll(id);
  };
}

function startPoll(id) {
  stopStream();
  const version = state.routeVersion;
  const tick = async () => {
    try {
      const evs = await api("/api/v1/runs/" + encodeURIComponent(id) + "/events?after=" + state.lastEvent + "&limit=100");
      if (version !== state.routeVersion) return;
      for (const e of evs) addEvent(e);
    } catch (e) { /* retry next tick */ }
  };
  tick();
  state.pollTimer = setInterval(tick, 2000);
}

function stopStream() {
  if (state.source) { state.source.close(); state.source = null; }
  if (state.pollTimer) { clearInterval(state.pollTimer); state.pollTimer = null; }
}

function clearRun() {
  state.run = null;
  state.pendingId = null;
  state.lastEvent = 0;
  for (const id of ["run-title", "run-meta", "tasks", "reqs", "evidence", "approvals", "budget", "events", "settings", "skip-status", "prompt-panel"]) {
    $(id).textContent = "";
  }
  $("prompt-panel").hidden = true;
  $("log-status").textContent = "idle";
  $("btn-pause").disabled = true;
  $("btn-hold").disabled = true;
  $("btn-resume").disabled = true;
  $("btn-run").disabled = true;
}

$("back").addEventListener("click", (e) => { e.preventDefault(); location.hash = "#/"; });

$("btn-doctor").addEventListener("click", async () => {
  try {
    const checks = await api("/api/v1/doctor");
    const ul = $("doctor");
    ul.textContent = "";
    for (const c of checks) {
      const li = document.createElement("li");
      li.textContent = (c.ok ? "ok" : "FAIL") + " " + c.name + (c.info ? " — " + c.info : "");
      ul.appendChild(li);
    }
  } catch (e) { alert("pre-flight check failed: " + e.message); }
});

// The file input only fills the textarea: the submit path below stays
// the single way a run is created, so it is the only path tests pin.
$("new-prd-file").addEventListener("change", () => {
  const input = $("new-prd-file");
  if (!window.FileReader || !input.files || !input.files[0]) return;
  const rd = new FileReader();
  rd.onload = () => { $("new-prd").value = String(rd.result || ""); };
  rd.readAsText(input.files[0]);
});

// Adapt runs the converter as a background job: POST returns an id at
// once, the log streams over SSE (polling where EventSource is
// missing) and the snapshot reports the verdict. The pasted PRD is
// never touched — Approve copies the edited result into the PRD box and
// starts the run, Discard drops it.
let adaptJob = null;
let adaptSource = null;
let adaptPoller = null;

function stopAdapt() {
  if (adaptSource) { adaptSource.close(); adaptSource = null; }
  if (adaptPoller) { clearInterval(adaptPoller); adaptPoller = null; }
}

async function pollAdapt() {
  const id = adaptJob;
  if (!id) return;
  let snap;
  try {
    snap = await api("/api/v1/prd/convert/" + encodeURIComponent(id));
  } catch (e) {
    if (adaptJob !== id) return;
    $("adapt-meta").textContent = "adapt failed: " + e.message;
    stopAdapt();
    $("btn-adapt").disabled = false;
    return;
  }
  if (adaptJob !== id) return;
  if (snap.status === "running") {
    $("adapt-meta").textContent = "adapting… model " + snap.model +
      (snap.fallback ? " (architect fallback)" : "") + " · " + (snap.events || 0) + " log events";
    return;
  }
  finishAdapt(snap);
}

function finishAdapt(snap) {
  stopAdapt();
  $("btn-adapt").disabled = false;
  const bits = "model " + snap.model + (snap.fallback ? " (architect fallback)" : "") +
    " · " + snap.duration_ms + "ms · " + snap.events + " log events";
  if (snap.status === "done") {
    $("adapt-meta").textContent = "adapted: " + snap.requirements.length + " requirement(s) · " + bits;
    $("adapt-out").hidden = false;
    $("adapt-out").value = snap.markdown;
    $("btn-adapt-approve").hidden = false;
    $("btn-adapt-discard").hidden = false;
    $("adapt-error-details").hidden = true;
  } else {
    $("adapt-meta").textContent = "adapt failed: " + (snap.error || "conversion failed") + " · " + bits;
    if (snap.markdown) {
      $("adapt-error-raw").textContent = snap.markdown;
      $("adapt-error-details").hidden = false;
    }
    $("btn-adapt-discard").hidden = false;
  }
}

$("btn-adapt").addEventListener("click", async () => {
  const prd = $("new-prd").value.trim();
  if (!prd) { alert("adapt failed: paste a PRD first"); return; }
  stopAdapt();
  adaptJob = null;
  $("adapt-panel").hidden = false;
  $("adapt-log").textContent = "";
  $("adapt-out").hidden = true;
  $("adapt-out").value = "";
  $("adapt-error-details").hidden = true;
  $("btn-adapt-approve").hidden = true;
  $("btn-adapt-discard").hidden = true;
  $("adapt-meta").textContent = "starting…";
  $("btn-adapt").disabled = true;
  let started;
  try {
    started = await api("/api/v1/prd/convert", authed({ prd_markdown: prd }));
  } catch (e) {
    $("adapt-meta").textContent = "adapt failed to start: " + e.message;
    $("btn-adapt").disabled = false;
    return;
  }
  adaptJob = started.id;
  if ("EventSource" in window) {
    adaptSource = new EventSource("/api/v1/prd/convert/" + encodeURIComponent(adaptJob) + "/events/stream?after=0");
    adaptSource.onmessage = (m) => {
      try { appendLogLine($("adapt-log"), JSON.parse(m.data)); } catch (_) { /* keep tailing */ }
    };
    adaptSource.addEventListener("status", () => { pollAdapt(); });
  }
  adaptPoller = setInterval(() => { pollAdapt(); }, 1000);
  await pollAdapt();
});

$("btn-adapt-approve").addEventListener("click", async () => {
  $("new-prd").value = $("adapt-out").value;
  $("adapt-panel").hidden = true;
  await createRun();
});

$("btn-adapt-discard").addEventListener("click", () => {
  stopAdapt();
  adaptJob = null;
  $("adapt-panel").hidden = true;
});

$("btn-create-run").addEventListener("click", () => createRun());

async function createRun() {
  const prd = $("new-prd").value.trim();
  if (!prd) { alert("create run failed: PRD markdown is required"); return; }
  let id = $("new-run-id").value.trim();
  if (!id) {
    id = "run-" + Date.now().toString(36) + "-" + Math.floor(Math.random() * 0xffff).toString(36);
  }
  $("new-prd").value = "";
  $("new-run-id").value = "";
  // The planning POST blocks until the architect finishes, so navigate
  // first: the stream narrates the background work live. POST errors
  // surface as run.blocked in that same stream — except when the run
  // row never gets created (see below).
  state.creating = id;
  location.hash = "#/runs/" + encodeURIComponent(id);
  await route();
  try {
    await api("/api/v1/runs", authed({ run_id: id, prd_markdown: prd }));
  } catch (e) {
    const exists = await api("/api/v1/runs/" + encodeURIComponent(id)).then(() => true, () => false);
    if (!exists) {
      stopStream();
      alert("create run failed: " + e.message);
      location.hash = "#/";
      await route();
      return;
    }
  } finally {
    if (state.creating === id) state.creating = null;
  }
  // Safety net: if the state event arrived before the stream opened,
  // the POST response is the freshest signal we have.
  await refreshRun();
}

async function route() {
  const version = ++state.routeVersion;
  stopStream();
  clearRun();
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  if (m) {
    $("overview").hidden = true;
    $("detail").hidden = false;
    try {
      await loadRun(decodeURIComponent(m[1]), version);
      if (version === state.routeVersion) state.pendingId = null;
    } catch (e) {
      if (version !== state.routeVersion) return;
      // A 404 here has two meanings: a run that does not exist, or a
      // run row not committed yet. Only a create in flight gets the
      // planning panel and the stream; anything else is really missing.
      const id = decodeURIComponent(m[1]);
      if (state.creating === id) {
        state.pendingId = id;
        $("run-title").textContent = "Run " + id + " — planning…";
        startStream(id);
      } else {
        $("run-title").textContent = "Run not found";
      }
    }
  } else {
    $("detail").hidden = true;
    $("overview").hidden = false;
    try { await loadRuns(); } catch (e) { /* offline */ }
  }
}

window.addEventListener("hashchange", route);
route();
