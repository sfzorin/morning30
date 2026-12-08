// Replacing and removing exercises: the same results as the server's
// internal/content/edit.go, and what the app's model does with them.
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/edit.dart';
import 'package:morning30/content/models.dart';
import 'package:morning30/data/store.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

Future<AppModel> start() async => AppModel.start(
  content: await Content.load(readContent),
  store: Store.memory(),
  deviceLanguages: ['ru'],
  now: () => DateTime(2026, 12, 7, 8),
);

Days daysOf(Map<String, dynamic> j) =>
    j['all'] == true ? const Days.all() : Days.only(((j['list'] as List?) ?? const []).cast<int>());

void main() {
  test('programs change exactly as the server changes them', () async {
    final content = await Content.load(readContent);
    final cases = jsonDecode(File('test/fixtures/edits.json').readAsStringSync()) as List;
    var steps = 0;
    for (final c in cases.cast<Map<String, dynamic>>()) {
      var program = await content.programJson(c['program'] as String);
      for (final s in (c['steps'] as List).cast<Map<String, dynamic>>()) {
        final what = '${c['program']}: ${s['op']} ${s['id']} ${s['to'] ?? s['part']} ${s['days']}';
        final days = daysOf(s['days'] as Map<String, dynamic>);
        String? result;
        EditError? error;
        try {
          result = switch (s['op']) {
            'replace' => replaceInProgram(program, s['id'] as String, content.library[s['to']]!, days),
            'add' => addToProgram(
              program,
              content.library[s['id']]!,
              s['part'] as String,
              days,
              s['value'] as int? ?? 0,
            ),
            _ => removeFromProgram(program, s['id'] as String, s['part'] as String, days),
          };
        } on EditFailure catch (e) {
          error = e.error;
        }
        expect(error, switch (s['error']) {
          'empty' => EditError.emptyPart,
          'missing' => EditError.notInProgram,
          'days' => EditError.noDays,
          _ => null,
        }, reason: what);
        if (result != null) {
          expect(jsonDecode(result), jsonDecode(s['result'] as String), reason: what);
          program = result;
        }
        steps++;
      }
    }
    expect(steps, greaterThan(44));
  });

  test('the library lists what the site lists', () async {
    final content = await Content.load(readContent);
    final cases = jsonDecode(File('test/fixtures/library.json').readAsStringSync()) as List;
    expect(cases.length, greaterThan(100));
    for (final c in cases.cast<Map<String, dynamic>>()) {
      final names = await content.exerciseTexts(c['lang'] as String);
      final list = content.libraryList(
        names,
        group: c['group'] as String,
        query: c['query'] as String,
        noJumps: c['noJumps'] as bool,
      );
      expect(
        [for (final e in list) e.id],
        c['ids'],
        reason: '${c['lang']} "${c['query']}" ${c['group']} ${c['noJumps']}',
      );
    }
  });

  test('the replace screen offers what the site offers', () async {
    final content = await Content.load(readContent);
    final cases = jsonDecode(File('test/fixtures/similar.json').readAsStringSync()) as Map<String, dynamic>;
    expect(cases.length, content.library.length);
    for (final e in cases.entries) {
      final similar = content.similar(e.key);
      List<String> ids(List<ExerciseDef> list) => [for (final d in list) d.id];
      final want = e.value as Map<String, dynamic>;
      expect(ids(similar.easier), want['easier'], reason: '${e.key} easier');
      expect(ids(similar.same), want['same'], reason: '${e.key} alike');
      expect(ids(similar.harder), want['harder'], reason: '${e.key} harder');
    }
  });

  test('the first change makes the morning workout a program of the user', () async {
    final m = await start();
    expect(m.selected, isEmpty);
    final first = m.program.days[0].items.first.id;
    final other = m.content.similar(first).same.first.id;
    final nextDay = [for (final it in m.program.days[1].items) it.id];

    await m.replaceExercise(first, other, Days.one(1));

    expect(m.program.days[0].items.first.id, other);
    expect([for (final it in m.program.days[1].items) it.id], nextDay);
    expect(m.selected, hasLength(1));
    expect(m.selected.single.current, isTrue);
    expect(m.selected.single.edited, isTrue);
    expect(m.programTitle, 'Утренняя зарядка');
    expect(m.workout(1).items.where((it) => it.slot == Slot.main).first.exerciseId, other);
  });

  test('a changed program keeps its name, day and settings', () async {
    final m = await start();
    await m.selectReady('plank30');
    m.setRounds(3);
    await m.renameProgram('Моя планка');
    final warm = m.program.warmup.first.id;

    await m.removeExercise(warm, Slot.warmup, const Days.all());

    expect(m.programTitle, 'Моя планка');
    expect(m.rounds, 3);
    expect(m.program.warmup.any((it) => it.id == warm), isFalse);
    expect(m.selected.where((p) => p.current).single.name, 'Моя планка');
    // Leaving and coming back brings the changed program.
    await m.selectReady('homewalking');
    await m.selectReady('plank30');
    expect(m.program.warmup.any((it) => it.id == warm), isFalse);
  });

  test('the last exercise of a part stays, and nothing is saved', () async {
    final m = await start();
    await m.selectReady('plank30');
    final ids = [for (final it in m.program.cooldown) it.id];
    for (final id in ids.skip(1)) {
      await m.removeExercise(id, Slot.cooldown, Days.one(1));
    }
    final before = m.store.activeProgram;

    await expectLater(
      m.removeExercise(ids.first, Slot.cooldown, Days.one(1)),
      throwsA(isA<EditFailure>().having((e) => e.error, 'error', EditError.emptyPart)),
    );

    expect(m.store.activeProgram, before);
    expect([for (final it in m.program.cooldownFor(0)) it.id], [ids.first]);
    expect(m.program.cooldownFor(1).length, ids.length);
  });

  test('a workout interrupted before a change is not offered again', () async {
    final m = await start();
    await m.selectReady('plank30');
    m.saveCheckpoint(1, m.position, {'index': 2});
    expect(m.resumeDay, 1);

    final first = m.program.days[0].items.first.id;
    await m.replaceExercise(first, m.content.similar(first).same.first.id, Days.one(1));

    expect(m.resumeDay, isNull);
  });
}
