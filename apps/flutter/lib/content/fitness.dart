/// The self-test and what it says: the fitness index from 0 to 100, the
/// weight among the WHO zones, and the program to start with. The same rules
/// as the server's internal/fitness, with its reference values read from
/// `fitness.json`, which the server's code writes.
library;

import 'dart:math' as math;

/// Concerns a person can mark in "About you", in screen order.
const concernKeys = ['back', 'knees', 'pressure', 'feet'];

/// The ages a profile accepts, in whole years.
const minAge = 3;
const maxAge = 110;

/// The reference values the index and the weight zones are computed with.
class FitnessTables {
  FitnessTables.fromJson(Map<String, dynamic> j)
    : men = _rows(j['men']),
      women = _rows(j['women']),
      boys = _rows(j['boys']),
      girls = _rows(j['girls']),
      whoBoys = _rows(j['whoBoys']),
      whoGirls = _rows(j['whoGirls']),
      whoFirst = j['whoFirst'] as int,
      adultBmi = [for (final v in j['adultBmi'] as List) (v as num).toDouble()],
      max = (j['max'] as List).cast<int>();

  static List<List<double>> _rows(Object? rows) => [
    for (final row in rows as List) [for (final v in row as List) (v as num).toDouble()],
  ];

  /// Push-ups, chair stands, plank seconds and pull-ups by age band.
  final List<List<double>> men, women, boys, girls;

  /// The BMI at the four borders between the weight zones, by month of age
  /// from [whoFirst].
  final List<List<double>> whoBoys, whoGirls;
  final int whoFirst;
  int get whoLast => whoFirst + whoBoys.length - 1;
  final List<double> adultBmi;

  /// The highest result of each exercise.
  final List<int> max;
}

/// Results of one test; a negative value means the exercise was skipped.
class FitnessResults {
  const FitnessResults(this.pushUps, this.squats, this.plankSec, this.pullUps);

  final int pushUps;

  /// Chair stands in 30 seconds; the test was squats in one minute before
  /// and the stored name stayed.
  final int squats;
  final int plankSec;
  final int pullUps;

  List<int> get values => [pushUps, squats, plankSec, pullUps];

  /// The number of exercises with a result, zero included.
  int get count => values.where((v) => v >= 0).length;
  bool get done => count > 0;

  /// Keeps the results in a sane range: a typo must not give 100 points.
  FitnessResults clamp(FitnessTables t) {
    int c(int v, int max) => v < 0 ? -1 : math.min(v, max);
    return FitnessResults(c(pushUps, t.max[0]), c(squats, t.max[1]), c(plankSec, t.max[2]), c(pullUps, t.max[3]));
  }

  @override
  bool operator ==(Object other) => other is FitnessResults && '$values' == '${other.values}';

  @override
  int get hashCode => Object.hashAll(values);
}

/// The age on a day from a year and month of birth: whole years and months.
/// Without a month the person counts as born in the middle of the year for
/// the months, and the age is the plain difference of years.
(int years, int months) ageOn(int birthYear, int birthMonth, DateTime now) {
  if (birthYear <= 0) return (0, 0);
  var years = now.year - birthYear;
  int months;
  if (birthMonth < 1 || birthMonth > 12) {
    months = years * 12 + now.month - 6;
  } else {
    months = years * 12 + now.month - birthMonth;
    years = months ~/ 12;
  }
  if (years < 0 || months < 0) return (0, 0);
  return (years, months);
}

/// Whether a year and month of birth can be kept: a month of 1..12 or none,
/// and a year that makes the person [minAge]..[maxAge] or none.
bool validBirth(int year, int month, DateTime now) {
  if (month < 0 || month > 12) return false;
  final age = now.year - year;
  return year == 0 || (age >= minAge && age <= maxAge);
}

/// The weight zones, from too light to too heavy.
abstract final class Zone {
  static const redLow = -2;
  static const yellowLow = -1;
  static const green = 0;
  static const yellowHigh = 1;
  static const redHigh = 2;
}

/// Where a person's weight stands among the zones.
class WeightScale {
  const WeightScale({
    required this.kg,
    required this.zone,
    required this.bounds,
    required this.within,
    required this.points,
  });

  final int kg;

  /// [Zone.redLow] .. [Zone.redHigh].
  final int zone;

  /// The kilograms at the four borders between the zones, for the height.
  final List<int> bounds;

  /// 0..1 through the zone, from its lighter end.
  final double within;

  /// What the weight takes off the index.
  final int points;
}

/// Lost by the far end of a yellow zone, and on top of that deep in a red one.
const _yellowPoints = 5.0;
const _redPoints = 15.0;

/// A red zone counts up to this many widths of the yellow zone next to it.
const _redReach = 1.5;

/// What the person tells about themselves, with the age counted on a day.
class FitnessProfile {
  const FitnessProfile({
    this.child = false,
    this.sex = 'm',
    this.birthYear = 0,
    this.birthMonth = 0,
    this.age = 0,
    this.months = 0,
    this.height = 0,
    this.weight = 0,
    this.concerns = const [],
  });

  /// The program is for a child: the figure is a boy or a girl.
  final bool child;

  /// m | f | b | g, as the figure.
  final String sex;
  final int birthYear;
  final int birthMonth;

  /// Whole years and months today; 0 when not known.
  final int age;
  final int months;

  /// Centimetres and kilograms; 0 when not given.
  final int height;
  final int weight;
  final List<String> concerns;

  bool has(String concern) => concerns.contains(concern);
  bool get female => sex == 'f' || sex == 'g';
  bool get hasAge => age >= minAge && age <= maxAge;

  /// The profile with its age counted on [now].
  FitnessProfile aged(DateTime now) {
    final (years, months) = ageOn(birthYear, birthMonth, now);
    return FitnessProfile(
      child: child,
      sex: sex,
      birthYear: birthYear,
      birthMonth: birthMonth,
      age: years,
      months: months,
      height: height,
      weight: weight,
      concerns: concerns,
    );
  }

  List<double> _norm(FitnessTables t) {
    if (child) {
      var band = 1;
      if (age > 0 && age <= 9) {
        band = 0;
      } else if (age >= 14) {
        band = 2;
      }
      return female ? t.girls[band] : t.boys[band];
    }
    var band = 1;
    if (age > 0 && age < 30) {
      band = 0;
    } else if (age >= 60) {
      band = 4;
    } else if (age >= 50) {
      band = 3;
    } else if (age >= 40) {
      band = 2;
    }
    return female ? t.women[band] : t.men[band];
  }

  /// The body-mass index, or 0 when the height or the weight is missing.
  double get bmi {
    if (height < 80 || weight < 15) return 0;
    final h = height / 100;
    return weight / (h * h);
  }

  List<double>? _zoneBorders(FitnessTables t) {
    if (!hasAge) return null;
    var m = months == 0 ? age * 12 + 6 : months;
    m = math.max(m, t.whoFirst);
    if (m > t.whoLast) return t.adultBmi;
    return (female ? t.whoGirls : t.whoBoys)[m - t.whoFirst];
  }

  /// The weight among the zones; null while the age, the height or the
  /// weight is not known.
  WeightScale? weightScale(FitnessTables t) {
    final bmi = this.bmi;
    final b = _zoneBorders(t);
    if (bmi == 0 || b == null) return null;
    final h = height / 100;
    double unit(double v) => math.max(0, math.min(1, v));
    int zone;
    double within;
    var points = 0.0;
    if (bmi < b[0]) {
      final depth = unit((b[0] - bmi) / (_redReach * (b[1] - b[0])));
      zone = Zone.redLow;
      within = 1 - depth;
      points = _yellowPoints + _redPoints * depth;
    } else if (bmi < b[1]) {
      zone = Zone.yellowLow;
      within = (bmi - b[0]) / (b[1] - b[0]);
      points = _yellowPoints * (1 - within);
    } else if (bmi < b[2]) {
      zone = Zone.green;
      within = (bmi - b[1]) / (b[2] - b[1]);
    } else if (bmi < b[3]) {
      zone = Zone.yellowHigh;
      within = (bmi - b[2]) / (b[3] - b[2]);
      points = _yellowPoints * within;
    } else {
      final depth = unit((bmi - b[3]) / (_redReach * (b[3] - b[2])));
      zone = Zone.redHigh;
      within = depth;
      points = _yellowPoints + _redPoints * depth;
    }
    return WeightScale(
      kg: weight,
      zone: zone,
      bounds: [for (final border in b) (border * h * h).round()],
      within: within,
      points: points.round(),
    );
  }

  /// What the weight takes off the index: nothing in the green zone or while
  /// the weight cannot be judged.
  int weightPoints(FitnessTables t) => weightScale(t)?.points ?? 0;
}

/// The zones of one result against the typical one for the age and sex.
abstract final class ResultZone {
  static const low = 0;
  static const below = 1;
  static const norm = 2;
  static const above = 3;
}

/// Where the zones above the lowest start, as parts of the typical result.
const _resultBorders = [.5, .8, 1.25];

/// Where one result stands among the zones.
class ResultScale {
  const ResultScale({required this.value, required this.zone, required this.bounds, required this.within});

  final int value;

  /// [ResultZone.low] .. [ResultZone.above].
  final int zone;

  /// The lowest result of each zone above the lowest.
  final List<int> bounds;

  /// 0..1 through the zone; the top zone ends at twice the typical result.
  final double within;
}

ResultScale _scale(int v, double typical, double step) {
  final bounds = <int>[];
  var zone = 0;
  for (final (i, part) in _resultBorders.indexed) {
    // The epsilon keeps a whole-number border (.8 × 20) from rounding up past it.
    final b = math.max(1, ((part * typical / step - 1e-9).ceil() * step).toInt());
    bounds.add(b);
    if (v >= b) zone = i + 1;
  }
  final lo = zone > 0 ? bounds[zone - 1] : 0;
  final hi = zone < 3 ? bounds[zone] : math.max(2 * typical, bounds[2] + step).toInt();
  final within = hi > lo ? ((v - lo) / (hi - lo)).clamp(0.0, 1.0) : .5;
  return ResultScale(value: v, zone: zone, bounds: bounds, within: within);
}

/// Each exercise of a test among the zones, in the order push-ups, chair
/// stands, plank, pull-ups; null for a skipped one, and for all of them
/// while the age is not known.
List<ResultScale?> resultScales(FitnessProfile p, FitnessResults r, FitnessTables t) {
  if (!p.hasAge) return const [null, null, null, null];
  final n = p._norm(t);
  return [
    for (final (i, v) in r.values.indexed)
      if (v < 0) null else _scale(v, n[i], i == 2 ? 5 : 1),
  ];
}

/// The index of four measured exercises from 0 to 100 for the person's age
/// band; null without an age or with an exercise skipped.
int? fitnessIndex(FitnessProfile p, FitnessResults r, FitnessTables t) {
  if (!p.hasAge || r.count != 4) return null;
  final n = p._norm(t);
  double points(int v, double typical) => math.min(100, 50 * v / typical);
  final sum = points(r.pushUps, n[0]) + points(r.squats, n[1]) + points(r.plankSec, n[2]) + points(r.pullUps, n[3]);
  return (sum / 4).round();
}

/// An index of the exercises lowered by the weight's points.
int withWeight(int index, int points) => math.max(0, index - points);

/// low | fair | good | great.
String fitnessLevel(int index) {
  if (index >= 75) return 'great';
  if (index >= 55) return 'good';
  if (index >= 35) return 'fair';
  return 'low';
}

/// Where a program starts: which ready program, how hard, how many rounds.
class FitnessPlan {
  const FitnessPlan(this.program, this.level, this.rounds);

  final String program;

  /// Difficulty, -3..3.
  final int level;
  final int rounds;
}

/// The program and its starting load for an index with the weight counted
/// in; without an index the load stays at the defaults.
FitnessPlan recommendPlan(FitnessProfile p, int? index) {
  var level = 0;
  var rounds = 2;
  if (index != null) {
    switch (fitnessLevel(index)) {
      case 'low':
        level = -2;
      case 'good':
        level = 1;
      case 'great':
        level = 2;
        rounds = 3;
    }
  }
  if (!p.child && p.bmi >= 32) level--;
  if (p.has('knees')) level--;
  if (p.has('pressure') || (!p.child && p.age >= 60)) {
    level = math.min(level, 0);
    rounds = math.min(rounds, 2);
  }
  return FitnessPlan(_program(p), level.clamp(-3, 3), rounds);
}

String _program(FitnessProfile p) {
  if (p.child) {
    if (p.has('back')) return 'kidsposture';
    if (p.has('feet')) return 'kidsfeet';
    return 'kids30';
  }
  if (p.has('back')) return 'backcare';
  if (p.has('feet')) return 'feet';
  if (p.has('pressure') || p.age >= 50) return 'age50';
  return 'demo';
}

/// The known concerns of a comma-separated list, in screen order.
List<String> parseConcerns(String s) {
  final parts = {for (final part in s.split(',')) part.trim()};
  return [
    for (final c in concernKeys)
      if (parts.contains(c)) c,
  ];
}
