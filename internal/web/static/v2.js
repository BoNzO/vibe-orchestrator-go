"use strict";

const $ = (id) => document.getElementById(id);
const ATTENTION = new Set(["awaiting_human", "blocked", "awaiting_plan_approval"]);
const LANES = ["Ready", "Running", "Verifying", "Rework", "Parked", "Approved"];

const state = {
  runs: [],
  selected: null,
  board: null,
  chronology: null,
  evidence: null,
  changes: null,
  tab: "activity",
  provenance: "all",
  timelineProvenance: "all",
  taskFocus: null,
  stream: null,
  refreshTimer: null,
  seq: 0,
};

function el(tag, props, children) {
  const node = document.createElement(tag);
  if (props) {
    for (const [key, value] of Object.entries(props)) {
      if (value === undefined || value === null) continue;
      if (key === "text") node.textContent = String(value);
      else if (key === "class") node.className = value;
      else if (key === "dataset") Object.assign(node.dataset, value);
      else if (key === "attrs") for (const [a, v] of Object.entries(value)) node.setAttribute(a, v);
      else node[key] = value;
    }
  }
  for (const child of children || []) {
    if (child === null || child === undefined) continue;
    node.append(child);
  }
  return node;
}

function chip(provenance) {
  const label = String(provenance || "unknown").replaceAll("_", " ");
  return el("span", { class: "chip", dataset: { provenance }, text: label });
}

function fmtTime(value) {
  if (!value) return "—";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return String(value).slice(0, 19);
  return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

function fmtDay(value) {
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return String(value).slice(0, 10) || "unknown";
  return d.toLocaleDateString([], { year: "numeric", month: "short", day: "2-digit" });
}

function log(level, message) {
  const list = $("console-log");
  const row = el("li", { dataset: { level }, text: `${new Date().toLocaleTimeString()}  ${message}` });
  list.append(row);
  while (list.children.length > 200) list.firstElementChild.remove();
  list.scrollTop = list.scrollHeight;
  $("console-state").textContent = level === "error" ? "error" : "ready";
}

async function api(path) {
  const res = await fetch(path, { headers: { Accept: "application/json" } });
  if (!res.ok) throw new Error(`${path}: HTTP ${res.status}`);
  return res.json();
}

function setConnection(status) {
  const dot = $("live-dot");
  dot.dataset.live = status === "live" ? "on" : status === "error" ? "error" : "off";
  $("live-label").textContent = status;
  $("status-connection").textContent = status;
}

function setRunStatus(status) {
  const node = $("run-status");
  node.textContent = status || "unknown";
  node.dataset.status = status || "unknown";
}

function setRefreshed() {
  $("status-refresh").textContent = `refreshed ${new Date().toLocaleTimeString()}`;
}

async function loadRuns() {
  try {
    state.runs = await api("/api/v1/runs");
    log("info", `loaded ${state.runs.length} run(s)`);
  } catch (err) {
    state.runs = [];
    log("error", err.message);
  }
  renderRuns();
  renderOverview();
  renderAttention();
  if (!state.runs.some((r) => r.id === state.selected)) {
    state.selected = state.runs.length ? state.runs[0].id : null;
  }
  if (state.selected) await loadSelected();
  else clearSelected();
}

async function loadSelected() {
  if (!state.selected) return;
  const id = state.selected;
  const seq = ++state.seq;
  renderRuns();
  try {
    const [board, chronology, evidence, changes] = await Promise.all([
      api(`/api/v1/runs/${encodeURIComponent(id)}/board`),
      api(`/api/v1/runs/${encodeURIComponent(id)}/chronology`),
      api(`/api/v1/runs/${encodeURIComponent(id)}/evidence`),
      api(`/api/v1/runs/${encodeURIComponent(id)}/changes`),
    ]);
    if (seq !== state.seq) return;
    state.board = board;
    state.chronology = chronology;
    state.evidence = evidence;
    state.changes = changes;
    if (state.taskFocus && !board.tasks.some((t) => t.id === state.taskFocus)) state.taskFocus = null;
    $("project-name").textContent = board.project || "—";
    setRunStatus(board.status);
    $("status-run").textContent = board.run_id;
    renderInspector();
    renderAgents();
    renderActivity();
    renderTasks();
    renderEvidence();
    renderChanges();
    renderTimeline();
    setRefreshed();
    log("info", `run ${id}: board, chronology and evidence loaded`);
  } catch (err) {
    if (seq !== state.seq) return;
    log("error", err.message);
    setConnection("error");
  }
}

function clearSelected() {
  state.board = null;
  state.chronology = null;
  state.evidence = null;
  state.changes = null;
  $("project-name").textContent = "—";
  setRunStatus("unknown");
  $("status-run").textContent = "no run";
  $("inspector-body").replaceChildren(el("p", { class: "empty", text: "Select a run." }));
  $("agents-list").replaceChildren();
  $("agents-empty").hidden = false;
  $("activity-list").replaceChildren();
  $("activity-empty").hidden = false;
  $("kanban").replaceChildren();
  $("tasks-empty").hidden = false;
  $("evidence-body").replaceChildren();
  $("changes-body").replaceChildren();
  $("timeline-list").replaceChildren();
  if (state.stream) state.stream.close();
  state.stream = null;
}

function selectRun(id) {
  if (state.selected === id) return;
  state.selected = id;
  state.taskFocus = null;
  openStream(id);
  loadSelected();
}

function renderRuns() {
  const list = $("runs-list");
  list.replaceChildren();
  for (const run of state.runs) {
    const button = el("button", {
      class: "run-button", type: "button",
      attrs: { "aria-current": run.id === state.selected ? "true" : "false" },
      onclick: () => selectRun(run.id),
    }, [
      el("span", { class: "run-line" }, [
        el("span", { class: "dot", dataset: { status: run.status } }),
        el("span", { class: "run-id", text: run.id }),
      ]),
      el("span", { class: "run-meta", text: `${run.status} · ${fmtTime(run.updated_at)}` }),
    ]);
    list.append(el("li", null, [button]));
  }
  $("runs-empty").hidden = state.runs.length > 0;
  $("explorer-run-count").textContent = `${state.runs.length} run${state.runs.length === 1 ? "" : "s"}`;
}

function renderOverview() {
  $("overview-total").textContent = String(state.runs.length);
  $("overview-attention").textContent = String(state.runs.filter((r) => ATTENTION.has(r.status)).length);
}

function renderAttention() {
  const list = $("attention-list");
  list.replaceChildren();
  const flagged = state.runs.filter((r) => ATTENTION.has(r.status));
  for (const run of flagged) {
    const button = el("button", {
      class: "run-button", type: "button",
      onclick: () => selectRun(run.id),
    }, [
      el("span", { class: "run-line" }, [
        el("span", { class: "dot", dataset: { status: run.status } }),
        el("span", { class: "run-id", text: run.id }),
      ]),
      el("span", { class: "run-meta", text: run.status }),
    ]);
    list.append(el("li", null, [button]));
  }
  $("attention-empty").hidden = flagged.length > 0;
}

function renderAgents() {
  const list = $("agents-list");
  list.replaceChildren();
  const agents = state.board ? state.board.agents || [] : [];
  for (const agent of agents) {
    list.append(el("li", { class: "agent-row" }, [
      el("span", { class: "agent-name", text: `${agent.role} · ${agent.model}` }),
      el("span", { class: "agent-state", text: agent.state || "unknown" }),
    ]));
  }
  $("agents-empty").hidden = agents.length > 0;
}

function inspectorCard(title, body) {
  return el("section", { class: "inspector-card" }, [el("h3", { text: title }), body]);
}

function kv(rows) {
  const dl = el("dl", { class: "kv" });
  for (const [key, value, mono] of rows) {
    dl.append(el("div", null, [
      el("dt", { text: key }),
      el("dd", { class: mono === false ? "" : "mono", text: value === null || value === undefined || value === "" ? "—" : String(value) }),
    ]));
  }
  return dl;
}

function renderInspector() {
  const board = state.board;
  const body = $("inspector-body");
  body.replaceChildren();
  $("inspector-scope").textContent = board ? board.run_id : "Run";
  if (!board) {
    body.append(el("p", { class: "empty", text: "Select a run." }));
    return;
  }
  body.append(inspectorCard("Run", kv([
    ["project", board.project],
    ["status", board.status],
    ["attention", board.needs_attention ? "yes" : "no"],
    ["intent (unsettled)", `${board.writer.intent}/${board.writer.max}`],
    ["worker observed", board.writer.observed],
    ["admission", board.quarantine.clean ? "local clean" : "quarantined"],
    ["account continuity", "not verifiable here"],
    ["quarantine", `run ${board.quarantine.run_open} · domain ${board.quarantine.domain_open}`],
    ["clean", board.quarantine.clean ? "yes" : "no"],
  ])));
  if (board.needs_attention) {
    const reasons = el("ul", { class: "reasons" });
    for (const reason of board.attention_reasons || []) reasons.append(el("li", { text: reason }));
    body.append(inspectorCard("Why attention", reasons));
  }
  const budget = board.budget;
  if (budget) {
    const bar = el("div", { class: "budget-bar", attrs: { role: "progressbar", "aria-valuemin": "0", "aria-valuemax": "100", "aria-valuenow": String(budget.percent) } }, [
      el("span", { style: `width:${Math.max(0, Math.min(100, budget.percent))}%` }),
    ]);
    body.append(inspectorCard("Budget", el("div", null, [
      bar,
      kv([
        ["attempts", `${budget.attempts_used}/${budget.attempts_max} (${budget.percent}%)`],
        ["tokens", `${budget.input_tokens} in / ${budget.output_tokens} out`],
        ["cost", `$${Number(budget.cost_usd || 0).toFixed(6)}`],
      ]),
    ])));
  } else {
    body.append(inspectorCard("Budget", el("p", { class: "empty", text: "Unavailable for this run." })));
  }
  const focused = state.taskFocus ? board.tasks.find((t) => t.id === state.taskFocus) : null;
  if (focused) {
    body.append(inspectorCard("Task", kv([
      ["id", focused.id],
      ["title", focused.title, false],
      ["status", focused.status],
      ["lane", focused.lane],
      ["agent", focused.agent],
      ["model", focused.agent_model],
      ["attempts", focused.attempts],
    ])));
  }
  if (board.agents && board.agents.length) {
    const dl = el("dl", { class: "kv" });
    for (const agent of board.agents) {
      dl.append(el("div", null, [
        el("dt", { text: agent.role }),
        el("dd", { text: `${agent.state} · ${agent.model} · ${agent.authority}` }),
      ]));
    }
    body.append(inspectorCard("Agents", dl));
  }
  if (board.last_event) {
    body.append(inspectorCard("Last event", el("div", null, [
      el("div", { class: "mono", text: board.last_event.type }),
      el("div", null, [chip(board.last_event.provenance)]),
      el("div", { class: "muted", text: `${board.last_event.actor || "unknown"} · ${fmtTime(board.last_event.at)}` }),
    ])));
  }
}

function renderActivity() {
  const list = $("activity-list");
  list.replaceChildren();
  const entries = (state.chronology && state.chronology.entries) || [];
  const filtered = state.provenance === "all" ? entries : entries.filter((e) => e.provenance === state.provenance);
  for (const entry of filtered.slice(0, 400)) {
    const row = el("li", { class: "activity-row" }, [
      el("span", { class: "activity-time", text: fmtTime(entry.at) }),
      el("span", null, [chip(entry.provenance)]),
      el("span", { class: "activity-title", text: entry.title }),
      el("span", { class: "activity-actor", text: entry.actor || "unknown" }),
    ]);
    if (entry.detail) row.append(el("span", { class: "activity-detail", text: entry.detail }));
    list.append(row);
  }
  $("activity-empty").hidden = filtered.length > 0;
}

function renderTasks() {
  const board = state.board;
  const kanban = $("kanban");
  kanban.replaceChildren();
  const tasks = board ? board.tasks || [] : [];
  const lanes = new Map(LANES.map((lane) => [lane, []]));
  for (const task of tasks) {
    if (!lanes.has(task.lane)) lanes.set(task.lane, []);
    lanes.get(task.lane).push(task);
  }
  for (const [lane, items] of lanes) {
    if (!items.length) continue;
    const column = el("div", { class: "lane" }, [
      el("h3", null, [el("span", { text: lane }), el("span", { text: String(items.length) })]),
    ]);
    for (const task of items) {
      const card = el("button", {
        class: "card", type: "button",
        attrs: { "aria-pressed": state.taskFocus === task.id ? "true" : "false" },
        onclick: () => {
          state.taskFocus = state.taskFocus === task.id ? null : task.id;
          renderTasks();
          renderInspector();
        },
      }, [
        el("span", { class: "card-title", text: `${task.id} · ${task.title}` }),
        el("span", { class: "card-meta", text: `${task.agent}${task.agent_model ? " · " + task.agent_model : ""}` }),
        el("span", { class: "card-meta", text: `status ${task.status}` }),
      ]);
      if (task.attempts > 0) card.append(el("span", { class: "attempts", text: `${task.attempts} attempt(s)` }));
      if (state.taskFocus === task.id) card.classList.add("task-focus");
      column.append(card);
    }
    kanban.append(column);
  }
  $("tasks-empty").hidden = tasks.length > 0;
}

function renderEvidence() {
  const body = $("evidence-body");
  body.replaceChildren();
  const evidence = state.evidence;
  if (!evidence) {
    body.append(el("p", { class: "empty", text: "Select a run." }));
    return;
  }
  if (!evidence.available) {
    body.append(el("div", { class: "notice" }, [
      el("strong", { text: "Candidate unavailable" }),
      el("p", { text: evidence.reason || "No execution result for this run." }),
    ]));
  }
  const grid = el("div", { class: "evidence-grid" });
  const refCard = (title, ref) => el("div", { class: "evidence-card" }, [
    el("h3", { text: title }),
    ref ? kv([["ref", ref.ref], ["commit", ref.commit]]) : el("p", { class: "empty", text: "not recorded" }),
  ]);
  grid.append(refCard("Checkpoint", evidence.checkpoint));
  grid.append(refCard("Candidate", evidence.candidate));
  grid.append(refCard("Settlement", evidence.settlement));
  body.append(grid);
  body.append(el("div", { class: "evidence-card" }, [
    el("h3", { text: "Manifest" }),
    el("p", { class: "empty", text: evidence.manifest && evidence.manifest.available ? "available" : `unavailable: ${(evidence.manifest && evidence.manifest.reason) || "unknown"}` }),
  ]));
  const v = evidence.verification;
  if (v) {
    const card = el("div", { class: "evidence-card" }, [el("h3", { text: "Verification" })]);
    if (!v.available) {
      card.append(el("p", { class: "empty", text: v.reason || "unavailable" }));
    } else {
      card.append(kv([
        ["status", v.status],
        ["manifest", v.manifest_hash],
        ["criteria", v.criteria_version],
        ["policy", v.policy_version],
        ["applicability", v.applicability_level || "unknown"],
        ["applicable", v.applicable ? "yes" : `no (${v.invalidation_reason || "unknown"})`],
        ["runtime", v.runtime_identity],
        ["dependencies", v.dependency_identity],
        ["protected tests", v.protected_bound ? "bound in manifest" : "not recorded"],
      ]));
      card.append(el("p", { class: "hint", text: "Fulfilled, waived and unfulfilled are reported separately; a waiver never counts as fulfillment." }));
      if (v.historical) {
        card.append(el("p", { class: "hint", text: "Historical passed manifest: it is not current fulfillment for this candidate." }));
      }
      card.append(el("div", null, [
        el("div", { class: "muted", text: "Fulfilled" }),
        el("div", null, (v.fulfilled || []).map((id) => el("span", { class: "pill", dataset: { state: "clean" }, text: id }))),
      ]));
      card.append(el("div", null, [
        el("div", { class: "muted", text: "Unfulfilled" }),
        el("div", null, (v.unfulfilled || []).map((id) => el("span", { class: "pill", dataset: { state: "open" }, text: id }))),
      ]));
      card.append(el("div", null, [
        el("div", { class: "muted", text: "Waived (not fulfillment)" }),
        el("div", null, (v.waived || []).map((id) => el("span", { class: "pill", text: id }))),
      ]));
    }
    body.append(card);
  }
  const effects = evidence.effects || [];
  const card = el("div", { class: "evidence-card" }, [el("h3", { text: `Observed effects (${effects.length})` })]);
  if (effects.length) {
    const table = el("table", { class: "table" }, [
      el("thead", null, [el("tr", null, [
        el("th", { text: "kind" }), el("th", { text: "resource" }), el("th", { text: "state" }), el("th", { text: "identity" }),
      ])]),
    ]);
    const tbody = el("tbody");
    for (const effect of effects) {
      tbody.append(el("tr", null, [
        el("td", { text: effect.kind }),
        el("td", { class: "mono", text: effect.resource }),
        el("td", { text: effect.state }),
        el("td", { class: "mono", text: effect.identity }),
      ]));
    }
    table.append(tbody);
    card.append(table);
  } else {
    card.append(el("p", { class: "empty", text: "No effects recorded." }));
  }
  body.append(card);
  const fencing = evidence.fencing;
  if (fencing) {
    body.append(el("div", { class: "evidence-card" }, [
      el("h3", { text: "Runtime fencing authority" }),
      el("p", { class: "empty", text: fencing.available ? "available" : `not verifiable here: ${fencing.reason || "unknown"}` }),
      el("p", { class: "hint", text: "Observed runtime state is not admission authority. No fencing or reconciliation control is exposed here." }),
    ]));
  }
  const incidents = evidence.incidents || [];
  body.append(el("div", { class: "evidence-card" }, [
    el("h3", { text: `Open incidents (${incidents.length})` }),
    incidents.length
      ? el("div", null, incidents.map((code) => el("span", { class: "pill", dataset: { state: "open" }, text: code })))
      : el("p", { class: "empty", text: "None." }),
  ]));
}

function renderChanges() {
  const body = $("changes-body");
  body.replaceChildren();
  const c = state.changes;
  if (!c) {
    body.append(el("p", { class: "empty", text: "Select a run." }));
    return;
  }
  if (c.baseline_commit || c.candidate_commit || c.manifest_id) {
    body.append(el("div", { class: "evidence-card" }, [
      el("h3", { text: "Binding" }),
      kv([
        ["baseline", c.baseline_commit],
        ["candidate", c.candidate_commit],
        ["manifest", c.manifest_id],
        ["evidence", c.evidence_applicable ? "applicable" : `not applicable (${c.invalidation_reason || "unknown"})`],
      ]),
    ]));
  }
  if (!c.available) {
    body.append(el("div", { class: "notice" }, [
      el("strong", { text: "Diff unavailable" }),
      el("p", { text: c.reason || "No bounded candidate diff for this run." }),
    ]));
    return;
  }
  const files = c.files || [];
  const card = el("div", { class: "evidence-card" }, [el("h3", { text: `Authorized files (${files.length})` })]);
  if (files.length) {
    const table = el("table", { class: "table" }, [
      el("thead", null, [el("tr", null, [el("th", { text: "status" }), el("th", { text: "path" })])]),
    ]);
    const tbody = el("tbody");
    for (const f of files) {
      tbody.append(el("tr", null, [el("td", { text: f.status }), el("td", { class: "mono", text: f.path })]));
    }
    table.append(tbody);
    card.append(table);
  } else {
    card.append(el("p", { class: "empty", text: "No authorized file changed." }));
  }
  body.append(card);
  if (c.diff) {
    if (c.diff_truncated) body.append(el("p", { class: "hint", text: "Diff truncated at the output cap." }));
    body.append(el("pre", { class: "diff", text: c.diff }));
  }
}

function renderTimeline() {
  const root = $("timeline-list");
  root.replaceChildren();
  const all = (state.chronology && state.chronology.entries) || [];
  const entries = state.timelineProvenance === "all" ? all : all.filter((e) => e.provenance === state.timelineProvenance);
  if (!entries.length) {
    root.append(el("p", { class: "empty", text: "No history for this run yet." }));
    return;
  }
  const days = new Map();
  for (const entry of entries) {
    const day = fmtDay(entry.at);
    if (!days.has(day)) days.set(day, []);
    days.get(day).push(entry);
  }
  for (const [day, items] of days) {
    const counts = {};
    for (const item of items) counts[item.provenance] = (counts[item.provenance] || 0) + 1;
    const summary = Object.entries(counts).map(([k, v]) => `${v} ${k.replaceAll("_", " ")}`).join(" · ");
    const block = el("div", { class: "timeline-day" }, [
      el("h3", { text: `${day} — ${summary}` }),
    ]);
    for (const item of items.slice(0, 400)) {
      block.append(el("div", { class: "timeline-entry" }, [
        el("span", { class: "timeline-time", text: fmtTime(item.at) }),
        el("span", null, [chip(item.provenance)]),
        el("span", { class: "timeline-title", text: item.title }),
      ]));
    }
    root.append(block);
  }
}

function openStream(runID) {
  if (state.stream) state.stream.close();
  state.stream = null;
  if (!runID || typeof EventSource === "undefined") {
    setConnection("offline");
    return;
  }
  const stream = new EventSource(`/api/v1/runs/${encodeURIComponent(runID)}/events/stream`);
  state.stream = stream;
  stream.onopen = () => {
    setConnection("live");
    log("info", `stream open for ${runID}`);
  };
  stream.onerror = () => {
    setConnection("error");
    log("error", "stream error; browser will retry");
  };
  stream.onmessage = () => {
    clearTimeout(state.refreshTimer);
    state.refreshTimer = setTimeout(() => loadSelected(), 250);
  };
}

function activateTab(name, focus) {
  state.tab = name;
  for (const tab of document.querySelectorAll('[role="tab"]')) {
    const active = tab.dataset.tab === name;
    tab.setAttribute("aria-selected", active ? "true" : "false");
    tab.tabIndex = active ? 0 : -1;
    const panel = $(tab.getAttribute("aria-controls"));
    if (panel) panel.hidden = !active;
  }
  const active = $(`tab-${name}`);
  if (focus && active) active.focus();
}

function setupTabs() {
  const tabs = [...document.querySelectorAll('[role="tab"]')];
  for (const tab of tabs) {
    tab.addEventListener("click", () => activateTab(tab.dataset.tab, false));
    tab.addEventListener("keydown", (event) => {
      const index = tabs.indexOf(tab);
      let next = null;
      if (event.key === "ArrowRight") next = tabs[(index + 1) % tabs.length];
      if (event.key === "ArrowLeft") next = tabs[(index - 1 + tabs.length) % tabs.length];
      if (event.key === "Home") next = tabs[0];
      if (event.key === "End") next = tabs[tabs.length - 1];
      if (next) {
        event.preventDefault();
        activateTab(next.dataset.tab, true);
      }
    });
  }
  activateTab("activity", false);
}

const SPLITS = { explorer: { css: "--explorer-w", min: 200, max: 480, from: "left" }, inspector: { css: "--inspector-w", min: 240, max: 520, from: "right" } };

function currentWidth(name) {
  const rect = $(name).getBoundingClientRect();
  return Math.round(name === "explorer" ? rect.width : rect.width);
}

function setWidth(name, px) {
  const spec = SPLITS[name];
  const width = Math.max(spec.min, Math.min(spec.max, Math.round(px)));
  document.documentElement.style.setProperty(spec.css, `${width}px`);
  const sep = document.querySelector(`.splitter[data-resize="${name}"]`);
  if (sep) sep.setAttribute("aria-valuenow", String(width));
  return width;
}

function setupSplitters() {
  for (const sep of document.querySelectorAll(".splitter")) {
    const name = sep.dataset.resize;
    const spec = SPLITS[name];
    const saved = Number(localStorage.getItem(`vibe-v2-${name}`));
    if (saved) setWidth(name, saved);
    else setWidth(name, currentWidth(name));
    sep.addEventListener("pointerdown", (event) => {
      event.preventDefault();
      sep.setPointerCapture(event.pointerId);
      const move = (ev) => {
        const px = spec.from === "left" ? ev.clientX : window.innerWidth - ev.clientX;
        setWidth(name, px);
      };
      const up = () => {
        sep.removeEventListener("pointermove", move);
        sep.removeEventListener("pointerup", up);
        localStorage.setItem(`vibe-v2-${name}`, String(currentWidth(name)));
      };
      sep.addEventListener("pointermove", move);
      sep.addEventListener("pointerup", up);
    });
    sep.addEventListener("keydown", (event) => {
      const step = event.shiftKey ? 40 : 16;
      if (event.key === "ArrowLeft") {
        event.preventDefault();
        setWidth(name, currentWidth(name) - step);
      } else if (event.key === "ArrowRight") {
        event.preventDefault();
        setWidth(name, currentWidth(name) + step);
      }
    });
  }
}

function setupConsole() {
  const toggle = $("console-toggle");
  const body = $("console-body");
  toggle.addEventListener("click", () => {
    const open = toggle.getAttribute("aria-expanded") === "true";
    toggle.setAttribute("aria-expanded", open ? "false" : "true");
    body.hidden = open;
    toggle.querySelector("span[aria-hidden]")?.replaceChildren(document.createTextNode(open ? "⌃" : "⌄"));
  });
  $("console-clear").addEventListener("click", () => $("console-log").replaceChildren());
  log("info", "mission control ready");
}

function setupFilters() {
  $("activity-filter").addEventListener("change", (event) => {
    state.provenance = event.target.value;
    renderActivity();
  });
  $("timeline-filter").addEventListener("change", (event) => {
    state.timelineProvenance = event.target.value;
    renderTimeline();
  });
  $("refresh").addEventListener("click", async () => {
    await loadRuns();
  });
}

async function main() {
  setupTabs();
  setupSplitters();
  setupConsole();
  setupFilters();
  setConnection("offline");
  await loadRuns();
  if (state.selected) openStream(state.selected);
}

main().catch((err) => log("error", err.message));
