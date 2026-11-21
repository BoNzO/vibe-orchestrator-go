const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const app = fs.readFileSync(path.join(__dirname, "..", "internal", "web", "static", "app.js"), "utf8");

function report(id) {
  return {
    run_id: id, status: "running", plan_version: 1, prd_hash: "hash",
    events: 0, tasks: [], requirements: [], pending_approvals: [], budget: null,
  };
}

function dashboard(hash, fetch) {
  const elements = new Map();
  function element(id) {
    if (!elements.has(id)) {
      const node = {
        id, hidden: false, disabled: false, value: "", children: [], listeners: {},
        addEventListener(type, fn) { this.listeners[type] = fn; },
        appendChild(child) { this.children.push(child); },
        append(...children) { this.children.push(...children); },
      };
      let content = "";
      Object.defineProperty(node, "textContent", {
        get() { return content; },
        set(value) { content = value; this.children = []; },
      });
      elements.set(id, node);
    }
    return elements.get(id);
  }
  const context = vm.createContext({
    document: {
      getElementById: element,
      createElement: () => element(Symbol()),
      createTextNode: (text) => ({ textContent: text }),
    },
    window: { addEventListener() {} },
    location: { hash },
    sessionStorage: { getItem: () => "test-token", setItem() {} },
    fetch,
    EventSource: class { close() {} },
    setInterval: () => 1,
    clearInterval() {},
    alert(message) { throw new Error(message); },
  });
  return { context, elements, start: () => vm.runInContext(app, context), route: () => vm.runInContext("route()", context) };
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
  assert.equal(ui.elements.get("run-title").textContent, "Run not found");
  assert.equal(vm.runInContext("state.run", ui.context), null);
  assert.equal(ui.elements.get("btn-pause").disabled, true);
  assert.equal(ui.elements.get("approvals").children.length, 0);
  await ui.elements.get("btn-pause").listeners.click();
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
  await ui.elements.get("btn-pause").listeners.click();
  assert.equal(requests.filter((r) => r.options?.method === "POST")[0].url, "/api/v1/runs/new/pause");
});

test("create run posts the PRD and navigates to the new run", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url, options) => {
    requests.push({ url, options });
    if (url === "/api/v1/runs" && options?.method === "POST") {
      const body = JSON.parse(options.body);
      assert.equal(body.run_id, "");
      assert.match(body.prd_markdown, /FR-01/);
      return { ok: true, json: async () => ({ run: "r9", plan_version: 1, plan_version_id: "pv-1", approval: "ap-9", tasks: ["t1"] }) };
    }
    if (url === "/api/v1/runs/r9") return { ok: true, json: async () => report("r9") };
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  vm.runInContext(`$("new-prd").value = "| FR-01 | P0 | test | done |"`, ui.context);
  await ui.elements.get("btn-create-run").listeners.click();
  assert.equal(ui.context.location.hash, "#/runs/r9");
  assert.equal(ui.elements.get("run-title").textContent, "Run r9");
  const posts = requests.filter((r) => r.options?.method === "POST");
  assert.equal(posts.length, 1);
  assert.equal(posts[0].url, "/api/v1/runs");
});

test("create run refuses an empty PRD without any request", async () => {
  const requests = [];
  const ui = dashboard("#/", async (url) => {
    requests.push({ url });
    return { ok: true, json: async () => [] };
  });
  await ui.start();
  await assert.rejects(ui.elements.get("btn-create-run").listeners.click(), /PRD markdown is required/);
  assert.equal(requests.filter((r) => r.url === "/api/v1/runs").length, 1);
});
