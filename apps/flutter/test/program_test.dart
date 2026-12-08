// The current program's own settings (difficulty, rounds, pauses, name) and
// the screen that changes them, by the same rules as the site's program page.
import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/models.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/program/program_screen.dart';
import 'package:morning30/ui/theme.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

Future<AppModel> start() async => AppModel.start(
  content: await Content.load(readContent),
  store: Store.memory(),
  deviceLanguages: ['ru'],
  now: () => DateTime(2026, 12, 7, 8),
);

void main() {
  test('settings stay within their limits and change the session', () async {
    final m = await start();
    final before = m.workout(1);

    m.setRounds(99);
    expect(m.rounds, 10);
    m.setRounds(0);
    expect(m.rounds, 1);
    expect(m.workout(1).items.length, lessThan(before.items.length));

    m.setLevel(7);
    expect(m.level, 3);
    m.setLevel(-7);
    expect(m.level, -3);

    m.setRest(Slot.main, 0);
    m.setRest(Slot.warmup, 0);
    m.setRest(Slot.cooldown, 400);
    expect((m.rests.warmup, m.rests.main, m.rests.cooldown), (0, 5, 40));
  });

  test('every selected program keeps its own difficulty and rounds', () async {
    final m = await start();
    await m.selectReady('plank30');
    m.setLevel(2);
    m.setRounds(4);

    await m.selectReady('homewalking');
    expect((m.level, m.rounds), (0, 2));
    m.setRounds(3);

    await m.selectReady('plank30');
    expect((m.level, m.rounds), (2, 4));
    await m.selectReady('homewalking');
    expect(m.rounds, 3);
  });

  group('the screen', () {
    Future<AppModel> load(WidgetTester tester) async {
      tester.view.physicalSize = const Size(402, 1600);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      late AppModel model;
      await tester.runAsync(() async {
        model = await start();
        await model.content.exerciseTexts('ru');
        for (final p in model.content.programs) {
          await model.content.program(p.key);
        }
      });
      return model;
    }

    /// Drags the slider under [label] to a point [part] of the way along.
    Future<void> slide(WidgetTester tester, String label, double part) async {
      final slider = find.bySemanticsLabel(label).last;
      final box = tester.getRect(slider);
      final from = tester.getSemantics(slider).value;
      final gesture = await tester.startGesture(box.center);
      await gesture.moveTo(Offset(box.left + 14 + part * (box.width - 24), box.center.dy));
      await tester.pump();
      // The value follows the finger before it is let go.
      expect(tester.getSemantics(slider).value, isNot(from));
      await gesture.up();
      await tester.pump();
    }

    testWidgets('opens from the home screen and changes the program', (tester) async {
      final m = await load(tester);
      await tester.pumpWidget(MorningApp(model: m));
      await tester.tap(find.textContaining('Утренняя зарядка', findRichText: true).first);
      await tester.pumpAndSettle();

      // «Мои программы» come first; the current one says its day and cycle,
      // and its settings follow under its name.
      expect(find.text('Мои программы'), findsOneWidget);
      expect(find.text('день 1 · цикл 1'), findsOneWidget);
      expect(find.text('УТРЕННЯЯ ЗАРЯДКА'), findsOneWidget);
      expect(find.text('Обычная'), findsOneWidget);
      final exercises = m.workout(1).items.length;
      // The count stands in one text with the arrow after it.
      final count = find.textContaining(RegExp('^$exercises\\uFFFC\$'), findRichText: true);
      expect(count, findsOneWidget);

      await slide(tester, 'Круги', 2 / 9);
      expect(m.rounds, 3);
      expect(count, findsNothing); // a round more, more exercises
      await slide(tester, 'Сложность', 1);
      expect(m.level, 3);
      expect(find.text('+30%'), findsOneWidget);
      await slide(tester, 'Пауза в основной части', 0);
      expect(m.rests.main, 5);
      expect(find.text('5 сек'), findsOneWidget);
      await slide(tester, 'Пауза в заминке', 1);
      expect(m.rests.cooldown, 40);

      // The pencil turns the name into a field; a new name is kept.
      await tester.tap(find.bySemanticsLabel('Переименовать'));
      await tester.pump();
      await tester.enterText(find.byType(EditableText), '  Моя   зарядка ');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      expect(find.byType(EditableText), findsNothing);
      expect(find.text('Моя зарядка'), findsOneWidget); // its row among «Мои программы»
      expect(find.text('МОЯ ЗАРЯДКА'), findsOneWidget); // and the heading of its settings
      expect(m.programTitle, 'Моя зарядка');

      // Leaving the field as it was closes it too.
      await tester.tap(find.bySemanticsLabel('Переименовать'));
      await tester.pump();
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      expect(find.byType(EditableText), findsNothing);

      // The plus beside «Мои программы» opens the catalog; starting a
      // program there leads home.
      await tester.tap(find.bySemanticsLabel('Добавить программу'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Зарядка 50+'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Начать'));
      await tester.pumpAndSettle();
      expect(find.text('Мои программы'), findsNothing);
      expect((m.level, m.rounds), (0, 2));

      // Back on the program screen both programs are listed, the current one
      // first in weight; a tap on the other switches to it and goes home.
      await tester.tap(find.textContaining('Зарядка 50+', findRichText: true).first);
      await tester.pumpAndSettle();
      expect(find.text('Зарядка 50+'), findsOneWidget);
      expect(find.text('день 1 · цикл 1'), findsOneWidget);
      await tester.tap(find.text('Моя зарядка'));
      await tester.pumpAndSettle();
      expect(find.text('Мои программы'), findsNothing);
      expect(m.programTitle, 'Моя зарядка');
      expect((m.level, m.rounds), (3, 3));
    });

    testWidgets('hands the program over as a file', (tester) async {
      final m = await load(tester);
      await tester.runAsync(() => m.selectReady('plank30'));
      final shared = <String>[];
      await tester.pumpWidget(
        Directionality(
          textDirection: TextDirection.ltr,
          child: DefaultTextStyle(
            style: ts(16),
            child: MediaQuery(
              data: const MediaQueryData(size: Size(402, 1600)),
              child: ProgramScreen(
                model: m,
                share: (json, origin) async {
                  expect(origin.width, greaterThan(300));
                  shared.add(json);
                },
              ),
            ),
          ),
        ),
      );
      await tester.runAsync(() async {
        await tester.tap(find.text('Скачать JSON'));
        await Future<void>.delayed(const Duration(milliseconds: 20));
      });
      expect((jsonDecode(shared.single) as Map<String, dynamic>)['name'], 'Планка за 30 дней');
    });
  });
}
