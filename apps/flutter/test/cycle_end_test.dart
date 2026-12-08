// The 30 days done: home offers the self-test before the next cycle, and
// each scale of the result opens into the history of its measurements.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/fitness.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/fitness/fitness_screens.dart';
import 'package:morning30/ui/icons.dart';

import 'home_screen_test.dart' show readContent;

void main() {
  testWidgets('after day 30 home offers the test, and each scale opens into its history', (tester) async {
    tester.view.physicalSize = const Size(402, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    var clock = DateTime(2026, 11, 7, 8);
    late AppModel model;
    await tester.runAsync(() async {
      model = await AppModel.start(
        content: await Content.load(readContent),
        store: Store.memory(),
        deviceLanguages: const ['ru-RU'],
        now: () => clock,
      );
    });
    model.setFigure('m');
    model.setProfileNumber('birth_year', '1984');
    model.setProfileNumber('height', '175');
    model.setProfileNumber('weight', '78');
    // A test on the first morning, then the 30 days.
    model.recordFitnessTest(const FitnessResults(12, 10, 40, 2));
    for (var day = 1; day <= 30; day++) {
      clock = DateTime(2026, 11, 7 + day, 8);
      model.complete(eventId: 'day-$day', day: day, startedAt: day - 1);
    }
    expect(model.position, 30);

    await tester.pumpWidget(MorningApp(model: model));
    await tester.pumpAndSettle();
    for (final text in ['30 дней позади', 'Посмотрите, как изменилась форма', 'Пройти тест', 'Начать цикл 2']) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    expect(find.text('День 1'), findsNothing);
    await tester.tap(find.text('Пройти тест'));
    await tester.pumpAndSettle();
    expect(find.text('Тест'), findsOneWidget);

    // Tested again after the 30 days, a lighter weight entered: home goes
    // back to day 1, and every scale has two points to show.
    clock = clock.add(const Duration(hours: 1));
    model.recordFitnessTest(const FitnessResults(21, 15, 63, 4));
    model.setProfileNumber('weight', '76');
    expect([for (final w in model.store.weightLog()) w.kg], [78, 76]);
    await tester.pumpWidget(const SizedBox());
    await tester.pumpWidget(MorningApp(model: model));
    await tester.pumpAndSettle();
    expect(find.text('30 дней позади'), findsNothing);
    expect(find.text('День 1'), findsOneWidget);
    FitnessResultScreen.open(tester.element(find.text('День 1')), model, fromSettings: false);
    await tester.pumpAndSettle();
    final arrows = find.byWidgetPredicate((w) => w is AppIcon && w.name == 'expand');
    final charts = find.byWidgetPredicate((w) => w.runtimeType.toString() == '_HistoryChart');
    expect(arrows, findsNWidgets(6));
    expect(charts, findsNothing);
    // The arrow opens the plank's history, and closes it again.
    await tester.tap(find.text('Планка'));
    await tester.pumpAndSettle();
    expect(charts, findsOneWidget);
    await tester.tap(find.text('Планка'));
    await tester.pumpAndSettle();
    expect(charts, findsNothing);
    // The weight's history: the two days it was entered.
    await tester.tap(find.text('Вес'));
    await tester.pumpAndSettle();
    expect(charts, findsOneWidget);
  });
}
