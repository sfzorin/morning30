// The self-test's index, the weight zones and the recommended program,
// compared with what the server's own code works out (fitness.json).
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/content/fitness.dart';

void main() {
  final tables = FitnessTables.fromJson(
    jsonDecode(File('assets/content/fitness.json').readAsStringSync()) as Map<String, dynamic>,
  );
  final fixture = jsonDecode(File('test/fixtures/fitness.json').readAsStringSync()) as Map<String, dynamic>;

  test('scores every person and test as the server does', () {
    final cases = fixture['cases'] as List;
    expect(cases.length, greaterThan(1000));
    for (final c in cases.cast<Map<String, dynamic>>()) {
      final j = c['profile'] as Map<String, dynamic>;
      final p = FitnessProfile(
        child: j['child'] as bool,
        sex: j['sex'] as String,
        age: j['age'] as int,
        months: j['months'] as int,
        height: j['height'] as int,
        weight: j['weight'] as int,
        concerns: (j['concerns'] as List).cast<String>(),
      );
      final r = (c['results'] as List).cast<int>();
      final results = FitnessResults(r[0], r[1], r[2], r[3]);
      final why = '$j $r';

      final index = fitnessIndex(p, results, tables);
      expect(index, c['index'], reason: why);
      final w = p.weightScale(tables);
      final want = c['weight'] as Map<String, dynamic>?;
      expect(w == null, want == null, reason: why);
      if (w != null && want != null) {
        expect(w.zone, want['zone'], reason: why);
        expect(w.bounds, (want['bounds'] as List).cast<int>(), reason: why);
        expect(w.within, closeTo((want['within'] as num).toDouble(), 1e-9), reason: why);
        expect(w.points, want['points'], reason: why);
      }
      final scales = resultScales(p, results, tables);
      for (final (i, want) in (c['scales'] as List).indexed) {
        final got = scales[i];
        expect(got == null, want == null, reason: '$why exercise $i');
        if (got != null && want is Map<String, dynamic>) {
          expect(got.zone, want['zone'], reason: '$why exercise $i');
          expect(got.bounds, (want['bounds'] as List).cast<int>(), reason: '$why exercise $i');
          expect(got.within, closeTo((want['within'] as num).toDouble(), 1e-9), reason: '$why exercise $i');
        }
      }
      final total = index == null ? null : withWeight(index, p.weightPoints(tables));
      expect(total, c['total'], reason: why);
      if (total != null) expect(fitnessLevel(total), c['level'], reason: why);
      final plan = recommendPlan(p, total);
      final wantPlan = c['plan'] as Map<String, dynamic>;
      expect(
        [plan.program, plan.level, plan.rounds],
        [wantPlan['Program'], wantPlan['Level'], wantPlan['Rounds']],
        reason: why,
      );
    }
  });

  test('turns a year and month of birth into an age as the server does', () {
    for (final c in (fixture['ages'] as List).cast<Map<String, dynamic>>()) {
      final now = DateTime.parse(c['now'] as String);
      final (years, months) = ageOn(c['year'] as int, c['month'] as int, now);
      expect([years, months], [c['years'], c['months']], reason: '$c');
      expect(validBirth(c['year'] as int, c['month'] as int, now), c['valid'], reason: '$c');
    }
  });

  test('keeps results in range and reads concerns', () {
    expect(const FitnessResults(500, -7, 5000, 3).clamp(tables), const FitnessResults(200, -1, 1200, 3));
    expect(const FitnessResults(-1, -1, 0, -1).count, 1);
    expect(parseConcerns(' feet,mood ,back'), ['back', 'feet']);
  });
}
