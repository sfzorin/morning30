/// One run through a day's workout: the steps, the clocks, the pauses, what
/// is said aloud and what survives leaving the app. It follows the site's
/// player (assets/player.js) rule for rule, so a workout feels the same in
/// both; the screen only draws what this holds.
library;

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/foundation.dart';

import '../content/models.dart';
import '../content/workout.dart';
import '../i18n/strings.dart';
import 'player_item.dart';

/// Says phrases aloud, one after another.
abstract interface class Speaker {
  /// Speaks [text] after anything already waiting.
  void say(String text);

  /// Drops the phrase being spoken and everything waiting.
  void stop();
}

/// What a workout needs from the rest of the app.
abstract interface class SessionHost {
  /// The interrupted run of this very workout, if one was saved.
  Map<String, dynamic>? loadCheckpoint();
  void saveCheckpoint(Map<String, dynamic> state);
  void clearCheckpoint();

  /// Records the finished workout and returns the streak that includes it.
  int complete({required String eventId, required DateTime at});

  /// Keeps the screen on while the workout runs.
  void keepAwake(bool on);

  /// Plays the cheering crowd.
  void cheer();

  /// A short buzz of the phone: a light tap for each of the last seconds,
  /// a firm one when an exercise or its second side begins.
  void buzz({required bool strong});
}

/// Where a run stands. The names are the ones saved in a checkpoint.
abstract final class Phase {
  static const ready = 'ready';
  static const rest = 'rest';
  static const exercise = 'exercise';
  static const sideChange = 'side-change';
  static const complete = 'complete';
}

/// One coloured stretch of the progress bar: a run of steps of one part.
class BarSegment {
  const BarSegment(this.slot, this.start, this.end);

  final String slot;
  final int start;
  final int end;
}

class _Clock {
  _Clock(this.lastAt, this.onTick, this.onDone);

  int lastAt;
  final void Function(int seconds) onTick;
  final void Function() onDone;
  int shown = -1;
}

String newEventId([math.Random? random]) {
  final r = random ?? math.Random.secure();
  return [for (var n = 0; n < 16; n++) r.nextInt(256).toRadixString(16).padLeft(2, '0')].join();
}

class WorkoutSession extends ChangeNotifier {
  WorkoutSession({
    required List<PlayerItem> items,
    required this.strings,
    required this.host,
    required this.speaker,
    this.voiceMode = 'normal',
    this.name = '',
    this.fixedDifficulty = false,
    this.selfManagedSides = false,
    int level = 0,
    this.reducedMotion = false,
    int Function()? nowMs,
    math.Random? random,
  }) : _original = List.of(items),
       items = List.of(items),
       _startLevel = fixedDifficulty ? 0 : level,
       level = fixedDifficulty ? 0 : level,
       _nowMs = nowMs ?? (() => DateTime.now().millisecondsSinceEpoch),
       _random = random ?? math.Random() {
    for (final it in items) {
      if (it.slot == Slot.main && it.round > mainRounds) mainRounds = it.round;
    }
    eventId = newEventId(_random);
    startedAt = _nowMs();
  }

  final Strings strings;
  final SessionHost host;
  final Speaker speaker;

  /// off | min | normal | detailed
  final String voiceMode;
  final String name;
  final bool fixedDifficulty;
  final bool selfManagedSides;
  final bool reducedMotion;
  final int Function() _nowMs;
  final math.Random _random;
  final List<PlayerItem> _original;
  final int _startLevel;

  /// The steps, with any replacement the user chose in its place.
  final List<PlayerItem> items;
  int mainRounds = 1;

  // ---- what the screen draws ---------------------------------------------

  /// Difficulty of this run, −3..+3.
  int level;

  /// The step on the stage.
  int index = 0;
  String phaseText = '';

  /// The part whose colour the screen takes; null before the first step.
  String? slot;
  List<BarSegment> bar = const [];

  /// How many steps are behind, and which part of the bar is lit.
  int donePosition = 0;
  String? activeSlot;
  bool stageVisible = true;
  bool controlsVisible = true;
  bool doneButtonVisible = false;
  String valueText = '';
  bool valuePrep = false;

  /// "Switch sides", shown above the countdown between two sides.
  String? sideCue;
  bool restVisible = false;
  String restTitle = '';
  String restCount = '';
  String restNext = '';

  /// What the rest leads into, its name and its dose apart, so the screen
  /// can set them where the exercise will show its own.
  String restName = '';
  String restDose = '';
  bool restBackEnabled = false;
  bool infoOpen = false;

  /// Everything but the buttons is dimmed while the run is on hold.
  bool frozen = false;

  /// The run was left and waits for "Continue" or "Start over".
  bool resumeNeeded = false;
  bool finished = false;

  /// Which picture of the movement is shown.
  int frameIndex = 0;

  /// The signal of a reaction exercise: "left" or "right" and its word.
  String? reactionDirection;
  String reactionWord = '';

  /// A label key explaining why nothing is heard; empty when all is well.
  String voiceProblem = '';

  // The finish.
  String doneTitle = '';
  String doneEncouragement = '';
  String doneStreak = '';
  String saveStatus = '';
  bool celebrated = false;

  PlayerItem? get current => index < items.length ? items[index] : null;

  /// What the rest or "get ready" screen leads into, shown on it.
  PlayerItem? get upNext => restVisible && nextIndex < items.length ? items[nextIndex] : null;

  /// The exercise shown on the technique card: the upcoming one during a
  /// rest or get-ready countdown, otherwise the current one on the stage.
  PlayerItem? get infoItem =>
      (phase == Phase.rest || phase == Phase.ready) ? (nextIndex < items.length ? items[nextIndex] : null) : current;

  /// How much of a timed side is left, 1 down to 0; null when the step has
  /// no clock running for it (repetitions, breaths, a rest).
  double? get timeLeft {
    final total = sideDurationMs, left = remainingMs;
    if (phase != Phase.exercise || total == null || total <= 0 || left == null) return null;
    if (current?.unit != Unit.seconds) return null;
    return (left / total).clamp(0.0, 1.0);
  }

  String get indexText => items.isEmpty ? '' : '${math.min(donePosition + 1, items.length)}/${items.length}';
  String get levelLabel {
    final s = level > 0 ? '+$level' : (level < 0 ? '−${-level}' : '0');
    return '${strings.t('settings.difficulty')} $s';
  }

  bool get canEase => !fixedDifficulty && level > -3;
  bool get canHarden => !fixedDifficulty && level < 3;
  bool get voiceProblemVisible => voiceProblem.isNotEmpty && !finished && !infoOpen;

  // ---- the run itself ----------------------------------------------------

  bool _paused = false;
  bool _disposed = false;
  bool _restoring = false;
  bool _visible = true;
  bool _awake = false;
  Timer? _ticker;
  Timer? _frameTimer;
  int _frameStep = 0;
  _Clock? _clock;
  int _side = 1;
  void Function()? _pendingStart;

  // What a checkpoint keeps.
  int _savedIndex = 0;
  int _savedSide = 1;
  String phase = Phase.ready;
  int? remainingMs = 3000;
  int? sideDurationMs;
  int nextIndex = 0;
  int nextSide = 1;
  Map<int, String> swaps = {};
  late String eventId;
  late int startedAt;

  bool get paused => _paused;

  /// The countdown is ticking: the next whole second comes in a second.
  bool get clockRunning => _running && _ticker != null;

  bool get _running => !_disposed && !finished && !_paused && _visible;
  bool get _voiceOn => voiceMode != 'off';
  bool get _talkative => voiceMode == 'normal' || voiceMode == 'detailed';
  String _t(String key) => strings.t('workout.$key');
  String _cue(String key) => strings.t('cue.$key');

  int _val(PlayerItem it) => it.scale && !fixedDifficulty ? scaleValue(it.unit, it.value, level) : it.value;

  /// Timed work on two sides runs as two stretches with a pause between.
  int _sides(PlayerItem it) => it.perSide && it.unit == Unit.seconds ? 2 : 1;

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  /// Begins the workout, or brings back the run that was left.
  void start() {
    _buildBar();
    final saved = host.loadCheckpoint();
    if (saved != null && _validSnapshot(saved)) {
      _apply(saved);
      for (final k in swaps.keys) {
        items[k] = _original[k].replacement!;
      }
      index = _savedIndex;
      _side = _savedSide;
      _paused = true;
      resumeNeeded = true;
      _restorePhase();
      frozen = true;
    } else if (items.isEmpty) {
      _finish();
    } else {
      if (saved != null) host.clearCheckpoint();
      _doRest(3, 0, true, () => _startItem(0));
      if (!_visible) {
        _pauseForReturn();
      } else {
        _requestWake();
      }
    }
    _changed();
  }

  void _checkpoint() {
    _savedIndex = index;
    _savedSide = _side;
    if (_disposed || finished) return;
    host.saveCheckpoint({
      'index': _savedIndex,
      'side': _savedSide,
      'phase': phase,
      'remainingMs': remainingMs,
      'sideDurationMs': sideDurationMs,
      'nextIndex': nextIndex,
      'nextSide': nextSide,
      'level': level,
      'swaps': {for (final e in swaps.entries) '${e.key}': e.value},
      'eventId': eventId,
      'startedAt': startedAt,
    });
  }

  void _apply(Map<String, dynamic> s) {
    _savedIndex = s['index'] as int;
    _savedSide = s['side'] as int;
    phase = s['phase'] as String;
    remainingMs = (s['remainingMs'] as num?)?.toInt();
    sideDurationMs = (s['sideDurationMs'] as num?)?.toInt();
    nextIndex = s['nextIndex'] as int;
    nextSide = s['nextSide'] as int;
    level = fixedDifficulty ? 0 : s['level'] as int;
    swaps = {for (final e in (s['swaps'] as Map).entries) int.parse(e.key as String): e.value as String};
    eventId = s['eventId'] as String;
    startedAt = (s['startedAt'] as num?)?.toInt() ?? _nowMs();
  }

  /// A saved run is taken back only when every part of it still makes sense
  /// for today's steps.
  bool _validSnapshot(Map<String, dynamic> s) {
    final idx = s['index'], side = s['side'], ph = s['phase'], id = s['eventId'], lvl = s['level'];
    final rawSwaps = s['swaps'];
    if (idx is! int || idx < 0 || idx >= items.length) return false;
    if (side is! int || side < 1 || side > 2) return false;
    if (ph is! String || !const [Phase.exercise, Phase.sideChange, Phase.ready, Phase.rest].contains(ph)) {
      return false;
    }
    if (id is! String || id.length < 32 || id.length > 128) return false;
    if (lvl is! int || lvl < -3 || lvl > 3) return false;
    if (rawSwaps is! Map) return false;
    final swapped = <int, String>{};
    for (final e in rawSwaps.entries) {
      final key = e.key, k = key is String ? int.tryParse(key) : null;
      if (k == null || '$k' != key || k < 0 || k >= _original.length) return false;
      if (_original[k].replacement?.id != e.value) return false;
      swapped[k] = e.value as String;
    }
    final ni = s['nextIndex'], ns = s['nextSide'];
    if (ni is! int || ni < 0 || ni >= items.length || ns is! int || ns < 1 || ns > 2) return false;
    final it = swapped.containsKey(idx) ? _original[idx].replacement! : _original[idx];
    if (side > _sides(it)) return false;
    final rem = s['remainingMs'], dur = s['sideDurationMs'];
    if (ph == Phase.sideChange) {
      if (_sides(it) != 2 || side != 1 || ni != idx || ns != 2) return false;
      if (rem is! num || rem > sideChangeSeconds * 1000) return false;
    } else if (ph != Phase.exercise && ns != 1) {
      return false;
    }
    if ((ph == Phase.exercise && it.unit == Unit.seconds) || ph == Phase.sideChange) {
      if (dur is! num || !dur.isFinite || dur <= 0 || dur > 86400000) return false;
      if (ph == Phase.exercise && (rem is! num || rem > dur)) return false;
    }
    if (ph != Phase.exercise || it.unit == Unit.seconds) {
      if (rem is! num || !rem.isFinite || rem < 0 || rem > 86400000) return false;
    }
    return true;
  }

  // ---- speech -------------------------------------------------------------
  // Two urgencies, so a spoken countdown lands on its second and never waits
  // behind a technique tip: [_sayNow] cuts in, [_utter] waits its turn.

  void _utter(String text) {
    if (!_voiceOn || text.isEmpty || _disposed || _paused || !_visible) return;
    speaker.say(text);
  }

  void _sayNow(String text) {
    if (!_voiceOn || text.isEmpty) return;
    _shutUp();
    _utter(text);
  }

  void _shutUp() => speaker.stop();

  /// The speaker reports that nothing can be heard ([key] names why), or
  /// that a phrase began after all (empty [key]).
  void reportVoice(String key) {
    if (_disposed || voiceProblem == key) return;
    voiceProblem = key;
    _changed();
  }

  // Technique tips and the "Rest, next exercise" line are the only speech
  // planned ahead; both are dropped on every change of step.
  Timer? _narrTimer;
  Timer? _announceTimer;
  List<String> _narrQueue = const [];
  int _narrIndex = 0;

  void _clearNarr() {
    _narrTimer?.cancel();
    _narrTimer = null;
    _announceTimer?.cancel();
    _announceTimer = null;
    _narrQueue = const [];
    _narrIndex = 0;
  }

  /// Tips begin a few seconds into the exercise, after "Go", and are spaced
  /// out; the closing countdown silences them.
  void _startNarr(PlayerItem it) {
    if (!_voiceOn || !_talkative || _reactionOf(it) != null) return;
    final detailed = voiceMode == 'detailed';
    _narrQueue = [
      ...it.correct.take(detailed ? it.correct.length : 2),
      ...it.wrong.take(detailed ? it.wrong.length : 1),
    ];
    _narrIndex = 0;
    if (_narrQueue.isEmpty) return;
    final gap = Duration(milliseconds: detailed ? 6500 : 11000);
    void step() {
      if (_paused) {
        _narrTimer = Timer(const Duration(seconds: 1), step);
        return;
      }
      if (_narrIndex >= _narrQueue.length) {
        _narrTimer = null;
        return;
      }
      _utter(_narrQueue[_narrIndex]);
      _narrIndex++;
      _narrTimer = Timer(gap, step);
    }

    _narrTimer = Timer(const Duration(seconds: 3), step);
  }

  // ---- reaction signals ---------------------------------------------------
  // They follow elapsed work time, so a pause or the technique card never
  // releases a burst of overdue signals.

  int? _reactionNextMs;
  Timer? _reactionCueTimer;
  Timer? _reactionHideTimer;
  List<String> _reactionBag = [];

  Reaction? _reactionOf(PlayerItem it) {
    final r = it.reaction;
    if (r == null || it.unit != Unit.seconds || it.perSide) return null;
    final d = r.directions;
    if (d.length != 2 || !d.contains('left') || !d.contains('right')) return null;
    if (r.hasCadence) {
      final a = r.startSeconds!, b = r.endSeconds!;
      if (a < 1 || a > 10 || b < 1 || b > a) return null;
    } else if (r.startSeconds != null || r.endSeconds != null) {
      return null;
    }
    return r;
  }

  void _clearReaction() {
    _reactionCueTimer?.cancel();
    _reactionHideTimer?.cancel();
    _reactionCueTimer = null;
    _reactionHideTimer = null;
    _reactionNextMs = null;
    _reactionBag = [];
    reactionDirection = null;
  }

  int _reactionDelay(Reaction r, int remaining, bool first) {
    if (!r.hasCadence) return 1000 * (first ? 3 : 3 + _random.nextInt(3));
    // Three of the fastest intervals stay before the closing 3–2–1.
    final ramp = math.max(1, sideDurationMs! - 3000 - 3 * r.endSeconds! * 1000);
    final progress = ((sideDurationMs! - remaining) / ramp).clamp(0.0, 1.0);
    return (1000 * (r.startSeconds! + (r.endSeconds! - r.startSeconds!) * progress)).round();
  }

  void _scheduleReaction(PlayerItem it, int remaining, int delay) {
    _reactionNextMs = remaining - delay;
    _reactionCueTimer = Timer(Duration(milliseconds: delay), () {
      _reactionCueTimer = null;
      _tickReaction(it);
      _changed();
    });
  }

  void _startReaction(PlayerItem it) {
    _clearReaction();
    final r = _reactionOf(it);
    if (r != null && _running) _scheduleReaction(it, remainingMs!, _reactionDelay(r, remainingMs!, true));
  }

  void _tickReaction(PlayerItem it) {
    final r = _reactionOf(it);
    if (r == null || !_running) return;
    final clock = _clock;
    final int remaining = remainingMs! - (clock == null ? 0 : math.max<int>(0, _nowMs() - clock.lastAt));
    if (remaining <= 3000) {
      _clearReaction();
      return;
    }
    if (_reactionNextMs == null || remaining > _reactionNextMs!) return;
    _reactionCueTimer?.cancel();
    _reactionHideTimer?.cancel();
    if (_reactionBag.isEmpty) {
      // A shuffled bag gives both directions without a guessable rhythm.
      _reactionBag = [...r.directions, ...r.directions]..shuffle(_random);
    }
    final direction = _reactionBag.removeLast();
    reactionDirection = direction;
    reactionWord = _cue('reaction_$direction');
    _sayNow(reactionWord);
    final delay = _reactionDelay(r, remaining, false);
    // Even the same direction twice is seen as two flashes.
    _reactionHideTimer = Timer(Duration(milliseconds: math.min(2000, delay - 250)), () {
      _reactionHideTimer = null;
      reactionDirection = null;
      _changed();
    });
    _scheduleReaction(it, remaining, delay);
  }

  // ---- the moving picture -------------------------------------------------

  /// How many pictures the movement of [it] has.
  int frameCount(PlayerItem it) {
    final art = it.art;
    if (art == null) return 0;
    return hasMotion(art) ? art.frames : 1;
  }

  static bool hasMotion(ArtFile art) =>
      art.strip.isNotEmpty &&
      (art.frames == 2 || art.frames == 3) &&
      (art.kind == 'movement' || art.kind == 'sequence' || (art.kind == 'alternating' && art.frames == 3));

  void _stopFrames() {
    _frameTimer?.cancel();
    _frameTimer = null;
  }

  void _playFrames(PlayerItem it, {required bool inInfo}) {
    _stopFrames();
    final count = frameCount(it);
    // During reaction work the signal is the only direction on the stage.
    if (count < 2 || _disposed || !_visible || (!inInfo && (!_running || _reactionOf(it) != null))) return;
    // A movement returns through the middle; alternating sides pass through neutral.
    final kind = it.art!.kind;
    final order = switch (kind) {
      'sequence' => [for (var n = 0; n < count; n++) n],
      'alternating' => const [0, 1, 0, 2],
      _ => [for (var n = 0; n < count; n++) n, for (var n = count - 2; n >= 1; n--) n],
    };
    _frameStep = math.max(0, order.indexOf(frameIndex));
    _frameTimer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (_disposed || !_visible || (inInfo ? !infoOpen : !_running)) {
        _stopFrames();
        return;
      }
      _frameStep = (_frameStep + 1) % order.length;
      frameIndex = order[_frameStep];
      _changed();
    });
  }

  void _showFrames(PlayerItem it) {
    _stopFrames();
    frameIndex = 0;
    if (!reducedMotion) _playFrames(it, inInfo: false);
  }

  // ---- clocks -------------------------------------------------------------
  // The time left lives outside the timer, so every phase survives leaving
  // the app. Time away never counts as exercise time.

  void _clearTicker() {
    _ticker?.cancel();
    _ticker = null;
  }

  void _countdown(int seconds, void Function(int) onTick, void Function() onDone, [int? remaining]) {
    _clearTicker();
    remainingMs = remaining ?? seconds * 1000;
    final clock = _clock = _Clock(_nowMs(), onTick, onDone);
    if (!_paused && _finishElapsedFinalExercise(clock.lastAt)) return;
    clock.shown = (remainingMs! / 1000).ceil();
    onTick(clock.shown);
    _checkpoint();
    if (_paused) return;
    if (remainingMs! <= 0) {
      _clock = null;
      onDone();
      return;
    }
    _ticker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (!_running) return;
      final c = _clock;
      if (c == null) return;
      final deadline = c.lastAt + remainingMs!;
      final now = _nowMs();
      remainingMs = math.max(0, remainingMs! - math.max(0, now - c.lastAt));
      c.lastAt = now;
      if (_finishElapsedFinalExercise(deadline)) {
        _changed();
        return;
      }
      final left = (remainingMs! / 1000).ceil();
      if (left != c.shown) {
        c.shown = left;
        c.onTick(left);
      }
      _checkpoint();
      if (remainingMs! <= 0) {
        _clearTicker();
        _clock = null;
        c.onDone();
      }
      _changed();
    });
  }

  void _freezeClock() {
    final c = _clock;
    if (c != null && !_paused) {
      final deadline = c.lastAt + remainingMs!;
      final now = _nowMs();
      remainingMs = math.max(0, remainingMs! - math.max(0, now - c.lastAt));
      c.lastAt = now;
      // Leaving may come before the last tick: credit work already done.
      if (_finishElapsedFinalExercise(deadline)) return;
    }
    _clearTicker();
  }

  bool _finishElapsedFinalExercise(int deadline) {
    final it = current;
    if (phase != Phase.exercise ||
        remainingMs != 0 ||
        it == null ||
        it.unit != Unit.seconds ||
        index != items.length - 1 ||
        _side < _sides(it)) {
      return false;
    }
    _finish(DateTime.fromMillisecondsSinceEpoch(deadline));
    return true;
  }

  void _requestWake() {
    if (!_running || _awake) return;
    _awake = true;
    host.keepAwake(true);
  }

  void _releaseWake() {
    if (!_awake) return;
    _awake = false;
    host.keepAwake(false);
  }

  void _pauseForReturn() {
    if (_disposed || finished) return;
    _freezeClock();
    if (finished) return;
    _paused = true;
    resumeNeeded = true;
    _clearNarr();
    _clearReaction();
    _stopFrames();
    _shutUp();
    _releaseWake();
    infoOpen = false;
    frozen = true;
    _checkpoint();
  }

  /// The app went to the background or came back to the front.
  void setVisible(bool visible) {
    if (_visible == visible) return;
    _visible = visible;
    if (!visible) {
      _pauseForReturn();
    } else if (_running) {
      _requestWake();
    }
    _changed();
  }

  // ---- drawing the step ---------------------------------------------------

  void _buildBar() {
    final segments = <BarSegment>[];
    var start = 0;
    for (var k = 1; k <= items.length; k++) {
      if (k == items.length || items[k].slot != items[start].slot) {
        segments.add(BarSegment(items[start].slot, start, k));
        start = k;
      }
    }
    bar = segments;
  }

  /// During a rest both point at the exercise it leads into, so the next
  /// part lights up the moment its lead-in pause begins.
  void _renderProgress(int done, String? active) {
    donePosition = done;
    activeSlot = active;
  }

  void _setPhaseLabel(PlayerItem it) {
    phaseText = it.slot == Slot.main ? '${_t('round')} ${it.round}/$mainRounds' : _t(it.slot);
    slot = it.slot;
  }

  PlayerItem? _showItem(int idx) {
    index = idx;
    final it = current;
    if (it == null) return null;
    frozen = _paused;
    restVisible = false;
    stageVisible = true;
    controlsVisible = true;
    _setPhaseLabel(it);
    _renderProgress(index, it.slot);
    return it;
  }

  void _startItem(int idx, [int side = 1, int? remaining]) {
    final it = _showItem(idx);
    if (it == null) return;
    if (remaining == null) sideDurationMs = it.unit == Unit.seconds ? _val(it) * 1000 : null;
    _runSide(it, side, remaining);
  }

  /// Each timed side keeps its own duration and the same step number.
  void _runSide(PlayerItem it, int side, [int? remaining]) {
    _showFrames(it);
    _side = side;
    phase = Phase.exercise;
    nextIndex = index;
    nextSide = side;
    remainingMs = it.unit == Unit.seconds ? (remaining ?? sideDurationMs) : null;
    _startReaction(it);
    restVisible = false;
    stageVisible = true;
    controlsVisible = true;
    _setPhaseLabel(it);
    sideCue = null;
    _clearNarr();
    if (!_restoring && !_paused) host.buzz(strong: true);
    if (side == 1 && !_restoring) {
      _sayNow(it.voiceStart);
      _startNarr(it);
    } else if (side == 2 && !_restoring) {
      _startNarr(it); // the side-change phrase is left to finish
    }

    if (it.unit == Unit.seconds) {
      doneButtonVisible = false;
      valuePrep = false;
      final d = sideDurationMs! ~/ 1000;
      final halfAt = (d * .5).round();
      final lastSide = side >= _sides(it);
      _countdown(
        d,
        (r) {
          valueText = '${r + (selfManagedSides && _sides(it) == 2 && side == 1 ? d : 0)}';
          _tickReaction(it);
          if (_reactionOf(it) == null && !it.perSide && d >= 12 && r == halfAt && r > 5 && _talkative) {
            _sayNow(_cue('halfway'));
          }
          if (r == 4) _clearNarr(); // quiet before the count
          if (r <= 3 && r >= 1 && lastSide) {
            _sayNow('$r');
            _tick();
          }
        },
        () => _nextSide(it, side),
        remaining,
      );
    } else {
      // Repetitions and breaths wait for "Done".
      _clearTicker();
      _clock = null;
      valuePrep = false;
      valueText = _activeValueDisplay(it);
      doneButtonVisible = true;
      _checkpoint();
    }
  }

  /// A light buzz for one of the last seconds, felt with the phone on the floor.
  void _tick() {
    if (!_restoring && !_paused) host.buzz(strong: false);
  }

  void _nextSide(PlayerItem it, int side) {
    _clearNarr();
    if (side < _sides(it)) {
      _beginSideChange();
    } else {
      _endItem();
    }
  }

  /// "Switch sides", when there is time for it before the count: the last
  /// three seconds are spoken one by one, each on its own second.
  void _sayGetSwitched(int remaining) {
    if (remaining > 3000) _sayNow(_cue('switch_side'));
  }

  void _beginSideChange([int? remaining]) {
    final it = _showItem(index)!;
    _showFrames(it);
    _stopFrames();
    _clearNarr();
    _side = 1;
    phase = Phase.sideChange;
    nextIndex = index;
    nextSide = 2;
    doneButtonVisible = false;
    valuePrep = true;
    sideCue = _cue('switch_side');
    if (remaining == null && !_paused) _sayGetSwitched(sideChangeSeconds * 1000);
    _countdown(
      sideChangeSeconds,
      (r) {
        valueText = '$r';
        if (r <= 3 && r >= 1) {
          _sayNow('$r');
          _tick();
        }
      },
      () => _runSide(it, 2),
      remaining,
    );
  }

  /// The count with "on each side" split off, so the number can stand
  /// large and the words small under it.
  (String, String) get valueParts {
    final each = _t('per_side');
    if (each.isNotEmpty && valueText.endsWith(' $each')) {
      return (valueText.substring(0, valueText.length - each.length - 1), each);
    }
    return (valueText, '');
  }

  String _activeValueDisplay(PlayerItem it) =>
      selfManagedSides || _sides(it) != 2 ? _valueDisplay(it, it.perSide) : _valueDisplay(it, false);

  /// The count on screen for repetitions and breaths, and in "next up".
  String _valueDisplay(PlayerItem it, bool perSide) {
    final v = _val(it);
    final each = perSide ? ' ${_t('per_side')}' : '';
    return switch (it.unit) {
      Unit.seconds => '$v″$each',
      Unit.breaths => '$v ${_t('breaths')}$each',
      _ => '× $v$each',
    };
  }

  String _unitWord(PlayerItem it) {
    final word = switch (it.unit) {
      Unit.seconds => _cue('seconds'),
      Unit.breaths => _t('breaths'),
      _ => _cue('reps'),
    };
    return it.perSide ? '$word ${_t('per_side')}' : word;
  }

  /// The rest or "get ready" screen with its countdown. The last three
  /// seconds are spoken on the second; a real rest first names what is next,
  /// after a beat, so it never lands on the previous set's "one".
  void _doRest(int seconds, int upIndex, bool isReady, void Function() onDone, [int? remaining]) {
    _clearNarr();
    _clearReaction();
    _stopFrames();
    final up = items[upIndex];
    phase = isReady ? Phase.ready : Phase.rest;
    nextIndex = upIndex;
    restBackEnabled = nextIndex > 0;
    nextSide = 1;
    remainingMs = remaining ?? seconds * 1000;
    stageVisible = false;
    controlsVisible = false;
    doneButtonVisible = false;
    restVisible = true;
    restTitle = isReady ? _t('get_ready') : _t('rest');
    restNext = '${_t('next')}: ${up.name} · ${_valueDisplay(up, up.perSide)}';
    restName = up.name;
    restDose = _valueDisplay(up, up.perSide);
    _setPhaseLabel(up);
    _renderProgress(upIndex, up.slot);
    _pendingStart = onDone;
    if (!isReady && seconds >= 6 && !_restoring && !_paused) {
      _announceTimer = Timer(const Duration(milliseconds: 700), () {
        _announceTimer = null;
        if (_paused || !restVisible) return;
        _shutUp();
        _utter(_cue('rest'));
        _utter('${_cue('next_ex')}: ${up.name}, ${_val(up)} ${_unitWord(up)}');
      });
    }
    _countdown(
      seconds,
      (r) {
        restCount = '$r';
        if (r <= 3 && r >= 1) {
          _sayNow('$r');
          _tick();
        }
      },
      () {
        final f = _pendingStart;
        _pendingStart = null;
        f?.call();
      },
      remaining,
    );
  }

  void _endItem() {
    _clearTicker();
    _clearNarr();
    if (index >= items.length - 1) {
      _finish();
      return;
    }
    final rest = items[index].rest;
    final next = index + 1;
    if (rest <= 0) {
      _startItem(next);
      return;
    }
    _doRest(rest, next, false, () => _startItem(next));
  }

  // ---- the finish ---------------------------------------------------------

  void _finish([DateTime? completedAt]) {
    if (finished) return;
    phaseText = strings.t('done.day_done');
    _paused = false;
    phase = Phase.complete;
    remainingMs = null;
    // The result is written before anything on screen changes.
    final streak = host.complete(eventId: eventId, at: completedAt ?? DateTime.fromMillisecondsSinceEpoch(_nowMs()));
    host.clearCheckpoint();
    finished = true;
    _renderProgress(items.length, null);
    _clearTicker();
    _clock = null;
    _stopFrames();
    _clearNarr();
    _clearReaction();
    _shutUp();
    _releaseWake();
    resumeNeeded = false;
    frozen = false;
    infoOpen = false;
    stageVisible = false;
    controlsVisible = false;
    doneButtonVisible = false;
    restVisible = false;

    saveStatus = strings.t('done.saved');
    final who = name.trim();
    doneTitle = who.isEmpty ? strings.t('done.title') : '$who, ${strings.t('done.bravo')}';
    doneStreak = '$streak · ${strings.t('done.streak')}';
    doneEncouragement = strings.t('enc.${_random.nextInt(20)}');
    if (_visible) {
      celebrated = true;
      host.cheer();
      _utter(who.isEmpty ? _cue('workout_end') : '$who, ${_cue('well_done')}');
    }
  }

  // ---- the buttons --------------------------------------------------------

  /// "Done" under repetitions or breaths.
  void done() {
    final it = current;
    if (_paused || finished || it == null || it.unit == Unit.seconds || phase != Phase.exercise) return;
    _nextSide(it, _side);
    _changed();
  }

  void skip() {
    if (_paused || finished) return;
    _shutUp();
    _clearNarr();
    if (phase == Phase.sideChange) {
      _clearTicker();
      _runSide(current!, 2);
    } else {
      _endItem();
    }
    _changed();
  }

  /// "Back", on the stage and on the rest screen. During a countdown the
  /// exercise shown is where it leads, so "back" starts the one before it.
  void back() {
    if (_paused || finished) return;
    _shutUp();
    _clearTicker();
    if (phase == Phase.rest || phase == Phase.ready) {
      _pendingStart = null;
      _startItem(math.max(0, nextIndex - 1));
    } else {
      final target = phase == Phase.sideChange ? index : math.max(0, index - 1);
      _doRest(3, target, true, () => _startItem(target));
    }
    _changed();
  }

  /// "Skip" on the rest screen: straight to what the countdown leads to.
  void skipRest() {
    if (_paused || finished) return;
    _clearTicker();
    _clearNarr();
    _shutUp();
    final f = _pendingStart;
    _pendingStart = null;
    f?.call();
    _changed();
  }

  /// Makes the rest of this run easier or harder. A running timer keeps its
  /// length; the new level applies from the next set.
  void changeLevel(int delta) {
    if (fixedDifficulty || _paused || finished) return;
    final next = (level + delta).clamp(-3, 3);
    if (next == level) return;
    level = next;
    final it = current;
    if (it != null && stageVisible && it.unit != Unit.seconds) valueText = _activeValueDisplay(it);
    if (upNext case final up?) restDose = _valueDisplay(up, up.perSide);
    _checkpoint();
    _changed();
  }

  bool _infoWasPaused = false;

  /// Opens the technique card. Reading is not part of the workout: the clock
  /// stops until the card is closed.
  void openInfo() {
    final it = infoItem;
    if (resumeNeeded || finished || it == null) return;
    _infoWasPaused = _paused;
    _freezeClock();
    if (finished) {
      _changed();
      return;
    }
    _paused = true;
    _clearNarr();
    _clearReaction();
    _stopFrames();
    _shutUp();
    _checkpoint();
    infoOpen = true;
    if (phase == Phase.rest || phase == Phase.ready) frameIndex = 0;
    // Opening the card asks to see the movement, so it always plays.
    _playFrames(it, inInfo: true);
    _changed();
  }

  void closeInfo() {
    if (!infoOpen) return;
    _stopFrames();
    infoOpen = false;
    if (!resumeNeeded) {
      _paused = _infoWasPaused;
      if (!_paused) {
        final wasSideChange = phase == Phase.sideChange;
        _restorePhase();
        if (wasSideChange && phase == Phase.sideChange) _sayGetSwitched(remainingMs!);
      }
      frozen = _paused;
    }
    _changed();
  }

  /// Puts the gentler exercise in place of the current (or upcoming) one.
  void replace() {
    final inRest = phase == Phase.rest || phase == Phase.ready;
    final target = inRest ? nextIndex : index;
    final it = target < items.length ? items[target] : null;
    if (resumeNeeded || finished || it == null || it.replacement == null) return;
    swaps[target] = it.replacement!.id;
    items[target] = it.replacement!;
    infoOpen = false;
    _stopFrames();
    frameIndex = 0;
    _shutUp();
    if (inRest) {
      _paused = _infoWasPaused;
      if (!_paused) {
        _restorePhase();
      } else {
        final up = items[target];
        restNext = '${_t('next')}: ${up.name} · ${_valueDisplay(up, up.perSide)}';
        restName = up.name;
        restDose = _valueDisplay(up, up.perSide);
        _checkpoint();
      }
      frozen = _paused;
    } else {
      _paused = false;
      frozen = false;
      _startItem(index);
    }
    _changed();
  }

  void _restorePhase() {
    index = _savedIndex;
    _side = _savedSide;
    _restoring = true;
    if (phase == Phase.exercise) {
      _startItem(index, _side, remainingMs);
    } else if (phase == Phase.sideChange) {
      _beginSideChange(remainingMs);
    } else {
      final target = nextIndex;
      _doRest((remainingMs! / 1000).ceil(), target, phase != Phase.rest, () => _startItem(target), remainingMs);
    }
    _restoring = false;
    _checkpoint();
  }

  /// "Continue" after the run was left.
  void resume() {
    if (_disposed || finished || !_visible || !resumeNeeded) return;
    _shutUp();
    resumeNeeded = false;
    _paused = false;
    frozen = false;
    final resumedPhase = phase;
    _restorePhase();
    if (phase == Phase.exercise) {
      final it = current!;
      if (it.unit != Unit.seconds || remainingMs! > 3000) _sayNow(_cue('go'));
      if (it.unit != Unit.seconds || remainingMs! > 7000) _startNarr(it);
    } else if (phase == Phase.sideChange && resumedPhase == Phase.sideChange) {
      _sayGetSwitched(remainingMs!);
    } else if (!finished && remainingMs! > 3000) {
      _sayNow(phase == Phase.rest ? _cue('rest') : _t('get_ready'));
    }
    _requestWake();
    _changed();
  }

  /// "Start over" after the run was left.
  void restart() {
    if (_disposed || finished || !resumeNeeded) return;
    host.clearCheckpoint();
    items
      ..clear()
      ..addAll(_original);
    index = 0;
    _side = 1;
    level = _startLevel;
    phase = Phase.ready;
    remainingMs = 3000;
    sideDurationMs = null;
    nextIndex = 0;
    nextSide = 1;
    swaps = {};
    eventId = newEventId(_random);
    startedAt = _nowMs();
    _paused = false;
    resumeNeeded = false;
    frozen = false;
    _doRest(3, 0, true, () => _startItem(0));
    _requestWake();
    _changed();
  }

  /// Leaves the workout; an unfinished run is kept for "Continue".
  @override
  void dispose() {
    if (!finished) {
      _freezeClock();
      _checkpoint();
    }
    _disposed = true;
    _clearTicker();
    _stopFrames();
    _clearNarr();
    _clearReaction();
    _shutUp();
    _releaseWake();
    super.dispose();
  }
}
