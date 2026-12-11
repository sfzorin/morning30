import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import vm from 'node:vm';

// Drive the shipped player with a small DOM and a deterministic clock: these
// tests check actual transitions, Done/Skip buttons and visible side labels.
function memoryState(options = {}) {
  const data = { checkpoint: null, events: new Map(), receipts: new Map(), subscribers: new Set(), nextId: 0 };
  let userId;
  const copy = value => value == null ? value : JSON.parse(JSON.stringify(value));
  const notify = event => data.subscribers.forEach(fn => fn(event));
  const api = {
    start(id) { userId = id; },
    newEventId() { return (++data.nextId).toString(16).padStart(32, '0'); },
    saveCheckpoint(payload, state) { data.checkpoint = { payload: copy(payload), state: copy(state) }; return !options.storageUnavailable; },
    loadCheckpoint(payload) {
      const record = data.checkpoint;
      if (!record) return null;
      if (!['userId', 'position', 'day', 'resumeKey'].every(k => record.payload[k] === payload[k])) {
        data.checkpoint = null; return null;
      }
      return copy(record.state);
    },
    clearCheckpoint() { data.checkpoint = null; },
    queueCompletion(event) { if (!data.events.has(event.eventId)) data.events.set(event.eventId, copy(event)); return { durable: !options.storageUnavailable }; },
    sendCompletion(event) {
      api.queueCompletion(event);
      notify({ ...event, status: 'saving' });
      if (options.rejectCompletion) {
        notify({ ...event, status: 'pending', durable: !options.storageUnavailable });
        return Promise.reject(new Error('Offline'));
      }
      return Promise.resolve().then(() => {
        const receipt = { saved: true, eventId: event.eventId, streak: 1, position: event.position + 1 };
        data.receipts.set(event.eventId, receipt);
        if (data.checkpoint?.state.eventId === event.eventId) data.checkpoint = null;
        notify({ ...event, status: 'saved', receipt });
        return receipt;
      });
    },
    ack(eventId, id) { return id === userId ? data.receipts.get(eventId) : null; },
    subscribe(fn) { data.subscribers.add(fn); return () => data.subscribers.delete(fn); },
  };
  return { api, data, options };
}
function player(items, extra = {}, options = {}) {
  const nodes = new Map();
  const timers = new Map();
  const spoken = [];
  const speechEvents = [];
  const utterances = [];
  let speechPending = 0;
  let speechResumes = 0;
  const navigations = [];
  const images = [];
  const persistence = options.persistence || memoryState(options);
  let now = 0, nextTimer = 1, cleanup = () => {};
  function eventTarget(target = {}) {
    const events = new Map();
    return Object.assign(target, {
      addEventListener(name, fn) { if (!events.has(name)) events.set(name, new Set()); events.get(name).add(fn); },
      removeEventListener(name, fn) { events.get(name)?.delete(fn); },
      dispatch(name, event = {}) { [...(events.get(name) || [])].forEach(fn => fn(event)); },
    });
  }
  function element() {
    const classes = new Set();
    const node = eventTarget({
      textContent: '', style: {}, children: [], disabled: false,
      classList: {
        add(...xs) { xs.forEach(x => classes.add(x)); },
        remove(...xs) { xs.forEach(x => classes.delete(x)); },
        contains(x) { return classes.has(x); },
        toggle(x, yes) { if (yes ?? !classes.has(x)) classes.add(x); else classes.delete(x); },
      },
      appendChild(child) { this.children.push(child); child.parentElement = this; },
      setAttribute(name, value) { this[name] = value; },
      removeAttribute(name) { delete this[name]; },
      click() { if (!this.disabled) this.dispatch('click', { preventDefault() {} }); },
    });
    Object.defineProperty(node, 'className', {
      get: () => [...classes].join(' '),
      set: value => { classes.clear(); value.split(/\s+/).forEach(cls => { classes.add(cls); if (cls && !nodes.has('.' + cls)) nodes.set('.' + cls, node); }); },
    });
    return node;
  }
  const root = element();
  const get = selector => {
    if (!nodes.has(selector)) {
      const node = element();
      node.parentElement = element();
      if (['.info-overlay', '.done-overlay', '.rest-overlay', '.side-change-cue'].includes(selector)) node.classList.add('hidden');
      nodes.set(selector, node);
    }
    return nodes.get(selector);
  };
  root.querySelector = get;
  const document = eventTarget({ querySelector: () => root, createElement: element, visibilityState: 'visible' });
  const schedule = (fn, delay, interval) => {
    const id = nextTimer++;
    timers.set(id, { fn, due: now + delay, interval });
    return id;
  };
  const window = eventTarget({
    matchMedia: () => ({ matches: !!options.reducedMotion }),
    MorningWorkoutState: persistence.api,
    speechSynthesis: { paused: !!options.speechPaused, getVoices: () => [], cancel() { speechPending = 0; },
      resume() { this.paused = false; speechResumes++; },
      speak(utterance) {
        utterances.push(utterance); spoken.push(utterance.text);
        speechEvents.push({ at: now, text: utterance.text, pendingBefore: speechPending++,
          arrow: get('.reaction-arrow')['data-dir'], visible: !get('.reaction-cue').classList.contains('hidden') });
      } },
  });
  if (options.noSpeech) delete window.speechSynthesis;
  const base = Date.parse(options.startAt || '2026-10-24T08:00:00Z');
  class ClockDate extends Date {
    constructor(...args) { super(...(args.length ? args : [base + now])); }
    static now() { return base + now; }
  }
  const context = {
    document, navigator: options.navigator || {}, window, Date: ClockDate,
    Math: options.random ? Object.assign(Object.create(Math), { random: options.random }) : Math,
    location: { assign(url) { navigations.push(url); } },
    Image: function () { images.push(this); },
    SpeechSynthesisUtterance: function (text) { this.text = text; },
    $data: () => ({ userId: 1, position: 0, day: 1, resumeKey: 'plan:0:1', programKey: 'plan', items, voiceMode: 'off',
      cues: { switch_side: 'Change sides', go: 'Go' }, labels: { side: 'Side', per_side: 'per side', resume_title: 'Paused', resume: 'Continue',
        saving: 'Saving', saved: 'Saved', save_pending: 'Waiting for connection', save_unavailable: 'Keep this page open', save_retry: 'Retry' }, ...extra }),
    $hook: () => { throw new Error('Completion must not depend on Doors hooks'); },
    $sys: { clean(fn) { cleanup = fn; } },
    setInterval: (fn, delay) => schedule(fn, delay, delay), clearInterval: id => timers.delete(id),
    setTimeout: (fn, delay) => schedule(fn, delay, 0), clearTimeout: id => timers.delete(id),
  };
  if (options.realStore) {
    const values = options.storageValues || new Map();
    delete window.MorningWorkoutState;
    window.localStorage = {
      get length() { return values.size; }, key: index => [...values.keys()][index] || null,
      getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value), removeItem: key => values.delete(key),
    };
    window.fetch = options.fetch || (() => Promise.reject(new Error('Offline')));
    vm.runInNewContext(readFileSync(new URL('./workout-state.js', import.meta.url), 'utf8'), context);
  }
  vm.runInNewContext(readFileSync(new URL('./player.js', import.meta.url), 'utf8'), context);
  function advance(seconds) {
    const end = now + seconds * 1000;
    while (true) {
      const next = [...timers].filter(([, t]) => t.due <= end).sort((a, b) => a[1].due - b[1].due)[0];
      if (!next) break;
      const [id, timer] = next;
      now = timer.due;
      if (timer.interval) timer.due += timer.interval; else timers.delete(id);
      timer.fn();
    }
    now = end;
  }
  return {
    get, advance, spoken, speechEvents, utterances, navigations, images, persistence, window, document, stateStore: window.MorningWorkoutState, cleanup: () => cleanup(),
    elapse(seconds) {
      // Let wall time pass without delivering callbacks, as a busy/frozen main
      // thread can do just before visibilitychange or pagehide arrives.
      now += seconds * 1000;
      timers.forEach(timer => { if (timer.due < now) timer.due = now; });
    },
    get speechResumes() { return speechResumes; },
    get completed() { return [...persistence.data.events.values()]; },
    hide() { document.visibilityState = 'hidden'; document.dispatch('visibilitychange'); window.dispatch('pagehide'); },
    show() { document.visibilityState = 'visible'; document.dispatch('visibilitychange'); window.dispatch('pageshow'); window.dispatch('focus'); },
  };
}
const item = (fields = {}) => ({ id: 'a', name: 'Exercise', unit: 'reps', value: 6, slot: 'main', round: 1, rest: 0, ...fields });
const hidden = node => node.classList.contains('hidden');

const reactionItem = (fields = {}) => item({ unit: 'seconds', value: 30,
  reaction: { directions: ['left', 'right'] }, correct: ['Keep moving'], wrong: ['Do not cross feet'], ...fields });
const reactionCues = { go: 'Go', halfway: 'Half', reaction_left: 'Left', reaction_right: 'Right' };
const directionsSaid = p => p.spoken.filter(word => word === 'Left' || word === 'Right');
const directionEvents = p => p.speechEvents.filter(event => event.text === 'Left' || event.text === 'Right');
const acceleratingReaction = (fields = {}) => reactionItem({
  reaction: { directions: ['left', 'right'], cadence: { startSeconds: 3, endSeconds: 1 } }, ...fields });

test('reaction cadence accelerates within active work and reaches one second before the closing count', () => {
  const p = player([acceleratingReaction()], { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
  p.advance(3); // ready
  p.advance(2.999);
  assert.equal(directionEvents(p).length, 0);
  p.advance(.001);
  assert.equal(directionEvents(p)[0].at, 6000, 'first signal follows three active seconds');
  p.advance(2.749);
  assert.equal(directionEvents(p).length, 1);
  p.advance(.001);
  assert.equal(directionEvents(p)[1].at, 8750, 'the next interval is already shorter');
  p.advance(21.25); // final countdown begins after 27 seconds of work
  const events = directionEvents(p);
  const gaps = events.slice(1).map((event, index) => event.at - events[index].at);
  assert.ok(gaps.length > 10, 'reaction work becomes materially faster');
  assert.ok(gaps.every((gap, index) => gap >= 1000 && (!index || gap <= gaps[index - 1])));
  assert.deepEqual(gaps.slice(-2), [1000, 1000], 'fastest cadence is used before countdown');
  assert.ok(events.every(event => event.at < 30000 && event.visible &&
    event.arrow === (event.text === 'Left' ? 'left' : 'right') && event.pendingBefore === 0));
  assert.ok(hidden(p.get('.reaction-cue')));
  assert.equal(p.get('.ex-value').textContent, '3');
  p.advance(3);
  assert.equal(directionEvents(p).length, events.length);
  assert.deepEqual(p.spoken.slice(-3), ['3', '2', '1']);
  assert.ok(!p.spoken.includes('Keep moving') && !p.spoken.includes('Do not cross feet'));
});

test('one-second reaction signals visibly flash even when the same direction repeats', () => {
  let draw = 0;
  const p = player([acceleratingReaction({ reaction: {
    directions: ['left', 'right'], cadence: { startSeconds: 1, endSeconds: 1 },
  } })], { voiceMode: 'normal', cues: reactionCues }, { random: () => [0, .99, .99][draw++ % 3] });
  p.advance(4);
  assert.equal(p.get('.reaction-word').textContent, 'Left');
  p.advance(.749);
  assert.ok(!hidden(p.get('.reaction-cue')));
  p.advance(.001);
  assert.ok(hidden(p.get('.reaction-cue')), 'a 250 ms gap separates consecutive arrows');
  p.advance(.25);
  assert.ok(!hidden(p.get('.reaction-cue')));
  assert.deepEqual(directionsSaid(p), ['Left', 'Left']);
  assert.deepEqual(directionEvents(p).map(event => event.at), [4000, 5000]);
  assert.ok(directionEvents(p).every(event => event.pendingBefore === 0), 'spoken directions never queue');
});

test('reaction acceleration freezes while hidden or reading details and resumes without bursts', () => {
  const p = player([acceleratingReaction()], { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
  p.advance(15); // 12 active seconds: current interval is two seconds
  const count = directionEvents(p).length;
  p.hide();
  p.advance(90);
  p.show();
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 18000);
  assert.equal(directionEvents(p).length, count);
  assert.ok(hidden(p.get('.reaction-cue')));
  p.get('.resume-continue').click();
  p.advance(1.999);
  assert.equal(directionEvents(p).length, count);
  p.advance(.001);
  assert.equal(directionEvents(p).length, count + 1, 'resume preserves acceleration rather than restarting at three seconds');
  p.get('.ex-name').click();
  p.advance(60);
  assert.equal(directionEvents(p).length, count + 1);
  p.get('.info-close').click();
  p.advance(1.832);
  assert.equal(directionEvents(p).length, count + 1);
  p.advance(.001);
  assert.equal(directionEvents(p).length, count + 2, 'reading time did not advance the ramp');
  p.cleanup();
  p.advance(30);
  assert.equal(directionEvents(p).length, count + 2);
});

test('reaction acceleration survives page recreation using saved active work remaining', () => {
  const persistence = memoryState();
  const first = player([acceleratingReaction()], { voiceMode: 'normal', cues: reactionCues }, { persistence });
  first.advance(15);
  first.hide(); first.cleanup();
  const resumed = player([acceleratingReaction()], { voiceMode: 'normal', cues: reactionCues }, { persistence });
  resumed.advance(120);
  assert.equal(directionEvents(resumed).length, 0);
  resumed.get('.resume-continue').click();
  resumed.advance(1.999);
  assert.equal(directionEvents(resumed).length, 0);
  resumed.advance(.001);
  assert.equal(directionEvents(resumed).length, 1);
  assert.equal(resumed.get('.ex-value').textContent, '16');
});

test('each reaction round starts at three seconds and retains the existing rest duration', () => {
  const p = player([acceleratingReaction({ rest: 7 }), acceleratingReaction({ round: 2 })],
    { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
  p.advance(33); // ready and first complete round
  const count = directionEvents(p).length;
  assert.equal(p.get('.rest-count').textContent, 7);
  p.advance(7);
  assert.equal(p.get('.ex-value').textContent, '30');
  p.advance(2.999);
  assert.equal(directionEvents(p).length, count);
  p.advance(.001);
  assert.equal(directionEvents(p).length, count + 1);
  assert.equal(directionEvents(p).at(-1).at, 43000);
});

test('reaction cues share continuous work time and balance randomized directions without fixed alternation', () => {
  const samples = [0, .99, .99, 0, 0, 0, 0];
  const p = player([reactionItem()], { voiceMode: 'normal', cues: reactionCues }, { random: () => samples.shift() ?? 0 });
  p.advance(3); // ready complete
  assert.ok(hidden(p.get('.reaction-cue')));
  assert.ok(!hidden(p.get('.ex-visual')), 'reaction still works before illustrations are published');
  p.advance(2);
  assert.equal(directionsSaid(p).length, 0);
  p.advance(1);
  assert.equal(p.get('.reaction-word').textContent, 'Left');
  assert.equal(p.get('.reaction-arrow')['data-dir'], 'left');
  assert.ok(!hidden(p.get('.reaction-cue')));
  assert.equal(p.get('.ex-value').textContent, '27');
  p.advance(9);
  assert.deepEqual(directionsSaid(p).slice(0, 4), ['Left', 'Left', 'Right', 'Right']);
  assert.equal(p.get('.ex-value').textContent, '18');
  assert.ok(!p.spoken.includes('Keep moving') && !p.spoken.includes('Do not cross feet') && !p.spoken.includes('Half'));
  p.advance(15);
  assert.equal(p.get('.ex-value').textContent, '3');
  assert.ok(hidden(p.get('.reaction-cue')));
  const count = directionsSaid(p).length;
  p.advance(3);
  assert.equal(directionsSaid(p).length, count);
  assert.deepEqual(p.spoken.slice(-3), ['3', '2', '1']);
  assert.equal(p.completed.length, 1);
});

test('reaction pacing varies from three to five seconds and muted cues remain visible', () => {
  for (const voiceMode of ['off', 'min', 'detailed']) {
    const p = player([reactionItem()], { voiceMode, cues: reactionCues }, { random: () => .99 });
    p.advance(6); // 3 ready + 3 work
    assert.equal(p.get('.reaction-word').textContent, 'Right');
    assert.ok(!hidden(p.get('.reaction-cue')));
    p.advance(2);
    assert.ok(hidden(p.get('.reaction-cue')));
    p.advance(2);
    assert.ok(hidden(p.get('.reaction-cue')), 'five-second interval has not expired');
    p.advance(1);
    assert.equal(p.get('.reaction-word').textContent, 'Left');
    assert.ok(!hidden(p.get('.reaction-cue')));
    if (voiceMode === 'off') assert.equal(p.spoken.length, 0);
    else assert.deepEqual(directionsSaid(p), ['Right', 'Left']);
  }
});

test('reaction cues pause through app backgrounding and technique cards without overdue bursts', () => {
  const p = player([reactionItem()], { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
  p.advance(6);
  assert.equal(directionsSaid(p).length, 1);
  p.hide();
  assert.ok(hidden(p.get('.reaction-cue')));
  p.advance(60);
  p.show();
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 27000);
  assert.equal(directionsSaid(p).length, 1);
  p.get('.resume-continue').click();
  p.advance(2);
  assert.equal(directionsSaid(p).length, 1);
  p.advance(1);
  assert.equal(directionsSaid(p).length, 2);
  p.get('.ex-visual').click();
  assert.ok(hidden(p.get('.reaction-cue')));
  p.advance(30);
  p.get('.info-close').click();
  p.advance(2);
  assert.equal(directionsSaid(p).length, 2);
  p.advance(1);
  assert.equal(directionsSaid(p).length, 3);
  assert.equal(p.get('.ex-value').textContent, '21');
  p.cleanup();
  assert.ok(hidden(p.get('.reaction-cue')));
  p.advance(60);
  assert.equal(directionsSaid(p).length, 3);
});

test('reaction cues stop at rest, skip, back and replacement; ordinary exercises keep their narration', () => {
  const p = player([reactionItem({ rest: 10 }), item({ id: 'next', unit: 'seconds', value: 30, correct: ['Steady'] })],
    { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
  p.advance(6);
  p.get('.ctl-skip').click();
  assert.ok(hidden(p.get('.reaction-cue')));
  p.advance(10);
  p.advance(3);
  assert.equal(directionsSaid(p).length, 1);
  assert.ok(p.spoken.includes('Steady'));
  p.get('.ctl-prev').click();
  p.advance(3);
  assert.ok(hidden(p.get('.reaction-cue')));
  p.advance(3);
  assert.equal(directionsSaid(p).length, 2);

  const replacement = item({ id: 'calm', unit: 'seconds', value: 10 });
  const swapped = player([reactionItem({ repl: replacement })], { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
  swapped.advance(6);
  swapped.get('.ex-visual').click();
  swapped.get('.info-replace').click();
  assert.ok(hidden(swapped.get('.reaction-cue')));
  swapped.advance(5);
  assert.equal(directionsSaid(swapped).length, 1);

  const intoReaction = player([item({ repl: reactionItem({ id: 'react' }) })], { voiceMode: 'off', cues: reactionCues }, { random: () => 0 });
  intoReaction.advance(3);
  intoReaction.get('.ex-visual').click();
  intoReaction.get('.info-replace').click();
  intoReaction.advance(3);
  assert.ok(!hidden(intoReaction.get('.reaction-cue')));
});

test('reloading a reaction drill preserves work remaining and waits for a fresh signal after Continue', () => {
  const persistence = memoryState();
  const first = player([reactionItem()], { voiceMode: 'normal', cues: reactionCues }, { persistence, random: () => 0 });
  first.advance(6);
  first.hide();
  first.cleanup();
  const resumed = player([reactionItem()], { voiceMode: 'normal', cues: reactionCues }, { persistence, random: () => 0 });
  assert.equal(resumed.get('.ex-value').textContent, '27');
  assert.ok(hidden(resumed.get('.reaction-cue')));
  resumed.advance(60);
  assert.equal(directionsSaid(resumed).length, 0);
  resumed.get('.resume-continue').click();
  resumed.advance(2);
  assert.equal(directionsSaid(resumed).length, 0);
  resumed.advance(1);
  assert.equal(directionsSaid(resumed).length, 1);
  assert.equal(resumed.get('.ex-value').textContent, '24');
});

test('reaction remains disabled for invalid, counted, and bilateral configurations', () => {
  const invalidCadences = [null, [], {}, { startSeconds: 3 }, { endSeconds: 1 },
    { startSeconds: '3', endSeconds: 1 }, { startSeconds: 3.5, endSeconds: 1 },
    { startSeconds: 3, endSeconds: 1.5 }, { startSeconds: 0, endSeconds: 1 },
    { startSeconds: 11, endSeconds: 1 }, { startSeconds: 3, endSeconds: 0 },
    { startSeconds: 3, endSeconds: 4 }, { startSeconds: 3, endSeconds: 1, rest: 10 }];
  for (const fields of [{ unit: 'reps' }, { perSide: true }, { reaction: { directions: ['left', 'left'] } },
    ...invalidCadences.map(cadence => ({ reaction: { directions: ['left', 'right'], cadence } }))]) {
    const p = player([reactionItem(fields)], { voiceMode: 'normal', cues: reactionCues }, { random: () => 0 });
    p.advance(10);
    assert.equal(directionsSaid(p).length, 0);
    assert.ok(hidden(p.get('.reaction-cue')));
    assert.ok(p.spoken.includes('Keep moving'));
  }
});

test('accelerating reaction remains visible with voice off and yields completely to a short final countdown', () => {
  const muted = player([acceleratingReaction()], { voiceMode: 'off', cues: reactionCues }, { random: () => 0 });
  muted.advance(6);
  assert.ok(!hidden(muted.get('.reaction-cue')));
  assert.equal(muted.get('.reaction-arrow')['data-dir'], 'left');
  muted.advance(2);
  assert.ok(hidden(muted.get('.reaction-cue')));
  muted.advance(.75);
  assert.ok(!hidden(muted.get('.reaction-cue')));
  assert.equal(muted.spoken.length, 0);

  const short = player([acceleratingReaction({ value: 6 })], { voiceMode: 'normal', cues: reactionCues });
  short.advance(9);
  assert.equal(directionEvents(short).length, 0, 'a first direction cannot interrupt the final three seconds');
  assert.deepEqual(short.spoken.slice(-3), ['3', '2', '1']);
});

test('reaction figure stays neutral while random signals run; technique card can play its demonstration', () => {
  const animation = { src: '/poses/react', frames: 3, kind: 'alternating' };
  const p = player([reactionItem({ animation })], { cues: reactionCues }, { random: () => 0 });
  p.advance(6);
  assert.equal(p.get('.ex-visual').style.backgroundPosition, '0% 50%');
  p.get('.ex-name').click();
  p.advance(1);
  assert.equal(p.get('.info-visual').style.backgroundPosition, '50% 50%');
  p.get('.info-close').click();
  p.advance(5);
  assert.equal(p.get('.ex-visual').style.backgroundPosition, '0% 50%');
});

test('exercise title opens technique before illustrations arrive and pauses work time', () => {
  const p = player([item({ unit: 'seconds', value: 30, desc: 'Small quick steps' })]);
  p.advance(5);
  assert.ok(hidden(p.get('.ex-visual')));
  p.get('.ex-name').click();
  assert.ok(!hidden(p.get('.info-overlay')));
  assert.equal(p.get('.info-desc').textContent, 'Small quick steps');
  p.advance(10);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 28000);
  p.get('.info-close').click();
  p.advance(1);
  assert.equal(p.get('.ex-value').textContent, '27');
});

test('speech failures are visible and narration resumes after returning without losing workout time', () => {
  const p = player([item({ unit: 'seconds', value: 30, correct: ['Stay steady'] })], { voiceMode: 'normal' });
  assert.ok(hidden(p.get('.voice-status')));
  p.advance(3);
  p.utterances.at(-1).onerror({ error: 'not-allowed' });
  assert.equal(p.get('.voice-status').textContent, 'voice_allow');
  p.hide();
  const remaining = p.persistence.data.checkpoint.state.remainingMs;
  p.advance(2);
  p.show();
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, remaining);
  p.get('.resume-continue').click();
  p.utterances.at(-1).onstart();
  assert.ok(hidden(p.get('.voice-status')));
  p.advance(3);
  assert.ok(p.spoken.includes('Stay steady'));
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, remaining - 3000);
});

test('speech reports actual missing engines and synthesis failures', () => {
  const missing = player([item()], { voiceMode: 'normal' }, { noSpeech: true });
  assert.equal(missing.get('.voice-status').textContent, 'voice_engine');
  const p = player([item()], { voiceMode: 'normal' });
  p.utterances.at(-1).onerror({ error: 'language-unavailable' });
  assert.equal(p.get('.voice-status').textContent, 'voice_engine');
  p.utterances.at(-1).onerror({ error: 'network' });
  assert.equal(p.get('.voice-status').textContent, 'voice_failed');
});

test('speech recovers a paused synthesizer and ignores canceled or stale utterances', () => {
  const p = player([item()], { voiceMode: 'normal' }, { speechPaused: true });
  assert.equal(p.speechResumes, 1);
  p.utterances.at(-1).onerror({ error: 'canceled' });
  assert.ok(hidden(p.get('.voice-status')));
  const old = p.utterances.at(-1);
  p.hide();
  old.onerror({ error: 'network' });
  assert.ok(hidden(p.get('.voice-status')));
  p.cleanup();
  old.onerror({ error: 'network' });
  p.advance(10);
  assert.ok(hidden(p.get('.voice-status')));
});

test('voice errors never cover exercise details or completion', () => {
  const p = player([item()], { voiceMode: 'normal' });
  p.advance(3);
  p.utterances.at(-1).onerror({ error: 'not-allowed' });
  assert.ok(!hidden(p.get('.voice-status')));
  p.get('.ex-visual').click();
  assert.ok(hidden(p.get('.voice-status')));
  p.get('.info-close').click();
  assert.ok(!hidden(p.get('.voice-status')));
  p.get('.ex-visual').click();
  p.hide();
  p.show();
  assert.ok(!hidden(p.get('.voice-status')));
  p.get('.resume-continue').click();
  p.get('.ctl-done').click();
  assert.ok(!hidden(p.get('.done-overlay')));
  assert.ok(hidden(p.get('.voice-status')));
});

test('unillustrated exercises clear the previous image until pictures are published', () => {
  const p = player([item({ svg: '/poses/old' }), item({ id: 'new' }), item({ svg: '/poses/new' })]);
  p.advance(3);
  assert.equal(p.get('.ex-svg').src, '/poses/old');
  p.get('.ctl-done').click();
  assert.ok(hidden(p.get('.ex-svg')));
  assert.equal(p.get('.ex-svg').src, undefined);
  assert.ok(hidden(p.get('.info-media')));
  p.get('.ctl-done').click();
  assert.ok(!hidden(p.get('.ex-svg')));
  assert.equal(p.get('.ex-svg').src, '/poses/new');
});

function assertWorkingSide(p, side) {
  assert.equal(p.persistence.data.checkpoint.state.side, side);
  assert.equal(p.get('.phase').textContent, 'round 1/1');
  assert.ok(hidden(p.get('.side-change-cue')));
}

test('stale authored side pauses cannot split counted work or change the universal preparation', () => {
  const p = player([
    item({ perSide: true, sideRest: 90, rest: 15 }),
    item({ id: 'hold', unit: 'seconds', value: 5, perSide: true, sideRest: 90, rest: 20 }),
    item({ id: 'next', name: 'Next' }),
  ]);
  p.advance(3);
  assert.equal(p.get('.ex-value').textContent, '× 6');
  assert.equal(p.get('.phase').textContent, 'round 1/1');
  p.get('.ctl-done').click();
  assert.equal(p.get('.rest-count').textContent, 15);
  p.advance(15);
  assertWorkingSide(p, 1);
  p.advance(5);
  assert.equal(p.persistence.data.checkpoint.state.phase, 'side-change');
  assert.equal(p.get('.ex-value').textContent, '5');
  assert.ok(hidden(p.get('.rest-overlay')));
  p.advance(5);
  assertWorkingSide(p, 2);
  p.advance(5);
  assert.equal(p.get('.rest-count').textContent, 20);
  p.advance(20);
  assert.equal(p.get('.ex-name').textContent, 'Next');
});

test('counted sides use one Done tap and timed sides get one preparation', () => {
  const p = player([item({ perSide: true }), item({ unit: 'seconds', value: 5, perSide: true })]);
  p.advance(3);
  assert.equal(p.get('.ex-value').textContent, '× 6');
  p.get('.ctl-done').click();
  p.advance(10);
  assertWorkingSide(p, 2);
  assert.ok(hidden(p.get('.rest-overlay')));
  p.advance(5);
  assert.equal(p.completed.length, 1);
});

test('self-managed timed sides keep one screen and 40 seconds of work around five-second preparation', () => {
  const p = player([
    item({ perSide: true }),
    item({ id: 'hold', name: 'Hold', unit: 'seconds', value: 20, perSide: true }),
    item({ id: 'next', name: 'Next' }),
  ], { selfManagedSides: true, voiceMode: 'normal', cues: { switch_side: 'Change sides.', halfway: 'Halfway' } });
  p.advance(3);
  assert.equal(p.get('.ex-value').textContent, '× 6');
  p.get('.ctl-done').click();
  assert.equal(p.get('.ex-value').textContent, '40');
  assert.equal(p.get('.phase').textContent, 'round 1/1');
  p.advance(19);
  assert.equal(p.get('.ex-value').textContent, '21');
  p.advance(1);
  assert.equal(p.persistence.data.checkpoint.state.phase, 'side-change');
  assert.equal(p.get('.side-change-cue').textContent, 'Change sides.');
  assert.ok(!hidden(p.get('.side-change-cue')));
  assert.equal(p.get('.phase').textContent, 'round 1/1');
  assert.equal(p.get('.ex-name').textContent, 'Hold');
  assert.equal(p.get('.ex-value').textContent, '5');
  assert.ok(hidden(p.get('.rest-overlay')));
  assert.equal(p.spoken.at(-1), 'Change sides.');
  // The count is spoken one number a second, each on its own second.
  p.advance(2);
  assert.deepEqual([p.spoken.at(-1), p.get('.ex-value').textContent], ['3', '3']);
  p.advance(1);
  assert.deepEqual([p.spoken.at(-1), p.get('.ex-value').textContent], ['2', '2']);
  p.advance(1);
  assert.deepEqual([p.spoken.at(-1), p.get('.ex-value').textContent], ['1', '1']);
  p.advance(1);
  assert.equal(p.get('.ex-value').textContent, '20');
  assertWorkingSide(p, 2);
  assert.equal(p.get('.phase').textContent, 'round 1/1');
  assert.equal(p.spoken.at(-1), '1'); // no Go after the count
  p.advance(19);
  assert.equal(p.get('.ex-name').textContent, 'Hold');
  assert.equal(p.get('.ex-value').textContent, '1');
  p.advance(1);
  assert.equal(p.get('.ex-name').textContent, 'Next');
  assert.equal(p.spoken.filter(x => x.includes('Change sides')).length, 1);
  assert.ok(!p.spoken.includes('Halfway'));
});

test('self-managed second side resumes its saved remainder without repeating the first side', () => {
  const items = [item({ unit: 'seconds', value: 20, perSide: true }), item({ name: 'Next' })];
  const first = player(items, { selfManagedSides: true });
  first.advance(34); // ready + first20 + preparation5 + second6
  first.hide(); first.cleanup();
  assert.equal(first.persistence.data.checkpoint.state.remainingMs, 14000);
  const second = player(items, { selfManagedSides: true }, { persistence: first.persistence });
  assert.equal(second.get('.ex-value').textContent, '14');
  second.advance(30);
  assert.equal(second.get('.ex-value').textContent, '14');
  second.get('.resume-continue').click();
  second.advance(14);
  assert.equal(second.get('.ex-name').textContent, 'Next');
});

test('a difficulty change preserves both running side durations across reload', () => {
  const items = [item({ unit: 'seconds', value: 20, perSide: true, scale: true }), item({ name: 'Next', unit: 'seconds', value: 10, scale: true })];
  const first = player(items, { selfManagedSides: true });
  first.advance(8); first.get('.lvl-up').click(); first.hide(); first.cleanup();
  const second = player(items, { selfManagedSides: true }, { persistence: first.persistence });
  assert.equal(second.get('.ex-value').textContent, '35');
  assertWorkingSide(second, 1);
  second.get('.resume-continue').click(); second.advance(20);
  assert.equal(second.get('.ex-value').textContent, '20');
  assertWorkingSide(second, 2);
  second.advance(20);
  assert.equal(second.get('.ex-name').textContent, 'Next');
  assert.equal(second.get('.ex-value').textContent, '11');
});

for (const selfManagedSides of [false, true]) {
  test(`side-change restores exact remaining preparation and targets side two (combined=${selfManagedSides})`, () => {
    const items = [item({ unit: 'seconds', value: 20, perSide: true }), item({ name: 'Next' })];
    const extra = { selfManagedSides, voiceMode: 'normal' };
    const first = player(items, extra);
    first.advance(26.4);
    first.hide(); first.cleanup();
    assert.equal(first.persistence.data.checkpoint.state.phase, 'side-change');
    assert.equal(first.persistence.data.checkpoint.state.remainingMs, 1600);
    assert.equal(first.persistence.data.checkpoint.state.sideDurationMs, 20000);
    const second = player(items, extra, { persistence: first.persistence });
    assert.equal(second.get('.phase').textContent, 'round 1/1');
    assert.equal(second.get('.side-change-cue').textContent, 'Change sides');
    assert.ok(!hidden(second.get('.side-change-cue')));
    assert.equal(second.get('.ex-value').textContent, '2');
    second.advance(30);
    second.get('.resume-continue').click();
    assert.equal(second.spoken.at(-1), '2');
    second.advance(2);
    assert.equal(second.get('.ex-value').textContent, '20');
    assert.equal(second.persistence.data.checkpoint.state.side, 2);
    assert.equal(second.spoken.filter(x => x.includes('Change sides')).length, 0);
    second.advance(20);
    assert.equal(second.get('.ex-name').textContent, 'Next');
  });
}

test('side-change details, Skip and Back preserve the exercise and intended side', () => {
  const p = player([item({ name: 'Before' }), item({ name: 'Hold', unit: 'seconds', value: 20, perSide: true }), item({ name: 'Next' })], { selfManagedSides: true });
  p.advance(3); p.get('.ctl-done').click(); p.advance(21);
  p.get('.ex-visual').click(); p.advance(10); p.get('.info-close').click();
  assert.equal(p.get('.ex-value').textContent, '4');
  p.get('.ctl-prev').click(); p.advance(3);
  assert.equal(p.get('.ex-name').textContent, 'Hold');
  assert.equal(p.get('.ex-value').textContent, '40');
  p.advance(20); p.get('.ctl-skip').click();
  assert.equal(p.get('.ex-name').textContent, 'Hold');
  assert.equal(p.get('.ex-value').textContent, '20');
  p.advance(20);
  assert.equal(p.get('.ex-name').textContent, 'Next');
});

test('phase shows warm-up, numbered main rounds including 1/1, and cool-down', () => {
  const p = player([
    item({ id: 'warm', slot: 'warmup' }),
    item({ id: 'a', round: 1 }), item({ id: 'b', round: 1 }),
    item({ id: 'a', round: 2 }), item({ id: 'b', round: 2 }),
    item({ id: 'cool', slot: 'cooldown' }),
  ], { labels: { warmup: 'Разминка', round: 'Круг', cooldown: 'Заминка', main: 'Основная часть' } });
  p.advance(3);
  assert.equal(p.get('.phase').textContent, 'Разминка');
  for (const expected of ['Круг 1/2', 'Круг 1/2', 'Круг 2/2', 'Круг 2/2', 'Заминка']) {
    p.get('.ctl-done').click();
    assert.equal(p.get('.phase').textContent, expected);
  }
  const single = player([item()], { labels: { round: 'Круг' } });
  assert.equal(single.get('.phase').textContent, 'Круг 1/1');
  single.advance(3);
  assert.equal(single.get('.phase').textContent, 'Круг 1/1');
});

test('fixed difficulty ignores saved level and all in-session level controls', () => {
  const p = player([item({ scale: true, value: 10 })], { fixedDifficulty: true, level: 3 });
  p.advance(3);
  assert.equal(p.get('.ex-value').textContent, '× 10');
  assert.ok(hidden(p.get('.lvl-row')));
  p.get('.lvl-up').click();
  p.get('.lvl-down').click();
  assert.equal(p.get('.ex-value').textContent, '× 10');
});

test('voice keeps technique and mistake cues without a spoken introduction', () => {
  const correct = ['Колени направлены по линии стоп.', 'Пятки остаются на полу.', 'Двигайся плавно.'];
  const wrong = ['Не своди колени и не отрывай пятки.', 'Не задерживай дыхание.'];
  for (const voiceMode of ['off', 'min', 'normal', 'detailed']) {
    const p = player([item({ correct, wrong, vStart: 'Начали.' })], { voiceMode });
    p.advance(60);
    const expected = voiceMode === 'off' ? [] : ['3', '2', '1', 'Начали.'];
    if (voiceMode === 'normal') expected.push(...correct.slice(0, 2), ...wrong.slice(0, 1));
    if (voiceMode === 'detailed') expected.push(...correct, ...wrong);
    assert.deepEqual(p.spoken, expected, voiceMode);
    p.get('.ex-visual').click();
    assert.deepEqual(p.get('.info-wrong').children.map(node => node.textContent), wrong);
  }
});

test('exercise details show both warning and safety, without repeating identical text', () => {
  for (const [warning, safety, expected] of [
    ['Count total repetitions.', 'Replace an unsteady hop with a step.', 'Count total repetitions. Replace an unsteady hop with a step.'],
    [' Keep your heels down. ', 'Keep your heels down.', 'Keep your heels down.'],
    ['', 'Learn this with an adult first.', 'Learn this with an adult first.'],
  ]) {
    const p = player([item({ warning, safety })]);
    p.advance(3);
    p.get('.ex-visual').click();
    assert.ok(!hidden(p.get('.info-overlay')));
    assert.ok(hidden(p.get('.ex-svg')));
    assert.equal(p.get('.info-warn').textContent, expected);
    assert.ok(!hidden(p.get('.info-warn-sec')));
  }
});

const settle = async () => { for (let n = 0; n < 20; n++) await Promise.resolve(); };

test('hiding freezes a fractional timer, stops narration and requires an explicit Continue', () => {
  const p = player([item({ unit: 'seconds', value: 20, correct: ['Stay steady'] }), item({ name: 'Next' })], { voiceMode: 'normal' });
  p.advance(8.4); // ready 3s + work 5.4s
  p.hide();
  const atHide = p.persistence.data.checkpoint.state;
  assert.equal(atHide.phase, 'exercise');
  assert.equal(atHide.remainingMs, 14600);
  const spoken = p.spoken.length;
  p.advance(120);
  p.show();
  p.advance(30);
  assert.equal(p.spoken.length, spoken);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 14600);
  assert.ok(!hidden(p.get('.resume-overlay')));
  p.get('.ctl-skip').click(); // covered controls cannot accidentally advance
  assert.equal(p.get('.ex-name').textContent, 'Exercise');
  p.get('.resume-continue').click();
  assert.ok(hidden(p.get('.resume-overlay')));
  p.advance(14);
  assert.equal(p.get('.ex-name').textContent, 'Exercise');
  p.advance(1);
  assert.equal(p.get('.ex-name').textContent, 'Next');
});

test('reload during the second timed side preserves its side and remaining time', () => {
  const items = [item({ unit: 'seconds', value: 5, perSide: true, rest: 20 }), item({ name: 'Next' })];
  const first = player(items);
  first.advance(15); // ready, first side, preparation, two seconds of the second side
  first.hide(); first.cleanup();
  const second = player(items, {}, { persistence: first.persistence });
  assertWorkingSide(second, 2);
  assert.equal(second.get('.ex-value').textContent, '3');
  assert.ok(!hidden(second.get('.resume-overlay')));
  second.advance(60);
  assert.equal(second.get('.ex-value').textContent, '3');
  second.get('.resume-continue').click();
  second.advance(3);
  assert.equal(second.get('.rest-count').textContent, 20);
});

test('a removed side-rest checkpoint cannot run a program-owned pause', () => {
  const items = [item({ unit: 'seconds', value: 5, perSide: true }), item({ name: 'Next' })];
  const first = player(items);
  first.advance(3); first.cleanup();
  Object.assign(first.persistence.data.checkpoint.state, { phase: 'side-rest', nextSide: 2, remainingMs: 90000 });
  const second = player(items, {}, { persistence: first.persistence });
  assert.ok(hidden(second.get('.resume-overlay')));
  assert.equal(second.get('.rest-count').textContent, 3);
  second.advance(3);
  assertWorkingSide(second, 1);
  assert.equal(second.completed.length, 0);
});

test('the header counter follows the upcoming exercise and never counts sides as exercises', () => {
  const p = player([item({ unit: 'seconds', value: 5, perSide: true, rest: 6 }), item({ name: 'Second' })]);
  const counter = p.get('.ex-index');
  assert.equal(counter.textContent, '1/2');
  p.get('.rest-skip').click();
  p.advance(5);  // change sides in the same exercise
  assert.equal(p.persistence.data.checkpoint.state.phase, 'side-change');
  assert.equal(counter.textContent, '1/2');
  p.get('.ctl-skip').click();
  assert.equal(counter.textContent, '1/2');
  p.advance(5);
  assert.equal(p.persistence.data.checkpoint.state.phase, 'rest');
  assert.equal(counter.textContent, '2/2');
  p.hide();
  p.show();
  assert.equal(counter.textContent, '2/2');
  p.get('.resume-continue').click();
  p.get('.rest-skip').click();
  p.get('.ctl-done').click();
  assert.equal(p.persistence.data.checkpoint.state.phase, 'complete');
  assert.equal(counter.textContent, '2/2');
});

test('Back during rest immediately reopens the preceding exercise and cancels the rest', () => {
  const p = player([item({ name: 'First', rest: 6 }), item({ name: 'Second' })],
    { voiceMode: 'normal', cues: { rest: 'Rest now' } });
  p.advance(3);
  p.get('.ctl-done').click();
  assert.equal(p.get('.ex-index').textContent, '2/2');
  p.get('.rest-back').click();
  assert.ok(hidden(p.get('.rest-overlay')));
  assert.equal(p.get('.ex-index').textContent, '1/2');
  assert.equal(p.get('.ex-name').textContent, 'First');
  p.advance(7);
  assert.equal(p.persistence.data.checkpoint.state.phase, 'exercise');
  assert.equal(p.persistence.data.checkpoint.state.index, 0);
  assert.ok(!p.spoken.includes('Rest now'));
});

test('Back during a restored preparation uses the exercise shown in the preview', () => {
  const items = ['First', 'Second', 'Third'].map(name => item({ name }));
  const first = player(items);
  first.advance(3);
  first.get('.ctl-done').click();
  first.get('.ctl-done').click();
  first.get('.ctl-prev').click();
  assert.equal(first.get('.ex-index').textContent, '2/3');
  first.cleanup();
  const p = player(items, {}, { persistence: first.persistence });
  p.get('.resume-continue').click();
  p.get('.rest-back').click();
  assert.ok(hidden(p.get('.rest-overlay')));
  assert.equal(p.get('.ex-name').textContent, 'First');
  p.advance(3);
  assert.equal(p.get('.ex-index').textContent, '1/3');
});

test('initial preparation has no previous exercise and keeps its countdown', () => {
  const p = player([item()]);
  p.advance(2);
  assert.equal(p.get('.rest-back').disabled, true);
  p.get('.rest-back').click();
  p.advance(1);
  assert.ok(hidden(p.get('.rest-overlay')));
});

test('reload during normal rest keeps its destination and Skip starts that exercise', () => {
  const items = [item({ rest: 90 }), item({ id: 'b', name: 'Next' })];
  const first = player(items);
  first.advance(3); first.get('.ctl-done').click(); first.advance(17); first.cleanup();
  const second = player(items, {}, { persistence: first.persistence });
  assert.equal(second.get('.rest-count').textContent, 73);
  assert.equal(second.get('.ex-index').textContent, '2/2');
  second.get('.resume-continue').click();
  second.get('.rest-skip').click();
  assert.equal(second.get('.ex-name').textContent, 'Next');
});

test('switching away with exercise details open cannot accidentally resume on closing details', () => {
  const p = player([item({ unit: 'seconds', value: 20 })]);
  p.advance(8); p.get('.ex-visual').click(); p.advance(8); p.hide(); p.show();
  p.get('.info-close').click(); p.advance(30);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 15000);
  assert.ok(!hidden(p.get('.resume-overlay')));
  p.get('.resume-continue').click(); p.advance(1);
  assert.equal(p.get('.ex-value').textContent, '14');
});

test('session difficulty and a manual replacement restore from canonical payload data', () => {
  const items = [item({ scale: true, value: 10, repl: { id: 'replacement', name: 'Alternative', unit: 'seconds', value: 20, scale: true } })];
  const first = player(items);
  first.advance(3); first.get('.lvl-up').click(); first.get('.ex-visual').click(); first.get('.info-replace').click(); first.advance(4); first.cleanup();
  const second = player(items, {}, { persistence: first.persistence });
  assert.equal(second.get('.ex-name').textContent, 'Alternative');
  assert.equal(second.get('.ex-value').textContent, '18'); // +10% 22 sec - 4
  assert.match(second.get('.lvl-label').textContent, /\+1/);
  second.get('.resume-restart').click(); second.advance(3);
  assert.equal(second.get('.ex-name').textContent, 'Exercise');
  assert.equal(second.get('.ex-value').textContent, '× 10');
});

for (const mismatch of [{ userId: 2 }, { resumeKey: 'new-plan:0:1' }, { position: 1 }]) {
  test('different account, plan or cycle does not restore a stale workout: ' + JSON.stringify(mismatch), () => {
    const items = [item({ unit: 'seconds', value: 20 })];
    const first = player(items); first.advance(10); first.cleanup();
    const second = player(items, mismatch, { persistence: first.persistence });
    assert.ok(hidden(second.get('.resume-overlay')));
    second.advance(3);
    assert.equal(second.get('.ex-value').textContent, '20');
  });
}

test('malformed snapshot is ignored without breaking a new workout', () => {
  const items = [item()];
  const first = player(items); first.advance(3); first.cleanup();
  first.persistence.data.checkpoint.state = { ...first.persistence.data.checkpoint.state, phase: 'complete', completion: { eventId: 'x' }, swaps: { constructor: 'x' } };
  const second = player(items, {}, { persistence: first.persistence });
  second.advance(3);
  assert.equal(second.get('.ex-name').textContent, 'Exercise');
  assert.equal(second.completed.length, 0);
});

for (const interruption of ['hide', 'cleanup', 'details']) {
  test('an expired final timer is saved before ' + interruption + ', with its original deadline', async () => {
    const persistence = memoryState({ rejectCompletion: true });
    const items = [item({ unit: 'seconds', value: 5 })];
    const first = player(items, {}, { persistence });
    first.advance(3);
    first.elapse(5.1); // the final interval callback has not run yet
    if (interruption === 'details') first.get('.ex-visual').click();
    else first[interruption]();
    assert.equal(first.completed.length, 1);
    const originalEvent = first.completed[0];
    assert.equal(originalEvent.completedAt, '2026-10-24T08:00:08.000Z');
    assert.equal(originalEvent.completedOn, '2026-10-24');
    assert.equal(persistence.data.checkpoint.state.phase, 'complete');
    assert.ok(hidden(first.get('.resume-overlay')));
    assert.ok(hidden(first.get('.info-overlay')));
    first.cleanup();

    const nextMorning = player(items, {}, { persistence, startAt: '2026-10-25T08:00:00Z' });
    await settle();
    assert.equal(nextMorning.completed.length, 1);
    assert.deepEqual(nextMorning.completed[0], originalEvent);
    assert.ok(hidden(nextMorning.get('.resume-overlay')));
    assert.equal(nextMorning.get('.save-status').textContent, 'Waiting for connection');
  });
}

test('a delayed final timer callback records its deadline rather than callback time', () => {
  const p = player([item({ unit: 'seconds', value: 5 })]);
  p.advance(3); p.elapse(5.7); p.advance(0);
  assert.equal(p.completed.length, 1);
  assert.equal(p.completed[0].completedAt, '2026-10-24T08:00:08.000Z');
});

test('hiding before the final deadline never credits hidden time; finishing next morning uses that date', () => {
  const p = player([item({ unit: 'seconds', value: 5 })]);
  p.advance(3); p.elapse(4.5); p.hide();
  assert.equal(p.completed.length, 0);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 500);
  p.elapse(24 * 60 * 60); p.hide(); p.show();
  assert.equal(p.completed.length, 0);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 500);
  p.get('.resume-continue').click(); p.advance(1);
  assert.equal(p.completed.length, 1);
  assert.equal(p.completed[0].completedAt, '2026-10-25T08:00:08.000Z');
  assert.equal(p.completed[0].completedOn, '2026-10-25');
});

test('an expired first side of the final exercise still requires the second side', () => {
  const p = player([item({ unit: 'seconds', value: 5, perSide: true })]);
  p.advance(3); p.elapse(5.1); p.hide();
  assert.equal(p.completed.length, 0);
  assert.equal(p.persistence.data.checkpoint.state.side, 1);
  p.elapse(24 * 60 * 60); p.show(); p.get('.resume-continue').click();
  p.advance(5); // side change
  assert.equal(p.completed.length, 0);
  p.advance(5);
  assert.equal(p.completed.length, 1);
  assert.equal(p.completed[0].completedOn, '2026-10-25');
});

test('completion survives a finish-screen error before any network send and replays its original date', async () => {
  const storageValues = new Map(), requests = [];
  const first = player([item()], {}, { realStore: true, storageValues });
  first.advance(3);
  first.get('.stage').classList.add = () => { throw new Error('render interrupted'); };
  assert.throws(() => first.get('.ctl-done').click(), /render interrupted/);
  const originalEvent = first.stateStore.pending(1)[0];
  assert.equal(originalEvent.completedOn, '2026-10-24');
  assert.equal(first.stateStore.loadCheckpoint({ userId: 1, position: 0, day: 1,
    resumeKey: 'plan:0:1', programKey: 'plan' }).phase, 'complete');
  first.cleanup();
  const second = player([item()], {}, { realStore: true, storageValues, startAt: '2026-10-25T08:00:00Z',
    fetch: async (_url, init) => {
      const event = JSON.parse(init.body); requests.push(event);
      return { ok: true, json: async () => ({ saved: true, eventId: event.eventId, position: 1, streak: 2 }) };
    },
  });
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0], JSON.parse(JSON.stringify(originalEvent)));
  assert.equal(second.get('.save-status').textContent, 'Saved');
});

test('a zero timer checkpoint with an existing completion reuses that event without another Continue tap', () => {
  const persistence = memoryState({ rejectCompletion: true });
  const items = [item({ unit: 'seconds', value: 5 })];
  const first = player(items, {}, { persistence });
  first.advance(8);
  const originalEvent = first.completed[0];
  Object.assign(persistence.data.checkpoint.state, { phase: 'exercise', remainingMs: 0 });
  first.cleanup();
  const second = player(items, {}, { persistence, startAt: '2026-10-25T08:00:00Z' });
  assert.ok(hidden(second.get('.resume-overlay')));
  assert.equal(persistence.data.checkpoint.state.phase, 'complete');
  assert.equal(second.completed.length, 1);
  assert.deepEqual(second.completed[0], originalEvent);
});

test('offline completion is pending across reload, reuses its event and celebrates only after acknowledgment', async () => {
  const persistence = memoryState({ rejectCompletion: true });
  const items = [item()];
  const first = player(items, {}, { persistence });
  first.advance(3); first.get('.ctl-done').click();
  await settle();
  const event = first.completed[0];
  assert.equal(first.get('.save-status').textContent, 'Waiting for connection');
  assert.ok(!hidden(first.get('.save-retry')));
  assert.equal(first.get('.done-overlay').children.filter(n => n.className === 'confetti-piece').length, 0);
  first.cleanup();
  const second = player(items, {}, { persistence });
  await settle();
  assert.equal(second.completed.length, 1);
  assert.equal(second.completed[0].eventId, event.eventId);
  assert.equal(second.completed[0].completedAt, event.completedAt);
  persistence.options.rejectCompletion = false;
  second.get('.save-retry').click();
  await settle();
  assert.equal(second.get('.save-status').textContent, 'Saved');
  assert.equal(persistence.data.checkpoint, null);
  assert.equal(second.get('.done-overlay').children.filter(n => n.className === 'confetti-piece').length, 60);
});

test('unavailable storage allows exercise and explains that offline completion is not durable', async () => {
  const p = player([item()], {}, { storageUnavailable: true, rejectCompletion: true });
  p.advance(3); p.get('.ctl-done').click();
  await settle();
  assert.equal(p.get('.save-status').textContent, 'Keep this page open');
  assert.ok(!hidden(p.get('.save-retry')));
});

test('duplicate resume events do not create extra timers or wake locks; late locks are released after cleanup', async () => {
  let resolveWake, requests = 0, releases = 0;
  const navigator = { wakeLock: { request() { requests++; return new Promise(resolve => { resolveWake = resolve; }); } } };
  const p = player([item({ unit: 'seconds', value: 20 })], {}, { navigator });
  p.show(); p.show();
  assert.equal(requests, 1);
  p.advance(8); p.hide(); p.show(); p.show();
  assert.equal(requests, 1);
  p.get('.resume-continue').click(); p.show();
  p.advance(1);
  assert.equal(p.get('.ex-value').textContent, '14');
  p.cleanup();
  resolveWake({ released: false, release() { releases++; return Promise.resolve(); }, addEventListener() {} });
  await settle();
  assert.equal(releases, 1);
  assert.equal(requests, 1);
});

test('real shared storage restores a paused timer in a fresh page and records the same finished event', async () => {
  const storageValues = new Map(), requests = [];
  const items = [item({ unit: 'seconds', value: 20 })];
  const first = player(items, {}, { realStore: true, storageValues });
  first.advance(8.25); first.hide(); first.cleanup();
  const second = player(items, {}, {
    realStore: true, storageValues,
    fetch: async (url, init) => {
      const event = JSON.parse(init.body);
      assert.equal(url, '/api/workouts/complete');
      const pending = second.stateStore.pending(1);
      assert.equal(pending[0].eventId, event.eventId); // persisted before send
      requests.push(event);
      return { ok: true, json: async () => ({ saved: true, eventId: event.eventId, position: 1, streak: 2 }) };
    },
  });
  assert.equal(second.get('.ex-value').textContent, '15');
  second.advance(60);
  assert.equal(requests.length, 0);
  second.get('.resume-continue').click(); second.advance(15);
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(second.get('.save-status').textContent, 'Saved');
  assert.equal(second.stateStore.pending(1).length, 0);
  assert.equal(second.stateStore.getResume(1, 0, 'plan'), null);
});

test('real module retries a pending finish after page eviction without a new event or false success', async () => {
  const storageValues = new Map(), requests = [];
  const first = player([item()], {}, { realStore: true, storageValues });
  first.advance(3); first.get('.ctl-done').click(); await settle();
  const originalEvent = first.stateStore.pending(1)[0];
  assert.equal(first.get('.save-status').textContent, 'Waiting for connection');
  assert.ok(hidden(first.get('.applause')));
  assert.ok(hidden(first.get('.done-streak')));
  first.cleanup();
  const second = player([item()], {}, { realStore: true, storageValues, fetch: async (url, init) => {
    const event = JSON.parse(init.body); requests.push(event);
    return { ok: true, json: async () => ({ saved: true, eventId: event.eventId, position: 1, streak: 3 }) };
  } });
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(requests[0].eventId, originalEvent.eventId);
  assert.equal(requests[0].completedAt, originalEvent.completedAt);
  assert.equal(second.get('.save-status').textContent, 'Saved');
  assert.ok(!hidden(second.get('.applause')));
  assert.equal(second.stateStore.getResume(1, 0, 'plan'), null);
});

test('a restored active attempt cannot use an older cached receipt as proof of a new finish', async () => {
  const storageValues = new Map(), requests = [];
  const identity = { userId: 9, day: 19, position: 108, programKey: 'plan', resumeKey: 'plan:108:19' };
  const savedResponse = event => ({ ok: true,
    json: async () => ({ saved: true, eventId: event.eventId, position: 109, streak: 5 }) });
  const first = player([item()], identity, { realStore: true, storageValues, startAt: '2026-10-30T08:00:00Z',
    fetch: async (_url, init) => { const event = JSON.parse(init.body); requests.push(event); return savedResponse(event); },
  });
  first.advance(3);
  const sharedAttemptId = first.stateStore.loadCheckpoint(identity).eventId;
  let acknowledgeSecond;
  const second = player([item()], identity, { realStore: true, storageValues, startAt: '2026-11-01T08:00:00Z',
    fetch: async (_url, init) => {
      const event = JSON.parse(init.body); requests.push(event);
      return new Promise(resolve => { acknowledgeSecond = () => resolve(savedResponse(event)); });
    },
  });
  assert.equal(second.stateStore.loadCheckpoint(identity).eventId, sharedAttemptId);
  // Earlier clients completed using the shared checkpoint identity. Keep this
  // legacy receipt to reproduce the failure on already installed applications.
  await first.stateStore.sendCompletion({ eventId: sharedAttemptId, userId: 9, day: 19, position: 108,
    completedAt: '2026-10-30T08:00:03.000Z', completedOn: '2026-10-30' });
  second.get('.resume-continue').click(); second.get('.ctl-done').click();
  await settle();
  assert.equal(requests.length, 2, 'the new finish must reach the server despite the old cached acknowledgment');
  assert.notEqual(requests[1].eventId, sharedAttemptId);
  assert.equal(requests[1].completedOn, '2026-11-01');
  assert.equal(requests[1].position, 108);
  assert.equal(second.get('.save-status').textContent, 'Saving');
  assert.ok(hidden(second.get('.applause')), 'no applause for the old receipt while the new request is pending');
  acknowledgeSecond(); await settle();
  assert.equal(second.get('.save-status').textContent, 'Saved');
  assert.ok(!hidden(second.get('.applause')));
  assert.equal(second.get('.done-overlay').children.filter(node => node.className === 'confetti-piece').length, 60);
});

test('a new finish remains distinct from an older unsent completion with the shared attempt identity', async () => {
  const storageValues = new Map(), requests = [];
  let online = false;
  const fetch = async (_url, init) => {
    const event = JSON.parse(init.body); requests.push(event);
    if (!online) throw Error('offline');
    return { ok: true, json: async () => ({ saved: true, eventId: event.eventId, position: 1, streak: 2 }) };
  };
  const identity = { userId: 1, day: 1, position: 0, programKey: 'plan', resumeKey: 'plan:0:1' };
  const first = player([item()], {}, { realStore: true, storageValues, fetch, startAt: '2026-10-30T08:00:00Z' });
  first.advance(3);
  const sharedAttemptId = first.stateStore.loadCheckpoint(identity).eventId;
  const second = player([item()], {}, { realStore: true, storageValues, fetch, startAt: '2026-11-01T08:00:00Z' });
  const original = { eventId: sharedAttemptId, userId: 1, day: 1, position: 0,
    completedAt: '2026-10-30T08:00:03.000Z', completedOn: '2026-10-30' };
  await assert.rejects(first.stateStore.sendCompletion(original), /offline/);
  second.get('.resume-continue').click(); second.get('.ctl-done').click(); await settle();
  const pending = JSON.parse(JSON.stringify(second.stateStore.pending(1)));
  assert.equal(pending.length, 2, 'the older unsent event must not absorb the newer finish');
  assert.deepEqual(pending.find(event => event.eventId === sharedAttemptId), original);
  const current = pending.find(event => event.eventId !== sharedAttemptId);
  assert.equal(current.completedOn, '2026-11-01');
  assert.equal(current.position, original.position);
  assert.ok(hidden(second.get('.applause')));
  online = true;
  await second.stateStore.flush(1);
  assert.deepEqual(requests.slice(-2).sort((a, b) => a.completedOn.localeCompare(b.completedOn)), [original, current]);
  assert.equal(second.stateStore.pending(1).length, 0);
  assert.equal(second.get('.save-status').textContent, 'Saved');
});

test('concurrent finishes from one shared active checkpoint have independent receipts and the same captured position', async () => {
  const storageValues = new Map(), requests = [];
  const fetch = async (_url, init) => {
    const event = JSON.parse(init.body); requests.push(event);
    return { ok: true, json: async () => ({ saved: true, eventId: event.eventId, position: 1, streak: 1 }) };
  };
  const identity = { userId: 1, day: 1, position: 0, programKey: 'plan', resumeKey: 'plan:0:1' };
  const first = player([item()], {}, { realStore: true, storageValues, fetch });
  first.advance(3);
  const attemptId = first.stateStore.loadCheckpoint(identity).eventId;
  const second = player([item()], {}, { realStore: true, storageValues, fetch });
  assert.equal(second.stateStore.loadCheckpoint(identity).eventId, attemptId);
  second.get('.resume-continue').click();
  first.get('.ctl-done').click(); second.get('.ctl-done').click(); await settle();
  assert.equal(requests.length, 2);
  assert.equal(new Set(requests.map(event => event.eventId)).size, 2);
  assert.ok(requests.every(event => event.eventId !== attemptId && event.position === 0 && event.day === 1));
  assert.equal(first.get('.save-status').textContent, 'Saved');
  assert.equal(second.get('.save-status').textContent, 'Saved');
});

test('an expired scheduled restart resolves the current day before reading an old checkpoint', () => {
  const persistence = memoryState();
  const first = player([item({ unit: 'seconds', value: 20 })], {}, { persistence });
  first.advance(8); first.cleanup();
  const original = JSON.stringify(persistence.data.checkpoint);
  const second = player([item({ unit: 'seconds', value: 20 })], { restartAt: '2026-10-24T07:59:59Z' }, { persistence });
  assert.deepEqual(second.navigations, ['/start']);
  assert.equal(JSON.stringify(persistence.data.checkpoint), original);
  second.advance(30);
  assert.equal(second.completed.length, 0);
});

test('a scheduled restart redirects on return, but never navigates while hidden', () => {
  const p = player([item({ unit: 'seconds', value: 20 })], { restartAt: '2026-10-24T08:00:10Z' });
  p.advance(8); p.hide(); p.advance(100);
  assert.equal(p.navigations.length, 0);
  p.show(); p.show();
  assert.deepEqual(p.navigations, ['/start']);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 15000);
  p.advance(20);
  assert.equal(p.completed.length, 0);
});

for (const control of ['.resume-continue', '.resume-restart']) {
  test(control + ' checks the restart deadline while already showing the paused page', () => {
    const p = player([item({ unit: 'seconds', value: 20 })], { restartAt: '2026-10-24T08:00:10Z' });
    p.advance(8); p.hide(); p.show(); p.advance(3);
    p.get(control).click();
    assert.deepEqual(p.navigations, ['/start']);
    p.advance(30);
    assert.equal(p.completed.length, 0);
  });
}

test('invalid restart deadlines are ignored and a finished pending event is preserved after the deadline', async () => {
  const invalid = player([item()], { restartAt: 'not-a-date' });
  invalid.advance(3);
  assert.equal(invalid.get('.ex-name').textContent, 'Exercise');
  assert.equal(invalid.navigations.length, 0);
  const p = player([item()], { restartAt: '2026-10-24T08:00:10Z' }, { rejectCompletion: true });
  p.advance(3); p.get('.ctl-done').click(); await settle();
  const event = p.completed[0];
  p.hide(); p.advance(100); p.show();
  assert.equal(p.navigations.length, 0);
  assert.equal(p.completed[0].eventId, event.eventId);
  assert.equal(p.get('.save-status').textContent, 'Waiting for connection');
});

const demo = (kind = 'alternating', fields = {}) => ({ src: '/poses/demo', frames: 3, kind, ...fields });
const demoPosition = p => p.get('.ex-visual').style.backgroundPosition;

test('plays published strips for all four figures and saved child demonstrations', () => {
  for (const figure of ['m', 'f', 'b', 'g']) {
    for (const src of [`/static/exercise-art/v1/IT45/${figure}/alternating.webp?v=0123456789abcdef`, `/poses/demo?sex=${figure}`]) {
      const p = player([item({ animation: demo('alternating', { src }) })]);
      p.advance(4);
      assert.equal(p.get('.ex-visual').style.backgroundImage, `url("${src}")`);
      assert.equal(demoPosition(p), '50% 50%');
      p.cleanup();
    }
  }
});

test('alternating demonstration shows both legs through neutral without adding workout steps', () => {
  const p = player([item({ perSide: true, animation: demo() }), item({ id: 'next' })], { selfManagedSides: true });
  p.advance(3);
  const positions = [demoPosition(p)];
  for (let n = 0; n < 4; n++) { p.advance(1); positions.push(demoPosition(p)); }
  assert.deepEqual(positions, ['0% 50%', '50% 50%', '0% 50%', '100% 50%', '0% 50%']);
  assert.ok(hidden(p.get('.ex-svg')));
  assert.equal(p.get('.ex-value').textContent, '× 6');
  assert.equal(p.get('.ex-each').textContent, 'per side');
  p.get('.ctl-done').click();
  assert.equal(p.get('.ex-index').textContent, '2/2');
  assert.equal(p.get('.ex-visual').style.backgroundImage, 'none');
  assert.ok(hidden(p.get('.ex-visual')));
});

test('movement returns through its middle and a second strip demonstrates the other side', () => {
  const p = player([item({ animation: demo('movement', { otherSrc: '/poses/other' }) })]);
  p.advance(3);
  const shown = [];
  for (let n = 0; n < 11; n++) {
    shown.push([p.get('.ex-visual').style.backgroundImage, demoPosition(p)]);
    p.advance(1);
  }
  assert.deepEqual(shown.map(x => x[1]), ['0% 50%', '50% 50%', '100% 50%', '50% 50%', '0% 50%', '0% 50%', '50% 50%', '100% 50%', '50% 50%', '0% 50%', '0% 50%']);
  assert.ok(shown.slice(0, 5).every(x => x[0] === 'url("/poses/demo")'));
  assert.ok(shown.slice(5, 10).every(x => x[0] === 'url("/poses/other")'));
});

test('a forward/back step sequence plays all phases in order instead of reversing the lead foot', () => {
  const p = player([item({ animation: demo('sequence', { otherSrc: '/poses/return' }) })]);
  p.advance(3);
  const shown = [];
  for (let n = 0; n < 7; n++) {
    shown.push([p.get('.ex-visual').style.backgroundImage, demoPosition(p)]);
    p.advance(1);
  }
  assert.deepEqual(shown, [
    ['url("/poses/demo")', '0% 50%'], ['url("/poses/demo")', '50% 50%'], ['url("/poses/demo")', '100% 50%'],
    ['url("/poses/return")', '0% 50%'], ['url("/poses/return")', '50% 50%'], ['url("/poses/return")', '100% 50%'],
    ['url("/poses/demo")', '0% 50%'],
  ]);
});

test('detail demonstration plays by itself without consuming exercise time', () => {
  const p = player([item({ unit: 'seconds', value: 20, animation: demo() })]);
  p.advance(5);
  p.get('.ex-visual').click();
  const remaining = p.persistence.data.checkpoint.state.remainingMs;
  assert.ok(!hidden(p.get('.info-overlay')));
  const seen = new Set();
  for (let n = 0; n < 4; n++) { p.advance(1); seen.add(demoPosition(p)); }
  assert.ok(seen.size > 1, 'the card keeps animating');
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, remaining);
  p.get('.info-close').click();
  p.advance(1);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, remaining - 1000);
  p.cleanup();
  const stopped = demoPosition(p);
  p.advance(20);
  assert.equal(demoPosition(p), stopped);
});

test('hidden app pauses the demonstration and requires Continue before restarting', () => {
  const p = player([item({ animation: demo() })]);
  p.advance(4);
  p.get('.ex-visual').click();
  p.hide();
  const stopped = demoPosition(p);
  p.advance(10);
  p.show();
  p.advance(10);
  assert.equal(demoPosition(p), stopped);
  assert.ok(hidden(p.get('.info-overlay')));
  p.get('.resume-continue').click();
  p.advance(1);
  assert.equal(demoPosition(p), '50% 50%');
});

test('missing animation falls back to the still and only current exercise strips are loaded', () => {
  const p = player([item({ svg: '/poses/still', animation: demo() }), item({ id: 'later', animation: demo('movement', { src: '/poses/later' }) })]);
  p.advance(3);
  assert.deepEqual(p.images.map(image => image.src), ['/poses/demo']);
  p.images[0].onerror();
  assert.equal(p.get('.ex-svg').src, '/poses/still');
  assert.ok(!hidden(p.get('.ex-svg')));
  assert.equal(p.get('.ex-visual').style.backgroundImage, 'none');
  p.advance(4);
  assert.equal(p.images.length, 1);
});

test('reduced motion keeps the workout still; opening the card shows the movement', () => {
  const p = player([item({ animation: demo() })], {}, { reducedMotion: true });
  p.advance(10);
  assert.equal(demoPosition(p), '0% 50%');
  p.get('.ex-visual').click();
  p.advance(1);
  assert.equal(demoPosition(p), '50% 50%');
});

test('compass demonstration visits all four directions with a return to neutral', () => {
  const p = player([item({ animation: demo('alternating', { otherSrc: '/poses/back-left' }) })]);
  p.advance(3);
  const shown = [];
  for (let n = 0; n < 8; n++) {
    shown.push([p.get('.ex-visual').style.backgroundImage, demoPosition(p)]);
    p.advance(1);
  }
  assert.deepEqual(shown.map(x => x[1]), ['0% 50%', '50% 50%', '0% 50%', '100% 50%', '0% 50%', '50% 50%', '0% 50%', '100% 50%']);
  assert.ok(shown.slice(0, 4).every(x => x[0] === 'url("/poses/demo")'));
  assert.ok(shown.slice(4).every(x => x[0] === 'url("/poses/back-left")'));
});

test('the ring of a timed side is empty just as its count reaches zero', () => {
  const p = player([item({ unit: 'seconds', value: 5 }), item({ name: 'Next' })]);
  p.advance(3); // get ready
  const ring = () => [p.get('.ex-value').textContent, Math.round(Number(p.get('.ring-arc').style.strokeDashoffset))];
  // Each whole second sends the arc on to where the next one will find it.
  assert.deepEqual(ring(), ['5', 20]);
  p.advance(1);
  assert.deepEqual(ring(), ['4', 40]);
  p.advance(3);
  assert.deepEqual(ring(), ['1', 100]); // empty when the last second runs out
  assert.equal(p.get('.ex-value').classList.contains('last'), false);
});

test('separate timed sides restart the demonstration when the side changes', () => {
  const p = player([item({ unit: 'seconds', value: 5, perSide: true, animation: demo('movement') })]);
  p.advance(13);
  assertWorkingSide(p, 2);
  assert.equal(demoPosition(p), '0% 50%');
  p.advance(1);
  assert.equal(demoPosition(p), '50% 50%');
});

test('tapping picture or title during get-ready and rest opens upcoming exercise card and pauses countdown', () => {
  const first = item({ id: 'first', name: 'First Exercise', rest: 10 });
  const second = item({
    id: 'second', name: 'Upcoming Plank', unit: 'seconds', value: 30, animation: demo('movement'),
    repl: { id: 'easier', name: 'Knee Plank', unit: 'seconds', value: 20, scale: false, perSide: false, svg: '/poses/knee' },
  });
  const p = player([first, second]);

  // 1. Tapping picture during initial 3-2-1 get-ready opens card for first exercise and pauses countdown
  p.advance(1);
  assert.equal(String(p.get('.rest-count').textContent), '2');
  p.get('.rest-visual').click();
  assert.ok(!hidden(p.get('.info-overlay')));
  assert.equal(p.get('.info-name').textContent, 'First Exercise');
  p.advance(25);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 2000);
  p.get('.info-close').click();
  assert.ok(hidden(p.get('.info-overlay')));
  p.advance(2);
  assert.equal(p.get('.ex-name').textContent, 'First Exercise');

  // 2. Finish first exercise -> enter 10s rest before second exercise
  p.get('.ctl-done').click();
  p.advance(3);
  assert.equal(String(p.get('.rest-count').textContent), '7');
  assert.equal(p.get('.rest-name').textContent, 'Upcoming Plank');

  // Tapping picture during rest opens card for UPCOMING exercise (not first), animates it, and pauses rest
  p.get('.rest-visual').click();
  assert.ok(!hidden(p.get('.info-overlay')));
  assert.equal(p.get('.info-name').textContent, 'Upcoming Plank');
  assert.ok(!hidden(p.get('.info-replace')));
  p.advance(20);
  assert.equal(p.persistence.data.checkpoint.state.remainingMs, 7000);

  // Replacing from the card during rest updates the rest preview and resumes countdown into the replacement
  p.get('.info-replace').click();
  assert.ok(hidden(p.get('.info-overlay')));
  assert.equal(p.get('.rest-name').textContent, 'Knee Plank');
  p.advance(7);
  assert.equal(p.get('.ex-name').textContent, 'Knee Plank');
});
