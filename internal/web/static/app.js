"use strict";
// Same-origin dashboard: no CDN, no external requests. Mutations send
// the bearer token from session storage; reads need no auth.
const $ = (id) => document.getElementById(id);
const state = { run: null, lastEvent: 0, source: null, pollTimer: null };

function token() { return sessionStorage.getItem("vibe-token") || ""; }
$("save-token").addEventListener("click", () => {
  sessionStorage.setItem("vibe-token", $("token").value);
  $("token").value = "";
});

async function api(path, opts) {
  const res = await fetch(path, opts);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || ("HTTP " + res.status));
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

async function loadRun(id) {
  const rep = await api("/api/v1/runs/" + encodeURIComponent(id));
  state.run = rep;
  $("run-title").textContent = "Run " + rep.run_id;
  $("run-meta").textContent = rep.status + " · plan v" + rep.plan_version + " · PRD " + rep.prd_hash + " · events " + rep.events;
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
      b.addEventListener("click", () => decide(a.id, d));
      div.appendChild(b);
      div.appendChild(document.createTextNode(" "));
    }
    ap.appendChild(div);
  }
  if (!rep.pending_approvals.length) ap.textContent = "No pending approvals.";
  const b = rep.budget;
  $("budget").textContent = b
    ? "attempts " + b.used_attempts + "/" + b.max_attempts +
      " · replans " + b.used_replans + "/" + b.max_replans +
      " · wall " + b.wall_secs + "s/" + b.max_wall_seconds + "s" +
      " · tokens in/out " + b.input_tokens + "/" + b.output_tokens +
      " · cost " + b.cost
    : "No budget row yet.";
  $("settings").textContent = "Loopback-only dashboard. Mutations require the API token and a same-origin request. No data leaves this host.";
  state.lastEvent = 0;
  $("events").textContent = "";
  startStream(id);
}

async function decide(id, decision) {
  try {
    await api("/api/v1/approvals/" + encodeURIComponent(id) + "/decision",
      authed({ decision: decision, reason: $("reason").value || ("dashboard " + decision), actor: "web" }));
    await route();
  } catch (e) { alert("decision failed: " + e.message); }
}

$("btn-pause").addEventListener("click", async () => {
  try {
    await api("/api/v1/runs/" + encodeURIComponent(state.run.run_id) + "/pause",
      authed({ reason: $("reason").value || "dashboard pause" }));
    await route();
  } catch (e) { alert("pause failed: " + e.message); }
});
$("btn-resume").addEventListener("click", async () => {
  try {
    await api("/api/v1/runs/" + encodeURIComponent(state.run.run_id) + "/resume", authed({}));
    await route();
  } catch (e) { alert("resume failed: " + e.message); }
});

function addEvent(e) {
  const li = document.createElement("li");
  li.textContent = "#" + e.id + " " + e.type + " " + (e.task_id || "") + " " + e.payload_json;
  $("events").appendChild(li);
  state.lastEvent = Number(e.id);
}

function startStream(id) {
  stopStream();
  if (!("EventSource" in window)) { startPoll(id); return; }
  const src = new EventSource("/api/v1/runs/" + encodeURIComponent(id) + "/events/stream?after=" + state.lastEvent);
  state.source = src;
  src.onmessage = (m) => { try { addEvent(JSON.parse(m.data)); } catch (e) { /* keep tailing */ } };
  src.onerror = () => { stopStream(); startPoll(id); };
}

function startPoll(id) {
  stopStream();
  const tick = async () => {
    try {
      const evs = await api("/api/v1/runs/" + encodeURIComponent(id) + "/events?after=" + state.lastEvent + "&limit=100");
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

$("back").addEventListener("click", (e) => { e.preventDefault(); location.hash = "#/"; });

async function route() {
  stopStream();
  const m = location.hash.match(/^#\/runs\/(.+)$/);
  if (m) {
    $("overview").hidden = true;
    $("detail").hidden = false;
    try { await loadRun(decodeURIComponent(m[1])); }
    catch (e) { $("run-title").textContent = "Run not found"; }
  } else {
    $("detail").hidden = true;
    $("overview").hidden = false;
    try { await loadRuns(); } catch (e) { /* offline */ }
  }
}

window.addEventListener("hashchange", route);
route();
