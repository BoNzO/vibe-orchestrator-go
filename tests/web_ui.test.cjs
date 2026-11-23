const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const app = fs.readFileSync(path.join(__dirname, "..", "internal", "web", "static", "app.js"), "utf8");

function runRow(id, status) {
  return { id, status: status || "running", plan_version_id: "pv-1", updated_at: "2026-11-23T12:00:00Z" };
}

function report(id) {
  return {
    run_id: id, status: "running", plan_version: 1, prd_hash: "hash",
    events: 0, tasks: [], requirements: [], pending_approvals: [], budget: null,
  };
}

// Dispatch every click listener in registration order, then drain the
// microtask queue: app chains (route, render, POST) are pure microtasks
// in tests, so one macrotask settles them deterministically.
async function isVisible(node) {
  let n = node;
  while (n) {
    if (n.hidden) return false;
    n = n.parentNode;
  }
  return true;
}

async function fire(node, event) {
  for (const fn of (node.listeners.click || [])) {
    fn({ target: node, preventDefault() {}, stopImmediatePropagation() {}, ...(event || {}) });
  }
  await new Promise((r) => setImmediate(r));
}

function dashboard(hash, fetch) {
  const elements = new Map();
  // Minimal DOM shim: the app uses standard DOM APIs (classList,
  // dataset, attributes, focus, scrollIntoView, remove) that the tests
  // never assert on, so they are faithful no-ops here.
  function makeNode(id) {
      const node = {
        hidden: false, disabled: false, value: "", open: false, children: [], listeners: {},
        parentNode: null,
        dataset: {}, style: {}, isConnected: false,
        classList: { add() {}, remove() {}, toggle() {}, contains() { return false; } },
        // Like a browser, keep every listener and fire in order:
        // collapsing to the last one hid the double-handler bug.
        addEventListener(type, fn) { (this.listeners[type] = this.listeners[type] || []).push(fn); },
        removeEventListener() {},
        appendChild(child) { child.parentNode = node; this.children.push(child); return child; },
        append(...children) { for (const c of children) c.parentNode = node; this.children.push(...children); },
        prepend(...children) { for (const c of children) c.parentNode = node; this.children.unshift(...children); },
        removeChild(child) { const i = node.children.indexOf(child); if (i >= 0) node.children.splice(i, 1); child.parentNode = null; return child; },
        remove() { if (node.parentNode) node.parentNode.removeChild(node); },
        setAttribute() {},
        removeAttribute() {},
        getAttribute() { return null; },
        hasAttribute() { return false; },
        focus() {}, blur() {},
        click() { for (const fn of (node.listeners.click || [])) fn({ target: node, preventDefault() {}, stopImmediatePropagation() {} }); },
        scrollIntoView() {},
        querySelector() { return null; },
        querySelectorAll() { return []; },
        before(...siblings) {
          const parent = node.parentNode;
          if (!parent) return;
          const at = parent.children.indexOf(node);
          for (const sib of siblings) sib.parentNode = parent;
          parent.children.splice(at < 0 ? parent.children.length : at, 0, ...siblings);
        },
        replaceChildren(...children) { for (const c of node.children) c.parentNode = null; node.children = [...children]; for (const c of children) c.parentNode = node; },
        closest(selector) {
          const match = (el) => {
            if (selector.startsWith("#")) return el.id === selector.slice(1);
            if (selector.startsWith(".")) return (el.className || "").split(/\\s+/).includes(selector.slice(1));
            return false;
          };
          let n = node;
          while (n) { if (match(n)) return n; n = n.parentNode; }
          return null;
        },
        showModal() { node.open = true; },
        close() { node.open = false; },
      };
      // Register under assigned ids too: the app creates some nodes
      // (review checkbox, inline console) and sets their id afterwards.
      let nodeId = id;
      Object.defineProperty(node, "id", {
        get() { return nodeId; },
        set(v) { nodeId = v; elements.set(v, node); },
        configurable: true,
      });
      Object.defineProperty(node, "firstChild", { get() { return node.children[0] || null; } });
      Object.defineProperty(node, "lastElementChild", { get() { return node.children[node.children.length - 1] || null; } });
      let content = "";
      Object.defineProperty(node, "textContent", {
        get() { return content; },
        set(value) { content = value; for (const c of this.children) c.parentNode = null; this.children = []; },
      });
      elements.set(id, node);
    return node;
  }
  // Pre-register every id in the markup, hidden flags included: like a
  // browser, getElementById returns null for unknown ids instead of
  // conjuring nodes. Unknown ids assigned at runtime (inline console,
  // review checkbox) register themselves through the id setter above.
  // A dangling $("...") in the app now fails here exactly as it would
  // in the browser, instead of passing against thin air.
  const markup = fs.readFileSync(path.join(__dirname, "..", "internal", "web", "static", "index.html"), "utf8");
  for (const m of markup.matchAll(/<[^>]*\bid="([^"]+)"[^>]*>/g)) {
    if (!elements.has(m[1])) {
      const node = makeNode(m[1]);
      if (/\bhidden\b/.test(m[0])) node.hidden = true;
      elements.set(m[1], node);
    }
  }
  function element(id) {
    return elements.get(id) || null;
  }
  const context = vm.createContext({
    document: {
      getElementById: element,
      createElement: () => makeNode(Symbol()),
      createTextNode: (text) => ({ textContent: text }),
      querySelector: () => null,
      querySelectorAll: () => [],
      addEventListener() {},
      removeEventListener() {},
      activeElement: null,
    },
    navigator: { clipboard: { writeText: async () => {} } },
    window: { addEventListener() {}, prompt: () => "" },
    MutationObserver: class { constructor() {} observe() {} disconnect() {} },
    location: { hash },
    sessionStorage: { getItem: () => "test-token", setItem() {} },
    fetch,
    EventSource: class { close() {} },
    setInterval: () => 1,
    clearInterval() {},
    setTimeout: () => 1,
    clearTimeout() {},
    alert(message) { throw new Error(message); },
  });
  // Start the app and drain the microtask queue, so the initial route
  // (and its first render) always completes before the test asserts.
  // This keeps the tests independent of whatever statement the bundle
  // happens to end with.
  async function start() {
    vm.runInContext(app, context);
    await new Promise((r) => setImmediate(r));
  }
  return { context, elements, start, route: () => vm.runInContext("route()", context) };
}

test("a failed run navigation cannot mutate the previously displayed run", async () => {
  const requests = [];
  const ui = dashboard("#/runs/r1", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    return { ok: false, status: 404, json: async () => ({ error: "missing" }) };
  });
  await ui.start();
  ui.context.location.hash = "#/runs/missing";
  await ui.route();
  assert.equal(ui.elements.get("run-title").textContent, "Run unavailable");
  assert.equal(vm.runInContext("state.run", ui.context), null);
  assert.equal(ui.elements.get("btn-pause").disabled, true);
  assert.equal(ui.elements.get("approvals").children.length, 0);
  await fire(ui.elements.get("btn-pause"));
  assert.equal(requests.filter((r) => r.options?.method === "POST").length, 0);
});

test("an older run response cannot replace a newer route", async () => {
  let resolveOld;
  const requests = [];
  const ui = dashboard("#/", (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs/old") return new Promise((resolve) => { resolveOld = resolve; });
    if (url === "/api/v1/runs/new") return Promise.resolve({ ok: true, json: async () => report("new") });
    if (url === "/api/v1/runs/new/pause") return Promise.resolve({ ok: true, json: async () => ({}) });
    return Promise.resolve({ ok: true, json: async () => [] });
  });
  await ui.start();
  ui.context.location.hash = "#/runs/old";
  const older = ui.route();
  ui.context.location.hash = "#/runs/new";
  await ui.route();
  resolveOld({ ok: true, json: async () => report("old") });
  await older;
  assert.equal(ui.elements.get("run-title").textContent, "Run new");
  assert.equal(vm.runInContext("state.run.run_id", ui.context), "new");
  await fire(ui.elements.get("btn-pause"));
  assert.equal(requests.filter((r) => r.options?.method === "POST")[0].url, "/api/v1/runs/new/pause");
});

test("create run posts the PRD and navigates to the client run id", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs" && options?.method === "POST") {
      const body = JSON.parse(options.body);
      assert.match(body.run_id, /^run-/);
      assert.match(body.prd_markdown, /FR-01/);
      return { ok: true, json: async () => ({ run: body.run_id, plan_version: 1, plan_version_id: "pv-1", approval: "ap-9", tasks: ["t1"] }) };
    }
    const m = url.match(/^\/api\/v1\/runs\/([^/]+)$/);
    if (m) return { ok: true, json: async () => report(decodeURIComponent(m[1])) };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("prd-review-enabled").checked = false`, ui.context);
  vm.runInContext(`$("new-prd").value = "| FR-01 | P0 | test | done |"`, ui.context);
  await fire(ui.elements.get("btn-create-run"));
  const id = decodeURIComponent(ui.context.location.hash.split("/").pop());
  assert.match(id, /^run-/);
  assert.equal(ui.elements.get("run-title").textContent, "Run " + id);
  const posts = requests.filter((r) => r.options?.method === "POST");
  assert.equal(posts.length, 1);
  assert.equal(posts[0].url, "/api/v1/runs");
});

test("create run streams planning live before the POST resolves", async () => {
  let postResolve;
  let runExists = false;
  const ui = dashboard("#/", (url, options) => {
    if (url === "/api/v1/runs" && options?.method === "POST") {
      return new Promise((resolve) => { postResolve = resolve; });
    }
    const m = url.match(/^\/api\/v1\/runs\/([^/]+)$/);
    if (m) {
      if (!runExists) return Promise.resolve({ ok: false, status: 404, json: async () => ({ error: "not found" }) });
      return Promise.resolve({ ok: true, json: async () => report(m[1]) });
    }
    return Promise.resolve({ ok: true, json: async () => [] });
  });
  await ui.start();
  vm.runInContext(`$("prd-review-enabled").checked = false`, ui.context);
  vm.runInContext(`$("new-prd").value = "| FR-01 | P0 | test | done |"`, ui.context);
  const created = fire(ui.elements.get("btn-create-run"));
  const id = decodeURIComponent(ui.context.location.hash.split("/").pop());
  assert.match(id, /^run-/);
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.match(ui.elements.get("run-title").textContent, /planning/);
  // The run row commits: the first streamed event reloads the detail.
  runExists = true;
  vm.runInContext(`addEvent({id:1, type:"run.created", task_id:"", payload_json:"{}"})`, ui.context);
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(ui.elements.get("run-title").textContent, "Run " + id);
  postResolve({ ok: true, json: async () => ({ run: id }) });
  await created;
});

test("create run failing before the run exists alerts", async () => {
  const ui = dashboard("#/", (url, options) => {
    if (url === "/api/v1/runs" && options?.method === "POST") {
      return Promise.resolve({ ok: false, status: 422, json: async () => ({ error: "bad prd" }) });
    }
    return Promise.resolve({ ok: false, status: 404, json: async () => ({ error: "not found" }) });
  });
  await ui.start();
  vm.runInContext(`$("prd-review-enabled").checked = false`, ui.context);
  vm.runInContext(`$("new-prd").value = "| FR-01 | P0 | test | done |"`, ui.context);
  await fire(ui.elements.get("btn-create-run"));
  const toastText = ui.elements.get("toast-region").children
    .map((t) => t.children.map((c) => c.textContent).join(" ")).join(" ");
  assert.match(toastText, /bad prd/);
  assert.equal(ui.elements.get("new-prd").value, "| FR-01 | P0 | test | done |");
  assert.equal(ui.context.location.hash, "#/");
});

test("create run refuses an empty PRD without any request", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url) => {
    requests.push({ url });
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("prd-review-enabled").checked = false`, ui.context);
  await fire(ui.elements.get("btn-create-run"));
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs" && r.options?.method === "POST").length, 0);
  assert.ok(ui.elements.get("toast-region").children.length > 0);
});

test("task shortcut opens its own skip dialog, not the technical drawer", async () => {
  const ui = dashboard("#/runs/r1", async (url) => {
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  vm.runInContext(`openTaskSkip("t9")`, ui.context);
  assert.equal(ui.elements.get("task-skip-dialog").open, true);
  assert.equal(ui.elements.get("task-skip-task").textContent, "t9");
  assert.equal(ui.elements.get("advanced-drawer").open, false);
});

test("task skip dialog confirms a skip for its own task", async () => {
  const requests = [];
  const ui = dashboard("#/runs/r1", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    if (url === "/api/v1/runs/r1/skip" && options?.method === "POST") {
      const body = JSON.parse(options.body);
      assert.equal(body.task_id, "t9");
      assert.equal(body.risk, "scope");
      assert.equal(body.reason, "dropped");
      assert.equal(body.actor, "web");
      return { ok: true, json: async () => ({ approval: "ap-7" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  vm.runInContext(`openTaskSkip("t9")`, ui.context);
  vm.runInContext(`$("task-skip-reason").value = "dropped"`, ui.context);
  await fire(ui.elements.get("btn-task-skip-confirm"));
  const posts = requests.filter((r) => r.url === "/api/v1/runs/r1/skip" && r.options?.method === "POST");
  assert.equal(posts.length, 1);
  assert.equal(ui.elements.get("task-skip-dialog").open, false);
  const toast = ui.elements.get("toast-region").children.map((t) => t.children.map((c) => c.textContent).join(" ")).join(" ");
  assert.match(toast, /t9.*ap-7/);
});

test("task skip dialog needs a reason and cancels cleanly", async () => {
  const requests = [];
  const ui = dashboard("#/runs/r1", async (url) => {
    requests.push({ url });
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  vm.runInContext(`openTaskSkip("t9")`, ui.context);
  await fire(ui.elements.get("btn-task-skip-confirm"));
  assert.equal(requests.filter((r) => r.url.endsWith("/skip") && r.options?.method === "POST").length, 0);
  const toastText = ui.elements.get("toast-region").children.map((t) => t.children.map((c) => c.textContent).join(" ")).join(" ");
  assert.match(toastText, /reason/);
  await fire(ui.elements.get("btn-task-skip-cancel"));
  assert.equal(ui.elements.get("task-skip-dialog").open, false);
  assert.equal(requests.filter((r) => String(r.url).endsWith("/skip")).length, 0);
});

test("skip request posts the selected skippable task", async () => {
  const requests = [];
  const rep = {
    run_id: "r1", status: "running", plan_version: 1, prd_hash: "hash", events: 1,
    tasks: [
      { id: "t1", title: "One", status: "ready", attempts: 0 },
      { id: "t2", title: "Two", status: "approved", attempts: 1, last_verdict: "APPROVE", gate_green: true },
      { id: "t3", title: "Three", status: "running", attempts: 1 },
    ],
    requirements: [], pending_approvals: [], budget: null,
  };
  const ui = dashboard("#/runs/r1", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => rep };
    if (url === "/api/v1/runs/r1/skip") {
      const body = JSON.parse(options.body);
      assert.equal(body.task_id, "t1");
      assert.equal(body.risk, "low value");
      assert.equal(body.reason, "dropped");
      assert.equal(body.actor, "web");
      return { ok: true, json: async () => ({ approval: "ap-7" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  const sel = ui.elements.get("skip-task");
  assert.equal(sel.children.length, 1);
  assert.equal(sel.children[0].value, "t1");
  vm.runInContext(`$("skip-task").value = "t1"; $("skip-risk").value = "low value"; $("skip-reason").value = "dropped";`, ui.context);
  await fire(ui.elements.get("btn-skip"));
  const posts = requests.filter((r) => r.options?.method === "POST" && r.url.endsWith("/skip"));
  assert.equal(posts.length, 1);
  assert.match(ui.elements.get("skip-status").textContent, /ap-7/);
});

test("pre-flight panel renders the doctor checks", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url) => {
    requests.push({ url });
    if (url === "/api/v1/doctor") {
      return { ok: true, json: async () => ([
        { name: "config", ok: true, info: "validated at startup" },
        { name: "opencode", ok: false, info: "probe: missing" },
      ]) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await fire(ui.elements.get("btn-doctor"));
  assert.equal(requests.filter((r) => r.url === "/api/v1/doctor").length, 1);
  const items = ui.elements.get("doctor").children.map((li) => li.textContent);
  assert.deepEqual(items, ["ok config — validated at startup", "FAIL opencode — probe: missing"]);
});

test("token toggle reveals and masks the field", async () => {
  const ui = dashboard("#/", async () => ({ ok: true, json: async () => ({}) }));
  await ui.start();
  vm.runInContext(`$("token").type = "password"`, ui.context);
  await fire(ui.elements.get("toggle-token"));
  assert.equal(vm.runInContext(`$("token").type`, ui.context), "text");
  assert.equal(ui.elements.get("toggle-token").textContent, "Hide");
  await fire(ui.elements.get("toggle-token"));
  assert.equal(vm.runInContext(`$("token").type`, ui.context), "password");
  assert.equal(ui.elements.get("toggle-token").textContent, "Show");
});

test("save token validates before storing", async () => {
  const ui = dashboard("#/", async (url, options) => {
    if (url === "/api/v1/auth") {
      const ok = options?.headers?.Authorization === "Bearer good-token";
      return ok
        ? { ok: true, json: async () => ({ ok: true }) }
        : { ok: false, status: 401, json: async () => ({ error: "unauthorized" }) };
    }
    return { ok: true, json: async () => ({}) };
  });
  await ui.start();
  vm.runInContext(`$("token").value = "bad-token"`, ui.context);
  await fire(ui.elements.get("save-token"));
  assert.equal(ui.elements.get("token-status").textContent, "token non valido");
  assert.equal(vm.runInContext(`$("token").value`, ui.context), "bad-token");
  vm.runInContext(`$("token").value = "good-token"`, ui.context);
  await fire(ui.elements.get("save-token"));
  assert.equal(ui.elements.get("token-status").textContent, "token valido");
  assert.equal(vm.runInContext(`$("token").value`, ui.context), "");
});

test("api maps a dropped connection to an actionable error", async () => {
  const ui = dashboard("#/", async () => { throw new TypeError("Failed to fetch"); });
  await ui.start();
  await assert.rejects(
    vm.runInContext(`api("/api/v1/runs")`, ui.context),
    /server not reachable.*vibe serve.*127\.0\.0\.1:8787/
  );
});

test("token check reports an unreachable server instead of the raw error", async () => {
  const ui = dashboard("#/", async () => { throw new TypeError("Failed to fetch"); });
  await ui.start();
  vm.runInContext(`$("token").value = "abc"`, ui.context);
  await fire(ui.elements.get("save-token"));
  assert.match(ui.elements.get("token-status").textContent, /server not reachable/);
});

test("agent log renders tool and text rows with badges", async () => {
  const ui = dashboard("#/", async () => ({ ok: true, json: async () => ({}) }));
  await ui.start();
  vm.runInContext(`addEvent({id:1, type:"run.prompt", task_id:"", payload_json:'{"path":"prompts/plan.md","bytes":10}'})`, ui.context);
  vm.runInContext(`addEvent({id:2, type:"agent.tool", task_id:"", payload_json:'{"tool":"read","target":"a.md","status":"completed"}'})`, ui.context);
  vm.runInContext(`addEvent({id:3, type:"agent.tool", task_id:"", payload_json:'{"tool":"edit","target":"b.md","status":"denied"}'})`, ui.context);
  vm.runInContext(`addEvent({id:4, type:"agent.text", task_id:"", payload_json:'{"text":"hello"}'})`, ui.context);
  const rows = ui.elements.get("events").children.map((li) => li.textContent);
  assert.deepEqual(rows, [
    "📄 prompt prompts/plan.md (10 bytes)",
    "🔧 read a.md — completed",
    "🔧 edit b.md — denied",
    "💬 hello",
  ]);
  const classes = ui.elements.get("events").children.map((li) => li.className);
  assert.deepEqual(classes, ["", "tool-ok", "tool-fail", ""]);
});

test("agent log caps rows and loads the prompt panel", async () => {
  const ui = dashboard("#/runs/r1", async (url) => {
    if (url === "/api/v1/runs/r1/artifact?name=plan") {
      return { ok: true, json: async () => ({ name: "plan", path: "prompts/plan.md", bytes: 12, truncated: false, content: "PROMPT-BODY" }) };
    }
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  for (let i = 1; i <= 505; i++) {
    vm.runInContext(`addEvent({id:${i}, type:"agent.text", task_id:"", payload_json:'{"text":"x"}'})`, ui.context);
  }
  assert.equal(ui.elements.get("events").children.length, 500);
  await vm.runInContext(`loadArtifact("plan")`, ui.context);
  assert.match(ui.elements.get("prompt-panel").textContent, /PROMPT-BODY/);
  assert.equal(ui.elements.get("prompt-panel").hidden, false);
});

function reportReady(id) {
  const r = report(id);
  r.status = "awaiting_plan_approval";
  r.plan_version = 1;
  r.tasks = [{ id: "t1", status: "pending", attempts: 0, last_verdict: null, gate_green: null }];
  r.requirements = [{ id: "FR-01", covered_by: ["t1"] }];
  r.pending_approvals = [{ id: "ap-1", kind: "plan_approval", risk: "scope", expires_at: "tomorrow" }];
  return r;
}

test("state events refresh the run report without wiping the log", async () => {
  let planReady = false;
  const requests = [];
  const ui = dashboard("#/runs/r9", (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs/r9" && !options?.method) {
      return Promise.resolve({ ok: true, json: async () => (planReady ? reportReady("r9") : report("r9")) });
    }
    return Promise.resolve({ ok: true, json: async () => [] });
  });
  await ui.start();
  await ui.route();
  assert.equal(ui.elements.get("tasks").children.length, 1);
  assert.match(ui.elements.get("tasks").children[0].children[0].textContent, /Task planning will populate/);
  assert.equal(ui.elements.get("approvals").children.length, 0);
  assert.equal(ui.elements.get("unassigned-approvals").hidden, true);
  const gets = () => requests.filter((r) => r.url === "/api/v1/runs/r9" && !r.options?.method).length;
  const baseline = gets();
  vm.runInContext(`addEvent({id:1, type:"run.agent_started", task_id:"", payload_json:'{"agent":"architect","model":"m"}'})`, ui.context);
  vm.runInContext(`addEvent({id:2, type:"agent.tool", task_id:"", payload_json:'{"tool":"read","target":"a.md","status":"completed"}'})`, ui.context);
  await new Promise((r) => setImmediate(r));
  assert.equal(gets(), baseline);
  planReady = true;
  vm.runInContext(`addEvent({id:3, type:"run.plan_ready", task_id:"", payload_json:'{"plan_version_id":"pv-1"}'})`, ui.context);
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(gets(), baseline + 1);
  assert.equal(ui.elements.get("tasks").children.length, 1);
  assert.equal(ui.elements.get("unassigned-approvals").hidden, false);
  const orphans = ui.elements.get("unassigned-approvals").children
    .map((c) => (c.children || []).map((g) => g.textContent).join(" ")).join(" ");
  assert.match(orphans, /ap-1/);
  const lines = ui.elements.get("events").children.map((li) => li.textContent);
  assert.ok(lines.some((l) => l.includes("architect") && l.includes("agent")));
  assert.ok(lines.some((l) => l.includes("plan ready")));
});

test("missing artifact shows an inline note instead of an alert", async () => {
  const ui = dashboard("#/runs/r1", async (url) => {
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    if (url === "/api/v1/runs/r1/artifact?name=result") {
      return { ok: false, status: 404, json: async () => ({ error: "artifact not available" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  await vm.runInContext(`loadArtifact("result")`, ui.context);
  assert.match(ui.elements.get("prompt-panel").textContent, /No rejected plan for this run\./);
  assert.equal(ui.elements.get("prompt-panel").hidden, false);
  assert.equal(ui.elements.get("log-status").textContent, "rejected plan unavailable");
});

test("run button is enabled only for ready runs and posts to run", async () => {
  const requests = [];
  const ui = dashboard("#/runs/r1", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs/r1" && !options?.method) {
      return { ok: true, json: async () => ({ ...report("r1"), status: "ready" }) };
    }
    if (url === "/api/v1/runs/r1/run") {
      assert.equal(options.method, "POST");
      assert.ok(options.headers.Authorization.startsWith("Bearer "));
      return { ok: true, json: async () => ({ run: "r1", status: "started" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  assert.equal(ui.elements.get("btn-run").disabled, false);
  await fire(ui.elements.get("btn-run"));
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs/r1/run").length, 1);

  const ui2 = dashboard("#/runs/r2", async (url) => {
    if (url === "/api/v1/runs/r2" && !url.includes("/run")) {
      return { ok: true, json: async () => report("r2") };
    }
    return { ok: true, json: async () => [] };
  });
  await ui2.start();
  await ui2.route();
  assert.equal(ui2.elements.get("btn-run").disabled, true);
});

test("files view shows produced files and flags binaries", async () => {
  const ui = dashboard("#/runs/r1", async (url) => {
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    if (url === "/api/v1/runs/r1/files") {
      return { ok: true, json: async () => ({ run: "r1", truncated: false, files: [
        { path: "greeting.txt", bytes: 6, content: "hello\n" },
        { path: "bin.dat", bytes: 5, binary: true },
      ] }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  await vm.runInContext(`loadFiles()`, ui.context);
  const text = ui.elements.get("prompt-panel").textContent;
  assert.match(text, /greeting\.txt \(6 bytes\)/);
  assert.match(text, /hello/);
  assert.match(text, /bin\.dat \(5 bytes\)/);
  assert.match(text, /binary file, not shown/);
  assert.equal(ui.elements.get("log-status").textContent, "2 file(s)");
});

test("run report renders requirement evidence", async () => {
  const rep = report("r1");
  rep.tasks = [{
    id: "t1", status: "approved", attempts: 1, last_verdict: "approve", gate_green: true,
    requirement_evidence: ["greeting.txt has one hello line", "gate green"],
  }];
  const ui = dashboard("#/runs/r1", async (url) => {
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => rep };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  const items = ui.elements.get("evidence").children.map((li) => li.textContent);
  assert.ok(items.some((l) => l.startsWith("t1: ") && l.includes("greeting.txt has one hello line")));
  assert.ok(items.some((l) => l.includes("gate green")));
});

test("adapt streams the job, then approve copies the edit and starts the run", async () => {
  const requests = [];
  const done = { id: "c1", status: "done", agent: "prd-converter", model: "m", fallback: true,
    prompt_bytes: 10, session: "s", markdown: "| FR-01 | P0 | x | y |", requirements: ["FR-01"],
    error: "", duration_ms: 1200, events: 2 };
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/prd/convert" && options.method === "POST") {
      assert.ok(options.headers.Authorization.startsWith("Bearer "));
      assert.match(JSON.parse(options.body).prd_markdown, /raw prd/);
      return { ok: true, json: async () => ({ id: "c1", status: "running" }) };
    }
    if (url === "/api/v1/prd/convert/c1") return { ok: true, json: async () => done };
    if (url === "/api/v1/runs" && options?.method === "POST") {
      assert.match(JSON.parse(options.body).prd_markdown, /EDITED/);
      return { ok: true, json: async () => ({ run: "run-x" }) };
    }
    const m = url.match(/^\/api\/v1\/runs\/([^/]+)$/);
    if (m) return { ok: true, json: async () => report(decodeURIComponent(m[1])) };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("new-prd").value = "raw prd"`, ui.context);
  await fire(ui.elements.get("btn-adapt"));
  // The panel shows the adapted document for review; the original PRD
  // is untouched until Approve.
  assert.equal(ui.elements.get("adapt-out").value, "| FR-01 | P0 | x | y |");
  assert.equal(ui.elements.get("new-prd").value, "raw prd");
  assert.match(ui.elements.get("adapt-meta").textContent, /adapted: 1 requirement/);
  assert.match(ui.elements.get("adapt-meta").textContent, /architect fallback/);
  assert.match(ui.elements.get("adapt-meta").textContent, /1200ms/);
  assert.equal(ui.elements.get("btn-adapt-approve").hidden, false);
  // Edit, then Approve starts the run with the edited text.
  vm.runInContext(`$("adapt-out").value = "EDITED | FR-01 |"`, ui.context);
  await fire(ui.elements.get("btn-adapt-approve"));
  const posts = requests.filter((r) => r.url === "/api/v1/runs" && r.options?.method === "POST");
  assert.equal(posts.length, 1);
});

test("review gate routes Create to Adapt, never to a run", async () => {
  const requests = [];
  const done = { id: "c9", status: "done", agent: "prd-converter", model: "m", fallback: false,
    prompt_bytes: 10, session: "s", markdown: "| FR-01 | P0 | x | y |", requirements: ["FR-01"],
    error: "", duration_ms: 400, events: 0 };
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/prd/convert" && options?.method === "POST") {
      return { ok: true, json: async () => ({ id: "c9", status: "running" }) };
    }
    if (url === "/api/v1/prd/convert/c9") return { ok: true, json: async () => done };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  assert.equal(vm.runInContext(`reviewCheckbox.checked`, ui.context), true);
  vm.runInContext(`$("new-prd").value = "| FR-01 | P0 | x | y |"`, ui.context);
  await fire(ui.elements.get("btn-create-run"));
  // The review gate opens Adapt instead of creating the run: no run
  // POST may fire, exactly one conversion POST must.
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs" && r.options?.method === "POST").length, 0);
  assert.equal(requests.filter((r) => r.url === "/api/v1/prd/convert" && r.options?.method === "POST").length, 1);
  assert.equal(ui.elements.get("adapt-panel").hidden, false);
  assert.equal(ui.elements.get("adapt-out").value, "| FR-01 | P0 | x | y |");
  assert.equal(ui.elements.get("new-prd").value, "| FR-01 | P0 | x | y |");
});

test("review off creates the run directly without converting", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs" && options?.method === "POST") {
      return { ok: true, json: async () => ({ run: "run-x" }) };
    }
    const m = url.match(/^\/api\/v1\/runs\/([^/]+)$/);
    if (m) return { ok: true, json: async () => report(decodeURIComponent(m[1])) };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("prd-review-enabled").checked = false`, ui.context);
  vm.runInContext(`$("adapt-panel").hidden = true`, ui.context);
  vm.runInContext(`$("new-prd").value = "| FR-01 | P0 | x | y |"`, ui.context);
  await fire(ui.elements.get("btn-create-run"));
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs" && r.options?.method === "POST").length, 1);
  assert.equal(requests.filter((r) => r.url === "/api/v1/prd/convert").length, 0);
  assert.equal(ui.elements.get("adapt-panel").hidden, true);
});

// The compat-storage era taught us that passing tests mean nothing when
// the app writes into display:none nodes: the harness auto-creates any
// id, so only the markup can prove the live surfaces are visible.
// This pins both: single occurrence nested in the visible detail
// section, plus events actually landing there at runtime.
test("live surfaces live in the visible detail section", async () => {
  const html = fs.readFileSync(path.join(__dirname, "..", "internal", "web", "static", "index.html"), "utf8");
  // No duplicate ids: getElementById returns the first match, so a
  // duplicate silently wires the app to the wrong node.
  const seen = new Set();
  for (const m of html.matchAll(/id="([^"]+)"/g)) {
    assert.ok(!seen.has(m[1]), `duplicate id="${m[1]}" in index.html`);
    seen.add(m[1]);
  }
  // Every static $() lookup must resolve in the markup (dynamic ids
  // assigned at runtime are exempt): a dangling lookup throws at load
  // in the browser and kills the whole dashboard.
  const assigned = new Set([...app.matchAll(/\.id\s*=\s*"([^"]+)"/g)].map((m) => m[1]));
  for (const m of new Set([...app.matchAll(/\$\("([^"]+)"\)/g)].map((m) => m[1]))) {
    if (assigned.has(m)) continue;
    assert.ok(html.includes(`id="${m}"`), `$("${m}") has no matching element in index.html`);
  }
  assert.ok(!html.includes("compat-storage"), "no hidden compat block");
  const detailAt = html.indexOf('id="detail"');
  const dialogAt = html.indexOf('id="delete-run-dialog"');
  assert.ok(detailAt >= 0 && dialogAt > detailAt);
  const live = ["events", "timeline", "task-flow", "console-search", "log-autoscroll",
    "prompt-panel", "timeline-count", "console-empty", "console-waiting", "log-status",
    "console-copy", "console-clear", "task-flow", "inspector-progress", "task-count"];
  for (const id of live) {
    assert.equal(html.split(`id="${id}"`).length - 1, 1, `${id} must exist exactly once`);
    const at = html.indexOf(`id="${id}"`);
    assert.ok(at > detailAt && at < dialogAt, `${id} must live in the visible detail section`);
  }
  const ui = dashboard("#/runs/r1", async (url) => {
    if (url === "/api/v1/runs/r1") return { ok: true, json: async () => report("r1") };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  assert.equal(ui.elements.get("detail").hidden, false);
  vm.runInContext(`addEvent({id:1, type:"agent.tool", task_id:"", payload_json:'{"tool":"read","target":"a.md","status":"completed"}'})`, ui.context);
  assert.ok(ui.elements.get("events").children.length > 0);
  vm.runInContext(`addEvent({id:2, type:"run.agent_finished", task_id:"t1", created_at:"2026-11-23T10:15:30Z", payload_json:'{}'})`, ui.context);
  const badges = [];
  const walk = (n) => { if (n.className === "timeline-task") badges.push(n); (n.children || []).forEach(walk); };
  walk(ui.elements.get("timeline"));
  assert.equal(badges.length, 1);
  assert.equal(badges[0].textContent, "Task");
  assert.match(badges[0].title, /t1/);
  assert.equal(badges[0].dataset.taskId, "t1");
  const times = [];
  const walkTime = (n) => { if (n.className === "timeline-time") times.push(n); (n.children || []).forEach(walkTime); };
  walkTime(ui.elements.get("timeline"));
  assert.equal(times.length, 1);
  assert.equal(times[0].dateTime, "2026-11-23T10:15:30Z");
  assert.ok(times[0].textContent.length > 0);
  for (const id of ["events", "timeline", "task-flow"]) {
    assert.ok(isVisible(ui.elements.get(id)), `${id} must have no hidden ancestors`);
  }
});

test("delete button opens a confirmation dialog with id and status", async () => {
  const ui = dashboard("#/", async (url) => {
    if (url === "/api/v1/runs") return { ok: true, json: async () => [runRow("r1")] };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  const rows = ui.elements.get("runs").children;
  assert.equal(rows.length, 1);
  const btn = rows[0].children[rows[0].children.length - 1].children[0];
  assert.equal(btn.textContent, "Delete");
  await fire(btn);
  assert.equal(ui.elements.get("delete-run-dialog").open, true);
  assert.match(ui.elements.get("delete-run-text").textContent, /r1/);
  assert.match(ui.elements.get("delete-run-text").textContent, /running/);
});

test("confirm deletes the run and removes the row", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs") return { ok: true, json: async () => [runRow("r1")] };
    if (url === "/api/v1/runs/r1" && options?.method === "DELETE") {
      return { ok: true, json: async () => ({ ok: true, run_id: "r1", status: "running", artifacts_removed: true, artifacts_warning: "" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  const rows = ui.elements.get("runs").children;
  await fire(rows[0].children[rows[0].children.length - 1].children[0]);
  await fire(ui.elements.get("btn-delete-confirm"));
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs/r1" && r.options?.method === "DELETE").length, 1);
  assert.equal(ui.elements.get("delete-run-dialog").open, false);
  assert.equal(ui.elements.get("runs").children.length, 0);
  const toast = ui.elements.get("toast-region").children.map((t) => t.children.map((c) => c.textContent).join(" ")).join(" ");
  assert.match(toast, /r1 deleted/);
});

test("deleting the open run navigates home", async () => {
  const ui = dashboard("#/runs/r1", async (url, options) => {
    const m = url.match(/^\/api\/v1\/runs\/([^/]+)$/);
    if (m && !options?.method) return { ok: true, json: async () => report(decodeURIComponent(m[1])) };
    if (url === "/api/v1/runs/r1" && options?.method === "DELETE") {
      return { ok: true, json: async () => ({ ok: true, run_id: "r1", status: "running", artifacts_removed: true, artifacts_warning: "" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await ui.route();
  await fire(ui.elements.get("btn-delete-run"));
  assert.equal(ui.elements.get("delete-run-dialog").open, true);
  await fire(ui.elements.get("btn-delete-confirm"));
  assert.equal(ui.context.location.hash, "#/");
  assert.equal(ui.elements.get("delete-run-dialog").open, false);
});

test("a busy run keeps its row and toasts", async () => {
  const ui = dashboard("#/", async (url, options) => {
    if (url === "/api/v1/runs") return { ok: true, json: async () => [runRow("r1")] };
    if (url === "/api/v1/runs/r1" && options?.method === "DELETE") {
      return { ok: false, status: 409, json: async () => ({ error: "run is executing (stop it first)" }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  const rows = ui.elements.get("runs").children;
  await fire(rows[0].children[rows[0].children.length - 1].children[0]);
  await fire(ui.elements.get("btn-delete-confirm"));
  assert.equal(ui.elements.get("runs").children.length, 1);
  const toast = ui.elements.get("toast-region").children.map((t) => t.children.map((c) => c.textContent).join(" ")).join(" ");
  assert.match(toast, /executing/);
});

test("cancel closes the dialog without any request", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url) => {
    requests.push({ url });
    if (url === "/api/v1/runs") return { ok: true, json: async () => [runRow("r1")] };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  const rows = ui.elements.get("runs").children;
  await fire(rows[0].children[rows[0].children.length - 1].children[0]);
  await fire(ui.elements.get("btn-delete-cancel"));
  assert.equal(ui.elements.get("delete-run-dialog").open, false);
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs/r1").length, 0);
});

test("discard keeps the original PRD and starts nothing", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/prd/convert") return { ok: true, json: async () => ({ id: "c2", status: "running" }) };
    if (url === "/api/v1/prd/convert/c2") {
      return { ok: true, json: async () => ({ id: "c2", status: "running", model: "m", fallback: false, duration_ms: 3, events: 0 }) };
    }
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("new-prd").value = "raw prd"`, ui.context);
  await fire(ui.elements.get("btn-adapt"));
  assert.match(ui.elements.get("adapt-meta").textContent, /adapting/);
  await fire(ui.elements.get("btn-adapt-discard"));
  assert.equal(ui.elements.get("adapt-panel").hidden, true);
  assert.equal(ui.elements.get("new-prd").value, "raw prd");
  assert.equal(requests.filter((r) => r.options?.method === "POST" && r.url !== "/api/v1/prd/convert").length, 0);
});

test("a failed conversion shows the error and the rejected output", async () => {
  const failed = { id: "c3", status: "failed", agent: "a", model: "m", fallback: false,
    prompt_bytes: 5, session: "", markdown: "prose only", requirements: [], error: "converted PRD rejected: PRD has no requirement IDs", duration_ms: 900, events: 1 };
  const ui = dashboard("#/", async (url, options) => {
    if (url === "/api/v1/prd/convert") return { ok: true, json: async () => ({ id: "c3", status: "running" }) };
    if (url === "/api/v1/prd/convert/c3") return { ok: true, json: async () => failed };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("new-prd").value = "raw prd"`, ui.context);
  await fire(ui.elements.get("btn-adapt"));
  assert.match(ui.elements.get("adapt-meta").textContent, /adapt failed: converted PRD rejected/);
  assert.equal(ui.elements.get("adapt-error-details").hidden, false);
  assert.equal(ui.elements.get("adapt-error-raw").textContent, "prose only");
  assert.equal(ui.elements.get("btn-adapt-approve").hidden, true);
});
