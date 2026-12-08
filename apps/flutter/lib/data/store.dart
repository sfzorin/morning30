/// What the phone keeps: settings, the days with a workout, a receipt for
/// every finished workout and the user's selected programs. Everything works
/// without a network; receipts are what a later sign-in sends to the server.
///
/// For sync (`lib/sync/`), the store notes when each part of the account the
/// user can change ([SyncUnit]) last changed, and which receipts and
/// self-tests the server has not had yet.
///
/// The program the user runs now lives in the settings (the "active slot":
/// its JSON, cycle position, difficulty, rounds and pauses). Every selected
/// program also has a row of its own; switching saves the slot into its row
/// and loads the next row into the slot — the server's arrangement
/// (internal/db/selected.go), so the two can be synchronised later.
library;

import 'package:sqlite3/sqlite3.dart';

import 'progress.dart';

/// The parts of the account that sync on their own: whichever was changed
/// later, on the phone or on the site, wins.
abstract final class SyncUnit {
  static const name = 'name';
  static const lang = 'lang';
  static const voice = 'voice';
  static const profile = 'profile';
  static const programs = 'programs';
  static const all = [name, lang, voice, profile, programs];

  /// The unit each setting belongs to.
  static const of = {
    'name': name,
    'lang': lang,
    'voice_mode': voice,
    'figure': profile,
    'birth_year': profile,
    'birth_month': profile,
    'height': profile,
    'weight': profile,
    'concerns': profile,
    'profile': profile,
    'program_json': programs,
    'current_selected': programs,
    'level': programs,
    'rounds': programs,
    'rest_warmup': programs,
    'rest_main': programs,
    'rest_cooldown': programs,
  };
}

/// One of the user's selected programs.
class SelectedRow {
  const SelectedRow({
    required this.id,
    required this.source,
    required this.name,
    required this.program,
    required this.position,
    required this.level,
    required this.rounds,
    this.restWarmup,
    this.restMain,
    this.restCooldown,
    this.server = false,
  });

  final int id;

  /// The row has the server's id: it came from the account.
  final bool server;

  /// The catalog key it came from; empty for a program of the user's own.
  final String source;
  final String name;

  /// The program's JSON, with the user's edits.
  final String program;

  /// Completed sessions of its own cycle.
  final int position;
  final int level;
  final int rounds;

  /// Its own pauses; null until it has been the current program once.
  final int? restWarmup;
  final int? restMain;
  final int? restCooldown;
}

/// One stored self-test. A negative result means the exercise was skipped.
/// A weight the person entered and the day they entered it (YYYY-MM-DD).
class WeightEntry {
  const WeightEntry(this.on, this.kg);

  final String on;
  final int kg;
}

class FitnessTestRow {
  const FitnessTestRow({
    required this.id,
    required this.pushUps,
    required this.squats,
    required this.plankSec,
    required this.pullUps,
    required this.score,
    required this.weightPoints,
    required this.takenAt,
    this.clientId = '',
  });

  final int id;

  /// The test's id everywhere: the phone's own, or "s…" for one taken on
  /// the site.
  final String clientId;
  final int pushUps;
  final int squats;
  final int plankSec;
  final int pullUps;

  /// The index of the four exercises; -1 while it cannot be worked out.
  final int score;

  /// What the weight took off the index on the day of the test.
  final int weightPoints;

  /// UTC, RFC 3339.
  final String takenAt;
}

/// A finished workout. The position is the one the workout started at, so the
/// same receipt can never move the cycle twice.
class Completion {
  const Completion({
    required this.eventId,
    required this.day,
    required this.position,
    required this.completedAt,
    required this.completedOn,
  });

  final String eventId;
  final int day;
  final int position;

  /// The moment of finishing, UTC, RFC 3339.
  final String completedAt;

  /// The user's calendar date of finishing, YYYY-MM-DD.
  final String completedOn;
}

class Store {
  Store._(this._db) {
    _migrate();
  }

  factory Store.open(String path) => Store._(sqlite3.open(path));
  factory Store.memory() => Store._(sqlite3.openInMemory());

  final Database _db;

  void _migrate() {
    final version = _db.select('PRAGMA user_version').first.values.first as int;
    if (version < 1) {
      _db.execute('''
        CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
        CREATE TABLE activity (done_on TEXT PRIMARY KEY);
        CREATE TABLE completions (
          event_id TEXT PRIMARY KEY,
          day INTEGER NOT NULL,
          position INTEGER NOT NULL,
          completed_at TEXT NOT NULL,
          completed_on TEXT NOT NULL,
          sent INTEGER NOT NULL DEFAULT 0
        );
        PRAGMA user_version = 1;
      ''');
    }
    if (version < 2) {
      _db.execute('''
        CREATE TABLE selected_programs (
          id INTEGER PRIMARY KEY AUTOINCREMENT,
          source TEXT NOT NULL DEFAULT '',
          name TEXT NOT NULL,
          program_json TEXT NOT NULL,
          position INTEGER NOT NULL DEFAULT 0,
          added_at TEXT NOT NULL,
          level INTEGER NOT NULL DEFAULT 0,
          rounds INTEGER NOT NULL DEFAULT 2,
          rest_warmup INTEGER,
          rest_main INTEGER,
          rest_cooldown INTEGER
        );
        DELETE FROM settings WHERE key = 'program';
        PRAGMA user_version = 2;
      ''');
    }
    if (version < 3) {
      _db.execute('''
        CREATE TABLE fitness_tests (
          id INTEGER PRIMARY KEY AUTOINCREMENT,
          push_ups INTEGER NOT NULL,
          squats INTEGER NOT NULL,
          plank_sec INTEGER NOT NULL,
          pull_ups INTEGER NOT NULL,
          score INTEGER NOT NULL,
          weight_points INTEGER NOT NULL DEFAULT 0,
          taken_at TEXT NOT NULL
        );
        PRAGMA user_version = 3;
      ''');
    }
    if (version < 4) {
      _db.execute('''
        ALTER TABLE fitness_tests ADD COLUMN client_id TEXT NOT NULL DEFAULT '';
        ALTER TABLE fitness_tests ADD COLUMN sent INTEGER NOT NULL DEFAULT 0;
        UPDATE fitness_tests SET client_id = lower(hex(randomblob(16)));
        ALTER TABLE selected_programs ADD COLUMN server INTEGER NOT NULL DEFAULT 0;
        PRAGMA user_version = 4;
      ''');
    }
    if (version < 5) {
      _db.execute('''
        CREATE TABLE weight_log (
          measured_on TEXT PRIMARY KEY,
          kg INTEGER NOT NULL,
          sent INTEGER NOT NULL DEFAULT 0
        );
        PRAGMA user_version = 5;
      ''');
    }
  }

  T _atomically<T>(T Function() change) {
    _db.execute('BEGIN IMMEDIATE');
    try {
      final result = change();
      _db.execute('COMMIT');
      return result;
    } catch (_) {
      _db.execute('ROLLBACK');
      rethrow;
    }
  }

  String? text(String key) {
    final rows = _db.select('SELECT value FROM settings WHERE key = ?', [key]);
    return rows.isEmpty ? null : rows.first['value'] as String;
  }

  int number(String key, int fallback) => int.tryParse(text(key) ?? '') ?? fallback;

  void put(String key, Object value) {
    if (text(key) == '$value') return;
    _set(key, value);
    _touched(key);
  }

  void _set(String key, Object value) => _db.execute(
    'INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value',
    [key, '$value'],
  );

  void remove(String key) {
    if (text(key) == null) return;
    _db.execute('DELETE FROM settings WHERE key = ?', [key]);
    _touched(key);
  }

  // ---- what sync needs to know ----------------------------------------------

  /// Called after every change sync should carry; the sync engine listens.
  void Function()? onChange;

  /// Counts changes, so sync can tell whether anything changed while it was
  /// talking to the server.
  int get generation => _generation;
  int _generation = 0;

  /// Set while the account from the server is written in: that is not a
  /// change of the user's.
  bool _quiet = false;

  void _touched(String key) {
    final unit = SyncUnit.of[key];
    if (unit != null) _mark(unit);
  }

  void _mark(String unit) {
    if (_quiet) return;
    _set('dirty_$unit', DateTime.now().millisecondsSinceEpoch);
    _changedNow();
  }

  void _changedNow() {
    if (_quiet) return;
    _generation++;
    onChange?.call();
  }

  /// The units changed since they last reached the server, with the moment
  /// of their last change (Unix milliseconds).
  Map<String, int> dirtyUnits() => {for (final unit in SyncUnit.all) unit: ?int.tryParse(text('dirty_$unit') ?? '')};

  /// Marks changed every unit the phone holds something for, at their own
  /// moments when they have one: the whole phone goes into a new account. A
  /// unit the phone never set stays out, so it cannot blank what the account
  /// already has, such as the name given when signing up on the site.
  void markHeldDirty() {
    final now = DateTime.now().millisecondsSinceEpoch;
    for (final unit in SyncUnit.all) {
      if (text('dirty_$unit') == null && _holds(unit)) _set('dirty_$unit', now);
    }
  }

  bool _holds(String unit) =>
      (unit == SyncUnit.programs && programRows().isNotEmpty) ||
      SyncUnit.of.entries.any((e) => e.value == unit && (text(e.key) ?? '').isNotEmpty);

  /// The moment the user started over, while the server does not know it.
  int get resetAt => number('reset_at', 0);

  /// Forgets what reached the server: units still at the moment that was
  /// sent, the reset, receipts and tests.
  void markSent({
    required Map<String, int> units,
    required int resetAt,
    required Iterable<String> completions,
    required Iterable<String> tests,
    Iterable<WeightEntry> weights = const [],
  }) => _atomically(() {
    units.forEach(
      (unit, at) => _db.execute("DELETE FROM settings WHERE key = ? AND value = ?", ['dirty_$unit', '$at']),
    );
    if (resetAt != 0) _db.execute("DELETE FROM settings WHERE key = 'reset_at' AND value = ?", ['$resetAt']);
    for (final id in completions) {
      _db.execute('UPDATE completions SET sent = 1 WHERE event_id = ?', [id]);
    }
    for (final id in tests) {
      _db.execute('UPDATE fitness_tests SET sent = 1 WHERE client_id = ?', [id]);
    }
    // A weight changed again since it was sent stays to be sent.
    for (final w in weights) {
      _db.execute('UPDATE weight_log SET sent = 1 WHERE measured_on = ? AND kg = ?', [w.on, w.kg]);
    }
  });

  /// Receipts the server has not had.
  List<Completion> unsentCompletions() => [
    for (final r in _db.select('SELECT * FROM completions WHERE sent = 0 ORDER BY completed_at'))
      Completion(
        eventId: r['event_id'] as String,
        day: r['day'] as int,
        position: r['position'] as int,
        completedAt: r['completed_at'] as String,
        completedOn: r['completed_on'] as String,
      ),
  ];

  /// Self-tests the server has not had.
  List<FitnessTestRow> unsentTests() => [
    for (final r in _db.select('SELECT * FROM fitness_tests WHERE sent = 0 ORDER BY id')) _test(r),
  ];

  /// The selected programs as stored, without the slot laid over the
  /// current one.
  List<SelectedRow> programRows() => [
    for (final r in _db.select('SELECT * FROM selected_programs ORDER BY id')) _row(r),
  ];

  /// Writes in the account as the server has it. Receipts stay: the server
  /// has had them all. [position] moves only when [slotPosition] is given.
  void applyAccount({
    required String name,
    required String? lang,
    required String voiceMode,
    required String figure,
    required Map<String, int>? profile,
    required String concerns,
    required List<SelectedRow> rows,
    required int current,
    required String program,
    required int slotPosition,
    required int level,
    required int rounds,
    required int restWarmup,
    required int restMain,
    required int restCooldown,
    required Set<String> activity,
    required List<FitnessTestRow> tests,
    List<WeightEntry> weights = const [],
  }) {
    _quiet = true;
    try {
      _atomically(() {
        _set('name', name);
        if (lang != null) _set('lang', lang);
        _set('voice_mode', voiceMode);
        _set('figure', figure);
        for (final key in const ['birth_year', 'birth_month', 'height', 'weight']) {
          if (profile == null) {
            _db.execute('DELETE FROM settings WHERE key = ?', [key]);
          } else {
            _set(key, profile[key] ?? 0);
          }
        }
        if (profile == null) {
          _db.execute("DELETE FROM settings WHERE key IN ('profile', 'concerns')");
        } else {
          _set('profile', '1');
          _set('concerns', concerns);
        }

        // A different program in the slot ends the interrupted workout.
        if (current != currentSelected || (current == 0 && program != activeProgram)) {
          _set('program_epoch', programEpoch + 1);
        }
        _db.execute('DELETE FROM selected_programs');
        for (final r in rows) {
          _db.execute(
            'INSERT INTO selected_programs (id, source, name, program_json, position, added_at, level, rounds, '
            'rest_warmup, rest_main, rest_cooldown, server) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)',
            [
              r.id,
              r.source,
              r.name,
              r.program,
              r.position,
              DateTime.now().toUtc().toIso8601String(),
              r.level,
              r.rounds,
              r.restWarmup,
              r.restMain,
              r.restCooldown,
            ],
          );
        }
        if (program.isEmpty) {
          _db.execute("DELETE FROM settings WHERE key = 'program_json'");
        } else {
          _set('program_json', program);
        }
        _set('current_selected', current);
        _set('position', slotPosition);
        _set('level', level);
        _set('rounds', rounds);
        _set('rest_warmup', restWarmup);
        _set('rest_main', restMain);
        _set('rest_cooldown', restCooldown);

        _db.execute('DELETE FROM activity');
        for (final day in activity) {
          _db.execute('INSERT INTO activity (done_on) VALUES (?)', [day]);
        }
        _db.execute('DELETE FROM fitness_tests');
        for (final t in tests) {
          _db.execute(
            'INSERT INTO fitness_tests (push_ups, squats, plank_sec, pull_ups, score, weight_points, taken_at, '
            'client_id, sent) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1)',
            [t.pushUps, t.squats, t.plankSec, t.pullUps, t.score, t.weightPoints, t.takenAt, t.clientId],
          );
        }
        _db.execute('DELETE FROM weight_log');
        for (final w in weights) {
          _db.execute('INSERT OR REPLACE INTO weight_log (measured_on, kg, sent) VALUES (?, ?, 1)', [w.on, w.kg]);
        }
      });
    } finally {
      _quiet = false;
    }
  }

  /// Forgets everything: the user signed out or deleted the account.
  void wipe() => _atomically(() {
    for (final table in const [
      'settings',
      'activity',
      'completions',
      'selected_programs',
      'fitness_tests',
      'weight_log',
    ]) {
      _db.execute('DELETE FROM $table');
    }
    _db.execute("DELETE FROM sqlite_sequence");
  });

  /// How many sessions of the cycle are behind.
  int get position => number('position', 0);

  /// Every day with a workout, as YYYY-MM-DD.
  Set<String> activity() => {for (final row in _db.select('SELECT done_on FROM activity')) row['done_on'] as String};

  /// Records a finished workout: its receipt, its day in the calendar and the
  /// move through the cycle, all or nothing. A repeated receipt changes nothing.
  void complete(Completion c) => _atomically(() {
    _db.execute(
      'INSERT INTO completions (event_id, day, position, completed_at, completed_on) VALUES (?, ?, ?, ?, ?) '
      'ON CONFLICT(event_id) DO NOTHING',
      [c.eventId, c.day, c.position, c.completedAt, c.completedOn],
    );
    if (_db.updatedRows > 0) {
      _db.execute('INSERT INTO activity (done_on) VALUES (?) ON CONFLICT(done_on) DO NOTHING', [c.completedOn]);
      // Only from where the workout started: a second workout begun at the
      // same position does not move the cycle again.
      if (position == c.position) put('position', positionAfter(c.position, c.day));
      _changedNow();
    }
  });

  // ---- selected programs --------------------------------------------------

  /// The row of the program in the active slot; 0 while the user runs the
  /// plain morning workout, which has no row.
  int get currentSelected => number('current_selected', 0);

  /// The current program's JSON; empty for the plain morning workout.
  String get activeProgram => text('program_json') ?? '';

  /// Counts program switches: a workout interrupted before a switch is never
  /// offered again, even after switching back.
  int get programEpoch => number('program_epoch', 0);

  SelectedRow _row(Row r) => SelectedRow(
    id: r['id'] as int,
    source: r['source'] as String,
    name: r['name'] as String,
    program: r['program_json'] as String,
    position: r['position'] as int,
    level: r['level'] as int,
    rounds: r['rounds'] as int,
    restWarmup: r['rest_warmup'] as int?,
    restMain: r['rest_main'] as int?,
    restCooldown: r['rest_cooldown'] as int?,
    server: r['server'] == 1,
  );

  /// The selected programs in the order they were added. The current one
  /// shows the slot's program and position.
  List<SelectedRow> selectedPrograms() {
    final current = currentSelected;
    return [
      for (final r in _db.select('SELECT * FROM selected_programs ORDER BY id'))
        if (r['id'] == current)
          SelectedRow(
            id: current,
            source: r['source'] as String,
            name: r['name'] as String,
            program: activeProgram.isEmpty ? r['program_json'] as String : activeProgram,
            position: position,
            level: r['level'] as int,
            rounds: r['rounds'] as int,
            restWarmup: r['rest_warmup'] as int?,
            restMain: r['rest_main'] as int?,
            restCooldown: r['rest_cooldown'] as int?,
            server: r['server'] == 1,
          )
        else
          _row(r),
    ];
  }

  SelectedRow? _selected(int id) {
    final rows = _db.select('SELECT * FROM selected_programs WHERE id = ?', [id]);
    return rows.isEmpty ? null : _row(rows.first);
  }

  /// Adds a program to the selected ones, at the start of its cycle.
  int addSelected({required String source, required String name, required String program}) {
    _db.execute(
      'INSERT INTO selected_programs (source, name, program_json, position, added_at) VALUES (?, ?, ?, 0, ?)',
      [source, name, program, DateTime.now().toUtc().toIso8601String()],
    );
    final id = _db.lastInsertRowId;
    _mark(SyncUnit.programs);
    return id;
  }

  /// Gives the program in the slot a row and makes it current, keeping its
  /// cycle day and settings. Does nothing when the slot already has a row.
  int adoptActive({required String source, required String name, required String program}) => _atomically(() {
    if (currentSelected != 0) return currentSelected;
    _db.execute(
      'INSERT INTO selected_programs (source, name, program_json, position, added_at, level, rounds, '
      'rest_warmup, rest_main, rest_cooldown) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)',
      [
        source,
        name,
        program,
        position,
        DateTime.now().toUtc().toIso8601String(),
        number('level', 0),
        number('rounds', 2),
        number('rest_warmup', 10),
        number('rest_main', 20),
        number('rest_cooldown', 10),
      ],
    );
    final id = _db.lastInsertRowId;
    put('program_json', program);
    put('current_selected', id);
    return id;
  });

  void _saveSlot(int id) => _db.execute(
    'UPDATE selected_programs SET program_json = ?, position = ?, level = ?, rounds = ?, '
    'rest_warmup = ?, rest_main = ?, rest_cooldown = ? WHERE id = ?',
    [
      activeProgram,
      position,
      number('level', 0),
      number('rounds', 2),
      number('rest_warmup', 10),
      number('rest_main', 20),
      number('rest_cooldown', 10),
      id,
    ],
  );

  /// Saves the slot into its row and loads another selected program into it,
  /// with that program's own cycle day and settings. False when [id] is not
  /// a selected program.
  bool switchSelected(int id) => _atomically(() {
    final target = _selected(id);
    if (target == null) return false;
    final current = currentSelected;
    if (current == id) return true;
    if (current != 0) _saveSlot(current);
    put('program_json', target.program);
    put('position', target.position);
    put('current_selected', id);
    put('program_epoch', programEpoch + 1);
    put('level', target.level);
    put('rounds', target.rounds);
    // Pauses it never stored keep the current ones.
    if (target.restWarmup != null) put('rest_warmup', target.restWarmup!);
    if (target.restMain != null) put('rest_main', target.restMain!);
    if (target.restCooldown != null) put('rest_cooldown', target.restCooldown!);
    return true;
  });

  /// Returns the slot to the plain morning workout at day 1, saving the
  /// slot's program into its row first.
  void clearActive() => _atomically(() {
    final current = currentSelected;
    if (current != 0) _saveSlot(current);
    remove('program_json');
    put('position', 0);
    put('current_selected', 0);
    put('program_epoch', programEpoch + 1);
    put('level', 0);
    put('rounds', 2);
  });

  /// Stores a changed current program in the slot and in its row.
  void saveActive({required String name, required String program}) => _atomically(() {
    put('program_json', program);
    final current = currentSelected;
    if (current != 0) {
      _db.execute('UPDATE selected_programs SET name = ?, program_json = ? WHERE id = ?', [name, program, current]);
      _mark(SyncUnit.programs);
    }
  });

  /// Removes a selected program that is not the current one.
  void deleteSelected(int id) {
    if (currentSelected == id) throw StateError('the current program cannot be removed');
    _db.execute('DELETE FROM selected_programs WHERE id = ?', [id]);
    _mark(SyncUnit.programs);
  }

  // ---- the self-test --------------------------------------------------------

  /// Keeps the day's weight; a second one the same day replaces it.
  void logWeight(WeightEntry w) {
    _db.execute(
      'INSERT INTO weight_log (measured_on, kg) VALUES (?, ?) '
      'ON CONFLICT (measured_on) DO UPDATE SET kg = excluded.kg, sent = 0',
      [w.on, w.kg],
    );
    _changedNow();
  }

  /// Every weight entered, oldest first.
  List<WeightEntry> weightLog() => [
    for (final r in _db.select('SELECT measured_on, kg FROM weight_log ORDER BY measured_on'))
      WeightEntry(r['measured_on'] as String, r['kg'] as int),
  ];

  /// Weights the server has not had.
  List<WeightEntry> unsentWeights() => [
    for (final r in _db.select('SELECT measured_on, kg FROM weight_log WHERE sent = 0 ORDER BY measured_on'))
      WeightEntry(r['measured_on'] as String, r['kg'] as int),
  ];

  /// Every test, oldest first.
  List<FitnessTestRow> fitnessHistory() => [
    for (final r in _db.select('SELECT * FROM fitness_tests ORDER BY id')) _test(r),
  ];

  void addFitnessTest(FitnessTestRow t) {
    _db.execute(
      'INSERT INTO fitness_tests (push_ups, squats, plank_sec, pull_ups, score, weight_points, taken_at, client_id) '
      'VALUES (?, ?, ?, ?, ?, ?, ?, lower(hex(randomblob(16))))',
      [t.pushUps, t.squats, t.plankSec, t.pullUps, t.score, t.weightPoints, t.takenAt],
    );
    _changedNow();
  }

  FitnessTestRow _test(Row r) => FitnessTestRow(
    id: r['id'] as int,
    pushUps: r['push_ups'] as int,
    squats: r['squats'] as int,
    plankSec: r['plank_sec'] as int,
    pullUps: r['pull_ups'] as int,
    score: r['score'] as int,
    weightPoints: r['weight_points'] as int,
    takenAt: r['taken_at'] as String,
    clientId: r['client_id'] as String,
  );

  /// The latest test and the most recent earlier one with all four results,
  /// newest first: what the result screen compares.
  List<FitnessTestRow> fitnessSummary() => [
    for (final r in _db.select(
      'SELECT * FROM fitness_tests WHERE id = (SELECT max(id) FROM fitness_tests) '
      'OR min(push_ups, squats, plank_sec, pull_ups) >= 0 ORDER BY id DESC LIMIT 2',
    ))
      _test(r),
  ];

  /// When day 30 of the cycle that ends at [position] was finished: the
  /// latest completion of day 30 started inside that cycle. Null when the
  /// cycle ended another way.
  DateTime? cycleFinishedAt(int position) {
    final rows = _db.select(
      'SELECT completed_at FROM completions WHERE day = 30 AND position BETWEEN ? AND ? '
      'ORDER BY rowid DESC LIMIT 1',
      [position - 30, position - 1],
    );
    return rows.isEmpty ? null : DateTime.tryParse(rows.first['completed_at'] as String);
  }

  /// Gives a test taken before the year of birth was known its score and
  /// the weight's points of the day it is scored; a scored test keeps its own.
  void setPendingFitnessScore(int id, int score, int weightPoints) => _db.execute(
    'UPDATE fitness_tests SET score = ?, weight_points = ? WHERE id = ? AND score < 0',
    [score, weightPoints, id],
  );

  /// Starts every program from day 1 and forgets the days with a workout.
  /// Receipts not yet sent go too, so a later sign-in does not move the
  /// cycle on again; the self-tests and the profile stay.
  void resetProgress() => _atomically(() {
    _db.execute('DELETE FROM activity');
    _db.execute('DELETE FROM completions WHERE sent = 0');
    _db.execute('UPDATE selected_programs SET position = 0');
    put('position', 0);
    remove('checkpoint');
    _set('reset_at', DateTime.now().millisecondsSinceEpoch);
    _changedNow();
  });

  void close() => _db.close();
}
