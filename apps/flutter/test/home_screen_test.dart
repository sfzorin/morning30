// The home screen, drawn from the content inside the app and an empty store:
// what a newcomer sees with no network at all.
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/icons.dart';
import 'package:morning30/ui/widgets.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

Future<AppModel> startModel(WidgetTester tester, {required String lang, required DateTime now, Store? store}) async {
  late AppModel model;
  await tester.runAsync(() async {
    model = await AppModel.start(
      content: await Content.load(readContent),
      store: store ?? Store.memory(),
      deviceLanguages: [lang],
      now: () => now,
    );
  });
  return model;
}

void main() {
  testWidgets('a newcomer sees day 1 of the morning workout, in their language', (tester) async {
    tester.view.physicalSize = const Size(393, 2000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'ru-RU', now: DateTime(2026, 12, 7, 8));
    await tester.pumpWidget(MorningApp(model: model));

    for (final text in [
      'Доброе утро!',
      'Утренняя зарядка',
      'День 1',
      'Круги: 2',
      '20 упражнений',
      '≈ 14 мин',
      'Начать',
      'ЦИКЛ 1',
      'лёгкий день',
      '22 мин',
    ]) {
      expect(find.textContaining(text), findsWidgets, reason: text);
    }
    // Programs live on the program screen; the home screen is the day's workout.
    expect(find.text('ГОТОВЫЕ ПРОГРАММЫ'), findsNothing);
    expect(find.text('Мои программы'), findsNothing);
    expect(find.text('Добавить программу'), findsNothing);
    expect(find.text('Планка за 30 дней'), findsNothing);
    expect(find.text('0'), findsOneWidget); // the streak
    expect(find.text('Серия'), findsNothing); // the flame says it
    expect(find.bySemanticsLabel(RegExp('Серия')), findsWidgets);
    expect(find.text('Сегодня выполнено!'), findsNothing);
    // The month is folded into the streak row, which shows this week.
    expect(find.text('Декабрь 2026'), findsNothing);
    expect(find.text('Пн'), findsOneWidget);
    await tester.tap(find.byType(FlameMark).first);
    await tester.pump();
    expect(find.text('Декабрь 2026'), findsOneWidget);
    expect(find.text('Пн'), findsOneWidget); // the month's own weekdays, not the week's
    await tester.tap(find.byType(FlameMark).first);
    await tester.pump();
    expect(find.text('Декабрь 2026'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a finished workout moves the day, the streak and the calendar', (tester) async {
    tester.view.physicalSize = const Size(393, 2000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'en', now: DateTime(2026, 12, 7, 8));
    await tester.pumpWidget(MorningApp(model: model));
    expect(find.text('Day 1'), findsOneWidget);
    expect(find.text('Start'), findsOneWidget);

    model.complete(eventId: 'first', day: 1, startedAt: 0);
    await tester.pump();
    expect(find.text('Day 2'), findsOneWidget);
    expect(find.text('Repeat'), findsOneWidget);
    expect(find.text('Done for today!'), findsOneWidget);
    // The streak and day 1 of the cycle; today, a Monday, has its flame
    // in the week instead of its date.
    expect(find.text('1'), findsNWidgets(2));
    expect(find.text('7'), findsOneWidget); // day 7 of the cycle only
    expect(find.text('8'), findsNWidgets(2)); // tomorrow in the week, and day 8 of the cycle

    // The month opens under the streak with the 1st, and turns to the months around.
    await tester.tap(find.byType(FlameMark).first);
    await tester.pump();
    expect(find.text('1'), findsNWidgets(3));
    final buttons = find.byType(RoundButton); // settings, previous month, next month
    await tester.tap(buttons.at(2));
    await tester.pump();
    expect(find.text('January 2027'), findsOneWidget);
    await tester.tap(buttons.at(1));
    await tester.tap(buttons.at(1));
    await tester.pump();
    expect(find.text('November 2026'), findsOneWidget);
  });

  testWidgets('right-to-left languages lay the screen out from the right', (tester) async {
    tester.view.physicalSize = const Size(393, 2000);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'ar', now: DateTime(2026, 12, 7, 8));
    await tester.pumpWidget(MorningApp(model: model));
    expect(Directionality.of(tester.element(find.byType(Column).first)), TextDirection.rtl);
    expect(tester.takeException(), isNull);
  });
}
