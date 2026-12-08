/// Builds a day's session exactly as the server does (internal/content:
/// WorkoutRounds, ScaleValue, assignRestsAndEst, LightDays). The tests compare
/// the result with sessions the server built, for every ready program.
library;

import 'models.dart';

const totalDays = 30;
const mainRounds = 2;
const roundsMin = 1;
const roundsMax = 10;
const restMax = 40;
const mainRestMin = 5;
const levelMin = -3;
const levelMax = 3;

/// The shortest pause a part of the workout may have: the main part always
/// leaves time to get into position.
int restMin(String slot) => slot == Slot.main ? mainRestMin : 0;

/// The fixed countdown between the two sides of a timed exercise.
const sideChangeSeconds = 5;

/// Applies the difficulty level: ten percent per step. Breaths never scale.
int scaleValue(String unit, int value, int level) {
  if (level == 0 || unit == Unit.breaths) return value;
  var out = (value * (10 + level) + 5) ~/ 10;
  if (unit == Unit.reps && out < 1) out = 1;
  if (unit == Unit.seconds && out < 5) out = 5;
  return out;
}

/// The planned lighter days of a ready program's cycle.
const _recoveryDays = {4, 7, 11, 14, 18, 21, 25, 28};

bool isRecoveryDay(int day) => _recoveryDays.contains(clampDay(day));

int clampRounds(int n) => n.clamp(roundsMin, roundsMax);

int clampDay(int day) => day.clamp(1, totalDays);

int _restBefore(String slot, Rests r) => switch (slot) {
  Slot.warmup => r.warmup.clamp(0, restMax),
  Slot.cooldown => r.cooldown.clamp(0, restMax),
  _ => r.main.clamp(mainRestMin, restMax),
};

/// One warm-up, the main part [rounds] times, one cool-down. The level scales
/// the main part only; the pause after an item is the one of the phase it
/// leads into.
Workout buildWorkout(
  Program program,
  Map<String, ExerciseDef> library, {
  required int day,
  int level = 0,
  int rounds = mainRounds,
  Rests rests = const Rests(),
}) {
  rounds = clampRounds(rounds);
  day = clampDay(day);
  final items = <WorkoutItem>[];
  void emit(ProgramItem it, String slot, int round) {
    // The library decides how a built-in exercise is measured.
    final def = library[it.id];
    final unit = def?.unit ?? it.unit;
    var value = it.value;
    if (slot == Slot.main && !program.fixedDifficulty) {
      value = scaleValue(unit, value, level);
    }
    items.add(
      WorkoutItem(
        exerciseId: it.id,
        unit: unit,
        value: value,
        slot: slot,
        perSide: def?.perSide ?? it.perSide,
        round: round,
        repSeconds: it.repSeconds,
      ),
    );
  }

  for (final it in program.warmupFor(day - 1)) {
    emit(it, Slot.warmup, 1);
  }
  for (var round = 1; round <= rounds; round++) {
    for (final it in program.days[day - 1].items) {
      emit(it, Slot.main, round);
    }
  }
  for (final it in program.cooldownFor(day - 1)) {
    emit(it, Slot.cooldown, 1);
  }

  var est = 0;
  for (var i = 0; i < items.length; i++) {
    final it = items[i];
    it.rest = i < items.length - 1 ? _restBefore(items[i + 1].slot, rests) : 0;
    var work = it.value;
    if (it.unit == Unit.reps) {
      work *= it.repSeconds > 0 ? it.repSeconds.clamp(1, 30) : 3;
    } else if (it.unit == Unit.breaths) {
      work *= 4;
    }
    if (it.perSide) {
      work *= 2;
      if (it.unit == Unit.seconds) work += sideChangeSeconds;
    }
    est += work + it.rest;
  }
  return Workout(
    day: day,
    items: items,
    estSec: est,
    fixedDifficulty: program.fixedDifficulty,
    selfManagedSides: program.selfManagedSides,
  );
}

/// Seconds as whole minutes, rounded up, never less than one.
int minutes(int sec) {
  final m = (sec + 59) ~/ 60;
  return m < 1 ? 1 : m;
}

/// The noticeably easier days of a cycle (1-based), found from what each day
/// takes: the shortest of the five days around it and at least 12% shorter
/// than their median.
Set<int> lightDays(List<int> est) {
  final light = <int>{};
  for (var i = 2; i + 2 < est.length; i++) {
    final week = est.sublist(i - 2, i + 3)..sort();
    if (est[i] > week[0]) continue;
    if (est[i] <= week[2] * 0.88) light.add(i + 1);
  }
  return light;
}
