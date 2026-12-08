// Settings and the self-test as the user meets them: "About you" filled in
// from the home screen, the test run through with its timers, the result
// with the weight scale, and the recommended program started from it.
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/content/fitness.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/workout/workout_screen.dart';

import 'home_screen_test.dart' show startModel;
import 'workout_screen_test.dart' show Voice, clockOf;

void main() {
  testWidgets('"About you" keeps each value, refuses impossible ones, and the reset asks first', (tester) async {
    tester.view.physicalSize = const Size(402, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'ru-RU', now: DateTime(2026, 12, 7, 8));
    await tester.pumpWidget(MorningApp(model: model));
    await tester.tap(find.bySemanticsLabel('Настройки'));
    await tester.pumpAndSettle();
    for (final text in [
      'Настройки',
      'О СЕБЕ',
      'Год и месяц рождения',
      'Рост, см',
      'Вес, кг',
      'Мужчина',
      'Девочка',
      'Что беспокоит',
      'Оценка физической формы',
      'Пройти тест',
      'Голосовые подсказки',
      'Нормально',
      'АККАУНТ',
      'Русский',
      'Политика конфиденциальности',
      'Поддержка',
      'Сбросить прогресс',
    ]) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    // Nothing is said about a test before the first one.
    expect(find.textContaining('из 100'), findsNothing);

    Future<void> type(int field, String text) async {
      await tester.enterText(find.byType(EditableText).at(field), text);
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pump();
    }

    await type(0, '1900');
    expect(find.text('Проверьте год и месяц рождения.'), findsOneWidget);
    expect(model.profile.birthYear, 0);
    await type(0, '1984');
    expect(find.text('Проверьте год и месяц рождения.'), findsNothing);
    await type(1, '9');
    await type(2, '175');
    await type(3, '84');
    expect(model.profile.age, 42);
    expect(model.profile.height, 175);
    expect(model.profile.weight, 84);

    await tester.tap(find.text('Девочка'));
    await tester.tap(find.text('Колени'));
    await tester.pump();
    expect(model.figure, 'g');
    expect(model.profile.child, isTrue);
    expect(model.profile.concerns, ['knees']);
    // A program for adults no longer changes the figure the person chose.
    await model.selectReady('demo');
    expect(model.figure, 'g');

    await tester.tap(find.text('Нормально'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Минимум'));
    await tester.pumpAndSettle();
    expect(model.voiceMode, 'min');

    await type(4, '  Сергей  ');
    expect(model.name, 'Сергей');

    model.complete(eventId: 'one', day: 1, startedAt: 0);
    await tester.tap(find.text('Сбросить прогресс'));
    await tester.pump();
    expect(find.text('Сбросить весь прогресс? Отменить нельзя.'), findsOneWidget);
    await tester.tap(find.text('Отмена'));
    await tester.pump();
    expect(model.position, 1);
    await tester.tap(find.text('Сбросить прогресс'));
    await tester.pump();
    await tester.tap(find.text('Да, сбросить'));
    await tester.pumpAndSettle();
    expect(model.position, 0);
    expect(model.activity, isEmpty);
    expect(find.text('Доброе утро, Сергей!'), findsOneWidget);
  });

  testWidgets('the test is run through with its timers and opens the result', (tester) async {
    tester.view.physicalSize = const Size(402, 874);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'ru-RU', now: DateTime(2026, 12, 7, 8));
    await tester.runAsync(() => model.content.exerciseTexts('ru'));
    model.setProfileNumber('birth_year', '1984');
    model.setProfileNumber('birth_month', '9');
    model.setProfileNumber('height', '175');
    model.setProfileNumber('weight', '84');
    final voice = Voice();
    var beeps = 0;
    final awake = <bool>[];
    await tester.pumpWidget(
      MorningApp(
        model: model,
        devices: WorkoutDevices(
          speaker: (_) => voice,
          keepAwake: awake.add,
          beep: () => beeps++,
          clock: clockOf(tester),
        ),
      ),
    );
    await tester.tap(find.bySemanticsLabel('Настройки'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Пройти тест'));
    await tester.pumpAndSettle();

    // Push-ups: counted and entered.
    expect(find.text('Тест'), findsOneWidget);
    expect(find.text('Отжимания'), findsOneWidget);
    expect(find.text('Сколько сможете без остановки'), findsOneWidget);
    expect(voice.said.last, 'Отжимания. Сколько сможете без остановки');
    expect(find.text('Запустить таймер'), findsNothing);
    await tester.tap(find.text('Готово')); // nothing entered yet
    await tester.pump();
    expect(find.text('Отжимания'), findsOneWidget);
    await tester.enterText(find.byType(EditableText), '20');
    await tester.pump();
    await tester.tap(find.bySemanticsLabel('+'));
    await tester.pump();
    expect(find.text('21'), findsOneWidget);
    await tester.tap(find.text('Готово'));
    await tester.pumpAndSettle();

    // Squats: a minute counted down, then the count entered.
    expect(find.text('Сколько успеете за минуту'), findsOneWidget);
    await tester.tap(find.text('Запустить таймер'));
    await tester.pump();
    expect(voice.said.last, 'Старт');
    expect(find.text('1:00'), findsOneWidget);
    expect(find.text('Готово'), findsNothing);
    await tester.pump(const Duration(seconds: 2));
    expect(find.text('0:58'), findsOneWidget);
    await tester.pump(const Duration(seconds: 59));
    expect(beeps, 1);
    expect(voice.said.last, 'Стоп');
    expect(awake, [true, false]);
    await tester.enterText(find.byType(EditableText), '30');
    await tester.pump();
    await tester.tap(find.text('Готово'));
    await tester.pumpAndSettle();

    // The plank: the time held is written in by itself.
    expect(find.text('секунд'), findsOneWidget);
    await tester.tap(find.text('Запустить таймер'));
    await tester.pump(const Duration(seconds: 63));
    expect(find.text('1:03'), findsOneWidget);
    await tester.tap(find.text('Стоп'));
    await tester.pump();
    expect(find.text('63'), findsOneWidget);
    await tester.tap(find.text('Готово'));
    await tester.pumpAndSettle();

    // Back returns to the plank with its time; pull-ups follow.
    await tester.tap(find.text('Назад'));
    await tester.pumpAndSettle();
    expect(find.text('63'), findsOneWidget);
    await tester.tap(find.text('Готово'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(EditableText), '4');
    await tester.pump();
    await tester.tap(find.text('Готово'));
    await tester.pumpAndSettle();

    final p = model.profile;
    final scale = p.weightScale(model.content.fitness)!;
    final index = withWeight(
      fitnessIndex(p, const FitnessResults(21, 30, 63, 4), model.content.fitness)!,
      scale.points,
    );
    expect(scale.zone, Zone.yellowHigh);
    for (final text in [
      'Ваша форма',
      '$index',
      'из 100',
      'Средняя',
      'Отжимания',
      '21',
      'Приседания за минуту',
      '30',
      '1:03',
      'Подтягивания',
      '4',
      'Вес',
      '84 кг',
      '49',
      '57',
      '77',
      '92 кг',
      'Пройти тест',
      'Утренняя зарядка',
      'Начать',
    ]) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    expect(find.textContaining('2 круга'), findsOneWidget);
    // The five zones of the weight scale are drawn, not only its mark.
    final zones = find.byWidgetPredicate(
      (w) =>
          w is DecoratedBox &&
          w.decoration is ShapeDecoration &&
          (w.decoration as ShapeDecoration).shape is StadiumBorder,
    );
    final drawn = zones.evaluate().where((zone) => zone.size!.height == 8 && zone.size!.width > 20);
    expect(drawn, hasLength(5));

    // Back on settings, the summary leads to the result.
    await tester.tap(find.bySemanticsLabel('Настройки'));
    await tester.pumpAndSettle();
    expect(find.text('$index · Средняя'), findsOneWidget);

    // "Start" switches to the recommended program and opens its workout.
    await tester.tap(find.text('$index · Средняя'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Начать'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 400));
    expect(find.byType(WorkoutScreen), findsOneWidget);
    expect(model.currentSource, 'demo');
  });

  testWidgets('a test with every exercise skipped keeps nothing', (tester) async {
    tester.view.physicalSize = const Size(402, 874);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'en', now: DateTime(2026, 12, 7, 8));
    await tester.runAsync(() => model.content.exerciseTexts('en'));
    await tester.pumpWidget(
      MorningApp(
        model: model,
        devices: WorkoutDevices(speaker: (_) => Voice()),
      ),
    );
    await tester.tap(find.bySemanticsLabel('Settings'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Take the test'));
    await tester.pumpAndSettle();
    for (var i = 0; i < 4; i++) {
      await tester.tap(find.text('Skip'));
      await tester.pumpAndSettle();
    }
    expect(find.text('Settings'), findsOneWidget);
    expect(model.fitness.$1, isNull);
  });
}
