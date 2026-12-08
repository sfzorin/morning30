/// The state every screen reads: who is training, in which language, on which
/// program and how far along.
library;

import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart' as crypto;
import 'package:flutter/foundation.dart';

import 'content/content.dart';
import 'content/edit.dart';
import 'content/editor.dart';
import 'content/fitness.dart';
import 'content/models.dart';
import 'content/workout.dart';
import 'data/progress.dart';
import 'data/store.dart';
import 'i18n/strings.dart';
import 'reminders.dart';
import 'sync/api.dart';
import 'sync/sign_in.dart';
import 'sync/sync.dart';
import 'workout/player_item.dart';

/// One of the user's selected programs as the screens show it.
class SelectedProgram {
  const SelectedProgram({
    required this.id,
    required this.source,
    required this.name,
    required this.day,
    required this.current,
    required this.edited,
  });

  final int id;

  /// The catalog key it came from; empty for a program of the user's own.
  final String source;
  final String name;

  /// The next day of its own cycle, 1..30.
  final int day;

  /// The program the user runs now.
  final bool current;

  /// Removing it would lose the user's work.
  final bool edited;
}

/// A ready program as the user would get it: their own copy with its day
/// and settings when starting it would bring that copy back.
class CoursePreview {
  const CoursePreview({
    required this.program,
    required this.day,
    required this.saved,
    required this.level,
    required this.rounds,
    required this.rests,
  });

  final Program program;
  final int day;

  /// It is among the selected programs.
  final bool saved;
  final int level;
  final int rounds;
  final Rests rests;

  Workout workout(Map<String, ExerciseDef> library, int day) =>
      buildWorkout(program, library, day: day, level: level, rounds: rounds, rests: rests);
}

/// A stored self-test as the screens show it.
/// One measurement and when it was taken.
class HistoryPoint {
  const HistoryPoint(this.at, this.value);

  final DateTime at;
  final int value;
}

/// Everything the person measured, oldest first.
class FitnessHistory {
  const FitnessHistory({required this.index, required this.results, required this.weight});

  final List<HistoryPoint> index;

  /// Push-ups, chair stands, plank seconds, pull-ups.
  final List<List<HistoryPoint>> results;
  final List<HistoryPoint> weight;
}

class FitnessScore {
  const FitnessScore({required this.results, this.index});

  final FitnessResults results;

  /// The four exercises with the weight counted in; null without an index.
  final int? index;
  String get level => index == null ? '' : fitnessLevel(index!);
}

/// The longest program name, in characters.
const programNameMax = 40;

/// Trims a typed program name and clips it on whole characters; an empty
/// result means no name was given.
String cleanProgramName(String name) {
  name = name.trim().split(RegExp(r'\s+')).join(' ');
  final runes = name.runes.toList();
  if (runes.length > programNameMax) name = String.fromCharCodes(runes.take(programNameMax)).trim();
  return name;
}

class AppModel extends ChangeNotifier {
  AppModel._(this.content, this.store, this._strings, this._now, this._deviceLang, this.sync, this.signInDevices);

  /// Opens the app's state. [deviceLanguages] are the phone's preferred
  /// languages, used until the user chooses one. Without [sync] the app has
  /// no accounts (tests of other parts).
  static Future<AppModel> start({
    required Content content,
    required Store store,
    List<String> deviceLanguages = const [],
    DateTime Function() now = DateTime.now,
    Sync? sync,
    SignInDevices signInDevices = const SignInDevices(),
    Reminders reminders = const NoReminders(),
  }) async {
    final codes = content.languageCodes;
    final device = deviceLanguages.map((tag) => matchLanguage(tag, codes)).nonNulls.firstOrNull ?? 'en';
    final chosen = store.text('lang');
    final lang = chosen != null && codes.contains(chosen) ? chosen : device;
    final model = AppModel._(content, store, await content.strings(lang), now, device, sync, signInDevices);
    model._reminders = reminders;
    await model._load();
    if (sync != null) {
      await sync.start();
      sync.api.lang = lang;
      sync.applied = model._synced;
    }
    return model;
  }

  final Content content;
  final Store store;
  final String _deviceLang;

  /// Keeps the phone and the account in step; null in tests without accounts.
  final Sync? sync;
  final SignInDevices signInDevices;
  final DateTime Function() _now;
  Strings _strings;
  late Program _program;
  late String _programMark;
  List<SelectedProgram> _selected = const [];

  Strings get strings => _strings;
  String get lang => _strings.lang;
  bool get rtl => content.language(lang).rtl;

  /// The current program: the user's copy, or the plain morning workout.
  Program get program => _program;

  /// Reads the current program and the selected ones from the phone.
  Future<void> _load() async {
    final raw = store.activeProgram;
    if (raw.isEmpty) {
      _program = await content.program(content.defaultProgram);
      _programMark = content.defaultProgram;
    } else {
      _program = Program.fromJson(jsonDecode(raw) as Map<String, dynamic>);
      _programMark = _fingerprint(raw);
    }
    final current = store.currentSelected;
    _selected = [
      for (final row in store.selectedPrograms())
        SelectedProgram(
          id: row.id,
          source: row.source,
          name: row.name,
          day: dayOf(row.position),
          current: row.id == current,
          edited: await _isEdited(row),
        ),
    ];
  }

  Future<void> _changed() async {
    await _load();
    notifyListeners();
  }

  // ---- programs -------------------------------------------------------------

  /// The user's selected programs, oldest first.
  List<SelectedProgram> get selected => _selected;

  /// The catalog key the current program came from: empty for the user's
  /// own, the morning workout for a newcomer.
  String get currentSource {
    if (store.currentSelected == 0) return content.defaultProgram;
    for (final p in _selected) {
      if (p.current) return p.source;
    }
    return '';
  }

  /// Someone who has not picked or changed a program yet.
  bool get newcomer => _selected.isEmpty && store.activeProgram.isEmpty;

  /// The name of the current program: its own, or the morning workout's
  /// title for a newcomer.
  String get programTitle {
    if (store.activeProgram.isNotEmpty && _program.name.trim().isNotEmpty) return _program.name.trim();
    return content.ready(content.defaultProgram)?.titleIn(lang) ?? _program.name;
  }

  static String _named(String program, String name) =>
      jsonEncode((jsonDecode(program) as Map<String, dynamic>)..['name'] = name);

  static String _body(String program) => jsonEncode((jsonDecode(program) as Map<String, dynamic>)..remove('name'));

  /// A short stable mark of a program's text.
  static String _fingerprint(String text) {
    var h = 0xcbf29ce484222325;
    for (final unit in text.codeUnits) {
      h = (h ^ unit) * 0x100000001b3;
    }
    return h.toRadixString(16);
  }

  /// Whether a selected program holds the user's work: a program of their
  /// own, changed exercises, or a name they gave it.
  Future<bool> _isEdited(SelectedRow row) async {
    final ready = content.ready(row.source);
    if (ready == null) return true;
    if (_body(row.program) != _body(await content.programJson(ready.key))) return true;
    return !ready.title.values.contains(row.name);
  }

  /// Gives the plain morning workout a row before the user leaves it, so its
  /// cycle day is kept. A newcomer who never trained gets none.
  Future<void> _adoptPlainDemo() async {
    if (store.currentSelected != 0) return;
    if (store.position == 0 && store.activeProgram.isEmpty) return;
    final demo = content.ready(content.defaultProgram)!;
    final name = demo.titleIn(lang);
    store.adoptActive(source: demo.key, name: name, program: _named(await content.programJson(demo.key), name));
  }

  Future<int> _star(ReadyProgram p) async {
    for (final row in store.selectedPrograms()) {
      if (row.source == p.key) return row.id;
    }
    final name = p.titleIn(lang);
    return store.addSelected(source: p.key, name: name, program: _named(await content.programJson(p.key), name));
  }

  /// A program for children shows a child of the same sex, any other an adult,
  /// until the person says who they are in "About you".
  void _adjustFigure(bool kids) {
    if (profileSaved) return;
    final female = const {'f', 'g'}.contains(store.text('figure'));
    store.put('figure', kids ? (female ? 'g' : 'b') : (female ? 'f' : 'm'));
  }

  /// Adds a ready program to the selected ones without switching to it.
  Future<void> starReady(String key) async {
    final p = content.ready(key);
    if (p == null) return;
    await _star(p);
    await _changed();
  }

  /// Switches to a ready program and adds it to the selected ones. When the
  /// user already has it, their own version and its day come back.
  Future<void> selectReady(String key) async {
    final p = content.ready(key);
    if (p == null) return;
    await _adoptPlainDemo();
    store.switchSelected(await _star(p));
    _adjustFigure(p.kids);
    await _changed();
  }

  /// Switches to one of the selected programs.
  Future<void> selectById(int id) async {
    final row = store.selectedPrograms().where((r) => r.id == id).firstOrNull;
    if (row == null) return;
    await _adoptPlainDemo();
    store.switchSelected(id);
    final ready = content.ready(row.source);
    if (ready != null) _adjustFigure(ready.kids);
    await _changed();
  }

  /// Removes a program from the selected ones; one with the user's work only
  /// with [discardEdits], because it cannot be brought back. Removing the
  /// current program switches to the most recently added other one, or to
  /// the plain morning workout when none is left.
  Future<bool> unselect(int id, {bool discardEdits = false}) async {
    final program = _selected.where((p) => p.id == id).firstOrNull;
    if (program == null || (program.edited && !discardEdits)) return false;
    if (store.currentSelected == id) {
      final next = _selected.where((p) => p.id != id).lastOrNull;
      if (next != null) {
        store.switchSelected(next.id);
      } else {
        store.clearActive();
      }
    }
    store.deleteSelected(id);
    await _changed();
    return true;
  }

  /// Gives the current program a name of the user's choosing. The plain
  /// morning workout becomes a selected program when it is first named.
  Future<bool> renameProgram(String name) async {
    name = cleanProgramName(name);
    if (name.isEmpty) return false;
    final raw = store.activeProgram.isEmpty ? await content.programJson(content.defaultProgram) : store.activeProgram;
    final program = _named(raw, name);
    if (store.currentSelected == 0) {
      store.adoptActive(source: content.defaultProgram, name: name, program: program);
    }
    store.saveActive(name: name, program: program);
    await _changed();
    return true;
  }

  /// Applies a change to the current program and keeps the result. The plain
  /// morning workout becomes a selected program when it is first changed.
  /// Throws [EditFailure] when the change cannot be made.
  Future<void> _edit(String Function(String program) change) async {
    final own = store.activeProgram.isNotEmpty;
    final changed = change(own ? store.activeProgram : await content.programJson(content.defaultProgram));
    var name = cleanProgramName(own ? _program.name : programTitle);
    if (name.isEmpty) name = 'My program';
    final program = _named(changed, name);
    if (store.currentSelected == 0) {
      store.adoptActive(source: content.defaultProgram, name: name, program: program);
    }
    store.saveActive(name: name, program: program);
    await _changed();
  }

  /// Puts the exercise [to] in place of [from] on the chosen days.
  Future<void> replaceExercise(String from, String to, Days days) {
    final def = content.library[to];
    if (def == null) throw const EditFailure(EditError.notInProgram);
    return _edit((program) => replaceInProgram(program, from, def, days));
  }

  /// Puts a library exercise last in one part ([Slot]) of the chosen days.
  Future<void> addExercise(String id, String part, Days days, int value) {
    final def = content.library[id];
    if (def == null) throw const EditFailure(EditError.notInProgram);
    return _edit((program) => addToProgram(program, def, part, days, value));
  }

  /// Takes an exercise out of one part ([Slot]) of the chosen days.
  Future<void> removeExercise(String id, String part, Days days) =>
      _edit((program) => removeFromProgram(program, id, part, days));

  /// Keeps a version of the current program changed in the day editor.
  Future<void> saveProgram(String program) => _edit((_) => program);

  /// Adds a program from text the user pasted or picked as a file, and
  /// switches to it; the program they had stays among the selected ones.
  /// Throws [FormatException] when the text is not a program.
  Future<void> importProgram(String text) async {
    text = text.trim();
    if (text.isEmpty) throw const FormatException('nothing to import');
    final read = readProgram(text, demo: await content.programJson(content.defaultProgram));
    var name = cleanProgramName((jsonDecode(read) as Map<String, dynamic>)['name'] as String);
    if (name.isEmpty) name = 'My program';
    final program = _named(read, name);
    await _adoptPlainDemo();
    store.switchSelected(store.addSelected(source: await _readySource(program), name: name, program: program));
    await _changed();
  }

  /// The catalog key of the ready program a program is an untouched copy
  /// of (whatever its name), or nothing.
  Future<String> _readySource(String program) async {
    final body = _body(program);
    for (final p in content.programs) {
      if (_body(await content.programJson(p.key)) == body) return p.key;
    }
    return '';
  }

  /// The current program as a file the user can keep or edit elsewhere.
  Future<String> programFile() async =>
      store.activeProgram.isEmpty ? content.programJson(content.defaultProgram) : store.activeProgram;

  /// A ready program before it is chosen. Looking neither adds nor selects it.
  Future<CoursePreview> previewCourse(ReadyProgram course) async {
    final saved = store.selectedPrograms().where((r) => r.source == course.key).firstOrNull;
    final current = store.currentSelected;
    final live =
        (saved != null && saved.id == current) ||
        (saved == null && current == 0 && store.position > 0 && course.key == content.defaultProgram);
    if (live) {
      return CoursePreview(
        program: _program,
        day: currentDay,
        saved: saved != null,
        level: level,
        rounds: rounds,
        rests: rests,
      );
    }
    final own = rests;
    return CoursePreview(
      program: saved == null
          ? await content.program(course.key)
          : Program.fromJson(jsonDecode(saved.program) as Map<String, dynamic>),
      day: dayOf(saved?.position ?? 0),
      saved: saved != null,
      level: saved?.level ?? 0,
      rounds: saved?.rounds ?? mainRounds,
      rests: Rests(
        warmup: saved?.restWarmup ?? own.warmup,
        main: saved?.restMain ?? own.main,
        cooldown: saved?.restCooldown ?? own.cooldown,
      ),
    );
  }

  // ---- the user and their settings -----------------------------------------

  String get name => store.text('name') ?? '';
  int get level => store.number('level', 0);
  int get rounds => store.number('rounds', mainRounds);
  Rests get rests => Rests(
    warmup: store.number('rest_warmup', 10),
    main: store.number('rest_main', 20),
    cooldown: store.number('rest_cooldown', 10),
  );

  /// The current program's difficulty, from -3 (30% easier) to 3.
  void setLevel(int level) => _put('level', level.clamp(levelMin, levelMax));

  /// How many times the main part of the current program repeats.
  void setRounds(int rounds) => _put('rounds', rounds.clamp(roundsMin, roundsMax));

  /// The pause between the exercises of one part of the workout ([Slot]), in
  /// seconds.
  void setRest(String part, int seconds) => _put(switch (part) {
    Slot.warmup => 'rest_warmup',
    Slot.cooldown => 'rest_cooldown',
    _ => 'rest_main',
  }, seconds.clamp(restMin(part), restMax));

  void _put(String key, int value) {
    store.put(key, value);
    notifyListeners();
  }

  DateTime get today {
    final n = _now();
    return DateTime(n.year, n.month, n.day);
  }

  int get position => store.position;
  int get currentDay => dayOf(position);
  int get cycle => cycleOf(position);

  /// The 30 days are done and the form not tested since: home offers the
  /// test before the next cycle.
  bool get cycleTestDue {
    final pos = position;
    if (pos <= 0 || pos % totalDays != 0) return false;
    final finished = store.cycleFinishedAt(pos);
    if (finished == null) return false;
    final tests = store.fitnessSummary();
    if (tests.isEmpty) return true;
    final taken = DateTime.tryParse(tests.first.takenAt);
    return taken == null || taken.isBefore(finished);
  }

  Set<String> get activity => store.activity();
  int get streak => streakOf(activity, today);
  bool get doneToday => activity.contains(dateKey(today));

  /// The session of a program day with the user's level, rounds and pauses.
  Workout workout(int day) =>
      buildWorkout(_program, content.library, day: day, level: level, rounds: rounds, rests: rests);

  /// How long each of the 30 days takes, in seconds (index 0 is day 1).
  List<int> cycleLoad() => [for (var d = 1; d <= totalDays; d++) workout(d).estSec];

  Future<void> setLanguage(String code) async {
    if (!content.languageCodes.contains(code)) return;
    store.put('lang', code);
    _strings = await content.strings(code);
    sync?.api.lang = code;
    notifyListeners();
  }

  /// Tells the screens to read the state again, after something outside the
  /// model's own actions changed it (a workout was left unfinished).
  void refresh() => notifyListeners();

  /// Whose pictures the exercises show: "m", "f", "b" (boy) or "g" (girl).
  String get figure {
    final f = store.text('figure');
    return const {'f', 'b', 'g'}.contains(f) ? f! : 'm';
  }

  /// How much is said during a workout: off, min, normal or detailed.
  String get voiceMode {
    final mode = store.text('voice_mode');
    return const {'off', 'min', 'detailed'}.contains(mode) ? mode! : 'normal';
  }

  /// How much is said during a workout.
  void setVoiceMode(String mode) {
    if (!const {'off', 'min', 'normal', 'detailed'}.contains(mode)) return;
    store.put('voice_mode', mode);
    notifyListeners();
  }

  /// The name the app greets the user by: trimmed, at most 40 characters.
  void setName(String name) {
    name = name.trim();
    final runes = name.runes.toList();
    if (runes.length > 40) name = String.fromCharCodes(runes.take(40));
    store.put('name', name);
    notifyListeners();
  }

  // ---- the morning reminder ---------------------------------------------------

  Reminders _reminders = const NoReminders();

  /// The time of the morning reminder, "HH:MM", or "" when it is off. It is
  /// kept on the phone only.
  String get reminderTime {
    final t = store.text('reminder_time') ?? '';
    return parseTime(t) == null ? '' : t;
  }

  /// Turns the reminder on at [time], or off with "". A phone that does not
  /// allow notifications leaves it off.
  Future<void> setReminderTime(String time) async {
    if (time.isNotEmpty && parseTime(time) == null) return;
    store.put('reminder_time', time);
    notifyListeners();
    if (time.isNotEmpty && !await _reminders.allow()) {
      store.put('reminder_time', '');
      notifyListeners();
    }
    await planReminders();
  }

  /// Sets the coming week's reminders with what they will find: the next
  /// day and how long it takes. Called whenever that may have changed.
  Future<void> planReminders() async {
    final day = currentDay;
    final body = '${_strings.tf('fmt.day', [day])} · ≈ ${_strings.tf('fmt.min', [minutes(workout(day).estSec)])}';
    final title = _strings.t('reminder.title');
    await _reminders.plan([
      for (final at in reminderMoments(reminderTime, _now(), doneToday: doneToday))
        ReminderShot(at: at, title: title, body: body),
    ], channel: _strings.t('settings.reminder'));
  }

  /// Takes over the reminder time of the old app, once.
  Future<void> carryOverOldReminder() async {
    if (store.text('reminder_time') != null || store.text('reminder_carried') == '1') return;
    store.put('reminder_carried', '1');
    final old = await _reminders.oldTime();
    if (parseTime(old) != null) {
      store.put('reminder_time', old);
      notifyListeners();
    }
  }

  /// Starts every program again from day 1 and forgets the workout days.
  Future<void> resetProgress() async {
    store.resetProgress();
    await _changed();
  }

  // ---- about you and the self-test -------------------------------------------

  /// Whether the person has said anything in "About you"; until then a
  /// program for children brings a child's figure, and others an adult's.
  bool get profileSaved => store.text('profile') != null;

  /// What the person told about themselves, with the age counted today.
  FitnessProfile get profile => FitnessProfile(
    child: const {'b', 'g'}.contains(figure),
    sex: figure,
    birthYear: store.number('birth_year', 0),
    birthMonth: store.number('birth_month', 0),
    height: store.number('height', 0),
    weight: store.number('weight', 0),
    concerns: parseConcerns(store.text('concerns') ?? ''),
  ).aged(_now());

  /// Stores one number of "About you": birth_year, birth_month, height or
  /// weight; empty clears it. Returns the key of the message to show when
  /// the value is out of its range, which leaves the profile as it was.
  String? setProfileNumber(String field, String text) {
    final year = _now().year;
    final (lo, hi, problem) = switch (field) {
      'birth_year' => (year - maxAge, year - minAge, 'fitness.birth_invalid'),
      'birth_month' => (1, 12, 'fitness.birth_invalid'),
      'height' => (80, 250, 'settings.save_failed'),
      'weight' => (15, 300, 'settings.save_failed'),
      _ => (0, -1, 'settings.save_failed'),
    };
    if (hi < lo) return problem;
    text = text.trim();
    final value = text.isEmpty ? 0 : int.tryParse(text);
    if (value == null || (value != 0 && (value < lo || value > hi))) return problem;
    final before = store.number(field, 0);
    store.put(field, value);
    // Each new weight goes into its history with the day it was entered.
    if (field == 'weight' && value > 0 && (value != before || store.weightLog().isEmpty)) {
      store.logWeight(WeightEntry(dateKey(today), value));
    }
    _profileChanged();
    return null;
  }

  /// Whose pictures the exercises show, and whether the profile is a child's.
  void setFigure(String figure) {
    if (!const {'m', 'f', 'b', 'g'}.contains(figure)) return;
    store.put('figure', figure);
    _profileChanged();
  }

  void toggleConcern(String concern) {
    if (!concernKeys.contains(concern)) return;
    final now = profile.concerns.toSet();
    if (!now.remove(concern)) now.add(concern);
    store.put(
      'concerns',
      [
        for (final c in concernKeys)
          if (now.contains(c)) c,
      ].join(','),
    );
    _profileChanged();
  }

  void _profileChanged() {
    store.put('profile', '1');
    notifyListeners();
  }

  /// The newest test and the previous complete one. The exercises are scored
  /// once; the newest test counts the weight in the profile today, so the
  /// index follows the scale, and the previous one keeps the weight of its day.
  (FitnessScore? latest, FitnessScore? previous) get fitness {
    final tests = store.fitnessSummary();
    if (tests.isEmpty) return (null, null);
    final p = profile;
    final today = p.weightPoints(content.fitness);
    FitnessScore score(FitnessTestRow t, bool newest) {
      final results = FitnessResults(t.pushUps, t.squats, t.plankSec, t.pullUps);
      if (!p.hasAge || results.count != 4) return FitnessScore(results: results);
      var exercises = t.score;
      var weight = t.weightPoints;
      if (exercises < 0) {
        // All four were measured before the year of birth was given.
        exercises = fitnessIndex(p, results, content.fitness)!;
        weight = today;
        store.setPendingFitnessScore(t.id, exercises, weight);
      }
      if (newest) weight = today;
      return FitnessScore(results: results, index: withWeight(exercises, weight));
    }

    final latest = score(tests.first, true);
    final previous = tests.length > 1 ? score(tests[1], false) : null;
    return (latest, previous?.index == null ? null : previous);
  }

  /// Everything measured, oldest first: the index of each complete test,
  /// each exercise, and each weight entered. Each test's index counts the
  /// weight of its own day, the newest the weight today.
  FitnessHistory get fitnessHistory {
    final p = profile;
    final t = content.fitness;
    final tests = store.fitnessHistory();
    final index = <HistoryPoint>[];
    final results = [for (var i = 0; i < 4; i++) <HistoryPoint>[]];
    for (final (i, row) in tests.indexed) {
      final at = DateTime.tryParse(row.takenAt)?.toLocal();
      if (at == null) continue;
      final r = FitnessResults(row.pushUps, row.squats, row.plankSec, row.pullUps);
      for (final (j, v) in r.values.indexed) {
        if (v >= 0) results[j].add(HistoryPoint(at, v));
      }
      if (!p.hasAge || r.count != 4) continue;
      var exercises = row.score;
      var weight = row.weightPoints;
      if (exercises < 0) {
        exercises = fitnessIndex(p, r, t)!;
        weight = p.weightPoints(t);
      }
      if (i == tests.length - 1) weight = p.weightPoints(t);
      index.add(HistoryPoint(at, withWeight(exercises, weight)));
    }
    return FitnessHistory(
      index: index,
      results: results,
      weight: [
        for (final w in store.weightLog())
          if (DateTime.tryParse(w.on) case final on?) HistoryPoint(on, w.kg),
      ],
    );
  }

  /// The most recent index: the newest test's, or the previous complete one's.
  int? get fitnessIndexNow {
    final (latest, previous) = fitness;
    return latest?.index ?? previous?.index;
  }

  /// What settings say about the last test: its index, or how many exercises
  /// it has; empty before the first test.
  String get fitnessSummary {
    final (latest, _) = fitness;
    if (latest == null) return '';
    if (latest.index == null) return _strings.tf('fitness.completed', [latest.results.count]);
    return '${latest.index} ${_strings.t('fitness.of100')}';
  }

  /// Keeps a finished self-test. Nothing is kept when every exercise was
  /// skipped. Returns the index, when the test has one.
  int? recordFitnessTest(FitnessResults results) {
    final r = results.clamp(content.fitness);
    if (!r.done) return null;
    final p = profile;
    final index = fitnessIndex(p, r, content.fitness);
    final points = p.weightPoints(content.fitness);
    store.addFitnessTest(
      FitnessTestRow(
        id: 0,
        pushUps: r.pushUps,
        squats: r.squats,
        plankSec: r.plankSec,
        pullUps: r.pullUps,
        score: index ?? -1,
        weightPoints: index == null ? 0 : points,
        takenAt: _now().toUtc().toIso8601String(),
      ),
    );
    notifyListeners();
    return index == null ? null : withWeight(index, points);
  }

  /// The program the profile and the latest test recommend.
  FitnessPlan get fitnessPlan => recommendPlan(profile, fitnessIndexNow);

  /// Switches to the recommended program, keeping the person's figure, and
  /// sets its starting difficulty and rounds.
  Future<void> applyFitnessPlan() async {
    final plan = fitnessPlan;
    final p = content.ready(plan.program);
    if (p == null) return;
    await _adoptPlainDemo();
    store.switchSelected(await _star(p));
    store.put('level', plan.level.clamp(levelMin, levelMax));
    store.put('rounds', plan.rounds.clamp(roundsMin, roundsMax));
    await _changed();
  }

  // ---- an interrupted workout ---------------------------------------------

  /// Everything that decides which steps a day has. A saved run is offered
  /// again only while this stays the same.
  String get _plan {
    final r = rests;
    return '$_programMark\n${r.warmup},${r.main},${r.cooldown}\n$rounds\nside-change:$sideChangeSeconds'
        '\nprogram-epoch:${store.programEpoch}';
  }

  Map<String, dynamic>? _checkpoint() {
    final raw = store.text('checkpoint');
    if (raw == null) return null;
    try {
      final saved = jsonDecode(raw);
      if (saved is Map<String, dynamic> && saved['state'] is Map<String, dynamic>) return saved;
    } on FormatException {
      // An unreadable run is dropped below.
    }
    store.remove('checkpoint');
    return null;
  }

  /// The day of the workout that was left unfinished, if it can still be
  /// continued. A run from another program or cycle position is forgotten.
  int? get resumeDay {
    final saved = _checkpoint();
    if (saved == null) return null;
    final day = saved['day'];
    if (saved['plan'] != _plan || saved['position'] != position || day is! int || day < 1 || day > totalDays) {
      store.remove('checkpoint');
      return null;
    }
    return day;
  }

  /// The saved run of [day], when it belongs to the workout as it is now.
  Map<String, dynamic>? loadCheckpoint(int day) {
    final saved = _checkpoint();
    if (saved == null) return null;
    if (saved['plan'] != _plan || saved['position'] != position || saved['day'] != day) {
      store.remove('checkpoint');
      return null;
    }
    return saved['state'] as Map<String, dynamic>;
  }

  /// Keeps the run of [day] that began at cycle [position].
  void saveCheckpoint(int day, int position, Map<String, dynamic> state) {
    if (position != this.position) return; // the cycle moved on meanwhile
    store.put('checkpoint', jsonEncode({'plan': _plan, 'position': position, 'day': day, 'state': state}));
  }

  void clearCheckpoint(int day) {
    final saved = _checkpoint();
    if (saved != null && saved['day'] == day) store.remove('checkpoint');
  }

  /// The steps of [day] as the player runs them: doses at difficulty 0 (the
  /// player applies the level, so it can change during the workout), texts
  /// in the current language and the user's figure.
  Future<List<PlayerItem>> playerItems(int day) async => buildPlayerItems(
    base: buildWorkout(_program, content.library, day: day, rounds: rounds, rests: rests),
    library: content.library,
    texts: await content.exerciseTexts(lang),
    strings: _strings,
    figure: figure,
  );

  // ---- the account --------------------------------------------------------

  /// The account the phone is signed in to; null without one.
  Account? get account => sync?.account;

  /// The sign-in screen has been passed: the person signed in or chose to
  /// go on without an account. Apps without accounts never show it.
  bool get welcomed => sync == null || account != null || store.text('welcomed') == '1';

  void continueWithoutAccount() {
    store.put('welcomed', '1');
    notifyListeners();
  }

  /// The account was written in: settings, programs, days and tests may all
  /// have changed.
  Future<void> _synced() async {
    final chosen = store.text('lang');
    final lang = chosen != null && content.languageCodes.contains(chosen) ? chosen : _deviceLang;
    if (lang != _strings.lang) {
      _strings = await content.strings(lang);
      sync?.api.lang = lang;
    }
    await _changed();
  }

  /// Syncs now, quietly: the phone works the same without the network.
  Future<void> syncNow() async {
    try {
      await sync?.run();
    } on ApiError {
      // Offline or refused: the next sync tries again.
    }
    notifyListeners();
  }

  /// Signs in with what [obtain] gets from the server and joins the phone to
  /// the account. Returns the message to show, or null.
  Future<String?> _signIn(Future<String> Function(Api api, String? token) obtain) async {
    final s = sync;
    if (s == null) return null;
    try {
      final token = await obtain(s.api, s.token);
      store.put('welcomed', '1');
      try {
        await s.signedInWith(token);
      } on ApiError {
        // Signed in; the first sync runs again when the network is back.
      }
      notifyListeners();
      return null;
    } on SignInCancelled {
      return null;
    } on ApiError catch (e) {
      return _message(e);
    } on Exception {
      return _message(const ApiError('try_again'));
    }
  }

  String _message(ApiError e) {
    if (e.key.startsWith('auth.') && _strings.has(e.key)) return _strings.t(e.key);
    return _strings.t('auth.offline');
  }

  Future<String?> signInWithEmail(String email, String password) {
    if (email.trim().isEmpty || password.isEmpty) return Future.value(_strings.t('auth.err_required'));
    return _signIn((api, token) => api.login(email, password, token: token));
  }

  Future<String?> register(String email, String password, String name) {
    if (email.trim().isEmpty || password.isEmpty) return Future.value(_strings.t('auth.err_required'));
    return _signIn((api, token) => api.register(email, password, name, lang, token: token));
  }

  /// Signs in with Google, or with [link] adds Google to this account.
  Future<String?> signInWithGoogle({bool link = false}) => _signIn((api, token) async {
    final start = await api.googleStart(token: token, link: link);
    final back = await signInDevices.browser(start.page);
    return api.googleFinish(token: token, cookie: start.cookie, callback: back);
  });

  Future<String?> signInWithApple() => _signIn((api, token) async {
    final start = await api.appleStart(token: token);
    final answer = await signInDevices.signInWithApple(start.nonce);
    return api.appleFinish(token: token, cookie: start.cookie, identityToken: answer.identityToken, code: answer.code);
  });

  /// Carries over the sign-in of the old app, once: on the iPhone from its
  /// web view, on Android from the browser it used.
  Future<void> carryOverOldSignIn() async {
    final s = sync;
    if (s == null || s.signedIn || store.text('carried_over') == '1') return;
    final session = await signInDevices.oldAppSession();
    if (session != null && session.isNotEmpty) {
      await _signIn((api, token) async => session);
      if (s.signedIn) store.put('carried_over', '1');
      return;
    }
    if (!await signInDevices.updatedOnAndroid()) {
      store.put('carried_over', '1');
      return;
    }
    store.put('carried_over', '1');
    final random = Random.secure();
    final verifier = base64Url.encode([for (var i = 0; i < 32; i++) random.nextInt(256)]).replaceAll('=', '');
    final challenge = base64Url.encode(crypto.sha256.convert(utf8.encode(verifier)).bytes).replaceAll('=', '');
    await _signIn((api, token) async {
      final back = await signInDevices.browser(api.handoffUrl(challenge));
      final code = back.queryParameters['code'];
      if (code == null) throw const SignInCancelled();
      return api.handoff(code, verifier);
    });
  }

  /// Sends what is left, signs out and empties the phone, as signing out of
  /// the site does.
  Future<void> signOut() async {
    await sync?.signOut();
    await _reset();
  }

  /// Deletes the account with all its data. Returns the message to show
  /// when the server could not be reached.
  Future<String?> deleteAccount() async {
    try {
      await sync?.deleteAccount();
    } on ApiError catch (e) {
      return _message(e);
    }
    await _reset();
    return null;
  }

  Future<void> _reset() async {
    _strings = await content.strings(_deviceLang);
    sync?.api.lang = _deviceLang;
    await _changed();
  }

  /// Records a workout of [day] finished at [at] that began at cycle
  /// position [startedAt].
  void complete({required String eventId, required int day, required int startedAt, DateTime? at}) {
    at ??= _now();
    store.complete(
      Completion(
        eventId: eventId,
        day: day,
        position: startedAt,
        completedAt: at.toUtc().toIso8601String(),
        completedOn: dateKey(at),
      ),
    );
    notifyListeners();
    // Today's reminder is no longer needed, and the next ones name a new day.
    planReminders();
  }
}
