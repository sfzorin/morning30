import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import vm from 'node:vm';

const source = readFileSync(new URL('./fitness-test.js', import.meta.url), 'utf8');
const steps = [
  { id: 'push', kind: 'count', max: 200 }, { id: 'squat', kind: 'timed', max: 60, seconds: 30 },
  { id: 'plank', kind: 'hold', max: 1200 }, { id: 'pull', kind: 'count', max: 100 },
].map(step => ({ ...step, name: step.id }));

function screen() {
  let now = 0;
  const nodes = new Map(), timers = new Set(), requests = [];
  function element() {
    return {
      style: {}, value: '', classList: { toggle(name, flag) { this[name] = flag; } },
      appendChild() {}, removeAttribute() {}, blur() {},
      addEventListener(name, fn) { this[name] = fn; },
      get valueAsNumber() { return this.value === '' ? NaN : Number(this.value); },
      get validity() {
        const n = this.valueAsNumber;
        return { valid: Number.isInteger(n) && n >= 0 && n <= this.max };
      },
      reportValidity() { return this.validity.valid; },
    };
  }
  function node(name) {
    if (!nodes.has(name)) nodes.set(name, element());
    return nodes.get(name);
  }
  const root = { querySelector: node, isConnected: true };
  const window = { location: {}, fetch: async (url, options) => {
    requests.push({ url, body: JSON.parse(options.body) }); return { ok: true };
  } };
  vm.runInNewContext(source, {
    document: { querySelector: () => root, createElement: element }, window,
    Date: { now: () => now }, setInterval(fn) { timers.add(fn); return fn; }, clearInterval: fn => timers.delete(fn),
    $data: () => ({ steps, labels: { start: 'Start timer', stop: 'Stop', reps: 'reps', seconds: 'seconds' } }),
    $sys: { clean() {} },
  });
  return {
    node, requests, input: node('.fit-value'),
    type(value) { this.input.value = value; this.input.input(); },
    click(name) {
      const button = node('.fit-' + name);
      assert.ok(!button.classList.hidden && !button.disabled, name + ' must be available');
      button.click();
    },
    advance(ms) { now += ms; for (const fn of timers) fn(); },
  };
}

test('known squats can be typed immediately and measured plank seconds can be confirmed or corrected', () => {
  const s = screen();
  s.click('skip-step');
  assert.equal(s.node('.fit-count').classList.hidden, false);
  assert.equal(s.node('.fit-unit').textContent, 'reps');
  s.type('23');
  s.click('main');
  assert.equal(s.node('.ex-name').textContent, 'plank');
  s.click('timer');
  s.advance(65750);
  assert.equal(s.node('.fit-clock').textContent, '1:05');
  s.click('timer');
  assert.equal(s.node('.ex-name').textContent, 'plank');
  assert.equal(s.input.value, '65');
  assert.equal(s.node('.fit-unit').textContent, 'seconds');
  s.advance(10000);
  s.click('back');
  assert.equal(s.input.value, '23');
  s.click('main');
  assert.equal(s.input.value, '65');
  s.type('64');
  s.click('main');
  s.type('0');
  s.click('main');
  assert.deepEqual(s.requests, [{ url: '/api/fitness/test', body: { pushUps: -1, squats: 23, plankSec: 64, pullUps: 0 } }]);
});

test('chair-stand countdown can finish early or run to 30 seconds and always returns to the count field', () => {
  const s = screen();
  s.click('skip-step');
  s.click('timer');
  s.advance(15250);
  assert.equal(s.node('.fit-clock').textContent, '0:15');
  s.click('timer');
  assert.equal(s.input.value, '');
  assert.ok(s.node('.fit-main').disabled);
  s.type('12');
  s.click('timer');
  s.advance(32000);
  assert.equal(s.node('.fit-count').classList.hidden, false);
  assert.equal(s.node('.fit-timer').textContent, 'Start timer');
  assert.equal(s.input.value, '12');
  s.click('main');
  assert.equal(s.node('.ex-name').textContent, 'plank');
});

test('empty steps require skipping, limits are enforced, and zero remains an explicit result', () => {
  const s = screen();
  for (const step of steps) {
    assert.equal(s.input.max, step.max);
    assert.ok(s.node('.fit-main').disabled);
    for (const invalid of ['-1', '2.5', String(step.max + 1)]) {
      s.type(invalid);
      s.click('main');
      assert.equal(s.node('.ex-name').textContent, step.id);
    }
    s.type(String(step.max));
    assert.ok(s.node('.fit-plus').disabled);
    s.type('');
    if (step.id === 'pull') {
      s.type('0');
      s.click('main');
    } else {
      s.click('skip-step');
    }
  }
  assert.deepEqual(s.requests[0].body, { pushUps: -1, squats: -1, plankSec: -1, pullUps: 0 });
});
