import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import test from "node:test";
import vm from "node:vm";

const script = readFileSync(new URL("./editor-view.js", import.meta.url), "utf8");

function editor() {
  const listeners = {}, sent = [];
  const draft = {dataset: {view: "1", viewSequence: "0"}, setAttribute() {}};
  const choice = {value: "1", selectedOptions: [{textContent: "Day"}], hasAttribute: () => true, closest: () => root};
  const status = {textContent: ""};
  let update;
  const root = {
    isConnected: true, pending: false,
    querySelector: s => ({".editor-draft": draft, "[data-editor-choice]": choice, ".editor-view-status": status})[s],
    toggleAttribute: (_, flag) => { root.pending = flag; },
  };
  const window = {addEventListener: (event, fn) => { listeners[event] = fn; }};
  vm.runInNewContext(script, {window, MutationObserver: class {
    constructor(cb) { update = cb; }
    observe() {}
    disconnect() {}
  }});
  return {
    root, choice, sent,
    choose(view) { choice.value = view; listeners.change({target: choice}); },
    ready() { listeners["m30:editor-ready"]({target: root, detail: item => { sent.push({...item}); }}); },
    tap(index, changesData = false) {
      const row = {dataset: {editorIndex: String(index)}, closest: () => ({dataset: {phase: "main"}})};
      const node = {closest: s => s.includes("data-view-pending") ? (root.pending ? root : null) :
        s.includes("editor-row") ? (changesData ? null : row) : draft};
      let prevented = false;
      listeners.click({target: node, button: 0, preventDefault() { prevented = true; }, stopImmediatePropagation() {}});
      return prevented;
    },
    render(item) {
      draft.dataset.view = item.view;
      draft.dataset.viewSequence = String(item.sequence);
      update?.();
    },
  };
}

test("the first tap before hydration opens the chosen day's row once", () => {
  const e = editor();
  e.choose("4");
  assert.ok(e.tap(2));
  assert.deepEqual(e.sent, []);
  e.ready();
  assert.deepEqual(e.sent, [{view: "4", sequence: 2, phase: "main", index: 2}]);
  e.render(e.sent[0]);
  assert.equal(e.root.pending, false);
});

test("rapid changes wait for the last view and never repeat a mutation button", () => {
  const e = editor();
  e.ready();
  e.choose("4");
  e.tap(1);
  e.choose("6");
  assert.ok(e.tap(0, true));
  assert.equal(e.sent.length, 3);
  e.tap(2);
  e.render(e.sent[0]);
  assert.ok(e.root.pending);
  e.render(e.sent[2]);
  assert.ok(e.root.pending);
  assert.deepEqual(e.sent[3], {view: "6", sequence: 4, phase: "main", index: 2});
  e.render(e.sent[3]);
  assert.equal(e.root.pending, false);
});
