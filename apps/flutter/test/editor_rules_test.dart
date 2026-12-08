// The day editor's changes and the reading of imported programs: the same
// results as the server's editor (segments/pages) and its ParseResolved.
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/editor.dart';
import 'package:morning30/data/store.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

Future<AppModel> start() async => AppModel.start(
  content: await Content.load(readContent),
  store: Store.memory(),
  deviceLanguages: ['ru'],
  now: () => DateTime(2026, 12, 7, 8),
);

void main() {
  test('the editor changes programs exactly as the server does', () async {
    final content = await Content.load(readContent);
    final cases = jsonDecode(File('test/fixtures/editor.json').readAsStringSync()) as List;
    var steps = 0;
    for (final c in cases.cast<Map<String, dynamic>>()) {
      var program = await content.programJson(c['program'] as String);
      for (final s in (c['steps'] as List).cast<Map<String, dynamic>>()) {
        final day = s['day'] as int;
        final list = s['target'] as String;
        final index = s['index'] as int;
        final def = content.library[s['id']];
        final next = switch (s['op']) {
          'replace' => def == null ? program : replaceAt(program, day, list, index, def, content.library),
          'value' => setValueAt(program, day, list, index, s['value'] as int? ?? 0),
          'up' => moveAt(program, day, list, index, -1),
          'down' => moveAt(program, day, list, index, 1),
          'remove' => removeAt(program, day, list, index),
          'add' => def == null ? program : addTo(program, day, list, def),
          _ => throw StateError('unknown step ${s['op']}'),
        };
        // The text itself must match, so an unchanged draft is seen as such.
        expect(next, s['result'], reason: '${c['program']} step $steps: ${s['op']} $list day $day row $index');
        program = next;
        steps++;
      }
    }
    expect(steps, greaterThan(60));
  });

  test('imported programs are read, repaired and refused as on the server', () async {
    final m = await start();
    final demo = await m.content.programJson(m.content.defaultProgram);
    final cases = jsonDecode(File('test/fixtures/imports.json').readAsStringSync()) as List;
    var accepted = 0;
    for (final c in cases.cast<Map<String, dynamic>>()) {
      final raw = c['raw'] as String;
      final what = raw.length > 90 ? '${raw.substring(0, 90)}…' : raw;
      if (c['error'] == true) {
        await expectLater(m.importProgram(raw), throwsFormatException, reason: what);
        continue;
      }
      // Read alone it differs from the server's text only by the name, which
      // is cleaned when the program is kept.
      final read = jsonDecode(readProgram(raw.trim(), demo: demo)) as Map<String, dynamic>;
      final want = jsonDecode(c['result'] as String) as Map<String, dynamic>;
      expect(read..remove('name'), want..remove('name'), reason: what);

      final before = m.selected.length;
      await m.importProgram(raw);
      accepted++;
      final current = m.selected.where((p) => p.current).single;
      expect(m.selected, hasLength(before + 1), reason: what);
      expect(current.name, c['name'], reason: what);
      expect(current.source, c['source'] ?? '', reason: what);
      expect(current.day, 1, reason: what);
      expect(jsonDecode(m.store.activeProgram), jsonDecode(c['result'] as String), reason: what);
    }
    expect(accepted, greaterThan(15));
  });

  test('a refused import changes nothing', () async {
    final m = await start();
    await m.selectReady('plank30');
    final before = m.store.activeProgram;
    await expectLater(m.importProgram('{"days":"x"}'), throwsFormatException);
    expect(m.store.activeProgram, before);
    expect(m.selected, hasLength(1));
  });

  test('saving the editor keeps the day, the name and the settings', () async {
    final m = await start();
    await m.selectReady('plank30');
    m.setRounds(3);
    final draft = addTo(await m.programFile(), 4, EditorList.dayMain, m.content.library['W01']!);

    await m.saveProgram(draft);

    expect(m.program.days[3].items.last.id, 'W01');
    expect(m.program.days[2].items.any((it) => it.id == 'W01'), isFalse);
    expect(m.programTitle, 'Планка за 30 дней');
    expect(m.rounds, 3);
    expect(m.selected.single.edited, isTrue);
  });

  test('the first save makes the morning workout a program of the user', () async {
    final m = await start();
    expect(m.selected, isEmpty);
    final draft = removeAt(await m.programFile(), 1, EditorList.warmup, 0);

    await m.saveProgram(draft);

    expect(m.selected.single.current, isTrue);
    expect(m.programTitle, 'Утренняя зарядка');
    expect(jsonDecode(m.store.activeProgram)['warmup'], (jsonDecode(draft) as Map)['warmup']);
  });
}
