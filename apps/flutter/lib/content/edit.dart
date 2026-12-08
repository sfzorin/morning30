/// Changes to a program, by the server's rules (internal/content/edit.go).
/// A program is kept as its JSON text, so a change takes the text and gives
/// back the changed text; nothing else in the program is touched. The tests
/// compare the results with programs the server changed.
library;

import 'dart:convert';

import 'models.dart';

/// Which days of the cycle a change touches.
class Days {
  /// Every day, and the warm-up and cool-down the days share.
  const Days.all() : all = true, list = const [];

  /// The listed days, numbered from 1.
  const Days.only(this.list) : all = false;

  /// One day.
  Days.one(int day) : this.only([day]);

  final bool all;
  final List<int> list;
}

/// Why a program was left unchanged.
enum EditError {
  /// No day was chosen, or a day outside the cycle.
  noDays,

  /// The exercise is not on the chosen days.
  notInProgram,

  /// The change would leave a part of a day with no exercises.
  emptyPart,
}

class EditFailure implements Exception {
  const EditFailure(this.error);

  final EditError error;

  @override
  String toString() => 'EditFailure(${error.name})';
}

const _parts = [Slot.warmup, Slot.main, Slot.cooldown];

typedef _Json = Map<String, dynamic>;

List<int> _indexes(Days days, int total) {
  if (days.all) return [for (var i = 0; i < total; i++) i];
  final out = <int>[];
  for (final day in days.list) {
    if (day < 1 || day > total) throw const EditFailure(EditError.noDays);
    if (!out.contains(day - 1)) out.add(day - 1);
  }
  if (out.isEmpty) throw const EditFailure(EditError.noDays);
  return out;
}

List<dynamic> _days(_Json program) => program['days'] as List;

/// The day's own list of a shared part, when it has one.
List<dynamic>? _own(_Json day, String part) {
  final own = day[part] as List?;
  return own == null || own.isEmpty ? null : own;
}

/// What a part of a zero-based day holds.
List<dynamic> _shown(_Json program, String part, int index) {
  final day = _days(program)[index] as _Json;
  if (part == Slot.main) return day['items'] as List;
  return _own(day, part) ?? program[part] as List;
}

/// Whether a part of any chosen day holds the exercise, so a change never
/// gives a day its own copy of a part it leaves as it was.
bool _contains(_Json program, String part, List<int> indexes, String id) =>
    indexes.any((i) => _shown(program, part, i).any((it) => (it as _Json)['id'] == id));

/// Every list a change of [part] on the chosen days works on. The warm-up
/// and the cool-down are shared: changing all days changes the shared list
/// and the days that have their own; changing some days gives those days
/// their own copy first.
List<List<dynamic>> _lists(_Json program, String part, Days days, List<int> indexes) {
  final out = <List<dynamic>>[];
  if (days.all && part != Slot.main) out.add(program[part] as List);
  for (final i in indexes) {
    final day = _days(program)[i] as _Json;
    if (part == Slot.main) {
      out.add(day['items'] as List);
      continue;
    }
    var own = _own(day, part);
    if (own == null) {
      if (days.all) continue; // the shared list above covers this day
      own = [for (final it in program[part] as List) Map<String, dynamic>.of(it as _Json)];
      day[part] = own;
    }
    out.add(own);
  }
  return out;
}

/// Puts an exercise last in one [part] of the chosen days; [value] of zero
/// is the usual dose of its unit.
String addToProgram(String program, ExerciseDef exercise, String part, Days days, int value) {
  final p = jsonDecode(program) as _Json;
  final indexes = _indexes(days, _days(p).length);
  for (final list in _lists(p, part, days, indexes)) {
    list.add(<String, dynamic>{
      'id': exercise.id,
      'unit': exercise.unit,
      'value': value > 0 ? value : defaultValue(exercise.unit),
      'perSide': exercise.perSide,
      'slot': part,
      'round': 1,
    });
  }
  return jsonEncode(p);
}

/// Puts [to] in place of the exercise [from] on the chosen days, in every
/// part that has it. The dose stays, converted when [to] is measured
/// differently.
String replaceInProgram(String program, String from, ExerciseDef to, Days days) {
  final p = jsonDecode(program) as _Json;
  final indexes = _indexes(days, _days(p).length);
  var changed = 0;
  for (final part in _parts) {
    if (!_contains(p, part, indexes, from)) continue;
    for (final list in _lists(p, part, days, indexes)) {
      for (var i = 0; i < list.length; i++) {
        final it = list[i] as _Json;
        if (it['id'] != from) continue;
        list[i] = <String, dynamic>{
          'id': to.id,
          'unit': to.unit,
          'value': convertValue(it['unit'] as String, to.unit, it['value'] as int),
          'perSide': to.perSide,
          'slot': it['slot'],
          'round': it['round'],
        };
        changed++;
      }
    }
  }
  if (changed == 0) throw const EditFailure(EditError.notInProgram);
  return jsonEncode(p);
}

/// Takes the exercise [id] out of one [part] of the chosen days. A part is
/// never left empty.
String removeFromProgram(String program, String id, String part, Days days) {
  final p = jsonDecode(program) as _Json;
  final indexes = _indexes(days, _days(p).length);
  if (!_contains(p, part, indexes, id)) throw const EditFailure(EditError.notInProgram);
  var removed = 0;
  for (final list in _lists(p, part, days, indexes)) {
    final before = list.length;
    list.removeWhere((it) => (it as _Json)['id'] == id);
    if (list.isEmpty) throw const EditFailure(EditError.emptyPart);
    removed += before - list.length;
  }
  if (removed == 0) throw const EditFailure(EditError.notInProgram);
  return jsonEncode(p);
}
