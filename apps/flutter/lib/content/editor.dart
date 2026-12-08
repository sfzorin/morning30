/// The day editor's changes to a program and the reading of an imported
/// one, by the server's rules (segments/pages: editProgramList and the
/// editor's handlers; internal/content: ParseResolved). Like the changes in
/// edit.dart these take a program's JSON text and give back the changed
/// text. The tests compare the results with what the server gives.
library;

import 'dart:convert';

import 'models.dart';

typedef _Json = Map<String, dynamic>;

/// The lists a program can be edited by.
abstract final class EditorList {
  /// The warm-up and the cool-down the days share.
  static const warmup = 'warmup';
  static const cooldown = 'cooldown';

  /// The three parts of one day.
  static const dayWarmup = 'day-warmup';
  static const dayMain = 'day';
  static const dayCooldown = 'day-cooldown';

  /// The part of the workout the exercises of a list belong to.
  static String slot(String list) => switch (list) {
    warmup || dayWarmup => Slot.warmup,
    cooldown || dayCooldown => Slot.cooldown,
    _ => Slot.main,
  };
}

/// The smallest and the largest dose the editor takes.
const doseMin = 1;
const doseMax = 600;

bool _sameItems(List<dynamic> a, List<dynamic> b) {
  if (a.length != b.length) return false;
  for (var i = 0; i < a.length; i++) {
    if (jsonEncode(_item(a[i] as _Json)) != jsonEncode(_item(b[i] as _Json))) return false;
  }
  return true;
}

/// An exercise of a list with its fields in the server's order.
_Json _item(_Json it) => {
  'id': it['id'],
  'unit': it['unit'],
  'value': it['value'],
  'perSide': it['perSide'] ?? false,
  'slot': it['slot'],
  'round': it['round'],
  if ((it['repSeconds'] ?? 0) != 0) 'repSeconds': it['repSeconds'],
};

/// A day with its fields in the server's order, and with its own [part]
/// set to [own].
_Json _dayWith(_Json day, String part, List<dynamic> own) => {
  'day': day['day'],
  'rounds': day['rounds'],
  'items': day['items'],
  if (part == Slot.warmup) 'warmup': own else if (day['warmup'] != null) 'warmup': day['warmup'],
  if (part == Slot.cooldown) 'cooldown': own else if (day['cooldown'] != null) 'cooldown': day['cooldown'],
};

/// Changes one [list] of a program as it stands on [day] (1-based; a shared
/// list ignores it). [change] gets the exercises and returns what they
/// become; a list is never left empty. A part of a day that still follows
/// the shared one gets its own copy only when the change alters something.
String _editList(String program, int day, String list, List<dynamic> Function(List<dynamic> items) change) {
  final p = jsonDecode(program) as _Json;
  final days = p['days'] as List;
  if (list == EditorList.warmup || list == EditorList.cooldown) {
    final items = change(p[list] as List);
    if (items.isNotEmpty) p[list] = items;
    return jsonEncode(p);
  }
  if (days.isEmpty) return program;
  final index = day.clamp(1, days.length) - 1;
  final d = days[index] as _Json;
  if (list == EditorList.dayMain) {
    final items = change(d['items'] as List);
    if (items.isNotEmpty) d['items'] = items;
    return jsonEncode(p);
  }
  final part = EditorList.slot(list);
  final own = d[part] as List?;
  final base = own != null && own.isNotEmpty ? own : p[part] as List;
  final items = change([for (final it in base) _Json.of(it as _Json)]);
  if (items.isNotEmpty && !_sameItems(items, base)) days[index] = _dayWith(d, part, items);
  return jsonEncode(p);
}

/// Puts the exercise [to] in the row [index] of a list. The dose stays,
/// converted when [to] is measured differently.
String replaceAt(String program, int day, String list, int index, ExerciseDef to, Map<String, ExerciseDef> library) =>
    _editList(program, day, list, (items) {
      if (index < 0 || index >= items.length) return items;
      final old = items[index] as _Json;
      // The library decides how a built-in exercise is measured.
      final unit = library[old['id']]?.unit ?? old['unit'] as String;
      items[index] = <String, dynamic>{
        'id': to.id,
        'unit': to.unit,
        'value': convertValue(unit, to.unit, old['value'] as int),
        'perSide': to.perSide,
        'slot': EditorList.slot(list),
        'round': old['round'],
      };
      return items;
    });

/// Sets the dose of the row [index] of a list, kept within what the editor
/// takes.
String setValueAt(String program, int day, String list, int index, int value) => _editList(program, day, list, (items) {
  if (index >= 0 && index < items.length) (items[index] as _Json)['value'] = value.clamp(doseMin, doseMax);
  return items;
});

/// Moves the row [index] of a list one place up ([by] -1) or down (1).
String moveAt(String program, int day, String list, int index, int by) => _editList(program, day, list, (items) {
  final to = index + by;
  if (index < 0 || index >= items.length || to < 0 || to >= items.length) return items;
  final moved = items[index];
  items[index] = items[to];
  items[to] = moved;
  return items;
});

/// Takes the row [index] out of a list; the last exercise of a list stays.
String removeAt(String program, int day, String list, int index) => _editList(program, day, list, (items) {
  if (index < 0 || index >= items.length || items.length < 2) return items;
  return items..removeAt(index);
});

/// Adds an exercise to the end of a list with the dose a new one starts with.
String addTo(String program, int day, String list, ExerciseDef def) => _editList(
  program,
  day,
  list,
  (items) => items
    ..add(<String, dynamic>{
      'id': def.id,
      'unit': def.unit,
      'value': defaultValue(def.unit),
      'perSide': def.perSide,
      'slot': EditorList.slot(list),
      'round': 1,
    }),
);

// ---- reading a program someone wrote or kept ------------------------------

const _days = 30;
const _mainRounds = 2;

/// The fields of a JSON object by the names the server knows them under; a
/// name written in other letter case counts, and a null is no value.
_Json _fields(Object? object, List<String> names) {
  if (object == null) return {};
  if (object is! _Json) throw const FormatException('not an object');
  final out = <String, dynamic>{};
  for (final e in object.entries) {
    if (e.value == null) continue;
    final lower = e.key.toLowerCase();
    final name = names.contains(e.key) ? e.key : names.where((n) => n.toLowerCase() == lower).firstOrNull;
    if (name != null) out[name] = e.value;
  }
  return out;
}

T _typed<T extends Object>(Object? value, T fallback) {
  if (value == null) return fallback;
  if (value is T) return value;
  throw FormatException('not ${fallback.runtimeType}');
}

class _Item {
  _Item(this.id, this.unit, this.value, this.perSide, this.slot, this.round, this.repSeconds);

  factory _Item.read(Object? json) {
    final f = _fields(json, const ['id', 'unit', 'value', 'perSide', 'slot', 'round', 'repSeconds']);
    return _Item(
      _typed(f['id'], ''),
      _typed(f['unit'], ''),
      _typed(f['value'], 0),
      _typed(f['perSide'], false),
      _typed(f['slot'], ''),
      _typed(f['round'], 0),
      _typed(f['repSeconds'], 0),
    );
  }

  final String id;
  final String unit;
  final int value;
  final bool perSide;
  String slot;
  int round;
  final int repSeconds;

  _Item as(String slot) => _Item(id, unit, value, perSide, slot, 1, repSeconds);

  /// What must match for two entries to be the same exercise and dose.
  String get dose => jsonEncode([id, unit, value, perSide, repSeconds]);
  String get whole => jsonEncode([id, unit, value, perSide, slot, round, repSeconds]);

  _Json toJson() => {
    'id': id,
    'unit': unit,
    'value': value,
    'perSide': perSide,
    'slot': slot,
    'round': round,
    if (repSeconds != 0) 'repSeconds': repSeconds,
  };
}

List<_Item>? _items(Object? json) {
  if (json == null) return null;
  if (json is! List) throw const FormatException('not a list');
  return [for (final it in json) _Item.read(it)];
}

class _Day {
  _Day(this.items, this.warmup, this.cooldown);

  factory _Day.read(Object? json) {
    final f = _fields(json, const ['day', 'rounds', 'items', 'warmup', 'cooldown']);
    _typed(f['day'], 0);
    _typed(f['rounds'], 0);
    return _Day(_items(f['items']) ?? [], _items(f['warmup']), _items(f['cooldown']));
  }

  List<_Item> items;
  List<_Item>? warmup;
  List<_Item>? cooldown;
}

int _round(_Item it) => it.round < 1 ? 1 : it.round;

/// An old file may list a part once per round. The rounds must be the same
/// exercises and doses, or the part cannot become one sequence.
void _sameRounds(List<_Item>? items) {
  if (items == null) return;
  final rounds = <int, List<String>>{};
  for (final it in items) {
    (rounds[_round(it)] ??= []).add(it.dose);
  }
  final all = rounds.values.map(jsonEncode).toSet();
  if (all.length > 1) throw const FormatException('the rounds of a part differ');
}

/// One round of a part: the earliest one, with every exercise marked as
/// belonging to the part it stands in.
List<_Item> _oneRound(List<_Item> items, String slot) {
  var first = 0;
  for (final it in items) {
    if (first == 0 || _round(it) < first) first = _round(it);
  }
  return [
    for (final it in items)
      if (_round(it) == first) it.as(slot),
  ];
}

bool _same(List<_Item> a, List<_Item> b) =>
    jsonEncode([for (final it in a) it.whole]) == jsonEncode([for (final it in b) it.whole]);

/// Reads a program from text someone pasted or kept in a file, and gives it
/// back as the server writes programs. Older files are brought to today's
/// shape; days that are missing come from the morning workout ([demo], its
/// JSON). Throws [FormatException] when the text is not a program.
String readProgram(String text, {required String demo}) {
  final f = _fields(jsonDecode(text), const [
    'version',
    'name',
    'totalDays',
    'warmupRounds',
    'warmup',
    'days',
    'cooldown',
    'fixedDifficulty',
    'selfManagedSides',
  ]);
  final version = _typed(f['version'], 0);
  final name = _typed(f['name'], '');
  _typed(f['totalDays'], 0);
  _typed(f['warmupRounds'], 0);
  final fixedDifficulty = _typed(f['fixedDifficulty'], false);
  final selfManagedSides = _typed(f['selfManagedSides'], false);
  var warmup = _items(f['warmup']) ?? [];
  var cooldown = _items(f['cooldown']) ?? [];
  final list = f['days'];
  if (list != null && list is! List) throw const FormatException('days are not a list');
  var days = [for (final d in list as List? ?? const []) _Day.read(d)];

  if (version < 2 && warmup.isEmpty && cooldown.isEmpty) {
    // Every day lists its whole session; the first day's warm-up and
    // cool-down become the shared ones, and a day that differs keeps its own.
    for (final (i, d) in days.indexed) {
      final wu = [
        for (final it in d.items)
          if (it.slot == Slot.warmup) it,
      ];
      final cd = [
        for (final it in d.items)
          if (it.slot == Slot.cooldown) it,
      ];
      final main = [
        for (final it in d.items)
          if (it.slot != Slot.warmup && it.slot != Slot.cooldown) it,
      ];
      if (i == 0) {
        warmup = wu;
        cooldown = cd;
      }
      if (d.warmup == null && wu.isNotEmpty && !_same(wu, warmup)) d.warmup = wu;
      if (d.cooldown == null && cd.isNotEmpty && !_same(cd, cooldown)) d.cooldown = cd;
      d.items = main;
    }
  }

  _sameRounds(warmup);
  _sameRounds(cooldown);
  for (final d in days) {
    _sameRounds(d.items);
    _sameRounds(d.warmup);
    _sameRounds(d.cooldown);
  }

  final fallback = jsonDecode(demo) as _Json;
  List<_Item> spare(Object? items) => _items(items)!;
  if (warmup.isEmpty) warmup = spare(fallback['warmup']);
  if (cooldown.isEmpty) cooldown = spare(fallback['cooldown']);
  if (days.length > _days) days = days.sublist(0, _days);
  while (days.length < _days) {
    days.add(_Day([], null, null));
  }
  List<_Json>? own(List<_Item>? items, String slot) =>
      items == null || items.isEmpty ? null : [for (final it in _oneRound(items, slot)) it.toJson()];
  return jsonEncode({
    'version': version,
    'name': name,
    'totalDays': _days,
    'warmupRounds': 1,
    'warmup': [for (final it in _oneRound(warmup, Slot.warmup)) it.toJson()],
    'days': [
      for (final (i, d) in days.indexed)
        {
          'day': i + 1,
          'rounds': _mainRounds,
          'items': [
            for (final it in _oneRound(
              d.items.isEmpty ? spare(((fallback['days'] as List)[i] as _Json)['items']) : d.items,
              Slot.main,
            ))
              it.toJson(),
          ],
          'warmup': ?own(d.warmup, Slot.warmup),
          'cooldown': ?own(d.cooldown, Slot.cooldown),
        },
    ],
    'cooldown': [for (final it in _oneRound(cooldown, Slot.cooldown)) it.toJson()],
    if (fixedDifficulty) 'fixedDifficulty': true,
    if (selfManagedSides) 'selfManagedSides': true,
  });
}
