// The app must build exactly the sessions the server builds. The expected
// results are written by `go run ./cmd/appcontent` from the server's own code.
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/workout.dart';
import 'package:morning30/content/models.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

void main() {
  late Content content;
  setUpAll(() async => content = await Content.load(readContent));

  test('every ready program builds the same sessions as the server', () async {
    final fixtures = jsonDecode(File('test/fixtures/workouts.json').readAsStringSync()) as Map<String, dynamic>;
    final cases = fixtures['workouts'] as List;
    expect(cases.length, greaterThan(1000));
    for (final c in cases.cast<Map<String, dynamic>>()) {
      final program = await content.program(c['program'] as String);
      final built = buildWorkout(
        program,
        content.library,
        day: c['day'] as int,
        level: c['level'] as int,
        rounds: c['rounds'] as int,
        rests: Rests(warmup: c['warmupRest'] as int, main: c['mainRest'] as int, cooldown: c['cooldownRest'] as int),
      );
      expect(
        jsonEncode(built.toJson()),
        jsonEncode(c['workout']),
        reason: '${c['program']} day ${c['day']} level ${c['level']} rounds ${c['rounds']}',
      );
    }
  });

  test('light days and newcomer minutes match the server', () async {
    final fixtures = jsonDecode(File('test/fixtures/workouts.json').readAsStringSync()) as Map<String, dynamic>;
    for (final c in (fixtures['lightDays'] as List).cast<Map<String, dynamic>>()) {
      final program = await content.program(c['program'] as String);
      final shown = [
        for (var d = 1; d <= totalDays; d++) minutes(buildWorkout(program, content.library, day: d).estSec),
      ];
      expect(shown, c['minutes'], reason: '${c['program']} minutes');
      expect(lightDays(shown).toList()..sort(), c['light'], reason: '${c['program']} light days');
      final meta = content.ready(c['program'] as String)!;
      expect([meta.firstMin, meta.peakMin], [shown[0], shown[totalDays - 2]], reason: '${c['program']} span');
    }
  });

  test('counted phrases use the plural form of each language', () async {
    final cases = jsonDecode(File('test/fixtures/plurals.json').readAsStringSync()) as List;
    for (final c in cases.cast<Map<String, dynamic>>()) {
      final strings = await content.strings(c['lang'] as String);
      expect(strings.tn(c['key'] as String, c['n'] as int), c['text'], reason: '${c['lang']} ${c['n']}');
    }
  });

  test('every language of the manifest has its strings and a full calendar', () async {
    expect(content.languages.length, 28);
    for (final l in content.languages) {
      final s = await content.strings(l.code);
      expect(s.t('home.start'), isNot('home.start'));
      expect([for (var m = 1; m <= 12; m++) s.month(m)], everyElement(isNotEmpty));
      expect([for (var d = 0; d < 7; d++) s.weekday(d)], everyElement(isNotEmpty));
    }
  });
}
