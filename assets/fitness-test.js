// The voice-guided fitness self-test: push-ups, chair stands in 30 seconds, a plank
// hold and pull-ups. Each result is entered on the spot; at the end the results
// go to /api/fitness/test and the result screen (/fitness) opens.
//
// Loaded as a managed inline script: $data is injected by doors.
(function () {
  var data = $data("payload") || {};
  if (typeof data === "string") { try { data = JSON.parse(data); } catch (_) { data = {}; } }
  var steps = data.steps || [];
  var L = data.labels || {};
  var root = document.querySelector(".fit-test");
  if (!root || !steps.length) return;
  function $(sel) { return root.querySelector(sel); }
  var el = {
    bar: $(".fit-bar"), img: $(".ex-svg"), name: $(".ex-name"), hint: $(".fit-hint"),
    count: $(".fit-count"), value: $(".fit-value"), unit: $(".fit-unit"), minus: $(".fit-minus"), plus: $(".fit-plus"),
    clock: $(".fit-clock"), timer: $(".fit-timer"), main: $(".fit-main"), back: $(".fit-back"), skip: $(".fit-skip-step"), err: $(".fit-err")
  };
  var results = {};       // step id -> number (-1 = skipped)
  var idx = 0;
  var startedAt = 0, ticker = null, frameTimer = null, sending = false;

  // ---- voice ----
  function speak(text) {
    if (!data.voice || !text || !window.speechSynthesis) return;
    try {
      window.speechSynthesis.cancel();
      var u = new SpeechSynthesisUtterance(text);
      u.lang = data.bcp47 || "en-US";
      window.speechSynthesis.speak(u);
    } catch (_) {}
  }
  function beep() {
    try {
      var Ctx = window.AudioContext || window.webkitAudioContext;
      var ac = new Ctx(), o = ac.createOscillator(), g = ac.createGain();
      o.frequency.value = 880; g.gain.value = 0.25;
      o.connect(g); g.connect(ac.destination);
      o.start(); o.stop(ac.currentTime + 0.35);
    } catch (_) {}
  }

  // ---- drawing ----
  function show(node, on) { if (node) node.classList.toggle("hidden", !on); }
  function clock(sec) { return Math.floor(sec / 60) + ":" + ("0" + sec % 60).slice(-2); }
  function drawBar() {
    el.bar.textContent = "";
    for (var i = 0; i < steps.length; i++) {
      var seg = document.createElement("div");
      seg.className = "pbar-seg slot-warmup" + (i === idx ? " active" : "");
      var fill = document.createElement("div");
      fill.className = "pbar-seg-fill";
      fill.style.width = i < idx ? "100%" : "0";
      seg.appendChild(fill);
      seg.style.flex = "1";
      el.bar.appendChild(seg);
    }
  }
  function drawFrames(step) {
    clearInterval(frameTimer);
    var frames = step.frames || [], f = 0;
    if (!frames.length) { el.img.removeAttribute("src"); return; }
    el.img.src = frames[0];
    if (frames.length > 1) {
      frameTimer = setInterval(function () { f = (f + 1) % frames.length; el.img.src = frames[f]; }, 900);
    }
  }
  function enteredValue() {
    return el.value.validity.valid ? el.value.valueAsNumber : -1;
  }
  function draw() {
    var step = steps[idx];
    var running = ticker !== null;
    var value = enteredValue();
    show(el.count, !running);
    show(el.clock, running);
    show(el.timer, step.kind !== "count");
    show(el.main, !running);
    el.timer.textContent = running ? L.stop : L.start;
    el.minus.disabled = value === 0 || sending;
    el.plus.disabled = value === step.max || sending;
    el.main.disabled = el.value.value === "" || sending;
    el.back.disabled = idx === 0 || sending;
    el.skip.disabled = sending;
  }
  function open(i) {
    stopClock();
    idx = i;
    var step = steps[idx];
    el.value.max = step.max;
    el.value.value = results[step.id] >= 0 ? String(results[step.id]) : "";
    el.unit.textContent = step.kind === "hold" ? L.seconds : L.reps;
    el.name.textContent = step.name;
    el.hint.textContent = step.hint;
    show(el.err, false);
    drawBar();
    drawFrames(step);
    draw();
    speak(step.name + ". " + step.hint);
  }

  // ---- clocks ----
  function stopClock() { clearInterval(ticker); ticker = null; }
  function elapsed() { return Math.max(0, Math.floor((Date.now() - startedAt) / 1000)); }
  function stopMeasurement(seconds) {
    stopClock();
    if (steps[idx].kind === "hold") {
      el.value.value = String(Math.min(seconds, steps[idx].max));
      results[steps[idx].id] = enteredValue();
    }
    draw();
  }
  function tick() {
    var step = steps[idx];
    var limit = step.kind === "timed" ? step.seconds : step.max;
    var seconds = elapsed();
    if (seconds >= limit) {
      stopMeasurement(limit);
      beep();
      speak(L.stop);
      return;
    }
    el.clock.textContent = clock(step.kind === "timed" ? limit - seconds : seconds);
  }
  function startClock() {
    startedAt = Date.now();
    speak(L.go);
    ticker = setInterval(tick, 200);
    tick();
    draw();
  }

  // ---- flow ----
  function record(v) {
    results[steps[idx].id] = v;
    if (idx + 1 < steps.length) { open(idx + 1); return; }
    finish();
  }
  function finish() {
    if (sending) return;
    stopClock(); clearInterval(frameTimer);
    var body = { pushUps: pick("push"), squats: pick("squat"), plankSec: pick("plank"), pullUps: pick("pull") };
    if (body.pushUps < 0 && body.squats < 0 && body.plankSec < 0 && body.pullUps < 0) {
      window.location.href = data.fromSettings ? "/settings" : "/";
      return;
    }
    sending = true;
    draw();
    window.fetch("/api/fitness/test", {
      method: "POST", credentials: "same-origin",
      headers: { "Content-Type": "application/json" }, body: JSON.stringify(body)
    }).then(function (r) {
      if (!r.ok) throw new Error("status " + r.status);
      if (root.isConnected) window.location.href = data.fromSettings ? "/fitness?from=settings" : "/fitness";
    }).catch(function () {
      sending = false;
      draw();
      el.err.textContent = L.error || "";
      show(el.err, true);
    });
  }
  function pick(id) { return typeof results[id] === "number" ? results[id] : -1; }

  function edit() {
    results[steps[idx].id] = enteredValue();
    draw();
  }
  function adjust(delta) {
    var value = Math.max(0, enteredValue());
    el.value.value = String(Math.min(steps[idx].max, Math.max(0, value + delta)));
    edit();
  }
  function confirm() {
    if (sending || ticker !== null || !el.value.reportValidity()) return;
    el.value.blur();
    record(enteredValue());
  }
  el.value.addEventListener("input", edit);
  el.value.addEventListener("keydown", function (event) {
    if (event.key === "Enter") { event.preventDefault(); confirm(); }
  });
  el.minus.addEventListener("click", function () { adjust(-1); });
  el.plus.addEventListener("click", function () { adjust(1); });
  el.main.addEventListener("click", confirm);
  el.timer.addEventListener("click", function () {
    if (sending) return;
    if (ticker === null) startClock();
    else stopMeasurement(elapsed());
  });
  el.back.addEventListener("click", function () { if (!sending && idx > 0) open(idx - 1); });
  el.skip.addEventListener("click", function () { if (!sending) record(-1); });
  $sys.clean(function () {
    stopClock();
    clearInterval(frameTimer);
    if (data.voice && window.speechSynthesis) window.speechSynthesis.cancel();
  });
  open(0);
})();
