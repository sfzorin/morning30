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
