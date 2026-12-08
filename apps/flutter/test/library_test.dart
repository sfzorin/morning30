// The exercise library's screen: the list by section, the search and the
// filters, an exercise's card, and adding an exercise to the program — as
// on the site's /library.
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

void main() {
  /// The app on the plank program, with everything the screens read loaded.
  Future<AppModel> start(WidgetTester tester) async {
    tester.view.physicalSize = const Size(402, 2600);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    late AppModel model;
    await tester.runAsync(() async {
      model = await AppModel.start(
        content: await Content.load(readContent),
        store: Store.memory(),
        deviceLanguages: ['ru'],
        now: () => DateTime(2026, 12, 7, 8),
      );
      await model.content.exerciseTexts('ru');
      for (final p in model.content.programs) {
        await model.content.program(p.key);
      }
      await model.selectReady('plank30');
    });
    await tester.pumpWidget(MorningApp(model: model));
    return model;
  }

  /// The library reached from the program's screen.
  Future<AppModel> open(WidgetTester tester) async {
    final m = await start(tester);
    await tester.tap(find.textContaining('Планка за 30 дней', findRichText: true).first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Библиотека упражнений'));
    await tester.pumpAndSettle();
    return m;
  }

  List<String> ids(Iterable<dynamic> items) => [for (final it in items) it.id as String];

  Future<void> search(WidgetTester tester, String text) async {
    await tester.enterText(find.byType(EditableText), text);
    await tester.pump();
  }

  testWidgets('lists the library by section and narrows it', (tester) async {
    await open(tester);

    expect(find.text('Библиотека упражнений'), findsOneWidget);
    expect(find.text('Найти упражнение'), findsOneWidget);
    // Every section that has exercises can be chosen; nobody's own ones here.
    expect(find.text('Все'), findsOneWidget);
    expect(find.text('Детские'), findsOneWidget);
    expect(find.text('Свои'), findsNothing);
    expect(find.text('РАЗМИНКА'), findsOneWidget);
    expect(find.text('Круги плечами'), findsOneWidget);
    expect(find.text('Низкие пого-прыжки'), findsNothing);

    // One section is listed without its heading.
    await tester.tap(find.text('Кардио'));
    await tester.pump();
    expect(find.text('РАЗМИНКА'), findsNothing);
    expect(find.text('КАРДИО'), findsNothing);
    expect(find.text('Круги плечами'), findsNothing);
    expect(find.text('Низкие пого-прыжки'), findsOneWidget);
    expect(find.text('Скалолаз'), findsOneWidget);

    await tester.tap(find.text('Без прыжков'));
    await tester.pump();
    expect(find.text('Низкие пого-прыжки'), findsNothing);
    expect(find.text('Скалолаз'), findsOneWidget);

    // The search works as it is typed, inside the chosen section.
    await search(tester, 'план');
    expect(find.text('Скалолаз'), findsNothing);
    expect(find.text('Ничего не нашлось. Попробуйте другое слово или раздел.'), findsOneWidget);
    expect(find.text('Найти упражнение'), findsNothing);

    await tester.tap(find.text('Все'));
    await tester.pump();
    expect(find.text('Ничего не нашлось. Попробуйте другое слово или раздел.'), findsNothing);
    expect(find.text('РАЗМИНКА'), findsOneWidget);
    expect(find.text('ПРЕСС И ПЛАНКА'), findsOneWidget);
    expect(find.text('Высокая планка с переносом веса'), findsOneWidget);
    expect(find.text('Планка на локтях'), findsOneWidget);
    expect(find.text('Круги плечами'), findsNothing);

    await search(tester, '  ПЛАНКА НА ');
    expect(find.text('Планка на локтях'), findsOneWidget);
    expect(find.text('Высокая планка с переносом веса'), findsNothing);

    await tester.tap(find.bySemanticsLabel('Назад'));
    await tester.pumpAndSettle();
    expect(find.text('Мои программы'), findsOneWidget); // back on the program screen
    expect(find.text('Найти упражнение'), findsNothing);
  });

  testWidgets('shows an exercise in full and adds it where it is told to', (tester) async {
    final m = await open(tester);
    final warmup = ids(m.program.warmup);
    await search(tester, 'планка на локтях');
    // The plank on the elbows opens the main part of day 1.
    final plank = m.program.days[0].items.first.id;

    await tester.tap(find.text('Планка на локтях'));
    await tester.pump();
    expect(find.text('КАК ДЕЛАТЬ'), findsOneWidget);
    expect(find.text('Локти под плечами.'), findsOneWidget);
    expect(find.text('Найти упражнение'), findsNothing);

    await tester.tap(find.text('Добавить в программу'));
    await tester.pump();
    expect(find.text('КАК ДЕЛАТЬ'), findsNothing);
    expect(find.text('Планка на локтях'), findsOneWidget);
    expect(find.text('в «Планка за 30 дней»'), findsOneWidget);
    expect(find.text('ЧАСТЬ'), findsOneWidget);
    expect(find.text('ДНИ'), findsOneWidget);
    expect(find.text('СКОЛЬКО'), findsOneWidget);
    expect(find.text('30 сек'), findsOneWidget);

    // Seconds go by five, and never below one step.
    await tester.tap(find.bySemanticsLabel('+'));
    await tester.pump();
    expect(find.text('35 сек'), findsOneWidget);
    for (var i = 0; i < 9; i++) {
      await tester.tap(find.bySemanticsLabel('−'));
      await tester.pump();
    }
    expect(find.text('5 сек'), findsOneWidget);
    for (var i = 0; i < 4; i++) {
      await tester.tap(find.bySemanticsLabel('+'));
      await tester.pump();
    }
    expect(find.text('25 сек'), findsOneWidget);

    // No day chosen: nothing is added, and the form says why.
    await tester.tap(find.text('Выбрать'));
    await tester.pump();
    await tester.tap(find.text('Добавить'));
    await tester.pumpAndSettle();
    expect(find.text('Выберите хотя бы один день.'), findsOneWidget);
    expect(ids(m.program.warmupFor(1)), warmup);

    await tester.tap(find.text('2'));
    await tester.pump();
    expect(find.text('Выберите хотя бы один день.'), findsNothing);
    await tester.tap(find.text('5'));
    await tester.tap(find.text('Разминка'));
    await tester.pump();
    await tester.tap(find.text('Добавить'));
    await tester.pumpAndSettle();

    // Back in the list, with the search kept and a word about what was done.
    expect(find.text('«Планка на локтях» добавлено в «Планка за 30 дней».'), findsOneWidget);
    expect(find.text('ЧАСТЬ'), findsNothing);
    expect(find.text('ПРЕСС И ПЛАНКА'), findsOneWidget);
    expect(tester.widget<EditableText>(find.byType(EditableText)).controller.text, 'планка на локтях');
    for (final day in [1, 4]) {
      final list = m.program.warmupFor(day);
      expect(ids(list), [...warmup, plank], reason: 'day ${day + 1}');
      expect(list.last.value, 25);
    }
    expect(ids(m.program.warmupFor(0)), warmup);
    expect(ids(m.program.warmup), warmup);

    // The word goes away as soon as the list is looked through again.
    await tester.tap(find.text('Кардио'));
    await tester.pump();
    expect(find.text('«Планка на локтях» добавлено в «Планка за 30 дней».'), findsNothing);
  });

  testWidgets('the form goes back to where it was opened from', (tester) async {
    await open(tester);

    // From a row of the list: the part is the exercise's own.
    await tester.tap(find.bySemanticsLabel('Добавить в программу').first);
    await tester.pump();
    expect(find.text('Круги плечами'), findsOneWidget);
    expect(find.text('ЧАСТЬ'), findsOneWidget);
    await tester.tap(find.text('Отмена'));
    await tester.pump();
    expect(find.text('ЧАСТЬ'), findsNothing);
    expect(find.text('Найти упражнение'), findsOneWidget);

    // From a card: back to the card, and from the card to the list.
    await tester.tap(find.text('Малые круги руками'));
    await tester.pump();
    await tester.tap(find.text('Добавить в программу'));
    await tester.pump();
    expect(find.text('ЧАСТЬ'), findsOneWidget);
    await tester.tap(find.bySemanticsLabel('Назад'));
    await tester.pump();
    expect(find.text('ЧАСТЬ'), findsNothing);
    expect(find.text('КАК ДЕЛАТЬ'), findsOneWidget);
    await tester.tap(find.bySemanticsLabel('Закрыть'));
    await tester.pump();
    expect(find.text('КАК ДЕЛАТЬ'), findsNothing);
    expect(find.text('Найти упражнение'), findsOneWidget);
    expect(find.text('Круги плечами'), findsOneWidget);
  });

  testWidgets('the day list leads to the library and shows what was added', (tester) async {
    final m = await start(tester);
    await tester.tap(find.textContaining('упражнений'));
    await tester.pumpAndSettle();
    final before = m.workout(1).items.length;
    expect(find.text('$before упражнений · ≈ 12 мин'), findsOneWidget);

    await tester.tap(find.text('Добавить упражнение'));
    await tester.pumpAndSettle();
    expect(find.text('Библиотека упражнений'), findsOneWidget);

    // Today, in the part the exercise belongs to, in its usual amount.
    await tester.tap(find.bySemanticsLabel('Добавить в программу').at(1));
    await tester.pump();
    expect(find.text('Малые круги руками'), findsOneWidget);
    await tester.tap(find.text('Добавить'));
    await tester.pumpAndSettle();
    expect(find.text('«Малые круги руками» добавлено в «Планка за 30 дней».'), findsOneWidget);
    expect(m.program.warmupFor(0).length, m.program.warmup.length + 1);
    expect(m.program.warmupFor(1).length, m.program.warmup.length);

    await tester.tap(find.bySemanticsLabel('Назад'));
    await tester.pumpAndSettle();
    expect(find.text('День 1 · Планка за 30 дней'), findsOneWidget);
    expect(find.text('Малые круги руками'), findsOneWidget);
    expect(find.textContaining('${before + 1} упражнений'), findsOneWidget);
  });
}
