import { strict as assert } from 'node:assert';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const src = readFileSync(new URL('./early-controls.js', import.meta.url), 'utf8');

function page() {
  const handlers = {};
  const observers = new Set();
  class MutationObserver {
    constructor(fn) { this.fn = fn; }
    observe(target) { this.target = target; observers.add(this); }
    disconnect() { observers.delete(this); }
  }
  runInNewContext(src, { window: { addEventListener: (key, fn) => { handlers[key] = fn; } }, MutationObserver, Event });
  function event(type, target, submitter) {
    const e = { target, submitter, button: 0, defaultPrevented: false,
      preventDefault() { this.defaultPrevented = true; }, stopImmediatePropagation() {} };
    handlers[type](e);
    return e;
  }
  function control(early = false) {
    return { isConnected: true, binding: 'unbound', getAttribute() { return this.binding; },
      hasAttribute: key => early && key === 'data-early-action', closest() { return this; } };
  }
  function ready(c) {
    c.binding = 'applied';
    for (const observer of observers) if (observer.target === c) observer.fn();
  }
  return { event, control, ready };
}

test('early submit waits for the same form, preserves its submitter and runs once', () => {
  const { event, control, ready } = page();
  const form = control(), button = { form };
  const submissions = [];
  form.requestSubmit = el => submissions.push(el);
  assert.equal(event('submit', form, button).defaultPrevented, true);
  assert.equal(event('submit', form, button).defaultPrevented, true);
  assert.deepEqual(submissions, []);
  ready(form); ready(form);
  assert.deepEqual(submissions, [button]);
  assert.equal(event('submit', form, button).defaultPrevented, false);
});

test('editing, navigation and leaving the page cancel a deferred submit', () => {
  for (const reason of ['input', 'click', 'pagehide']) {
    const { event, control, ready } = page();
    const form = control();
    form.requestSubmit = () => assert.fail('old submission must not run');
    event('submit', form);
    assert.equal(event(reason, control()).defaultPrevented, false);
    ready(form);
  }
});

test('early navigation buttons execute once, only on the original live control', () => {
  for (const connected of [true, false]) {
    const { event, control, ready } = page();
    const button = control(true);
    let clicks = 0;
    button.click = () => { clicks++; };
    event('click', button); event('click', button);
    button.isConnected = connected;
    ready(button);
    assert.equal(clicks, connected ? 1 : 0);
    assert.equal(event('click', control(false)).defaultPrevented, false);
  }
});

test('changing the day early renders the latest selection once', () => {
  const { event, control, ready } = page();
  const select = control();
  select.matches = selector => selector === 'select[data-early-change]';
  const rendered = [];
  select.dispatchEvent = () => rendered.push(select.value);
  select.value = '12'; event('change', select);
  event('input', select);
  select.value = '25'; event('change', select);
  ready(select);
  assert.deepEqual(rendered, ['25']);
});
