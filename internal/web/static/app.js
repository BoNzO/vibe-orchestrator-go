"use strict";
// Same-origin dashboard: no CDN, no external requests. Mutations send
// the bearer token from session storage; reads need no auth.
const $ = (id) => document.getElementById(id);
const state = { runFilter: "all", runSearch: "", cachedRuns: [], run: null, routeVersion: 0, lastEvent: 0, source: null, pollTimer: null, pendingId: null, creating: null, refreshing: false, refreshAgain: false };

// Accessible, non-blocking feedback; no external libraries or remote assets.
let toastDismissTimer = null;
function notify(message, tone = "info") {
  const region = $("toast-region");
  region.textContent = "";
  const toast = document.createElement("div");
  toast.className = "toast";
  toast.dataset.tone = tone;
  const symbol = document.createElement("span"); symbol.className = "toast-symbol";
  symbol.textContent = tone === "error" ? "!" : tone === "success" ? "✓" : "i";
  const content = document.createElement("span"); content.textContent = message;
  const close = document.createElement("button"); close.type = "button";
  close.className = "toast-close"; close.setAttribute("aria-label", "Dismiss notification");
  close.textContent = "×"; close.addEventListener("click", () => { region.textContent = ""; });
  toast.append(symbol, content, close); region.appendChild(toast);
  clearTimeout(toastDismissTimer);
  toastDismissTimer = setTimeout(() => { if (toast.isConnected) toast.remove(); }, tone === "error" ? 9000 : 4500);
}
async function withPending(button, work, label = "Working…") {
  if (button.disabled) return;
  const old = button.textContent;
  button.disabled = true; button.classList.add("is-pending");
  button.setAttribute("aria-busy", "true"); button.textContent = label;
  try { return await work(); }
  finally { button.disabled = false; button.classList.remove("is-pending"); button.removeAttribute("aria-busy"); button.textContent = old; }
}
function renderRunSkeleton() {
  $("run-metrics").setAttribute("aria-busy", "true");
  $("runs-table-wrap").setAttribute("aria-busy", "true");
  for (const id of ["metric-total", "metric-active", "metric-complete", "metric-attention"]) {
    $(id).textContent = ""; $(id).classList.add("skeleton", "skeleton-number");
  }
  $("runs-state").hidden = true;
  const table = $("runs"); table.textContent = "";
  for (let n = 0; n < 5; n++) {
    const tr = document.createElement("tr"); tr.className = "skeleton-row";
    for (let c = 0; c < 4; c++) {
      const td = document.createElement("td"); const bar = document.createElement("span");
      bar.className = "skeleton skeleton-bar";
      if (c === 1) bar.classList.add("skeleton-short");
      td.appendChild(bar); tr.appendChild(td);
    }
    table.appendChild(tr);
  }
}
function clearRunSkeleton() {
  $("run-metrics").setAttribute("aria-busy", "false");
  $("runs-table-wrap").setAttribute("aria-busy", "false");
  for (const id of ["metric-total", "metric-active", "metric-complete", "metric-attention"]) $(id).classList.remove("skeleton", "skeleton-number");
}
function showRunState(title, message, buttonLabel, action) {
  $("runs-state").hidden = false;
  $("runs-state-title").textContent = title;
  $("runs-feedback").textContent = message;
  $("runs-state-action").textContent = buttonLabel;
  $("runs-state-action").onclick = action;
}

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
  } catch (e) { status.textContent = "auth check failed: " + unreachable(e).message; }
});

// The dashboard talks to a loopback server, so a dropped connection
// always means the server is down, never the network: say so instead
// of leaking the raw TypeError. The instanceof check is
// realm-sensitive (a foreign TypeError fails it), so match on the
// error name and message as well.
function unreachable(e) {
  const msg = String((e && e.message) || e || "");
  const network = (e instanceof TypeError) || (e && e.name === "TypeError") ||
    /failed to fetch|network error|load failed/i.test(msg);
  return network
    ? new Error("server not reachable — is 'vibe serve' running on 127.0.0.1:8787?")
    : e;
}

async function api(path, opts) {
  let res;
  try {
    res = await fetch(path, opts);
  } catch (e) {
    throw unreachable(e);
  }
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

const ACTIVE_STATES = ["running", "planning", "active", "in_progress"];
const COMPLETE_STATES = ["completed", "done", "succeeded"];
const ATTENTION_STATES = ["blocked", "failed", "error", "held"];
function runStatusTone(value) {
  const status = String(value || "").toLowerCase();
  if (COMPLETE_STATES.includes(status)) return "success";
  if (ACTIVE_STATES.includes(status)) return "active";
  if (["failed", "error"].includes(status)) return "danger";
  if (ATTENTION_STATES.includes(status)) return "warning";
  return "neutral";
}
function displayTimestamp(value) {
  if (!value) return "—";
  const date = new Date(value);
  if (!Number.isFinite(date.getTime())) return String(value);
  return new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(date);
}
function renderRuns() {
  const runs = state.cachedRuns;
  const total = runs.length;
  const count = (statuses) => runs.filter(r => statuses.includes(String(r.status || "").toLowerCase())).length;
  $("metric-total").textContent = String(total);
  $("metric-active").textContent = String(count(ACTIVE_STATES));
  $("metric-complete").textContent = String(count(COMPLETE_STATES));
  $("metric-attention").textContent = String(count(ATTENTION_STATES));
  const query = state.runSearch.trim().toLowerCase();
  const filtered = runs.filter(r => {
    const status = String(r.status || "").toLowerCase();
    const matchesFilter = state.runFilter === "all" ||
      (state.runFilter === "active" && ACTIVE_STATES.includes(status)) ||
      (state.runFilter === "attention" && ATTENTION_STATES.includes(status));
    return matchesFilter && (String(r.id || "").toLowerCase().includes(query) || status.includes(query) || String(r.plan_version_id || "").toLowerCase().includes(query));
  });
  const tb = $("runs");
  tb.textContent = "";
  $("runs-state").hidden = true;
  if (!filtered.length) {
    if (!runs.length) showRunState("A clean slate", "Your first orchestration will appear here with its current status and execution details.", "Create first run", scrollToRunCreate);
    else showRunState("Nothing matches", "Try a different keyword or reset your filters.", "Clear filters", () => {
      $("run-search").value = ""; state.runSearch = ""; state.runFilter = "all";
      document.querySelectorAll("[data-run-filter]").forEach(b => { const selected = b.dataset.runFilter === "all"; b.classList.toggle("is-selected", selected); b.setAttribute("aria-pressed", String(selected)); });
      renderRuns(); $("run-search").focus();
    });
  }
  for (const r of filtered) {
    const tr = document.createElement("tr");
    const link = document.createElement("a");
    link.href = "#/runs/" + encodeURIComponent(r.id);
    link.textContent = r.id;
    const td0 = document.createElement("td"); td0.appendChild(link);
    const badge = document.createElement("span");
    badge.className = "status-badge";
    badge.dataset.tone = runStatusTone(r.status);
    badge.textContent = String(r.status || "unknown").replaceAll("_", " ");
    const td1 = document.createElement("td"); td1.appendChild(badge);
    const td2 = document.createElement("td"); td2.textContent = r.plan_version_id || "—";
    const td3 = document.createElement("td");
    td3.textContent = displayTimestamp(r.updated_at);
    if (r.updated_at) td3.title = String(r.updated_at);
    const del = document.createElement("button");
    del.type = "button"; del.className = "btn-subtle delete-run-inline"; del.textContent = "Delete";
    del.setAttribute("aria-label", "Delete run " + r.id);
    del.addEventListener("click", () => openDeleteDialog(r.id, r.status));
    const td4 = document.createElement("td"); td4.appendChild(del);
    tr.append(td0, td1, td2, td3, td4);
    tb.appendChild(tr);
  }
}
async function loadRuns() {
  const runs = await api("/api/v1/runs");
  state.cachedRuns = Array.isArray(runs) ? runs : [];
  clearRunSkeleton();
  renderRuns();
}
$("run-search").addEventListener("input", e => {
  state.runSearch = e.target.value;
  renderRuns();
});
document.querySelectorAll("[data-run-filter]").forEach(button => {
  button.addEventListener("click", () => {
    state.runFilter = button.dataset.runFilter;
    document.querySelectorAll("[data-run-filter]").forEach(item => {
      const selected = item === button;
      item.classList.toggle("is-selected", selected);
      item.setAttribute("aria-pressed", String(selected));
    });
    renderRuns();
  });
});
$("refresh-runs").addEventListener("click", () => withPending($("refresh-runs"), async () => {
  try { await loadRuns(); notify("Run list is up to date", "success"); }
  catch (e) { notify("Could not refresh runs: " + e.message, "error"); }
}, "Refreshing…"));
function scrollToRunCreate() {
  if (location.hash.startsWith("#/runs/")) location.hash = "#/";
  const dialog = $("new-run-dialog");
  if (!dialog.open) dialog.showModal();
  $("new-run-id").focus();
}
$("new-run-cta").addEventListener("click", e => { e.preventDefault(); scrollToRunCreate(); });
// NOTE: the compat nav (nav-create/nav-activity) was deleted with the
// hidden compat block; its handlers went with it. Do not re-add
// top-level $() bindings without checking the id exists in index.html:
// a null lookup here kills the whole dashboard script at load.

function esc(s) { return String(s); }

async function loadRun(id, version) {
  const rep = await api("/api/v1/runs/" + encodeURIComponent(id));
  if (version !== state.routeVersion) return;
  renderRun(rep);
  state.lastEvent = 0;
  $("events").textContent = "";
  resetInspectorEvents();
  clearTaskEvents();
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
  $("btn-run").hidden = rep.status !== "ready";
  $("btn-pause").hidden = !["running", "planning", "active", "in_progress"].includes(String(rep.status).toLowerCase());
  $("btn-resume").hidden = !["paused", "held", "blocked"].includes(String(rep.status).toLowerCase());
  $("btn-run").disabled = rep.status !== "ready";
  $("run-title").textContent = "Run " + rep.run_id;
  $("run-meta").textContent = rep.status + " · plan v" + rep.plan_version + " · PRD " + rep.prd_hash + " · events " + rep.events;
  $("log-status").textContent = rep.status;
  $("detail").classList.remove("detail-loading");
  renderInspectorSummary(rep);
  renderTaskFlow(rep.tasks);
  renderExecutionTasks(rep);
  $("task-count").textContent = rep.tasks.length + " task" + (rep.tasks.length === 1 ? "" : "s");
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
  if (!anyEvidence) ev.textContent = "Evidence will appear as reviews are completed.";
  // Approvals are rendered on their exact task; run-scoped approvals are separate.
  const ap = $("approvals"); ap.textContent = "";
  renderUnassignedApprovals(rep);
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
    : "No budget row yet — budgets appear once the engine starts working this run.";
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
    await route(); notify("Decision recorded", "success");
  } catch (e) { notify("decision failed: " + e.message, "error"); }
}

$("btn-pause").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/pause",
      authed({ reason: $("reason").value || "dashboard pause" }));
    await route(); notify("Run paused", "success");
  } catch (e) { notify("pause failed: " + e.message, "error"); }
});
$("btn-resume").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/resume", authed({}));
    await refreshRun(); notify("Run resumed", "success");
  } catch (e) { notify("resume failed: " + e.message, "error"); }
});
$("btn-run").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  $("btn-run").disabled = true;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/run", authed({}));
    await refreshRun(); notify("Run started", "success");
  } catch (e) { notify("run failed: " + e.message, "error"); $("btn-run").disabled = false; }
});
// A human review is an explicit, reasoned hold; do not silently send a default reason.
$("btn-hold").addEventListener("click", () => {
  if (!activeRunID()) return;
  $("human-review-reason").value = $("reason").value || "";
  $("human-review-dialog").showModal();
  $("human-review-reason").focus();
});
for (const id of ["close-human-review", "cancel-human-review"]) {
  $(id).addEventListener("click", () => $("human-review-dialog").close());
}
$("confirm-human-review").addEventListener("click", () => withPending($("confirm-human-review"), async () => {
  const runID = activeRunID();
  const reason = $("human-review-reason").value.trim();
  if (!runID) return;
  if (!reason) { notify("Add a reason so the reviewer knows what to check.", "error"); $("human-review-reason").focus(); return; }
  try {
    await api("/api/v1/runs/" + encodeURIComponent(runID) + "/hold", authed({ reason }));
    $("reason").value = reason;
    $("human-review-dialog").close();
    await route(); notify("Run paused for human review", "success");
  } catch (e) { notify("Could not request review: " + e.message, "error"); }
}, "Requesting…"));

$("btn-skip").addEventListener("click", async () => {
  const runID = activeRunID();
  if (!runID) return;
  const taskID = $("skip-task").value;
  if (!taskID) { notify("Choose a task to request a skip", "error"); return; }
  try {
    const res = await api("/api/v1/runs/" + encodeURIComponent(runID) + "/skip",
      authed({ task_id: taskID, risk: $("skip-risk").value || "scope", reason: $("skip-reason").value || "", actor: "web" }));
    await route();
    $("skip-status").textContent = "skip requested: " + res.approval + " — decide it in Approvals above";
  } catch (e) { notify("request skip failed: " + e.message, "error"); }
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
  li.dataset.eventType = e.type || "";
  li.title = e.type + " #" + e.id;
  list.appendChild(li);
  while (list.children.length > LOG_MAX_ROWS) {
    list.removeChild(list.firstChild);
  }
}

function addEvent(e) {
  rememberTaskEvent(e);
  appendLogLine($("events"), e);
  addInspectorTimelineEvent(e);
  filterConsoleEvents();
  scheduleInlineLog();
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
  resetInspectorEvents();
  clearTaskEvents();
  resetInspectorSummary();
  $("detail").classList.remove("detail-loading");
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
  } catch (e) { notify("Diagnostics failed: " + e.message, "error"); }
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

// Run deletion is a confirm-then-DELETE flow: the dialog names the run
// and its status, the server refuses live runs (409), and the list
// refreshes from the local cache. Deleting the open run returns home.
let deleteRunTarget = null;

function openDeleteDialog(id, status) {
  deleteRunTarget = { id, status };
  $("delete-run-text").textContent = `Delete run ${id} (status ${status || "unknown"})?`;
  $("delete-run-dialog").showModal();
}

function authedDelete() {
  return { method: "DELETE", headers: { Authorization: "Bearer " + token() } };
}

$("btn-delete-run").addEventListener("click", () => {
  const id = activeRunID();
  if (!id) { notify("Open a run first.", "error"); return; }
  openDeleteDialog(id, state.run ? state.run.status : "");
});

$("close-delete-run").addEventListener("click", () => { $("delete-run-dialog").close(); deleteRunTarget = null; });
$("btn-delete-cancel").addEventListener("click", () => { $("delete-run-dialog").close(); deleteRunTarget = null; });
$("btn-delete-confirm").addEventListener("click", () => withPending($("btn-delete-confirm"), async () => {
  const target = deleteRunTarget;
  if (!target) return;
  try {
    await api("/api/v1/runs/" + encodeURIComponent(target.id), authedDelete());
  } catch (e) {
    if (e.status === 404) {
      // Already gone (deleted elsewhere): refresh as if it worked.
    } else if (e.status === 409) {
      notify("Run is executing — stop it first.", "error");
      return;
    } else {
      notify("Delete failed: " + unreachable(e).message, "error");
      return;
    }
  }
  $("delete-run-dialog").close();
  deleteRunTarget = null;
  state.cachedRuns = (state.cachedRuns || []).filter((r) => r.id !== target.id);
  renderRuns();
  notify(`Run ${target.id} deleted.`, "success");
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  if (m && decodeURIComponent(m[1]) === target.id) {
    location.hash = "#/";
    await route();
  }
}));

$("btn-create-run").addEventListener("click", () => {
  // The review gate decides here: with review on, the PRD goes to Adapt
  // first and the run is created only by Approve & run. A second
  // listener cannot do this job: on the target, listeners run in
  // registration order, so createRun would already have fired.
  if (reviewCheckbox.checked) { $("btn-adapt").click(); return; }
  createRun();
});

async function createRun() {
  const prd = $("new-prd").value.trim();
  if (!prd) { notify("Add a PRD before creating a run", "error"); $("new-prd").focus(); return; }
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
  $("new-run-dialog").close();
  location.hash = "#/runs/" + encodeURIComponent(id);
  await route();
  try {
    await api("/api/v1/runs", authed({ run_id: id, prd_markdown: prd }));
  } catch (e) {
    const exists = await api("/api/v1/runs/" + encodeURIComponent(id)).then(() => true, () => false);
    if (!exists) {
      stopStream();
      $("new-prd").value = prd;
      $("new-run-id").value = id;
      notify("Create run failed: " + e.message, "error");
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
  closeV5Drawers();
  clearRun();
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  if (m) {
    $("overview").hidden = true;
    $("detail").hidden = false;
    $("detail").classList.add("detail-loading");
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
        $("detail").classList.remove("detail-loading");
        $("run-title").textContent = "Run unavailable";
        $("run-meta").textContent = e.status === 404 ? "This run could not be found. Return to Overview to select another run." : "Unable to load run: " + e.message;
        notify("Could not load this run: " + e.message, "error");
      }
    }
  } else {
    $("detail").hidden = true;
    $("overview").hidden = false;
    renderRunSkeleton();
    try { await loadRuns(); }
    catch (e) {
      clearRunSkeleton(); state.cachedRuns = [];
      for (const id of ["metric-total", "metric-active", "metric-complete", "metric-attention"]) $(id).textContent = "—";
      $("runs").textContent = "";
      showRunState("Unable to load runs", "The local service may be offline or temporarily unreachable. " + e.message, "Try again", () => route());
    }
  }
}

window.addEventListener("hashchange", route);
// Initial routing runs after all inspector and v5 state is initialized.

// Presentation-only enhancements; API and orchestration behavior are unchanged.
// Navigation state needs no sync: the topbar brand links home and the
// detail page carries its own back-link. (The old breadcrumb/nav-link
// sync died with the compat block it addressed.)


// Inspector presentation layer: derived only from the existing run report and event stream.
let inspectorTimelineCount = 0;
let consoleFilter = "all";
const INSPECTOR_TIMELINE_LIMIT = 80;
function resetInspectorSummary() {
  $("inspector-run-status").textContent = "Awaiting run";
  $("inspector-progress-label").textContent = "0%";
  $("inspector-progress").setAttribute("aria-valuenow", "0");
  $("inspector-progress-fill").style.width = "0%";
  $("task-count").textContent = "0 tasks";
  $("task-flow").textContent = "";
}
function renderInspectorSummary(rep) {
  const tasks = Array.isArray(rep.tasks) ? rep.tasks : [];
  const completed = tasks.filter(t => ["done", "completed", "passed", "success", "skipped"].includes(String(t.status).toLowerCase())).length;
  const percent = tasks.length ? Math.round(completed / tasks.length * 100) : 0;
  $("inspector-run-status").textContent = String(rep.status || "unknown").replaceAll("_", " ");
  $("inspector-run-status").dataset.tone = runStatusTone(rep.status);
  $("inspector-progress-label").textContent = percent + "%";
  $("inspector-progress").setAttribute("aria-valuenow", String(percent));
  $("inspector-progress-fill").style.width = percent + "%";
}
function resetInspectorEvents() {
  inspectorTimelineCount = 0;
  if (!$("timeline")) return;
  $("timeline").textContent = "";
  const placeholder = document.createElement("li");
  placeholder.className = "empty-timeline";
  placeholder.textContent = "Waiting for execution events…";
  $("timeline").appendChild(placeholder);
  $("timeline-count").textContent = "0 events";
  $("console-empty").hidden = true;
  $("console-waiting").hidden = false;
}
function addInspectorTimelineEvent(e) {
  $("console-waiting").hidden = true;
  // Agent text/tool logs belong to the console; milestones stay in the timeline.
  if (["agent.text", "agent.tool", "agent.truncated"].includes(e.type)) return;
  const timeline = $("timeline");
  const empty = timeline.querySelector(".empty-timeline");
  if (empty) empty.remove();
  const li = document.createElement("li");
  li.className = "timeline-item";
  if (/error|fail|blocked|reject/.test(e.type)) li.classList.add("timeline-danger");
  else if (/finish|complete|approved|ready|pass/.test(e.type)) li.classList.add("timeline-success");
  const marker = document.createElement("span"); marker.className = "timeline-marker";
  const content = document.createElement("div"); content.className = "timeline-content";
  const top = document.createElement("div"); top.className = "timeline-entry-top";
  const title = document.createElement("strong"); title.textContent = String(e.type || "event").replaceAll("_", " ").replaceAll(".", " / ");
  const number = document.createElement("span"); number.textContent = "#" + e.id;
  top.append(title, number);
  const ts = e.created_at || e.timestamp;
  if (ts) {
    const when = document.createElement("time");
    when.className = "timeline-time";
    when.dateTime = String(ts);
    when.title = String(ts);
    when.textContent = displayTimestamp(ts);
    top.append(when);
  }
  const desc = document.createElement("p"); desc.textContent = logLine(e);
  if (e.task_id) { const task = document.createElement("span"); task.className = "timeline-task"; task.textContent = "Task"; task.title = "Task " + e.task_id; task.dataset.taskId = String(e.task_id); content.appendChild(task); }
  content.prepend(top); content.appendChild(desc); li.append(marker, content);
  timeline.prepend(li);
  while (timeline.children.length > INSPECTOR_TIMELINE_LIMIT) timeline.lastElementChild.remove();
  inspectorTimelineCount += 1;
  $("timeline-count").textContent = inspectorTimelineCount + " milestones";
}
function filterConsoleEvents() {
  const query = $("console-search").value.trim().toLowerCase();
  let count = 0;
  for (const li of $("events").children) {
    const type = li.dataset.eventType || "";
    let matches = consoleFilter === "all" || (consoleFilter === "agent" && type.startsWith("agent.")) ||
      (consoleFilter === "tools" && type === "agent.tool") ||
      (consoleFilter === "errors" && (/error|fail|blocked|reject/.test(type) || li.classList.contains("tool-fail")));
    if (query && !li.textContent.toLowerCase().includes(query)) matches = false;
    li.hidden = !matches;
    if (matches) count++;
  }
  $("console-empty").hidden = count > 0 || $("events").children.length === 0;
  $("console-waiting").hidden = $("events").children.length > 0;
}
for (const button of document.querySelectorAll("[data-console-filter]")) {
  button.addEventListener("click", () => {
    consoleFilter = button.dataset.consoleFilter;
    document.querySelectorAll("[data-console-filter]").forEach(b => {
      const selected = b === button;
      b.classList.toggle("is-active", selected);
      b.setAttribute("aria-pressed", String(selected));
    });
    filterConsoleEvents();
  });
}
$("console-search").addEventListener("input", filterConsoleEvents);
$("console-clear").addEventListener("click", () => {
  $("events").textContent = "";
  filterConsoleEvents();
  notify("Console view cleared. New events will continue to appear.");
});
$("console-copy").addEventListener("click", async () => {
  const visible = [...$("events").children].filter(li => !li.hidden).map(li => li.textContent).join("\n");
  if (!visible) return;
  try { await navigator.clipboard.writeText(visible); $("console-copy").textContent = "Copied"; }
  catch (_) { $("console-copy").textContent = "Copy failed"; }
  setTimeout(() => { $("console-copy").textContent = "Copy"; }, 1600);
});

function renderTaskFlow(tasks) {
  const flow = $("task-flow");
  flow.textContent = "";
  if (!tasks.length) {
    const empty = document.createElement("p"); empty.className = "task-flow-empty";
    empty.textContent = "Task progression appears after planning.";
    flow.appendChild(empty); return;
  }
  const total = tasks.length;
  for (let i = 0; i < total; i++) {
    const t = tasks[i];
    const chip = document.createElement("div");
    chip.className = "task-step";
    chip.dataset.tone = runStatusTone(t.status);
    chip.title = String(t.id) + " · " + String(t.status);
    const index = document.createElement("span"); index.className = "task-step-index";
    index.textContent = String(i + 1).padStart(2, "0");
    const label = document.createElement("div"); label.className = "task-step-label";
    const name = document.createElement("strong"); name.textContent = t.id;
    const status = document.createElement("small"); status.textContent = String(t.status || "unknown").replaceAll("_", " ");
    label.append(name, status); chip.append(index, label); flow.appendChild(chip);
  }
}

// Progressive enhancement: keyboard affordances and accessible motion.
document.addEventListener("keydown", e => {
  const tag = e.target && e.target.tagName;
  if (e.key === "/" && !e.ctrlKey && !e.metaKey && !e.altKey && !["INPUT", "TEXTAREA", "SELECT"].includes(tag) && !e.target.isContentEditable && !$("overview").hidden) {
    e.preventDefault(); $("run-search").focus();
  }
  if (e.key === "Escape" && document.activeElement === $("run-search")) $("run-search").blur();
});

// V5 Simplified Workspace — presentation and contextual interactions.
// Source of truth remains the run report and real SSE/polled events.
const v5TaskEvents = [];
let v5InlineFilter = "all";
let v5CurrentTask = "";
let v5DrawerTask = "";
function clearTaskEvents() { v5TaskEvents.length = 0; v5CurrentTask = ""; }
function rememberTaskEvent(e) {
  v5TaskEvents.push(e);
  if (v5TaskEvents.length > 600) v5TaskEvents.splice(0, v5TaskEvents.length - 600);
}
function v5El(tag, className, text) {
  const n = document.createElement(tag);
  if (className) n.className = className;
  if (text !== undefined) n.textContent = String(text);
  return n;
}
function v5Button(label, callback, className = "btn-secondary") {
  const b = v5El("button", className, label); b.type = "button"; b.addEventListener("click", callback); return b;
}
function v5ApprovalFor(rep, taskId) {
  return (rep.pending_approvals || []).filter(a => a.task_id && a.task_id === taskId);
}
function renderUnassignedApprovals(rep) {
  const el = $("unassigned-approvals"); el.textContent = "";
  const unassigned = (rep.pending_approvals || []).filter(a => !a.task_id || !(rep.tasks || []).some(t => t.id === a.task_id));
  el.hidden = !unassigned.length;
  if (!unassigned.length) return;
  el.append(v5El("h3", "", "Run approvals"), v5El("p", "subtle-text", "These decisions concern the run, or reference a task not present in the active plan."));
  for (const a of unassigned) {
    const row = v5El("div", "orphan-approval");
    row.append(v5El("span", "", `${a.kind} · ${a.id}${a.risk ? " · " + a.risk : ""}`));
    row.append(v5Button("Approve", () => v5ConfirmApproval(a, "approve", rep.run_id), "btn-primary"));
    row.append(v5Button("Reject", () => v5ConfirmApproval(a, "reject", rep.run_id), "btn-danger"));
    el.append(row);
  }
}
function v5ConfirmApproval(approval, decision, runId) {
  const reason = window.prompt(`${decision === "approve" ? "Approve" : "Reject"} ${approval.kind} (${approval.id})\nReason for audit trail (Cancel to abort):`, "");
  if (reason === null) return;
  $("reason").value = reason.trim() || `dashboard ${decision}`;
  decide(approval.id, decision, runId);
}
function v5TaskStatusClass(value) {
  const s = String(value || "").toLowerCase();
  if (["approved", "done", "completed", "succeeded", "passed", "skipped"].includes(s)) return "good";
  if (["running", "active", "executing", "in_progress"].includes(s)) return "running";
  if (["blocked", "failed", "error", "rejected"].includes(s)) return "bad";
  if (["paused", "held"].includes(s)) return "warn";
  return "pending";
}
function renderExecutionTasks(rep) {
  const tb = $("tasks"); tb.textContent = "";
  const tasks = rep.tasks || [];
  const running = tasks.find(t => v5TaskStatusClass(t.status) === "running");
  v5CurrentTask = running ? running.id : "";
  for (const task of tasks) {
    const tr = v5El("tr", "task-record");
    if (task.id === v5CurrentTask) tr.classList.add("is-running");
    const summaryCell = v5El("td", "task-summary-cell");
    const id = v5El("span", "task-id", task.id);
    const title = v5El("strong", "task-title", task.title || task.id);
    const body = v5El("p", "task-full-summary", task.summary || task.description || "Summary unavailable in this report.");
    summaryCell.append(id, title, body);
    const tags = v5El("div", "task-tags");
    tags.append(v5El("span", "task-tag", `${task.attempts || 0} attempt${task.attempts === 1 ? "" : "s"}`));
    if (task.last_verdict) tags.append(v5El("span", "task-tag", `Verdict: ${task.last_verdict}`));
    if (task.gate_green != null) tags.append(v5El("span", "task-tag", `Gate: ${task.gate_green ? "Passed" : "Failed"}`));
    // No separate "View evidence" link: evidence lives one scroll below
    // in the same task drawer that "View results"/"Details" opens.
    summaryCell.append(tags);
    const status = v5El("td", "task-status-cell");
    const rawStatus = String(task.status || "unknown").toLowerCase();
    const statusTone = v5TaskStatusClass(rawStatus);
    const statusLabel = String(task.status || "unknown").replaceAll("_", " ");
    const stateIcon = {good: "✓", running: "◉", bad: "!", warn: "!", pending: "○"}[statusTone];
    const stateBadge = v5El("span", "execution-state execution-state--" + statusTone);
    stateBadge.dataset.status = rawStatus;
    stateBadge.append(v5El("span", "execution-state-icon", stateIcon), v5El("span", "execution-state-label", statusLabel));
    status.append(stateBadge);
    const actions = v5El("td", "task-actions-cell");
    const group = v5El("div", "task-action-group");
    const approvals = v5ApprovalFor(rep, task.id);
    for (const a of approvals) {
      group.append(v5Button("✓ Approve", () => v5ConfirmApproval(a, "approve", rep.run_id), "execution-action execution-action--approve"));
      group.append(v5Button("Reject", () => v5ConfirmApproval(a, "reject", rep.run_id), "execution-action execution-action--reject"));
    }
    if (!approvals.length) group.append(v5Button(["good", "bad"].includes(v5TaskStatusClass(task.status)) ? "View results ↗" : "Details ↗", () => openV5TaskDrawer(task.id), "execution-action execution-action--details"));
    if (["pending", "ready", "blocked"].includes(String(task.status || "").toLowerCase())) {
      const moreAction = v5Button("···", () => openTaskSkip(task.id), "execution-action execution-action--more");
      moreAction.setAttribute("aria-label", "More actions for task " + task.id);
      moreAction.title = "More task actions";
      group.append(moreAction);
    }
    actions.append(group); tr.append(summaryCell, status, actions); tb.append(tr);
    if (task.id === v5CurrentTask) {
      const streamRow = v5El("tr", "task-stream-row");
      const cell = v5El("td", "task-stream-cell"); cell.colSpan = 3;
      const panel = v5El("section", "inline-console");
      const head = v5El("div", "inline-console-head");
      head.append(v5El("strong", "", "Recent activity"), v5El("span", "live-pill", "● LIVE"));
      const toolbar = v5El("div", "inline-console-toolbar");
      for (const [value, label] of [["all", "All events"], ["agent", "Agent"], ["tools", "Tools"], ["errors", "Errors"]]) {
        const b = v5Button(label, () => { v5InlineFilter = value; scheduleInlineLog(); }, "inline-filter");
        b.dataset.inlineFilter = value; b.setAttribute("aria-pressed", String(v5InlineFilter === value)); toolbar.append(b);
      }
      const auto = v5El("label", "inline-autoscroll");
      const check = document.createElement("input"); check.type = "checkbox"; check.id = "inline-autoscroll"; check.checked = $("log-autoscroll").checked;
      check.addEventListener("change", () => { $("log-autoscroll").checked = check.checked; });
      auto.append(check, document.createTextNode(" Auto-scroll")); toolbar.append(auto);
      const list = v5El("ol", "inline-log-list"); list.id = "inline-events";
      panel.append(head, toolbar, list); cell.append(panel); streamRow.append(cell); tb.append(streamRow);
    }
  }
  if (!tasks.length) { const tr = v5El("tr"), td = v5El("td", "table-empty", "Task planning will populate this view automatically."); td.colSpan = 3; tr.append(td); tb.append(tr); }
  renderInlineLog();
  if ($( "task-drawer").open && v5DrawerTask) renderV5TaskDrawer(v5DrawerTask);
}
function v5MatchesInline(e) {
  if (!v5CurrentTask || String(e.task_id || "") !== v5CurrentTask) return false;
  if (v5InlineFilter === "agent") return String(e.type).startsWith("agent.");
  if (v5InlineFilter === "tools") return e.type === "agent.tool";
  if (v5InlineFilter === "errors") return /error|fail|blocked|reject/i.test(e.type) || logClass(e) === "tool-fail";
  return true;
}
// The inline log rebuilds up to a hundred rows per call; agent text
// arrives in bursts, so coalesce rebuilds to one per animation frame.
// Without rAF (tests, old WebViews) it renders synchronously.
let inlineLogQueued = false;
function scheduleInlineLog() {
  if (typeof requestAnimationFrame === "undefined") { renderInlineLog(); return; }
  if (inlineLogQueued) return;
  inlineLogQueued = true;
  requestAnimationFrame(() => { inlineLogQueued = false; renderInlineLog(); });
}
function renderInlineLog() {
  const list = $("inline-events"); if (!list) return;
  const atBottom = list.scrollHeight - list.scrollTop - list.clientHeight < 32;
  list.textContent = "";
  const entries = v5TaskEvents.filter(v5MatchesInline).slice(-100);
  for (const e of entries) {
    const li = v5El("li", logClass(e));
    const ts = e.created_at || e.timestamp || "";
    if (ts) li.append(v5El("time", "log-time", displayTimestamp(ts)));
    li.append(v5El("span", "log-type", String(e.type || "event")), v5El("span", "log-message", logLine(e)));
    list.append(li);
  }
  if (!entries.length) list.append(v5El("li", "inline-empty", v5TaskEvents.length ? "No events match this filter for this task." : "Waiting for this task's events…"));
  document.querySelectorAll("[data-inline-filter]").forEach(b => {
    b.classList.toggle("is-active", b.dataset.inlineFilter === v5InlineFilter);
    b.setAttribute("aria-pressed", String(b.dataset.inlineFilter === v5InlineFilter));
  });
  const check = $("inline-autoscroll");
  if (check && check.checked && atBottom) list.scrollTop = list.scrollHeight;
}
function openV5TaskDrawer(id) {
  v5DrawerTask = id; renderV5TaskDrawer(id);
  if (!$("task-drawer").open) $("task-drawer").showModal();
}
function renderV5TaskDrawer(id) {
  const t = (state.run && state.run.tasks || []).find(x => x.id === id); if (!t) return;
  $("drawer-kicker").textContent = id;
  $("drawer-title").textContent = t.title || id;
  const b = $("task-drawer-body"); b.textContent = "";
  // Summary intentionally lives only in Execution, and is never duplicated in the drawer.
  const meta = v5El("div", "drawer-metadata");
  meta.append(v5El("span", "task-tag", `Status: ${t.status}`), v5El("span", "task-tag", `Attempts: ${t.attempts || 0}`));
  if (t.last_verdict) meta.append(v5El("span", "task-tag", `Verdict: ${t.last_verdict}`));
  b.append(meta);
  const section = v5El("section", "drawer-section");
  section.append(v5El("h3", "", "Evidence"));
  const evid = t.requirement_evidence || [];
  if (!evid.length) section.append(v5El("p", "subtle-text", "No task-specific evidence has been recorded yet."));
  else { const ul = v5El("ul", "evidence-list"); evid.forEach(line => ul.append(v5El("li", "", line))); section.append(ul); }
  b.append(section);
  if (v5TaskEvents.some(e => e.task_id === t.id)) {
    const history = v5El("section", "drawer-section"); history.append(v5El("h3", "", "Task events"));
    const pre = v5El("pre", "task-event-history", v5TaskEvents.filter(e => e.task_id === t.id).slice(-60).map(logLine).join("\n"));
    history.append(pre); b.append(history);
  }
}
let taskSkipTarget = null;
function openTaskSkip(id) {
  // A per-task skip gets its own dialog: reusing the global technical
  // drawer here confused it with Settings, which opens the same view.
  taskSkipTarget = id;
  $("task-skip-task").textContent = id;
  $("task-skip-risk").value = "scope";
  $("task-skip-reason").value = "";
  $("task-skip-dialog").showModal();
}
$("close-task-skip").addEventListener("click", () => { $("task-skip-dialog").close(); taskSkipTarget = null; });
$("btn-task-skip-cancel").addEventListener("click", () => { $("task-skip-dialog").close(); taskSkipTarget = null; });
$("btn-task-skip-confirm").addEventListener("click", () => withPending($("btn-task-skip-confirm"), async () => {
  const runID = activeRunID();
  const taskID = taskSkipTarget;
  if (!runID || !taskID) return;
  const reason = $("task-skip-reason").value.trim();
  if (!reason) { notify("Add a reason so the reviewer knows what to skip.", "error"); $("task-skip-reason").focus(); return; }
  try {
    const res = await api("/api/v1/runs/" + encodeURIComponent(runID) + "/skip",
      authed({ task_id: taskID, risk: $("task-skip-risk").value || "scope", reason, actor: "web" }));
    $("task-skip-dialog").close();
    taskSkipTarget = null;
    await route();
    notify("Skip requested for " + taskID + ": " + res.approval + " — decide it in Approvals.", "success");
  } catch (e) { notify("request skip failed: " + e.message, "error"); }
}));
function openAdvanced(name) {
  $("advanced-title").textContent = name === "summary" ? "Run summary" : name === "artifacts" ? "Artifacts" : "Technical details";
  for (const key of ["summary", "artifacts", "technical"]) $("advanced-view-" + key).hidden = key !== name;
  if (!$("advanced-drawer").open) $("advanced-drawer").showModal();
}
function closeV5Drawers() {
  for (const id of ["task-drawer", "advanced-drawer"]) if ($(id).open) $(id).close();
}
$("open-summary").addEventListener("click", () => openAdvanced("summary"));
$("open-artifacts").addEventListener("click", () => openAdvanced("artifacts"));
// NOTE: the technical view opens from topbar Settings (open-settings);
// do not re-add a run-menu shortcut without removing that one first,
// or the two entries will drift again.
$("open-settings").addEventListener("click", () => openAdvanced("technical"));
$("close-task-drawer").addEventListener("click", () => $("task-drawer").close());
$("close-advanced-drawer").addEventListener("click", () => $("advanced-drawer").close());
$("close-new-run").addEventListener("click", () => $("new-run-dialog").close());
// Existing artifact loaders render into the original hidden prompt panel. Mirror
// their text into the visible artifacts drawer without changing API semantics.
// Mirror the console into the artifacts drawer. Guarded: without a
// MutationObserver (very old WebView, strict test env) the dashboard
// still works, the drawer just does not live-update.
if (typeof MutationObserver !== "undefined") {
  new MutationObserver(() => { $("artifact-view").textContent = $("prompt-panel").textContent; })
    .observe($("prompt-panel"), { childList: true, characterData: true, subtree: true });
}
// Default PRD-review preference is explicit and changeable.
const reviewToggle = v5El("label", "review-toggle");
const reviewCheckbox = document.createElement("input"); reviewCheckbox.type = "checkbox"; reviewCheckbox.id = "prd-review-enabled"; reviewCheckbox.checked = true;
reviewToggle.append(reviewCheckbox, document.createTextNode("Review and adapt the PRD with an agent before running"));
$("adapt-panel").before(reviewToggle);
function v5UpdateCreateLabel() { $("btn-create-run").textContent = reviewCheckbox.checked ? "Review PRD →" : "Create run →"; }
reviewCheckbox.addEventListener("change", v5UpdateCreateLabel); v5UpdateCreateLabel();
// Closing the dialog never creates or changes a run.
for (const id of ["new-run-dialog", "task-drawer", "advanced-drawer", "delete-run-dialog", "task-skip-dialog"]) {
  $(id).addEventListener("click", event => {
    if (event.target === $(id)) $(id).close();
  });
}

// Initialize once after all presentation state declarations.
route();
