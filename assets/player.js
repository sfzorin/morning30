// Morning workout player — runs entirely client-side from a server-provided
// payload. It steps through exercises (reps + timed), rest periods, voice cues
// and the celebratory finish, then durably reports completion through the stable HTTP API.
//
// Loaded as a managed inline script: $data / $sys are injected by doors.

(function () {
  var raw;
  try { raw = $data("payload"); } catch (e) { raw = null; }
  var payload = {};
  try {
    if (typeof raw === "string") payload = JSON.parse(raw);
    else if (raw && typeof raw === "object") payload = raw;
  } catch (e) { payload = {}; }
  var items = (payload.items || []).slice();
  var originalItems = items.slice();
  var mainRounds = 1;
  items.forEach(function (it) {
    if (it.slot === "main") mainRounds = Math.max(mainRounds, it.round || 1);
  });
  var store = window.MorningWorkoutState;
  if (store) store.start(payload.userId);
  var labels = payload.labels || {};
  var cues = payload.cues || {};
  var enc = payload.enc || [];
  var voiceMode = payload.voiceMode || "normal";   // off | min | normal | detailed
  var voiceOn = voiceMode !== "off";
  var voiceLang = payload.bcp47 || "en-US";        // e.g. "tr-TR"
  var voicePrefix = (payload.lang || "en").toLowerCase(); // e.g. "tr"
  var fixedDifficulty = !!payload.fixedDifficulty;
  var selfManagedSides = !!payload.selfManagedSides;
  var sideChangeSeconds = payload.sideChangeSeconds || 5;
  var level = fixedDifficulty ? 0 : (payload.level || 0); // difficulty −3..+3

  // jsScale mirrors the server's ScaleValue: ±10% per level on reps/seconds,
  // breaths fixed, with min clamps. Lets us re-scale main sets on the fly.
  function jsScale(base, unit, lvl) {
    if (lvl === 0 || unit === "breaths") return base;
    var out = Math.floor((base * (10 + lvl) + 5) / 10);
    if (unit === "reps" && out < 1) out = 1;
    if (unit === "seconds" && out < 5) out = 5;
    return out;
  }
  function val(it) { return it && it.scale && !fixedDifficulty ? jsScale(it.value, it.unit, level) : (it ? it.value : 0); }

  // A short buzz of the phone where it can: a light tap for each of the last
  // seconds, a firm one when an exercise or its second side begins.
  function buzz(strong) {
    if (restoring || paused) return;
    try { if (navigator.vibrate) navigator.vibrate(strong ? 40 : 15); } catch (e) {}
  }

  // The ring around a timed side's seconds: left runs from 1 down to 0; null
  // hides the ring. The clock counts whole seconds, so at each one the arc sets
  // off for where the next will find it: it moves on smoothly and is empty
  // just as the count reaches zero. A paused clock holds it where time stands.
  var ringLeft = null;
  function ringAt(left) {
    el.ringArc.style.strokeDashoffset = String(100 * (1 - left));
    el.ringHead.style.transform = "rotate(" + (360 * left) + "deg)";
  }
  function drawRing(left, totalMs) {
    if (!el.ring || !el.dial) return;
    el.ring.classList.toggle("hidden", left == null);
    el.dial.classList.toggle("ringed", left != null);
    if (left == null) { ringLeft = null; return; }
    // A fresh side fills the ring at once instead of winding it back.
    if (ringLeft == null || left > ringLeft || reducedMotion) {
      el.ringArc.style.transition = el.ringHead.style.transition = "none";
      ringAt(left);
      if (el.ringArc.getBoundingClientRect) el.ringArc.getBoundingClientRect(); // take the full ring first
    }
    ringLeft = left;
    var ahead = running() && !reducedMotion && totalMs > 0 ? Math.max(0, left - 1000 / totalMs) : left;
    el.ringArc.style.transition = el.ringHead.style.transition = reducedMotion ? "none" : "";
    ringAt(ahead);
  }
  // One of the last three seconds: the count beats with the phone's buzz;
  // its colour stays.
  function lastSecond(on) {
    if (!el.dial) return;
    if (!on || reducedMotion) return;
    el.value.classList.remove("beat");
    void el.value.offsetWidth; // restart the beat
    el.value.classList.add("beat");
    buzz(false);
  }

  // Voice selection. Browsers otherwise default to an English voice even when
  // utterance.lang is "tr-TR", so we explicitly pick a voice whose lang matches
  // the target language (this is the Turkish-falls-back-to-English fix).
  var voices = [];
  var chosenVoice = null;
  function loadVoices() {
    if (!("speechSynthesis" in window)) return;
    try { voices = window.speechSynthesis.getVoices() || []; } catch (e) { voices = []; }
    chosenVoice = null;
    var i;
    for (i = 0; i < voices.length; i++) { // exact region match (tr-TR)
      if (voices[i].lang && voices[i].lang.toLowerCase() === voiceLang.toLowerCase()) { chosenVoice = voices[i]; return; }
    }
    for (i = 0; i < voices.length; i++) { // any voice of the language (tr-*)
      var lng = (voices[i].lang || "").toLowerCase().replace("_", "-");
      if (lng === voicePrefix || lng.indexOf(voicePrefix + "-") === 0) { chosenVoice = voices[i]; return; }
    }
  }
  if ("speechSynthesis" in window) {
    loadVoices();
    window.speechSynthesis.onvoiceschanged = loadVoices;
  }

  var root = document.querySelector(".player") || (document.currentScript && document.currentScript.parentElement);
  // Call sites pass CSS selectors (".pbar", ".ex-svg"). Do not prepend another
  // "." — querySelector("..pbar") throws and leaves the player blank.
  var $ = function (sel) {
    if (!root) return null;
    return root.querySelector(sel);
  };

  var el = {
    pbar: $(".pbar"),
    phase: $(".phase"),
    index: $(".ex-index"),
    svg: $(".ex-svg"),
    visual: $(".ex-visual"),
    name: $(".ex-name"),
    value: $(".ex-value"),
    each: $(".ex-each"),
    sideCue: $(".side-change-cue"),
    stage: $(".stage"),
    infoOverlay: $(".info-overlay"),
    infoMedia: $(".info-media"),
    infoVisual: $(".info-visual"),
    infoName: $(".info-name"),
    infoDesc: $(".info-desc"),
    infoHow: $(".info-how"),
    infoHowSec: $(".info-how-sec"),
    infoCorrect: $(".info-correct"),
    infoCorrectSec: $(".info-correct-sec"),
    infoWrong: $(".info-wrong"),
    infoWrongSec: $(".info-wrong-sec"),
    infoBreathing: $(".info-breathing"),
    infoBreathingSec: $(".info-breathing-sec"),
    infoWarn: $(".info-warn"),
    infoWarnSec: $(".info-warn-sec"),
    infoReplace: $(".info-replace"),
    infoClose: $(".info-close"),
    controls: $(".controls"),
    prev: $(".ctl-prev"),
    skip: $(".ctl-skip"),
    done: $(".ctl-done"),
    rest: $(".rest-overlay"),
    restCount: $(".rest-count"),
    restNext: $(".rest-next"),
    restSkip: $(".rest-skip"),
    restBack: $(".rest-back"),
    restTitle: $(".rest-title"),
    restName: $(".rest-name"),
    restVisual: $(".rest-visual"),
    restImg: $(".rest-img"),
    dial: $(".ex-dial"),
    ring: $(".ex-ring"),
    ringArc: $(".ring-arc"),
    ringHead: $(".ring-head"),
    doneOverlay: $(".done-overlay"),
    applause: $(".applause"),
    doneTitle: $(".done-title"),
    doneEnc: $(".done-enc"),
    doneStreak: $(".done-streak"),
    backHome: $(".back-home"),
    diff: $(".lvl-row"),
    diffUp: $(".lvl-up"),
    diffDown: $(".lvl-down"),
    diffLabel: $(".lvl-label")
  };
  var vis = function (e) { return e && !e.classList.contains("hidden"); };

  var i = 0;          // current item index
  var paused = false;
  var ticker = null;
  var frameTimer = null;
  var frameIdx = 0;
  var frameStep = 0;
  var failedAnimations = Object.create(null);
  var reducedMotion = !!(window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches);
  var disposed = false;
  var resumeNeeded = false;
  var redirecting = false;
  var restoring = false;
  var activeClock = null;
  var state = {
    index: 0, side: 1, phase: "ready", remainingMs: 3000, sideDurationMs: null,
    nextIndex: 0, nextSide: 1, level: level, swaps: {},
    eventId: store ? store.newEventId() : String(Date.now()) + Math.random().toString(16).slice(2).repeat(3),
    completion: null, startedAt: Date.now()
  };
  function checkpoint() {
    state.index = i;
    state.side = curSide || 1;
    state.level = level;
    if (store && !disposed) store.saveCheckpoint(payload, state);
  }
  function running() { return !disposed && !finished && !paused && document.visibilityState === "visible"; }

  // Reaction signals use elapsed WORK time, so hidden time and reading a detail
  // card cannot produce overdue bursts. Every resume starts a fresh signal window.
  var reactionNextMs = null, reactionCueTimer = null, reactionHideTimer = null, reactionBag = [];
  var reactionMinSeconds = 3, reactionMaxSeconds = 5;
  function reactionOf(it) {
    var r = it && it.reaction, d = r && r.directions, c = r && r.cadence;
    if (c !== undefined && (!c || Array.isArray(c) || Object.keys(c).length !== 2 ||
      !Number.isInteger(c.startSeconds) || !Number.isInteger(c.endSeconds) ||
      c.startSeconds < 1 || c.startSeconds > 10 || c.endSeconds < 1 || c.endSeconds > c.startSeconds)) return null;
    return it && it.unit === "seconds" && !it.perSide && Array.isArray(d) && d.length === 2 &&
      ((d[0] === "left" && d[1] === "right") || (d[0] === "right" && d[1] === "left")) ? r : null;
  }
  function clearReaction() {
    if (reactionCueTimer != null) clearTimeout(reactionCueTimer);
    if (reactionHideTimer != null) clearTimeout(reactionHideTimer);
    reactionNextMs = null; reactionCueTimer = null; reactionHideTimer = null; reactionBag = [];
    if (el.reaction) el.reaction.classList.add("hidden");
  }
  function reactionDelay(it, remainingMs, first) {
    var cadence = it.reaction.cadence;
    if (!cadence) return 1000 * (first ? reactionMinSeconds :
      reactionMinSeconds + Math.floor(Math.random() * (reactionMaxSeconds - reactionMinSeconds + 1)));
    // Leave three fastest intervals before the closing 3–2–1. The ramp uses
    // only consumed work, including after restoring a paused exercise.
    var rampMs = Math.max(1, state.sideDurationMs - 3000 - 3 * cadence.endSeconds * 1000);
    var progress = Math.max(0, Math.min(1, (state.sideDurationMs - remainingMs) / rampMs));
    return Math.round(1000 * (cadence.startSeconds + (cadence.endSeconds - cadence.startSeconds) * progress));
  }
  function scheduleReaction(it, remainingMs, delay) {
    reactionNextMs = remainingMs - delay;
    reactionCueTimer = setTimeout(function () {
      reactionCueTimer = null;
      tickReaction(it);
    }, delay);
  }
  function startReaction(it) {
    clearReaction();
    if (reactionOf(it) && running()) scheduleReaction(it, state.remainingMs, reactionDelay(it, state.remainingMs, true));
  }
  function drawReactionDirection(it) {
    if (!reactionBag.length) {
      // A shuffled bag gives both directions without a predictable alternation.
      reactionBag = it.reaction.directions.concat(it.reaction.directions);
      for (var n = reactionBag.length - 1; n > 0; n--) {
        var j = Math.floor(Math.random() * (n + 1));
        var swap = reactionBag[n]; reactionBag[n] = reactionBag[j]; reactionBag[j] = swap;
      }
    }
    return reactionBag.pop();
  }
  function tickReaction(it) {
    if (!reactionOf(it) || !running()) return;
    // The workout display ticks once a second; reaction intervals can be
    // fractional. Read the same active clock without advancing its checkpoint.
    var remainingMs = state.remainingMs - (activeClock ? Math.max(0, Date.now() - activeClock.lastAt) : 0);
    if (remainingMs <= 3000) { clearReaction(); return; }
    if (reactionNextMs == null || remainingMs > reactionNextMs) return;
    if (reactionCueTimer != null) clearTimeout(reactionCueTimer);
    if (reactionHideTimer != null) clearTimeout(reactionHideTimer);
    var direction = drawReactionDirection(it);
    var word = cues["reaction_" + direction] || direction;
    el.reactionArrow.setAttribute("data-dir", direction); // drawn as an icon in CSS
    el.reactionWord.textContent = word;
    el.reaction.classList.remove("hidden");
    sayNow(word);
    var delay = reactionDelay(it, remainingMs, false);
    // Even repeated directions visibly flash at the one-second cadence.
    reactionHideTimer = setTimeout(function () {
      reactionHideTimer = null;
      el.reaction.classList.add("hidden");
    }, Math.min(2000, delay - 250));
    // Schedule from current work time, never replay overdue signals in a burst.
    scheduleReaction(it, remainingMs, delay);
  }

  function framesOf(it) {
    if (it && it.frames && it.frames.length) return it.frames;
    if (it && it.svg) return [it.svg];
    return [];
  }
  function stopFrames() {
    if (frameTimer) { clearInterval(frameTimer); frameTimer = null; }
  }
  function animationOf(it) {
    var a = it && it.animation;
    var poseURL = /^(?:\/poses\/[a-z0-9_-]+(?:\?sex=[mfbg])?|\/static\/exercise-art\/v1\/[A-Z]+[0-9]+\/[mfbg]\/(?:movement|sequence|alternating)\.webp(?:\?v=[a-f0-9]{16})?)$/;
    return a && el.visual && el.infoVisual && typeof a.src === "string" &&
      poseURL.test(a.src) && !failedAnimations[a.src] &&
      (!a.otherSrc || (typeof a.otherSrc === "string" && poseURL.test(a.otherSrc) && !failedAnimations[a.otherSrc])) &&
      (a.frames === 2 || a.frames === 3) &&
      (a.kind === "movement" || a.kind === "sequence" || (a.kind === "alternating" && a.frames === 3)) ? a : null;
  }
  function frameCount(it) {
    var a = animationOf(it);
    return a ? a.frames * (a.otherSrc ? 2 : 1) : framesOf(it).length;
  }
  function paintFrame(it, idx) {
    var a = animationOf(it), frames = framesOf(it), count = frameCount(it);
    if (!count) return;
    frameIdx = ((idx % count) + count) % count;
    if (a) {
      [el.visual, el.infoVisual].forEach(function (visual) {
        visual.style.backgroundImage = 'url("' + (frameIdx < a.frames ? a.src : a.otherSrc) + '")';
        visual.style.backgroundPosition = ((frameIdx % a.frames) * 100 / (a.frames - 1)) + "% 50%";
      });
    } else {
      var src = frames[frameIdx];
      if (el.svg) el.svg.src = src;
      if (el.infoMedia) el.infoMedia.src = src;
    }
  }
  function playFrames(it, inInfo) {
    stopFrames();
    var a = animationOf(it), count = frameCount(it);
    // During reaction work the random cue is the only directional instruction.
    // Keep the stage figure neutral; the detail card can still demonstrate it.
    if (count < 2 || disposed || document.visibilityState !== "visible" || (!inInfo && (!running() || reactionOf(it)))) return;
    // Return through the middle for a movement, or through neutral between sides.
    var order = [];
    if (a && a.kind === "sequence") {
      for (var n = 0; n < count; n++) order.push(n);
    } else if (a && a.kind === "alternating") order = a.otherSrc ? [0, 1, 0, 2, 3, 4, 3, 5] : [0, 1, 0, 2];
    else {
      var stripSize = a ? a.frames : count;
      for (var base = 0; base < count; base += stripSize) {
        for (var f = 0; f < stripSize; f++) order.push(base + f);
        for (var back = stripSize - 2; back >= (a && a.otherSrc ? 0 : 1); back--) order.push(base + back);
      }
    }
    frameStep = Math.max(0, order.indexOf(frameIdx));
    frameTimer = setInterval(function () {
      if (disposed || document.visibilityState !== "visible" || (inInfo ? !vis(el.infoOverlay) : !running())) { stopFrames(); return; }
      frameStep = (frameStep + 1) % order.length;
      paintFrame(it, order[frameStep]);
    }, 1000);
  }
  function showFrames(it) {
    stopFrames();
    var a = animationOf(it), frames = framesOf(it), count = frameCount(it);
    [el.visual, el.infoVisual].forEach(function (visual) {
      if (!visual) return;
      visual.classList.toggle("hidden", !count && !(visual === el.visual && reactionOf(it)));
      visual.style.backgroundImage = a ? 'url("' + a.src + '")' : "none";
      visual.style.backgroundSize = a ? (a.frames * 100) + "% 100%" : "";
      visual.setAttribute("aria-label", it.name || "");
    });
    [el.svg, el.infoMedia].forEach(function (img) {
      if (!img) return;
      img.classList.toggle("hidden", !!a || !frames.length);
      if (a || !frames.length) img.removeAttribute("src");
      img.alt = it.name || "";
    });
    paintFrame(it, 0);
    if (a) {
      // Load only this exercise. A missing strip must retain the original still.
      [a.src, a.otherSrc].filter(Boolean).forEach(function (src) {
        var preload = new Image();
        preload.onerror = function () {
          failedAnimations[src] = true;
          var active = (state.phase === "rest" || state.phase === "ready") ? items[state.nextIndex] : items[i];
          if (!disposed && active === it) {
            showFrames(it);
            if (vis(el.infoOverlay)) playFrames(it, true);
          }
        };
        preload.src = src;
      });
    }
    if (!reducedMotion) playFrames(it, false);
  }
  var finished = false;
  var wakeLock = null;

  // ---- helpers ----------------------------------------------------------
  function t(key) { return labels[key] || key; }

  // ---- speech coordinator ----------------------------------------------
  // Two priorities, so the spoken countdown always lands on its second and
  // never queues behind technique narration:
  //   sayNow(text) — time-critical (countdown digits, Go, Rest, next-exercise,
  //                  half-time): cancels whatever is speaking, then speaks.
  //   utter(text)  — plain queued speech (narration, the rest announcement,
  //                  finish messages); any sayNow cuts the current line off.
  var speechEpoch = 0, speechUtterances = [];
  function voiceStatus(key) {
    if (!el.voiceStatus) return;
    el.voiceStatus.textContent = key ? t(key) : "";
    el.voiceStatus.classList.toggle("hidden", !key || finished || vis(el.infoOverlay));
  }
  function speechError(code) {
    if (code === "canceled" || code === "interrupted") return;
    if (code === "not-allowed") voiceStatus("voice_allow");
    else if (code === "language-unavailable" || code === "voice-unavailable" || code === "synthesis-unavailable") voiceStatus("voice_engine");
    else voiceStatus("voice_failed");
  }
  function utter(text) {
    if (!voiceOn || !text || disposed || paused || document.visibilityState !== "visible") return;
    if (!("speechSynthesis" in window)) { speechError("synthesis-unavailable"); return; }
    var epoch = speechEpoch;
    try {
      if (!voices.length || !chosenVoice) loadVoices();
      var u = new SpeechSynthesisUtterance(text);
      if (chosenVoice) {
        u.voice = chosenVoice;
        u.lang = chosenVoice.lang;
      } else {
        u.lang = voiceLang; // no matching voice installed on this device
      }
      u.rate = 1.0;
      u.volume = 1;
      speechUtterances.push(u);
      function release() { speechUtterances = speechUtterances.filter(function (x) { return x !== u; }); }
      u.onstart = function () {
        if (disposed || epoch !== speechEpoch) return;
        voiceStatus("");
      };
      u.onend = release;
      u.onerror = function (event) {
        release();
        if (!disposed && epoch === speechEpoch) speechError(event.error);
      };
      if (window.speechSynthesis.paused && typeof window.speechSynthesis.resume === "function") window.speechSynthesis.resume();
      window.speechSynthesis.speak(u);
    } catch (e) { speechError("synthesis-failed"); }
  }
  var speak = utter; // queued (finish / celebration messages)
  function sayNow(text) {
    if (!voiceOn || !text) return;
    shutUp();      // drop any in-progress narration so the cue is on time
    utter(text);
  }
  function shutUp() {
    speechEpoch++;
    speechUtterances = [];
    if ("speechSynthesis" in window) { try { window.speechSynthesis.cancel(); } catch (e) {} }
  }

  function clearTicker() {
    if (ticker) { clearInterval(ticker); ticker = null; }
  }

  // talkative covers the two spoken levels: "detailed" (chatty) and "normal".
  function talkative() { return voiceMode === "normal" || voiceMode === "detailed"; }

  // ---- scheduled speech: technique narration + the rest announcement -------
  // narrTimer drives the short technique cues; announceTimer holds the
  // delayed "Rest / next exercise" line. clearNarr cancels both — they are the
  // only pre-scheduled speech, and both must die on every transition.
  var narrTimer = null, narrQ = [], narrI = 0, announceTimer = null;
  function clearNarr() {
    if (narrTimer) { clearTimeout(narrTimer); narrTimer = null; }
    if (announceTimer) { clearTimeout(announceTimer); announceTimer = null; }
    narrQ = []; narrI = 0;
  }
  // startNarr begins the narration a few seconds into the exercise (after the Go
  // cue), spaced out and low priority. runSide stops it before the closing
  // countdown; any sayNow cue cuts the current line off. detailed = all cues.
  function startNarr(it) {
    if (!voiceOn || !talkative() || reactionOf(it)) return;
    var c = it.correct || [], w = it.wrong || [], k;
    var nc = voiceMode === "detailed" ? c.length : Math.min(2, c.length);
    var nw = voiceMode === "detailed" ? w.length : Math.min(1, w.length);
    narrQ = []; narrI = 0;
    for (k = 0; k < nc; k++) narrQ.push(c[k]); // how to do it (phrased as a do)
    for (k = 0; k < nw; k++) narrQ.push(w[k]); // speak the cue without an introduction
    if (!narrQ.length) return;
    var gap = voiceMode === "detailed" ? 6500 : 11000;
    function step() {
      if (paused) { narrTimer = setTimeout(step, 1000); return; }
      if (narrI >= narrQ.length) { narrTimer = null; return; }
      utter(narrQ[narrI]); narrI++;
      narrTimer = setTimeout(step, gap);
    }
    narrTimer = setTimeout(step, 3000); // small pause after "Go" before instructions
  }

  // flashHalf speaks "half the time" at the midpoint of a timed set, clear of
  // both the start and the closing count. Voice only — nothing on screen.
  function flashHalf() {
    if (talkative()) sayNow(cues.halfway);
  }

  // Keep the remaining duration outside the timer closure so every phase can
  // survive page recreation. Hidden time never counts as exercise time.
  function countdown(seconds, onTick, onDone, remainingMs) {
    clearTicker();
    state.remainingMs = remainingMs == null ? seconds * 1000 : remainingMs;
    activeClock = { lastAt: Date.now(), onTick: onTick, onDone: onDone, shown: -1 };
    if (!paused && finishElapsedFinalExercise(activeClock.lastAt)) return;
    onTick(Math.ceil(state.remainingMs / 1000));
    activeClock.shown = Math.ceil(state.remainingMs / 1000);
    checkpoint();
    if (paused) return;
    if (state.remainingMs <= 0) { activeClock = null; onDone(); return; }
    ticker = setInterval(function () {
      if (!running()) return;
      var clock = activeClock;
      if (!clock) return;
      var deadline = clock.lastAt + state.remainingMs;
      var now = Date.now();
      state.remainingMs = Math.max(0, state.remainingMs - Math.max(0, now - clock.lastAt));
      clock.lastAt = now;
      if (finishElapsedFinalExercise(deadline)) return;
      var remaining = Math.ceil(state.remainingMs / 1000);
      if (remaining !== clock.shown) { clock.shown = remaining; clock.onTick(remaining); }
      checkpoint();
      if (state.remainingMs <= 0) {
        clearTicker(); activeClock = null;
        clock.onDone();
      }
    }, 1000);
  }

  function freezeClock() {
    if (activeClock && !paused) {
      var deadline = activeClock.lastAt + state.remainingMs;
      var now = Date.now();
      state.remainingMs = Math.max(0, state.remainingMs - Math.max(0, now - activeClock.lastAt));
      activeClock.lastAt = now;
      // A visibility/pagehide event may run before the final timer callback.
      // Credit only work that already elapsed while this clock was active.
      if (finishElapsedFinalExercise(deadline)) return;
    }
    clearTicker();
  }

  function finishElapsedFinalExercise(deadline) {
    var it = items[i];
    if (state.phase !== "exercise" || state.remainingMs !== 0 || !it ||
        it.unit !== "seconds" || i !== items.length - 1 || curSide < sides(it)) return false;
    finish(new Date(deadline));
    return true;
  }

  var wakeRequest = null;
  async function requestWake() {
    if (!running() || !("wakeLock" in navigator) || wakeRequest || (wakeLock && !wakeLock.released)) return;
    var request;
    try {
      request = navigator.wakeLock.request("screen");
      wakeRequest = request;
      var sentinel = await request;
      if (!running()) { await sentinel.release(); return; }
      wakeLock = sentinel;
      sentinel.addEventListener("release", function () { if (wakeLock === sentinel) wakeLock = null; });
    } catch (e) {
      // The Continue tap retries when a browser requires a user gesture.
    } finally {
      if (wakeRequest === request) wakeRequest = null;
    }
  }
  function releaseWake() {
    var sentinel = wakeLock;
    wakeLock = null;
    try { if (sentinel) sentinel.release(); } catch (e) {}
  }
  function pauseForReturn() {
    if (disposed || finished) return;
    freezeClock();
    if (finished) return;
    paused = true;
    resumeNeeded = true;
    clearNarr(); clearReaction(); stopFrames(); shutUp(); releaseWake();
    if (el.infoOverlay) el.infoOverlay.classList.add("hidden");
    if (el.voiceStatus) el.voiceStatus.classList.toggle("hidden", !el.voiceStatus.textContent);
    root.classList.add("frozen");
    checkpoint();
    if (el.resumeOverlay) el.resumeOverlay.classList.remove("hidden");
  }
  // A scheduled cycle restart changes which day this page may run. Let the
  // server resolve the current day instead of resuming an overnight snapshot.
  function redirectAfterRestart() {
    if (disposed || finished || document.visibilityState !== "visible") return false;
    if (redirecting) return true;
    var deadline = typeof payload.restartAt === "string" ? Date.parse(payload.restartAt) : NaN;
    if (!Number.isFinite(deadline) || Date.now() < deadline) return false;
    redirecting = true;
    freezeClock();
    if (finished) return false;
    paused = true;
    clearNarr(); clearReaction(); stopFrames(); shutUp(); releaseWake();
    location.assign("/start");
    return true;
  }
  function onVisibility() {
    if (document.visibilityState !== "visible") pauseForReturn();
    else if (!redirectAfterRestart() && resumeNeeded && el.resumeOverlay) el.resumeOverlay.classList.remove("hidden");
  }
  function onPageShow() {
    if (redirectAfterRestart()) return;
    if (resumeNeeded && el.resumeOverlay) el.resumeOverlay.classList.remove("hidden");
    else if (running()) requestWake();
  }
  document.addEventListener("visibilitychange", onVisibility);
  window.addEventListener("pagehide", pauseForReturn);
  window.addEventListener("pageshow", onPageShow);
  window.addEventListener("focus", onPageShow);

  // ---- rendering --------------------------------------------------------
  // The top bar is split into one segment per phase (warm-up / main / cool-down),
  // each sized to its share of the exercises and tinted its phase colour. A
  // segment starts greyish-dim, brightens while it's the active phase, and fills
  // left→right as its exercises complete. barSegs is built once from the items.
  var barSegs = [];
  function buildBar() {
    barSegs = [];
    if (!el.pbar) return;
    el.pbar.textContent = "";
    var start = 0;
    for (var k = 1; k <= items.length; k++) {
      if (k === items.length || items[k].slot !== items[start].slot) {
        var slot = items[start].slot;
        var seg = document.createElement("div");
        seg.className = "pbar-seg slot-" + slot;
        seg.style.flexGrow = (k - start);          // width ∝ exercises in the phase
        var fill = document.createElement("div");
        fill.className = "pbar-seg-fill";
        seg.appendChild(fill);
        el.pbar.appendChild(seg);
        barSegs.push({ slot: slot, start: start, end: k, seg: seg, fill: fill });
        start = k;
      }
    }
  }

  // renderProgress fills each phase segment by how many of its exercises are done
  // and marks activeSlot's segment active. During a rest, donePos/activeSlot point
  // at the UPCOMING exercise, so the next phase lights up the moment its rest
  // begins (e.g. the main set "starts" during the pause that leads into it).
  function renderProgress(donePos, activeSlot) {
    el.index.textContent = Math.min(donePos + 1, items.length) + "/" + items.length;
    for (var k = 0; k < barSegs.length; k++) {
      var s = barSegs[k];
      var n = s.end - s.start;
      var f = Math.max(0, Math.min(n, donePos - s.start));
      s.fill.style.width = (f / n * 100) + "%";
      s.seg.classList.toggle("active", s.slot === activeSlot);
    }
  }

  // setSlotTheme paints the whole player in the active phase colour
  // (warm-up = blue, main = amber, cool-down = mint) so counters, rest
  // overlay and primary buttons match the status-bar segment.
  function setSlotTheme(slot) {
    root.classList.remove("slot-warmup", "slot-main", "slot-cooldown");
    if (slot) root.classList.add("slot-" + slot);
  }

  // The main set is identified by its round, including single-round workouts.
  function setPhaseLabel(it) {
    el.phase.textContent = it.slot === "main"
      ? t("round") + " " + (it.round || 1) + "/" + mainRounds
      : t(it.slot);
    el.phase.classList.remove("slot-warmup", "slot-main", "slot-cooldown");
    el.phase.classList.add("slot-" + it.slot);
    setSlotTheme(it.slot);
  }

  var pendingStart = null; // start-fn the rest/ready countdown will run at 0
  var curSide = 1;

  // Timed work always has two work segments for two sides. Self-managed plans
  // keep one screen and show their combined remaining work; reps use one Done.
  function sides(it) { return it.perSide && it.unit === "seconds" ? 2 : 1; }

  function showItem(idx) {
    i = idx;
    var it = items[i];
    if (!it || !el.svg) return;
    if (root) root.classList.toggle("frozen", paused);
    if (el.rest) el.rest.classList.add("hidden");
    if (el.stage) el.stage.classList.remove("hidden");
    if (el.controls) el.controls.classList.remove("hidden");

    if (el.name) el.name.textContent = it.name;
    setPhaseLabel(it);
    renderProgress(i, it.slot);
    return it;
  }
  function startItem(idx, side, remainingMs) {
    var it = showItem(idx);
    if (!it) return;
    if (remainingMs == null) state.sideDurationMs = it.unit === "seconds" ? val(it) * 1000 : null;
    runSide(it, side || 1, remainingMs);
  }

  // Each timed side keeps its work duration and the same exercise number.
  function runSide(it, side, remainingMs) {
    showFrames(it);
    curSide = side;
    state.phase = "exercise";
    state.nextIndex = i;
    state.nextSide = side;
    state.remainingMs = it.unit === "seconds" ? (remainingMs == null ? state.sideDurationMs : remainingMs) : null;
    startReaction(it);
    if (el.rest) el.rest.classList.add("hidden");
    if (el.stage) el.stage.classList.remove("hidden");
    if (el.controls) el.controls.classList.remove("hidden");
    setPhaseLabel(it);
    el.sideCue.classList.add("hidden");
    clearNarr();
    if (remainingMs == null) buzz(true);
    if (side === 1 && !restoring) {
      sayNow(it.vStart);   // "Go" / "Старт"
      startNarr(it);       // first instruction ~3 s later
    } else if (side === 2 && !restoring) {
      startNarr(it);       // leave the complete side-change phrase uninterrupted
    }

    if (it.unit === "seconds") {
      el.done.classList.add("hidden");
      el.value.classList.add("timer");
      el.value.classList.remove("prep");
      var D = state.sideDurationMs / 1000;
      var halfAt = Math.round(D * 0.5);
      var lastSide = side >= sides(it);
      countdown(D, function (r) {
        showValue(String(r + (selfManagedSides && sides(it) === 2 && side === 1 ? D : 0)));
        drawRing(Math.max(0, Math.min(1, state.remainingMs / state.sideDurationMs)), state.sideDurationMs);
        lastSecond(r <= 3 && lastSide);
        tickReaction(it);
        if (!reactionOf(it) && !it.perSide && D >= 12 && r === halfAt && r > 5) flashHalf(); // mid-set, clear of the count
        if (r === 4) clearNarr();                // silence narration before the count
        if (r <= 3 && r >= 1 && lastSide) sayNow(String(r));
      }, function () { nextSide(it, side); }, remainingMs);
    } else {
      // reps / breaths: wait for the user to tap Done.
      clearTicker(); activeClock = null;
      drawRing(null);
      el.value.classList.remove("timer", "prep");
      showValue(activeValueDisplay(it));
      el.done.classList.remove("hidden");
      checkpoint();
    }
  }

  function nextSide(it, side) {
    clearNarr();
    if (side < sides(it)) {
      beginSideChange();
    } else {
      endItem();
    }
  }

  // "Switch sides", when there is time for it before the count: the last
  // three seconds are spoken one by one, each on its own second.
  function sayGetSwitched(remainingMs) {
    if (remainingMs > 3000) sayNow(cues.switch_side || t("side"));
  }
  // The count on the stage: the number large, "on each side" small under it.
  function showValue(text) {
    var each = t("per_side"), tail = " " + each;
    var split = each && text.length > tail.length && text.slice(-tail.length) === tail;
    el.value.textContent = split ? text.slice(0, -tail.length) : text;
    if (el.each) el.each.textContent = split ? each : "";
  }
  function beginSideChange(remainingMs) {
    var it = showItem(i);
    showFrames(it);
    stopFrames(); clearNarr();
    curSide = 1;
    state.phase = "side-change";
    state.nextIndex = i;
    state.nextSide = 2;
    el.done.classList.add("hidden");
    drawRing(null);
    el.value.classList.add("timer", "prep");
    el.sideCue.textContent = cues.switch_side || t("side");
    el.sideCue.classList.remove("hidden");
    if (remainingMs == null && !paused) sayGetSwitched(sideChangeSeconds * 1000);
    countdown(sideChangeSeconds, function (r) {
      showValue(String(r));
      if (r <= 3 && r >= 1) { sayNow(String(r)); buzz(false); }
    }, function () {
      runSide(it, 2);
    }, remainingMs);
  }

  function activeValueDisplay(it) {
    if (selfManagedSides || sides(it) !== 2) return valueDisplay(it);
    var displayItem = Object.assign({}, it, { perSide: false });
    return valueDisplay(displayItem);
  }

  // valueDisplay is the on-screen count for reps/breaths and the rest preview.
  function valueDisplay(it) {
    var v = val(it);
    if (it.unit === "seconds") {
      return it.perSide ? v + "″ " + t("per_side") : v + "″";
    }
    if (it.unit === "breaths") {
      return it.perSide ? v + " " + t("breaths") + " " + t("per_side") : v + " " + t("breaths");
    }
    return it.perSide ? "× " + v + " " + t("per_side") : "× " + v;
  }

  // unitFor returns the spoken unit word for an item.
  function unitWord(it) {
    if (it.unit === "seconds") {
      var w = cues.seconds || t("sec");
      return it.perSide ? w + " " + t("per_side") : w;
    }
    if (it.unit === "breaths") {
      var w = t("breaths");
      return it.perSide ? w + " " + t("per_side") : w;
    }
    var w = cues.reps || t("reps");
    return it.perSide ? w + " " + t("per_side") : w;
  }

  // doRest shows the rest/get-ready overlay and counts down. The big number
  // counts the seconds and the final 3 are spoken (3-2-1, exactly on the tick).
  // For a real rest it then speaks "Rest" + the next exercise with its count —
  // after a short beat so it never lands on top of the previous set's "one".
  // The get-ready before an exercise is just the spoken 3-2-1, leading into "Go".
  function doRest(seconds, upItem, isReady, onDone, remainingMs) {
    if (!el.rest) { if (onDone) onDone(); return; }
    clearNarr(); clearReaction(); stopFrames();
    state.phase = isReady ? "ready" : "rest";
    state.nextIndex = items.indexOf(upItem);
    if (el.restBack) el.restBack.disabled = state.nextIndex <= 0;
    state.nextSide = 1;
    state.remainingMs = remainingMs == null ? seconds * 1000 : remainingMs;
    el.stage.classList.add("hidden");
    el.controls.classList.add("hidden");
    el.done.classList.add("hidden"); // Done lives on its own row, outside .controls
    el.rest.classList.remove("hidden");
    el.restTitle.textContent = isReady ? t("ready") : t("rest");
    // What comes next stands where it will: its name under its picture, and
    // its dose under the name.
    if (el.restName) el.restName.textContent = upItem ? upItem.name : "";
    el.restNext.textContent = upItem ? valueDisplay(upItem) : "";
    drawRing(null);
    if (el.restImg) {
      var still = upItem && (upItem.svg || framesOf(upItem)[0]);
      // The name is read out just below it, so the picture stays silent.
      if (still) el.restImg.src = still; else el.restImg.removeAttribute("src");
    }
    // Keep the counter, phase label and bar aligned with the exercise the rest
    // leads into — the upcoming phase lights up during its lead-in pause.
    if (upItem) {
      var upIdx = state.nextIndex;
      setPhaseLabel(upItem);
      renderProgress(upIdx, upItem.slot);
    }
    pendingStart = onDone;
    if (upItem && !isReady && seconds >= 6 && !restoring && !paused) {
      announceTimer = setTimeout(function () {
        announceTimer = null;
        if (paused || el.rest.classList.contains("hidden")) return;
        shutUp();
        if (cues.rest) utter(cues.rest); // "Rest" (queued)
        utter((cues.next_ex || t("next")) + ": " + upItem.name + ", " + val(upItem) + " " + unitWord(upItem));
      }, 700);
    }
    countdown(seconds, function (r) {
      el.restCount.textContent = r;
      if (r <= 3 && r >= 1) { sayNow(String(r)); buzz(false); } // digits land exactly on the second
    }, function () {
      var f = pendingStart; pendingStart = null;
      if (f) f();
    }, remainingMs);
  }

  // During a countdown the visible exercise is its destination; i still
  // points at the last active exercise until the countdown completes.
  function prev() {
    if (paused || finished) return;
    shutUp();
    clearTicker();
    if (state.phase === "rest" || state.phase === "ready") {
      pendingStart = null;
      startItem(Math.max(0, state.nextIndex - 1));
      return;
    }
    var target = state.phase === "side-change" ? i : Math.max(0, i - 1);
    doRest(3, items[target], true, function () { startItem(target); });
  }

  function endItem() {
    clearTicker();
    clearNarr();
    if (i >= items.length - 1) { finish(); return; }
    var rest = items[i].rest || 0;
    var next = i + 1;
    if (rest <= 0) { startItem(next); return; }
    doRest(rest, items[next], false, function () { startItem(next); });
  }

  function localDate(date) {
    return date.getFullYear() + "-" + String(date.getMonth() + 1).padStart(2, "0") + "-" + String(date.getDate()).padStart(2, "0");
  }
  var celebrated = false;
  function showCompletionStatus(status, receipt, durable) {
    if (disposed || !finished) return;
    el.saveStatus.textContent = t(status === "saved" ? "saved" : status === "saving" ? "saving" : (durable === false ? "save_unavailable" : "save_pending"));
    el.saveRetry.classList.toggle("hidden", status !== "pending");
    if (status !== "saved") {
      el.doneTitle.textContent = t("day_done");
      return;
    }
    if (el.applause) el.applause.classList.remove("hidden");
    el.doneStreak.classList.remove("hidden");
    var name = (payload.name || "").trim();
    el.doneTitle.textContent = name ? name + ", " + t("bravo") : t("done_title");
    if (receipt && typeof receipt.streak === "number") el.doneStreak.textContent = receipt.streak + " · " + t("streak"); // the flame is drawn in CSS
    if (!celebrated) {
      celebrated = true;
      var message = enc.length ? enc[Math.floor(Math.random() * enc.length)] : "";
      el.doneEnc.textContent = message;
      if (document.visibilityState === "visible") {
        celebrate();
        speak(name ? name + ", " + cues.well_done : cues.workout_end);
      }
    }
  }
  function sendCompletion() {
    if (!state.completion || disposed) return;
    if (!store) { showCompletionStatus("pending", null, false); return; }
    var queued = store.queueCompletion(state.completion);
    showCompletionStatus("saving", null, queued.durable);
    store.sendCompletion(state.completion).then(function (saved) {
      showCompletionStatus("saved", saved);
    }).catch(function () { showCompletionStatus("pending", null, queued.durable); });
  }
  // The event is stored before any network call. Closing the page while offline
  // leaves the same event for the authenticated home page to retry.
  function finish(completedAt) {
    if (finished) return;
    finished = true;
    el.phase.textContent = t("day_done");
    paused = false;
    state.phase = "complete";
    state.remainingMs = null;
    if (!state.completion) {
      // Active checkpoints can be restored in more than one tab. Mint the
      // completion identity here so another tab's old receipt cannot stand in
      // for this finish. A stored completion keeps its identity on every retry.
      if (store) state.eventId = store.newEventId();
      var date = completedAt || new Date();
      state.completion = { eventId: state.eventId, userId: payload.userId, day: payload.day,
        position: payload.position, completedAt: date.toISOString(), completedOn: localDate(date) };
    }
    // Persist the immutable event before any rendering or cleanup can fail.
    if (store) store.queueCompletion(state.completion);
    checkpoint();
    renderProgress(items.length, null);
    clearTicker(); activeClock = null;
    stopFrames(); clearNarr(); clearReaction(); shutUp(); releaseWake();
    if (el.voiceStatus) el.voiceStatus.classList.add("hidden");
    el.resumeOverlay.classList.add("hidden");
    root.classList.remove("frozen");
    el.stage.classList.add("hidden"); el.controls.classList.add("hidden");
    el.done.classList.add("hidden");
    if (el.done.parentElement) el.done.parentElement.classList.add("hidden");
    el.rest.classList.add("hidden"); el.doneOverlay.classList.remove("hidden");
    if (el.applause) el.applause.classList.add("hidden");
    el.doneStreak.classList.add("hidden");
    sendCompletion();
    // The phone apps write the workout to Apple Health / Health Connect (app-bridge.js).
    if (!payload.programKind) return;
    try {
      document.dispatchEvent(new CustomEvent("m30:workout", { detail: { eventId: state.eventId, start: state.startedAt,
        end: Date.parse(state.completion.completedAt), title: payload.programTitle || "", kind: payload.programKind, estSec: payload.estSec || 0 } }));
    } catch (_) {}
  }

  // ---- celebration: confetti + a roaring crowd (applause, cheers, whistles) ----
  function celebrate() {
    confetti();
    fireworks();
    applause();
  }

  // applause plays a real recording of a cheering, clapping crowd
  // (static/sounds/cheer.mp3: BigSoundBank #237, CC0). Phones only play sound
  // that follows a tap, so the first tap in the workout opens the audio and
  // loads the recording; the finish then plays it through Web Audio (a plain
  // fetch, which also works when the service worker serves it from cache).
  var cheerCtx = null, cheerBuf = null;
  function primeCheer() {
    if (cheerCtx) return;
    var Ctx = window.AudioContext || window.webkitAudioContext;
    if (!Ctx || !window.fetch) return;
    try {
      cheerCtx = new Ctx();
      if (cheerCtx.resume) cheerCtx.resume();
      window.fetch("/static/sounds/cheer.mp3").then(function (r) { return r.arrayBuffer(); }).then(function (data) {
        return new Promise(function (ok, fail) { cheerCtx.decodeAudioData(data, ok, fail); });
      }).then(function (buf) { cheerBuf = buf; }).catch(function () {});
    } catch (e) { cheerCtx = null; }
  }
  function onFirstTap() {
    document.removeEventListener("pointerdown", onFirstTap, true);
    document.removeEventListener("keydown", onFirstTap, true);
    primeCheer();
  }
  document.addEventListener("pointerdown", onFirstTap, true);
  document.addEventListener("keydown", onFirstTap, true);

  function applause() {
    primeCheer();
    if (!cheerCtx) return;
    var tries = 0;
    (function play() {
      if (disposed) return;
      if (!cheerBuf) { if (++tries < 20) setTimeout(play, 150); return; }
      try {
        if (cheerCtx.resume) cheerCtx.resume();
        var src = cheerCtx.createBufferSource(), gain = cheerCtx.createGain();
        src.buffer = cheerBuf;
        gain.gain.value = 0.9;
        src.connect(gain); gain.connect(cheerCtx.destination);
        src.start();
      } catch (e) {}
    })();
  }

  // fireworks fires about four seconds of rockets over the done screen and a
  // finale of five at once (silently; the sound is the applause). Bursts come
  // in three kinds: a coloured peony, a ring and a slow golden willow; some
  // sparks glitter. Glowing trails use additive blending. Skipped with reduced
  // motion or without a canvas.
  function fireworks() {
    if (reducedMotion || !el.doneOverlay) return;
    var canvas = document.createElement("canvas");
    var cx = canvas.getContext && canvas.getContext("2d");
    if (!cx) return;
    canvas.className = "fireworks";
    el.doneOverlay.appendChild(canvas);
    var dpr = Math.min(window.devicePixelRatio || 1, 2);
    var W = canvas.width = Math.round((el.doneOverlay.clientWidth || window.innerWidth) * dpr);
    var H = canvas.height = Math.round((el.doneOverlay.clientHeight || window.innerHeight) * dpr);
    var palette = [["#ff4d6d", "#ffd6e0"], ["#4dabf7", "#d0ebff"], ["#69db7c", "#d3f9d8"],
      ["#ffd43b", "#fff3bf"], ["#b197fc", "#e5dbff"], ["#ff922b", "#ffe8cc"]];
    var kinds = ["peony", "ring", "willow", "peony", "glitter"];
    var plan = [], rockets = [], sparks = [], start = 0, t;
    for (t = 150; t < 3300; t += 380 + Math.random() * 220) plan.push({ at: t, kind: kinds[Math.floor(Math.random() * kinds.length)] });
    for (var f = 0; f < 5; f++) plan.push({ at: 3500 + f * 90, kind: f % 2 ? "willow" : "peony" });

    function launch(kind) {
      var x = W * (0.15 + Math.random() * 0.7);
      rockets.push({ x: x, y: H, vx: (Math.random() - 0.5) * 1.6 * dpr, vy: -(13.5 + Math.random() * 4) * dpr,
        top: H * (0.1 + Math.random() * 0.28), kind: kind, c: palette[Math.floor(Math.random() * palette.length)] });
    }
    function spark(x, y, vx, vy, life, decay, g, c, w, glitter) {
      sparks.push({ x: x, y: y, px: x, py: y, vx: vx, vy: vy, life: life, decay: decay, g: g, c: c, w: w, glitter: glitter });
    }
    function burst(r) {
      var willow = r.kind === "willow", ring = r.kind === "ring";
      var n = willow ? 90 : ring ? 70 : 120;
      for (var k = 0; k < n; k++) {
        var a = k / n * Math.PI * 2 + Math.random() * 0.05;
        var sp = (ring ? 6.2 : willow ? 1.5 + Math.random() * 4 : 2 + Math.random() * 6) * dpr;
        var c = willow ? (Math.random() < 0.5 ? "#ffd43b" : "#ffa94d") : (Math.random() < 0.8 ? r.c[0] : r.c[1]);
        spark(r.x, r.y, Math.cos(a) * sp, Math.sin(a) * sp, 1, willow ? 0.006 : 0.012 + Math.random() * 0.006,
          (willow ? 0.05 : 0.075) * dpr, c, willow ? 2.2 : 2.8, r.kind === "glitter" || Math.random() < 0.15);
      }
      for (k = 0; k < 14; k++) { // the white flash at the centre
        var b = Math.random() * Math.PI * 2, s = Math.random() * 1.5 * dpr;
        spark(r.x, r.y, Math.cos(b) * s, Math.sin(b) * s, 0.7, 0.03, 0, "#ffffff", 5, false);
      }
    }
    function frame(ts) {
      if (disposed) { canvas.remove(); return; }
      if (!start) start = ts;
      var now = ts - start;
      cx.globalCompositeOperation = "destination-out"; // fade into trails
      cx.fillStyle = "rgba(0,0,0,0.2)";
      cx.fillRect(0, 0, W, H);
      cx.globalCompositeOperation = "lighter"; // overlapping sparks glow
      while (plan.length && plan[0].at <= now) launch(plan.shift().kind);
      cx.lineCap = "round";
      rockets = rockets.filter(function (r) {
        var px = r.x, py = r.y;
        r.x += r.vx; r.y += r.vy; r.vy += 0.16 * dpr;
        cx.strokeStyle = "rgba(255,236,200,0.9)";
        cx.lineWidth = 1.5 * dpr;
        cx.beginPath(); cx.moveTo(px, py + 5 * dpr); cx.lineTo(r.x, r.y); cx.stroke();
        if (Math.random() < 0.6) spark(r.x, r.y + 3 * dpr, (Math.random() - 0.5) * dpr, Math.random() * dpr, 0.5, 0.05, 0.05 * dpr, "#ffd8a8", 2, false);
        if (r.y <= r.top || r.vy >= 0) { burst(r); return false; }
        return true;
      });
      sparks = sparks.filter(function (p) {
        p.px = p.x; p.py = p.y;
        p.x += p.vx; p.y += p.vy; p.vx *= 0.982; p.vy = p.vy * 0.982 + p.g;
        p.life -= p.decay;
        if (p.life <= 0) return false;
        var alpha = p.life;
        if (p.glitter && Math.random() < 0.5) alpha *= 0.15;
        cx.globalAlpha = Math.min(1, alpha);
        cx.strokeStyle = p.c;
        cx.lineWidth = p.w * Math.max(0.4, p.life) * dpr / 2;
        cx.beginPath(); cx.moveTo(p.px, p.py); cx.lineTo(p.x, p.y); cx.stroke();
        cx.globalAlpha = 1;
        return true;
      });
      if (now < 9000 && (plan.length || rockets.length || sparks.length)) requestAnimationFrame(frame);
      else canvas.remove();
    }
    requestAnimationFrame(frame);
  }

  function confetti() {
    var colors = ["#fbbf24", "#f472b6", "#34d399", "#60a5fa", "#f87171"];
    for (var n = 0; n < 60; n++) {
      var c = document.createElement("div");
      c.className = "confetti-piece";
      c.style.left = Math.random() * 100 + "%";
      c.style.background = colors[n % colors.length];
      c.style.animationDelay = (Math.random() * 0.6) + "s";
      c.style.transform = "rotate(" + (Math.random() * 360) + "deg)";
      el.doneOverlay.appendChild(c);
    }
  }

  // ---- controls ---------------------------------------------------------
  if (el.done) el.done.addEventListener("click", function () {
    var it = items[i];
    if (!paused && !finished && it && it.unit !== "seconds") { nextSide(it, curSide); }
  });
  // Full page load — Doors ALink can pushState to "/" before the server
  // reroutes, after which further taps no-op and the overlay never closes.
  if (el.backHome) {
    el.backHome.addEventListener("click", function (e) {
      e.preventDefault();
      location.assign("/");
    });
  }
  if (el.skip) el.skip.addEventListener("click", function () {
    if (paused || finished) return;
    shutUp(); clearNarr();
    if (state.phase === "side-change") { clearTicker(); runSide(items[i], 2); }
    else endItem();
  });
  if (el.prev) el.prev.addEventListener("click", prev);
  if (el.restBack) el.restBack.addEventListener("click", prev);
  // Skip jumps straight to whatever the rest/ready countdown was about to start.
  if (el.restSkip) el.restSkip.addEventListener("click", function () {
    if (paused || finished) return;
    clearTicker();
    clearNarr();
    shutUp();
    var f = pendingStart; pendingStart = null;
    if (f) f();
  });

  // ---- in-workout difficulty nudge (this session only) ----
  function clampLevel(n) { return n < -3 ? -3 : (n > 3 ? 3 : n); }
  function updateDiff() {
    if (el.diff) el.diff.classList.toggle("hidden", fixedDifficulty);
    if (!el.diffLabel) return;
    var s = level > 0 ? "+" + level : (level < 0 ? "−" + (-level) : "0");
    el.diffLabel.textContent = (labels.difficulty || "") + " " + s;
    if (el.diffDown) el.diffDown.disabled = fixedDifficulty || level <= -3;
    if (el.diffUp) el.diffUp.disabled = fixedDifficulty || level >= 3;
  }
  function changeLevel(delta) {
    if (fixedDifficulty || paused || finished) return;
    var nl = clampLevel(level + delta);
    if (nl === level) return;
    level = nl;
    updateDiff();
    // Refresh the current rep target live; a running timer keeps its duration and
    // the new level applies from the next set on.
    var it = items[i];
    if (it && vis(el.stage) && it.unit !== "seconds") {
      showValue(activeValueDisplay(it));
    }
    var up = vis(el.rest) && items[state.nextIndex];
    if (up) el.restNext.textContent = valueDisplay(up);
    checkpoint();
  }
  if (el.diffUp) el.diffUp.addEventListener("click", function () { changeLevel(1); });
  if (el.diffDown) el.diffDown.addEventListener("click", function () { changeLevel(-1); });
  updateDiff();

  // Exercise detail card: description, how-to, correct, mistakes, breathing,
  // warning, and a manual replace button. Opening it pauses the timer (reading
  // is a pull action, not part of the workout flow).
  var infoWasPaused = false;
  function setSec(sec, p, text) {
    if (!sec) return;
    if (text) { p.textContent = text; sec.classList.remove("hidden"); }
    else { sec.classList.add("hidden"); }
  }
  function cautionText(it) {
    var warning = (it.warning || "").trim();
    var safety = (it.safety || "").trim();
    if (warning && safety && warning !== safety) return warning + " " + safety;
    return warning || safety;
  }
  function fillList(list, arr) {
    if (!list) return;
    var sec = list.parentElement;
    list.innerHTML = "";
    if (!arr || !arr.length) { sec.classList.add("hidden"); return; }
    sec.classList.remove("hidden");
    for (var k = 0; k < arr.length; k++) {
      var li = document.createElement("li");
      li.textContent = arr[k];
      list.appendChild(li);
    }
  }
  function infoIndex() {
    return (state.phase === "rest" || state.phase === "ready") ? state.nextIndex : i;
  }
  function openInfo() {
    if (resumeNeeded || finished) return;
    var inRest = state.phase === "rest" || state.phase === "ready";
    var it = items[infoIndex()];
    if (!it) return;
    infoWasPaused = paused;
    if (el.voiceStatus) el.voiceStatus.classList.add("hidden");
    freezeClock();
    if (finished) return;
    paused = true;
    clearNarr(); clearReaction(); stopFrames(); shutUp();
    checkpoint();
    if (inRest) showFrames(it);
    else paintFrame(it, frameIdx);
    el.infoName.textContent = it.name;
    el.infoDesc.textContent = it.desc || "";
    fillList(el.infoHow, it.howTo);
    fillList(el.infoCorrect, it.correct);
    fillList(el.infoWrong, it.wrong);
    setSec(el.infoBreathingSec, el.infoBreathing, it.breathing);
    setSec(el.infoWarnSec, el.infoWarn, cautionText(it));
    if (el.infoReplace) {
      if (it.repl) el.infoReplace.classList.remove("hidden");
      else el.infoReplace.classList.add("hidden");
    }
    el.infoOverlay.classList.remove("hidden");
    // Opening the card asks to see the movement, so it plays even with reduced motion.
    playFrames(it, true);
  }
  function closeInfo() {
    stopFrames();
    el.infoOverlay.classList.add("hidden");
    if (el.voiceStatus) el.voiceStatus.classList.toggle("hidden", !el.voiceStatus.textContent);
    if (resumeNeeded) return;
    paused = infoWasPaused;
    if (!paused) {
      var wasSideChange = state.phase === "side-change";
      restorePhase();
      if (wasSideChange && state.phase === "side-change") sayGetSwitched(state.remainingMs);
    }
    root.classList.toggle("frozen", paused);
  }
  // doReplace swaps the current exercise for its replacement and restarts it.
  function replacementItem(it) {
    var r = it.repl;
    return {
      id: r.id, unit: r.unit, value: r.value, scale: r.scale, slot: it.slot, perSide: r.perSide,
      round: it.round, rest: it.rest, name: r.name, hint: r.hint, warning: r.warning,
      svg: r.svg, frames: r.frames || (r.svg ? [r.svg] : []), animation: r.animation, reaction: r.reaction, desc: "", howTo: [], correct: [], wrong: [],
      breathing: "", safety: "", vStart: cues.go, vMid: [], vLast: cues.five || "",
      vFinish: cues.well_done, repl: null
    };
  }
  function doReplace() {
    if (resumeNeeded || finished) return;
    var inRest = state.phase === "rest" || state.phase === "ready";
    var idx = infoIndex();
    var it = items[idx];
    if (!it || !it.repl) return;
    state.swaps[idx] = it.repl.id;
    items[idx] = replacementItem(it);
    el.infoOverlay.classList.add("hidden");
    if (el.voiceStatus) el.voiceStatus.classList.toggle("hidden", !el.voiceStatus.textContent);
    paused = false;
    shutUp();
    if (inRest) restorePhase();
    else startItem(idx);
  }
  if (el.visual || el.svg) (el.visual || el.svg).addEventListener("click", openInfo);
  if (el.name) el.name.addEventListener("click", openInfo);
  if (el.restVisual || el.restImg) (el.restVisual || el.restImg).addEventListener("click", openInfo);
  if (el.restName) el.restName.addEventListener("click", openInfo);
  if (el.infoClose) el.infoClose.addEventListener("click", closeInfo);
  if (el.infoReplace) el.infoReplace.addEventListener("click", doReplace);

  // Static control labels
  if (el.prev) el.prev.textContent = t("prev");
  if (el.skip) el.skip.textContent = t("skip");
  if (el.done) el.done.textContent = t("done");
  if (el.restSkip) el.restSkip.textContent = t("skip");
  if (el.restBack) el.restBack.textContent = t("prev");

  // Controls are created here so older cached page markup can also recover.
  function addNode(parent, tag, cls, text) {
    var node = document.createElement(tag);
    node.className = cls;
    if (text) node.textContent = text;
    parent.appendChild(node);
    return node;
  }
  el.reaction = addNode(el.visual || el.stage, "span", "reaction-cue hidden");
  el.reaction.setAttribute("role", "status");
  el.reactionArrow = addNode(el.reaction, "span", "reaction-arrow");
  el.reactionArrow.setAttribute("aria-hidden", "true");
  el.reactionWord = addNode(el.reaction, "span", "reaction-word");
  el.resumeOverlay = addNode(root, "div", "resume-overlay rest-overlay hidden");
  el.resumeOverlay.style.zIndex = "30";
  el.resumeOverlay.setAttribute("role", "dialog");
  el.resumeOverlay.setAttribute("aria-modal", "true");
  el.resumeOverlay.setAttribute("aria-label", t("resume_title"));
  addNode(el.resumeOverlay, "h2", "resume-title", t("resume_title"));
  el.resume = addNode(el.resumeOverlay, "button", "resume-continue btn primary", t("resume"));
  el.restart = addNode(el.resumeOverlay, "button", "resume-restart btn", t("restart"));
  el.resume.type = el.restart.type = "button";
  if (voiceOn) {
    el.voiceStatus = addNode(root, "p", "voice-status hidden");
    el.voiceStatus.setAttribute("role", "status");
  }
  var doneContent = $(".done-content") || el.doneOverlay;
  el.saveStatus = addNode(doneContent, "p", "save-status");
  el.saveStatus.setAttribute("role", "status");
  el.saveRetry = addNode(doneContent, "button", "save-retry btn hidden", t("save_retry"));
  el.saveRetry.type = "button";
  el.saveRetry.addEventListener("click", sendCompletion);

  function restorePhase() {
    var snapshot = Object.assign({}, state);
    i = snapshot.index; curSide = snapshot.side;
    restoring = true;
    if (snapshot.phase === "complete") { restoring = false; finish(); return; }
    if (snapshot.phase === "exercise") {
      startItem(i, curSide, snapshot.remainingMs);
    } else if (snapshot.phase === "side-change") {
      beginSideChange(snapshot.remainingMs);
    } else {
      var target = snapshot.nextIndex;
      doRest(Math.ceil(snapshot.remainingMs / 1000), items[target], snapshot.phase !== "rest", function () {
        startItem(target);
      }, snapshot.remainingMs);
    }
    restoring = false;
    checkpoint();
  }
  function validSnapshot(s) {
    if (!s || !Number.isInteger(s.index) || s.index < 0 || s.index >= items.length ||
        !Number.isInteger(s.side) || s.side < 1 || s.side > 2 ||
        ["exercise", "side-change", "ready", "rest", "complete"].indexOf(s.phase) < 0 ||
        typeof s.eventId !== "string" || s.eventId.length < 32 || s.eventId.length > 128 ||
        !Number.isInteger(s.level) || s.level < -3 || s.level > 3 ||
        !s.swaps || typeof s.swaps !== "object" || Array.isArray(s.swaps)) return false;
    var validSwaps = Object.keys(s.swaps).every(function (key) {
      var idx = Number(key), it = originalItems[idx];
      return String(idx) === key && Number.isInteger(idx) && it && it.repl && it.repl.id === s.swaps[key];
    });
    if (!validSwaps) return false;
    var validCompletion = s.completion && s.completion.eventId === s.eventId &&
      s.completion.userId === payload.userId && s.completion.day === payload.day && s.completion.position === payload.position &&
      typeof s.completion.completedAt === "string" && Number.isFinite(Date.parse(s.completion.completedAt)) &&
      /^\d{4}-\d{2}-\d{2}$/.test(s.completion.completedOn);
    if (s.phase === "complete") return validCompletion;
    if (s.completion && !validCompletion) return false;
    if (!Number.isInteger(s.nextIndex) || s.nextIndex < 0 || s.nextIndex >= items.length ||
        !Number.isInteger(s.nextSide) || s.nextSide < 1 || s.nextSide > 2) return false;
    var it = s.swaps[s.index] ? replacementItem(originalItems[s.index]) : originalItems[s.index];
    if (s.side > sides(it)) return false;
    if (s.phase === "side-change") {
      if (sides(it) !== 2 || s.side !== 1 || s.nextIndex !== s.index || s.nextSide !== 2 || s.remainingMs > sideChangeSeconds * 1000) return false;
    } else if (s.phase !== "exercise" && s.nextSide !== 1) return false;
    if ((s.phase === "exercise" && it.unit === "seconds") || s.phase === "side-change") {
      if (!Number.isFinite(s.sideDurationMs) || s.sideDurationMs <= 0 || s.sideDurationMs > 86400000) return false;
      if (s.phase === "exercise" && s.remainingMs > s.sideDurationMs) return false;
    }
    if (s.phase !== "exercise" || it.unit === "seconds") {
      if (!Number.isFinite(s.remainingMs) || s.remainingMs < 0 || s.remainingMs > 86400000) return false;
    }
    return true;
  }
  el.resume.addEventListener("click", function () {
    if (disposed || finished || document.visibilityState !== "visible" || redirectAfterRestart()) return;
    shutUp();
    resumeNeeded = false; paused = false;
    el.resumeOverlay.classList.add("hidden");
    root.classList.remove("frozen");
    var resumedPhase = state.phase;
    restorePhase();
    if (state.phase === "exercise") {
      var resumed = items[i];
      if (resumed.unit !== "seconds" || state.remainingMs > 3000) sayNow(cues.go);
      if (resumed.unit !== "seconds" || state.remainingMs > 7000) startNarr(resumed);
    } else if (state.phase === "side-change" && resumedPhase === "side-change") {
      sayGetSwitched(state.remainingMs);
    } else if (state.remainingMs > 3000) {
      sayNow(state.phase === "rest" ? (cues.rest || t("rest")) : t("ready"));
    }
    requestWake();
  });
  el.restart.addEventListener("click", function () {
    if (disposed || finished || redirectAfterRestart()) return;
    if (store) store.clearCheckpoint(payload);
    items = originalItems.slice();
    i = 0; curSide = 1;
    level = fixedDifficulty ? 0 : (payload.level || 0);
    state = { index: 0, side: 1, phase: "ready", remainingMs: 3000, sideDurationMs: null, nextIndex: 0, nextSide: 1,
      level: level, swaps: {}, eventId: store ? store.newEventId() : state.eventId, completion: null, startedAt: Date.now() };
    paused = false; resumeNeeded = false;
    updateDiff();
    el.resumeOverlay.classList.add("hidden");
    root.classList.remove("frozen");
    doRest(3, items[0], true, function () { startItem(0); });
    requestWake();
  });
  var unsubscribe = store ? store.subscribe(function (event) {
    if (event.userId === payload.userId && event.eventId === state.eventId) showCompletionStatus(event.status, event.receipt, event.durable);
  }) : function () {};

  // ---- go ---------------------------------------------------------------
  $sys.clean(function () {
    if (!finished) { freezeClock(); checkpoint(); }
    disposed = true;
    clearTicker(); stopFrames(); clearNarr(); clearReaction(); shutUp(); releaseWake();
    unsubscribe();
    document.removeEventListener("visibilitychange", onVisibility);
    window.removeEventListener("pagehide", pauseForReturn);
    window.removeEventListener("pageshow", onPageShow);
    window.removeEventListener("focus", onPageShow);
    if (window.speechSynthesis && window.speechSynthesis.onvoiceschanged === loadVoices) window.speechSynthesis.onvoiceschanged = null;
    document.removeEventListener("pointerdown", onFirstTap, true);
    document.removeEventListener("keydown", onFirstTap, true);
    if (cheerCtx && cheerCtx.close) { try { cheerCtx.close(); } catch (e) {} }
  });

  if (redirectAfterRestart()) return;
  buildBar();
  var saved = store ? store.loadCheckpoint(payload) : null;
  if (saved && validSnapshot(saved)) {
    state = saved;
    Object.keys(state.swaps || {}).forEach(function (key) { items[key] = replacementItem(originalItems[key]); });
    i = state.index; curSide = state.side;
    level = fixedDifficulty ? 0 : state.level;
    updateDiff();
    if (state.phase === "complete" || state.completion) finish();
    else {
      paused = true; resumeNeeded = true;
      restorePhase();
      root.classList.add("frozen");
      el.resumeOverlay.classList.remove("hidden");
    }
  } else if (items.length === 0) {
    finish();
  } else {
    if (saved && store) store.clearCheckpoint(payload);
    doRest(3, items[0], true, function () { startItem(0); });
    if (document.visibilityState !== "visible") pauseForReturn();
    else requestWake();
  }
})();
