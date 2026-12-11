// The workout screen as the user meets it: started from the home screen,
// left half-way, continued, finished, and back on the home screen.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/workout/workout_screen.dart';
import 'package:morning30/workout/session.dart';

import 'home_screen_test.dart' show startModel;

class Voice implements Speaker {
  final said = <String>[];

  @override
  void say(String text) => said.add(text);

  @override
  void stop() {}
}

/// The phone's clock for a workout: 8 in the morning of the model's day,
/// moving with the test's own time.
int Function() clockOf(WidgetTester tester) {
  final began = tester.binding.clock.now();
  final morning = DateTime(2026, 12, 7, 8).millisecondsSinceEpoch;
  return () => morning + tester.binding.clock.now().difference(began).inMilliseconds;
}

void main() {
  testWidgets('a workout runs from "Start" to the trophy and moves the home screen on', (tester) async {
    tester.view.physicalSize = const Size(402, 874);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'ru-RU', now: DateTime(2026, 12, 7, 8));
    await tester.runAsync(() => model.playerItems(1)); // the texts are read from the phone once
    final voice = Voice();
    var cheers = 0;
    final awake = <bool>[];
    await tester.pumpWidget(
      MorningApp(
        model: model,
        devices: WorkoutDevices(
          speaker: (_) => voice,
          keepAwake: awake.add,
          cheer: () => cheers++,
          clock: clockOf(tester),
        ),
      ),
    );
    Future<void> settle() async {
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));
    }

    await tester.tap(find.text('Начать'));
    await settle();
    // The next exercise's name and dose stand where the exercise will show them.
    for (final text in ['День 1', 'Разминка', '1/20', 'ПРИГОТОВЬСЯ', 'Круги плечами', '15″', 'Сложность 0']) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    expect(awake, [true]);
    // Tapping the picture/name on "GET READY" opens the upcoming exercise card and pauses the countdown.
    await tester.pump(const Duration(seconds: 1));
    expect(find.text('2'), findsOneWidget);
    await tester.tap(find.text('Круги плечами'));
    await settle();
    expect(find.text('КАК ДЕЛАТЬ'), findsOneWidget);
    await tester.pump(const Duration(seconds: 10));
    await tester.tap(find.bySemanticsLabel('Закрыть'));
    await settle();
    expect(find.text('КАК ДЕЛАТЬ'), findsNothing);
    expect(find.text('ПРИГОТОВЬСЯ'), findsOneWidget);
    expect(find.text('2'), findsOneWidget);
    await tester.pump(const Duration(seconds: 2));
    await tester.pump();
    expect(find.text('Круги плечами'), findsOneWidget);
    expect(find.text('ПРИГОТОВЬСЯ'), findsNothing);
    expect(voice.said.last, 'Старт');
    await tester.pump(const Duration(seconds: 2));
    expect(find.text('13'), findsOneWidget);

    // The technique card.
    await tester.tap(find.text('Круги плечами'));
    await settle();
    for (final text in ['КАК ДЕЛАТЬ', 'ПРАВИЛЬНО', 'ОШИБКИ', 'Встаньте прямо, руки расслаблены.', '4.']) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    expect(find.text('Заменить упражнение'), findsNothing);
    await tester.pump(const Duration(seconds: 20));
    await tester.tap(find.bySemanticsLabel('Закрыть'));
    await settle();
    expect(find.text('КАК ДЕЛАТЬ'), findsNothing);
    expect(find.text('13'), findsOneWidget);

    // Leaving keeps the run; the home screen offers to continue it.
    await tester.tap(find.bySemanticsLabel('Выйти'));
    await settle();
    expect(find.text('Продолжить'), findsOneWidget);
    expect(find.text('Начать'), findsNothing);
    expect(model.resumeDay, 1);
    await tester.tap(find.text('Продолжить'));
    await settle();
    expect(find.text('Тренировка на паузе'), findsOneWidget);
    expect(find.text('Начать заново'), findsOneWidget);
    await tester.tap(find.text('Продолжить'));
    await settle();
    expect(find.text('Тренировка на паузе'), findsNothing);
    expect(find.text('Круги плечами'), findsOneWidget);

    // Skip to the end: every tap moves one screen on.
    for (var taps = 0; taps < 60 && find.text('На главную').evaluate().isEmpty; taps++) {
      await tester.tap(find.text('Пропустить').hitTestable().first);
      await tester.pump();
    }
    await tester.pump(const Duration(seconds: 1));
    for (final text in [
      'День завершён',
      '20/20',
      'Отлично!',
      '1 · Серия',
      'Результат засчитан в серию',
      'На главную',
    ]) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    expect(cheers, 1);
    expect(voice.said.last, 'Тренировка завершена');
    expect(awake.last, isFalse);
    expect(model.resumeDay, isNull);
    await tester.pump(const Duration(seconds: 10)); // the fireworks burn out

    await tester.tap(find.text('На главную'));
    await settle();
    for (final text in ['День 2', 'Повторить', 'Сегодня выполнено!']) {
      expect(find.text(text), findsOneWidget, reason: text);
    }
    expect(tester.takeException(), isNull);
  });

  testWidgets('the ring of a timed exercise is empty just as its seconds run out', (tester) async {
    tester.view.physicalSize = const Size(402, 874);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'ru-RU', now: DateTime(2026, 12, 7, 8));
    await tester.runAsync(() => model.playerItems(1));
    await tester.pumpWidget(
      MorningApp(
        model: model,
        devices: WorkoutDevices(speaker: (_) => Voice(), keepAwake: (_) {}, cheer: () {}, clock: clockOf(tester)),
      ),
    );
    double ring() =>
        (tester
                    .widget<CustomPaint>(
                      find.byWidgetPredicate((w) => w is CustomPaint && w.painter is TimeRingPainter),
                    )
                    .painter!
                as TimeRingPainter)
            .value;

    await tester.tap(find.text('Начать'));
    await tester.pump();
    await tester.pump(const Duration(seconds: 3)); // "get ready"
    await tester.pump();
    // "Круги плечами", 15 seconds: the ring starts full and runs with the clock.
    expect(find.text('15'), findsOneWidget);
    expect(ring(), closeTo(1, .01));
    await tester.pump(const Duration(milliseconds: 500));
    expect(ring(), closeTo(14.5 / 15, .01));
    for (var i = 0; i < 135; i++) {
      await tester.pump(const Duration(milliseconds: 100)); // frame by frame, as on a phone
    }
    expect(find.text('1'), findsOneWidget);
    expect(ring(), closeTo(1 / 15, .01));
    await tester.pump(const Duration(milliseconds: 500));
    expect(ring(), closeTo(.5 / 15, .01));
    await tester.pump(const Duration(milliseconds: 490));
    expect(ring(), lessThan(.002)); // empty as the count reaches zero
  });

  testWidgets('going to the background puts the workout on hold', (tester) async {
    tester.view.physicalSize = const Size(402, 874);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final model = await startModel(tester, lang: 'en', now: DateTime(2026, 12, 7, 8));
    await tester.runAsync(() => model.playerItems(1));
    await tester.pumpWidget(
      MorningApp(
        model: model,
        devices: WorkoutDevices(speaker: (_) => Voice(), keepAwake: (_) {}, cheer: () {}, clock: clockOf(tester)),
      ),
    );
    await tester.tap(find.text('Start'));
    await tester.pump();
    await tester.pump(const Duration(seconds: 5));
    expect(find.text('13'), findsOneWidget);

    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive); // a banner or the app switcher
    await tester.pump(const Duration(seconds: 1));
    expect(find.text('12'), findsOneWidget);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
    await tester.pump(const Duration(minutes: 5));
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await tester.pump();
    expect(find.text('Workout paused'), findsOneWidget);
    expect(find.text('12'), findsOneWidget);
    await tester.tap(find.text('Start again'));
    await tester.pump();
    expect(find.text('GET READY'), findsOneWidget);
    await tester.tap(find.bySemanticsLabel('Quit'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 400));
    expect(tester.takeException(), isNull);
  });
}
