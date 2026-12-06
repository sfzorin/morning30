// Talks to the morning30 apps for iPhone and Android. The site is the same
// everywhere; inside an app it shows the app-only rows (the morning reminder)
// and hands their values to the phone, which schedules the notification.
//
// iOS: the app injects window.morning30App = {platform, reminder} before the
// page loads and listens on webkit.messageHandlers.morning30.
// Android: the app opens the site with ?app=android#reminder=HH:MM; the values
// are kept in localStorage, and changes go back through an intent:// link.
(function () {
  // Some screens have more than one entry point. Use a known in-app history
  // entry when possible. A direct visit uses the link's normal destination.
  if (!window.__m30BackLinks) {
    window.__m30BackLinks = true;
    // Older WebViews do not expose the preceding entry. Doors creates these
    // entries with pushState, so record the source on the entry itself. This
    // also survives reload and back/forward without tracking other tabs.
    if (!window.navigation) {
      var push = history.pushState;
      history.pushState = function (state, title, url) {
        if (state == null || Object.getPrototypeOf(state) === Object.prototype) {
          state = Object.assign({}, state, { m30PreviousPath: location.pathname });
        }
        return push.call(this, state, title, url);
      };
    }
    window.addEventListener("click", function (event) {
      if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
      var link = event.target.closest && event.target.closest("a[data-back-paths]");
      if (!link) return;
      var nav = window.navigation;
      var previous = nav && nav.currentEntry && nav.entries()[nav.currentEntry.index - 1];
      var previousPath = !nav && history.state && history.state.m30PreviousPath;
      if (previous && previous.url) {
        var url = new URL(previous.url);
        if (url.origin === location.origin) previousPath = url.pathname;
      }
      if (!previousPath || !link.dataset.backPaths.split(" ").includes(previousPath.replace(/\/$/, "") || "/")) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      if (nav) nav.traverseTo(previous.key).finished.catch(function () { location.assign(link.href); });
      else history.back();
    }, true);
  }
  var KEY = "m30.app";
  var data = {};
  try {
    data = $data("reminder") || {};
    if (typeof data === "string") data = JSON.parse(data);
  } catch (_) {}

  function load() {
    var q = new URLSearchParams(window.location.search);
    if (q.get("app") === "android") {
      var fragment = new URLSearchParams(window.location.hash.slice(1));
      // Older Android builds send the reminder in the query string.
      var reminder = fragment.has("reminder") ? fragment.get("reminder") : q.get("reminder");
      if (reminder === null) {
        try { reminder = JSON.parse(window.localStorage.getItem(KEY)).reminder; } catch (_) {}
      }
      save({ platform: "android", reminder: reminder || "", confirmReminder: q.get("confirmReminder") === "1" });
      if (fragment.has("reminder")) {
        q.delete("reminderChanged");
        window.history.replaceState(window.history.state, "", window.location.pathname + "?" + q);
      }
    }
    if (window.morning30App && window.morning30App.platform) return window.morning30App;
    try { return JSON.parse(window.localStorage.getItem(KEY) || "null"); } catch (_) { return null; }
  }
  function save(app) {
    try { window.localStorage.setItem(KEY, JSON.stringify(app)); } catch (_) {}
  }
  // ---- Finished workouts → Apple Health (iOS) / Health Connect (Android) ----
  // player.js fires "m30:workout" when a workout ends. Each workout is sent once.
  var SENT = "m30.health.sent";
  function readList(key) {
    try { var v = JSON.parse(window.localStorage.getItem(key) || "[]"); return Array.isArray(v) ? v : []; } catch (_) { return []; }
  }
  function writeList(key, list) {
    try { window.localStorage.setItem(key, JSON.stringify(list.slice(-20))); } catch (_) {}
  }
  function workoutOf(d) {
    var end = Number(d && d.end);
    if (!Number.isFinite(end)) end = Date.now();
    var start = Number(d && d.start);
    // An interrupted and resumed workout can span hours; fall back to its planned length.
    if (!Number.isFinite(start) || start >= end || end - start > 3 * 3600 * 1000) {
      start = end - Math.max(60, Number(d && d.estSec) || 900) * 1000;
    }
    return { id: String(d && d.eventId || end), start: Math.round(start), end: Math.round(end),
      title: String(d && d.title || "").slice(0, 80), kind: d && d.kind === "stretch" ? "stretch" : "strength" };
  }
  function healthURL(w) {
    return "intent://health?start=" + w.start + "&end=" + w.end + "&kind=" + w.kind + "&title=" + encodeURIComponent(w.title) +
      "#Intent;scheme=morning30;package=" + (data.androidPackage || "com.morning30.app") + ";end";
  }
  function listenForWorkouts(app) {
    if (window.__m30Health) return; // the bridge can load more than once
    window.__m30Health = true;
    if (app.platform === "android") {
      // Older versions saved unsent exports on this device without an account ID.
      try { window.localStorage.removeItem("m30.health.pending"); } catch (_) {}
    }
    document.addEventListener("m30:workout", function (e) {
      var w = workoutOf(e.detail);
      if (w.end - w.start < 60000) return; // skipped through: not a workout worth recording
      if (app.platform === "android") {
        // Only the explicit export tap opens Health Connect. The native app
        // uses the workout start as its record ID, so a retry is safe.
        var link = document.querySelector(".done-overlay [data-health-export]");
        if (link) {
          link.href = healthURL(w);
          link.classList.remove("hidden");
        }
        return;
      }
      var sent = readList(SENT);
      if (sent.indexOf(w.id) >= 0) return;
      sent.push(w.id);
      writeList(SENT, sent);
      if (app.platform === "ios" && window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.morning30) {
        window.webkit.messageHandlers.morning30.postMessage({ type: "workout", start: w.start, end: w.end, title: w.title, kind: w.kind });
        return;
      }
    });
  }

  function send(app, time) {
    var msg = { type: "reminder", time: time, title: data.title || "", body: data.body || "" };
    if (app.platform === "ios" && window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.morning30) {
      window.webkit.messageHandlers.morning30.postMessage(msg);
      return;
    }
    if (app.platform === "android") {
      var query = "time=" + encodeURIComponent(time);
      if (app.confirmReminder) {
        var language = row.closest("[lang]");
        if (language) query += "&lang=" + encodeURIComponent(language.lang);
      } else {
        query += "&title=" + encodeURIComponent(msg.title) + "&body=" + encodeURIComponent(msg.body);
      }
      window.location.href = "intent://reminder?" + query + "#Intent;scheme=morning30;package=" + (data.androidPackage || "com.morning30.app") + ";end";
    }
  }

  var app = load();
  if (!app) return;
  if (app.platform === "android" && !window.__m30AndroidLinks) {
    window.__m30AndroidLinks = true;
    // On route links Doors pushes the URL before its server hook has updated the
    // screen. If the connection was suspended, the URL can already match while
    // the old screen is still visible, so tapping again does nothing. In the
    // Android app let Chrome load the link and own the corresponding Back entry.
    window.addEventListener("click", function (event) {
      if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
      var link = event.target.closest && event.target.closest("a[data-d0c][href^='/']");
      if (link && link.origin === location.origin && !link.target && !link.hasAttribute("download")) {
        event.stopImmediatePropagation();
      }
    }, true);
  }
  listenForWorkouts(app);
  var row = document.querySelector("[data-app-reminder]");
  if (!row) return;
  var select = row.querySelector("select");
  row.classList.remove("hidden");
  select.value = app.reminder || "";
  if (app.confirmReminder && !window.__m30ReminderSync) {
    window.__m30ReminderSync = true;
    window.addEventListener("storage", function (e) {
      if (e.key !== KEY || !e.newValue) return;
      var current = document.querySelector("[data-app-reminder] select");
      if (current) {
        try { current.value = JSON.parse(e.newValue).reminder || ""; } catch (_) {}
      }
    });
  }
  select.addEventListener("change", function () {
    if (app.confirmReminder) {
      var requested = select.value;
      var confirmed = load();
      select.value = confirmed && confirmed.reminder || "";
      send(app, requested);
      return;
    }
    app.reminder = select.value;
    if (window.morning30App) window.morning30App.reminder = select.value;
    save(app);
    send(app, select.value);
  });
})();
