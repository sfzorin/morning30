import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const script = readFileSync(new URL('./app-bridge.js', import.meta.url), 'utf8');

function browser(start, useNavigationAPI) {
  let click, index = 0;
  const entries = [{ url: new URL(start), state: null }];
  const location = {
    get origin() { return entries[index].url.origin; },
    get pathname() { return entries[index].url.pathname; },
    get search() { return entries[index].url.search; },
  };
  const history = {
    get state() { return entries[index].state; },
    pushState(state, title, href) {
      entries.splice(index + 1, Infinity, { url: new URL(href, entries[index].url), state });
      index++;
    },
    back() { index--; },
  };
  const window = { location, addEventListener(type, fn) { if (type === 'click') click = fn; } };
  if (useNavigationAPI) {
    window.navigation = {
      get currentEntry() { return { index }; },
      entries: () => entries.map(({ url }, key) => ({ key, url: url.href })),
      traverseTo(key) { index = key; return { finished: Promise.resolve() }; },
    };
  }
  runInNewContext(script, { window, location, history, URL, URLSearchParams });
  return {
    history, location,
    clickBack(paths) {
      const link = { dataset: { backPaths: paths } };
      let handled = false;
      click({ button: 0, target: { closest: () => link }, stopImmediatePropagation() {}, preventDefault() { handled = true; } });
      return handled;
    },
  };
}

for (const navigationAPI of [true, false]) {
  test('screen links return to the previous allowed route with Navigation API ' + navigationAPI, () => {
    const page = browser('https://morning.test/today', navigationAPI);
    page.history.pushState(null, '', '/library');
    assert.equal(page.clickBack('/program /today'), true);
    assert.equal(page.location.pathname, '/today');
    page.history.pushState(null, '', '/register');
    assert.equal(page.clickBack('/ /settings'), false);
    assert.equal(page.location.pathname, '/register');
  });
  test('a direct visit keeps its normal Back destination with Navigation API ' + navigationAPI, () => {
    const page = browser('https://morning.test/coach', navigationAPI);
    assert.equal(page.clickBack('/ /program'), false);
  });
}

test('an external entry with an allowed pathname does not handle Back', () => {
  const page = browser('https://outside.test/program', true);
  page.history.pushState(null, '', 'https://morning.test/coach');
  assert.equal(page.clickBack('/ /program'), false);
});

test('Android export is offered only on the finished workout and never consumes a navigation tap', () => {
  const local = new Map([['m30.health.pending', '[{"title":"older workout"}]']]);
  const documentHandlers = new Map();
  const windowClicks = [];
  const exportLink = { classList: { remove(name) { assert.equal(name, 'hidden'); } } };
  const location = { origin: 'https://morning.test', search: '?app=android', hash: '', href: 'https://morning.test/' };
  const window = {
    location,
    addEventListener(name, handler) { if (name === 'click') windowClicks.push(handler); },
    localStorage: {
      setItem: (k, v) => local.set(k, v),
      getItem: k => local.get(k) ?? null,
      removeItem: k => local.delete(k),
    },
  };
  const document = {
    addEventListener: (name, handler) => documentHandlers.set(name, handler),
    querySelector: selector => selector.includes('data-health-export') ? exportLink : null,
  };
  runInNewContext(script, { window, location, history: {}, document, URLSearchParams });
  assert.equal(local.has('m30.health.pending'), false);
  assert.equal(documentHandlers.has('click'), false);
  const detail = { start: 1000, end: 61000, title: 'Mobility', kind: 'stretch' };
  documentHandlers.get('m30:workout')({ detail: { ...detail, end: 1500 } });
  assert.equal(exportLink.href, undefined);
  documentHandlers.get('m30:workout')({ detail });
  assert.match(exportLink.href, /^intent:\/\/health\?start=1000&end=61000&kind=stretch&title=Mobility#/);
  assert.equal(location.href, 'https://morning.test/');

  const route = { origin: location.origin, target: '', hasAttribute: () => false };
  let hookStopped = false, browserDefaultPrevented = false;
  const click = {
    button: 0,
    target: { closest: selector => selector.includes('data-d0c') ? route : null },
    preventDefault() { browserDefaultPrevented = true; },
    stopImmediatePropagation() { hookStopped = true; },
  };
  for (const handler of windowClicks) handler(click);
  assert.equal(hookStopped, true);
  assert.equal(browserDefaultPrevented, false);
  hookStopped = false;
  for (const handler of windowClicks) handler({ ...click, ctrlKey: true });
  assert.equal(hookStopped, false);
});
