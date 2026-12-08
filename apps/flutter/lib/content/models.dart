/// The program and workout shapes the server defines in internal/content.
/// Programs arrive as the server's canonical JSON, so nothing here repairs
/// old or partial files.
library;

/// How an exercise is measured.
abstract final class Unit {
  static const reps = 'reps';
  static const seconds = 'seconds';
  static const breaths = 'breaths';
}

/// The part of a session an exercise belongs to.
abstract final class Slot {
  static const warmup = 'warmup';
  static const main = 'main';
  static const cooldown = 'cooldown';
}

/// One prescribed exercise with its dose.
class ProgramItem {
  const ProgramItem({
    required this.id,
    required this.unit,
    required this.value,
    required this.perSide,
    this.repSeconds = 0,
  });

  factory ProgramItem.fromJson(Map<String, dynamic> j) => ProgramItem(
    id: j['id'] as String,
    unit: j['unit'] as String,
    value: j['value'] as int,
    perSide: j['perSide'] as bool? ?? false,
    repSeconds: j['repSeconds'] as int? ?? 0,
  );

  final String id;
  final String unit;
  final int value;
  final bool perSide;
  final int repSeconds;
}

/// One of the 30 days: its main sequence, and its own warm-up or cool-down
/// when the day replaces the shared one.
class ProgramDay {
  const ProgramDay({required this.items, this.warmup, this.cooldown});

  factory ProgramDay.fromJson(Map<String, dynamic> j) => ProgramDay(
    items: _items(j['items']),
    warmup: j['warmup'] == null ? null : _items(j['warmup']),
    cooldown: j['cooldown'] == null ? null : _items(j['cooldown']),
  );

  final List<ProgramItem> items;
  final List<ProgramItem>? warmup;
  final List<ProgramItem>? cooldown;
}

/// A 30-day program.
class Program {
  const Program({
    required this.name,
    required this.warmup,
    required this.days,
    required this.cooldown,
    this.fixedDifficulty = false,
    this.selfManagedSides = false,
  });

  factory Program.fromJson(Map<String, dynamic> j) => Program(
    name: j['name'] as String? ?? '',
    warmup: _items(j['warmup']),
    days: [for (final d in j['days'] as List) ProgramDay.fromJson(d as Map<String, dynamic>)],
    cooldown: _items(j['cooldown']),
    fixedDifficulty: j['fixedDifficulty'] as bool? ?? false,
    selfManagedSides: j['selfManagedSides'] as bool? ?? false,
  );

  final String name;
  final List<ProgramItem> warmup;
  final List<ProgramDay> days;
  final List<ProgramItem> cooldown;
  final bool fixedDifficulty;
  final bool selfManagedSides;

  /// The warm-up of a zero-based day: its own when it has one.
  List<ProgramItem> warmupFor(int index) {
    final own = days[index].warmup;
    return own != null && own.isNotEmpty ? own : warmup;
  }

  /// The cool-down of a zero-based day: its own when it has one.
  List<ProgramItem> cooldownFor(int index) {
    final own = days[index].cooldown;
    return own != null && own.isNotEmpty ? own : cooldown;
  }

  /// Whether any exercise of the program satisfies [test].
  bool uses(Map<String, ExerciseDef> library, bool Function(ExerciseDef) test) {
    bool any(List<ProgramItem> items) => items.any((it) => library[it.id] != null && test(library[it.id]!));
    if (any(warmup) || any(cooldown)) return true;
    for (var i = 0; i < days.length; i++) {
      if (any(days[i].items) || any(warmupFor(i)) || any(cooldownFor(i))) return true;
    }
    return false;
  }
}

List<ProgramItem> _items(Object? list) => [
  for (final it in list as List? ?? const []) ProgramItem.fromJson(it as Map<String, dynamic>),
];

/// The pictures of one figure of an exercise, as file names in the art folder.
class ArtFile {
  const ArtFile({required this.still, this.strip = '', this.frames = 0, this.kind = ''});

  factory ArtFile.fromJson(Map<String, dynamic> j) => ArtFile(
    still: j['still'] as String,
    strip: j['strip'] as String? ?? '',
    frames: j['frames'] as int? ?? 0,
    kind: j['kind'] as String? ?? '',
  );

  final String still;
  final String strip;
  final int frames;
  final String kind;
}

/// Unpredictable "left" / "right" signals during continuous timed work.
class Reaction {
  const Reaction({required this.directions, this.startSeconds, this.endSeconds});

  static Reaction? fromJson(Map<String, dynamic>? j) {
    if (j == null) return null;
    final cadence = j['cadence'] as Map<String, dynamic>?;
    return Reaction(
      directions: (j['directions'] as List).cast<String>(),
      startSeconds: cadence?['startSeconds'] as int?,
      endSeconds: cadence?['endSeconds'] as int?,
    );
  }

  final List<String> directions;

  /// The signals speed up from one every [startSeconds] to one every
  /// [endSeconds]; without them the interval is random.
  final int? startSeconds;
  final int? endSeconds;

  bool get hasCadence => startSeconds != null && endSeconds != null;
}

/// A library exercise: how it is measured and where it belongs.
class ExerciseDef {
  const ExerciseDef({
    required this.id,
    required this.slot,
    required this.unit,
    required this.perSide,
    this.difficulty = 0,
    this.group = '',
    this.replacement = '',
    this.jumps = false,
    this.equipment = false,
    this.reaction,
    this.art = const {},
  });

  factory ExerciseDef.fromJson(Map<String, dynamic> j) => ExerciseDef(
    id: j['id'] as String,
    slot: j['slot'] as String,
    unit: j['unit'] as String,
    perSide: j['perSide'] as bool? ?? false,
    difficulty: j['difficulty'] as int? ?? 0,
    group: j['group'] as String? ?? '',
    replacement: j['replacement'] as String? ?? '',
    jumps: j['jumps'] as bool? ?? false,
    equipment: j['equipment'] as bool? ?? false,
    reaction: Reaction.fromJson(j['reaction'] as Map<String, dynamic>?),
    art: {
      for (final e in (j['art'] as Map<String, dynamic>? ?? const {}).entries)
        e.key: ArtFile.fromJson(e.value as Map<String, dynamic>),
    },
  );

  final String id;
  final String slot;
  final String unit;
  final bool perSide;

  /// How hard it is next to the other exercises of its [group].
  final int difficulty;

  /// The section of the library it stands in: "core", "legs", "stretch"…
  final String group;

  /// The gentler exercise offered instead of this one; empty when none.
  final String replacement;

  /// Leaves the floor; needs something beyond a mat.
  final bool jumps;
  final bool equipment;
  final Reaction? reaction;

  /// Figure ("m", "f", "b", "g") to its pictures.
  final Map<String, ArtFile> art;
}

/// What an exercise says in one language: its name, the technique card and
/// the phrases spoken during the workout.
class ExerciseText {
  const ExerciseText({
    this.name = '',
    this.hint = '',
    this.warning = '',
    this.desc = '',
    this.howTo = const [],
    this.correct = const [],
    this.wrong = const [],
    this.breathing = '',
    this.safety = '',
    this.voiceStart = '',
    this.voiceMid = const [],
    this.voiceLast = '',
    this.voiceFinish = '',
  });

  factory ExerciseText.fromJson(Map<String, dynamic> j) {
    final voice = j['voice'] as Map<String, dynamic>? ?? const {};
    List<String> list(Object? v) => (v as List? ?? const []).cast<String>();
    return ExerciseText(
      name: j['name'] as String? ?? '',
      hint: j['hint'] as String? ?? '',
      warning: j['warning'] as String? ?? '',
      desc: j['desc'] as String? ?? '',
      howTo: list(j['howTo']),
      correct: list(j['correct']),
      wrong: list(j['wrong']),
      breathing: j['breathing'] as String? ?? '',
      safety: j['safety'] as String? ?? '',
      voiceStart: voice['start'] as String? ?? '',
      voiceMid: list(voice['mid']),
      voiceLast: voice['last'] as String? ?? '',
      voiceFinish: voice['finish'] as String? ?? '',
    );
  }

  final String name;
  final String hint;
  final String warning;
  final String desc;
  final List<String> howTo;
  final List<String> correct;
  final List<String> wrong;
  final String breathing;
  final String safety;
  final String voiceStart;
  final List<String> voiceMid;
  final String voiceLast;
  final String voiceFinish;
}

/// The dose a newly added exercise starts with.
int defaultValue(String unit) => switch (unit) {
  Unit.seconds => 30,
  Unit.breaths => 5,
  _ => 10,
};

/// The dose of an exercise that stands in for another measured differently:
/// two seconds for a repetition, never less than 6 reps or 15 seconds.
int convertValue(String from, String to, int value) {
  if (from == to) return value;
  if (from == Unit.seconds && to == Unit.reps) return value ~/ 2 < 6 ? 6 : value ~/ 2;
  if (from == Unit.reps && to == Unit.seconds) return value * 2 < 15 ? 15 : value * 2;
  if (to == Unit.breaths) return 5;
  return value;
}

/// The user's pause before each exercise of a phase, in seconds.
class Rests {
  const Rests({this.warmup = 10, this.main = 20, this.cooldown = 10});

  final int warmup;
  final int main;
  final int cooldown;
}

/// One step the player walks the user through.
class WorkoutItem {
  WorkoutItem({
    required this.exerciseId,
    required this.unit,
    required this.value,
    required this.slot,
    required this.perSide,
    required this.round,
    this.repSeconds = 0,
  });

  final String exerciseId;
  final String unit;
  final int value;
  final String slot;
  final bool perSide;
  final int round;
  final int repSeconds;

  /// Seconds of rest after this item; zero after the last one.
  int rest = 0;

  Map<String, dynamic> toJson() => {
    'id': exerciseId,
    'unit': unit,
    'value': value,
    'slot': slot,
    'perSide': perSide,
    'round': round,
    'rest': rest,
    if (repSeconds != 0) 'repSeconds': repSeconds,
  };
}

/// A full session for one day.
class Workout {
  const Workout({
    required this.day,
    required this.items,
    required this.estSec,
    required this.fixedDifficulty,
    required this.selfManagedSides,
  });

  final int day;
  final List<WorkoutItem> items;
  final int estSec;
  final bool fixedDifficulty;
  final bool selfManagedSides;

  /// How many times the main part runs.
  int get mainRounds {
    var rounds = 1;
    for (final it in items) {
      if (it.slot == Slot.main && it.round > rounds) rounds = it.round;
    }
    return rounds;
  }

  Map<String, dynamic> toJson() => {
    'day': day,
    'items': [for (final it in items) it.toJson()],
    'estSec': estSec,
    if (fixedDifficulty) 'fixedDifficulty': true,
    if (selfManagedSides) 'selfManagedSides': true,
  };
}
