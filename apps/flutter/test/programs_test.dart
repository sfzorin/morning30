// The user's selected programs: picking, starring, switching, renaming and
// removing them, by the same rules as the server (internal/app/programs.go),
// and the screen that does it.
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/widgets.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

Future<AppModel> start({String lang = 'ru', Store? store}) async => AppModel.start(
  content: await Content.load(readContent),
  store: store ?? Store.memory(),
  deviceLanguages: [lang],
  now: () => DateTime(2026, 12, 7, 8),
);

/// Finishes the current day of the current program.
void train(AppModel m, String id) => m.complete(eventId: id, day: m.currentDay, startedAt: m.position);

SelectedProgram row(AppModel m, String source) => m.selected.firstWhere((p) => p.source == source);

void main() {
  test('a newcomer picks a program and gets no morning workout they never did', () async {
    final m = await start();
    expect(m.newcomer, isTrue);
    expect(m.currentSource, 'demo');
    expect(m.programTitle, 'Утренняя зарядка');

    await m.selectReady('plank30');
    expect(m.newcomer, isFalse);
    expect(m.currentSource, 'plank30');
    expect(m.programTitle, 'Планка за 30 дней');
    expect(m.currentDay, 1);
    expect(m.selected, hasLength(1));
    expect(m.selected.single.current, isTrue);
    expect(m.selected.single.edited, isFalse);
  });

  test('each program keeps its own day', () async {
    final m = await start();
    train(m, 'a');
    train(m, 'b');
    train(m, 'c');
    expect(m.currentDay, 4);

    await m.selectReady('plank30');
    expect(m.currentDay, 1);
    expect(row(m, 'demo').day, 4); // the morning workout was kept with its day
    train(m, 'd');
    expect(m.currentDay, 2);

    await m.selectById(row(m, 'demo').id);
    expect(m.currentSource, 'demo');
    expect(m.currentDay, 4);
    expect(row(m, 'plank30').day, 2);

    await m.selectReady('plank30'); // choosing it again brings the user's own back
    expect(m.currentDay, 2);
    expect(m.selected, hasLength(2));
  });

  test('each program keeps its own difficulty and rounds', () async {
    final m = await start();
    train(m, 'a');
    m.store.put('level', 2);
    m.store.put('rounds', 3);
    await m.selectReady('abs30');
    expect((m.level, m.rounds), (0, 2));
    m.store.put('level', -1);
    await m.selectById(row(m, 'demo').id);
    expect((m.level, m.rounds), (2, 3));
    await m.selectById(row(m, 'abs30').id);
    expect((m.level, m.rounds), (-1, 2));
  });

  test('the star adds a program without switching to it', () async {
    final m = await start();
    await m.starReady('slim30');
    await m.starReady('slim30');
    expect(m.selected, hasLength(1));
    expect(m.selected.single.current, isFalse);
    expect(m.currentSource, 'demo');
    expect(m.newcomer, isFalse);

    expect(await m.unselect(m.selected.single.id), isTrue);
    expect(m.selected, isEmpty);
    expect(m.newcomer, isTrue);
  });

  test('removing the current program moves to another one, then to the morning workout', () async {
    final m = await start();
    await m.selectReady('plank30');
    train(m, 'a');
    await m.selectReady('abs30');
    train(m, 'b');
    train(m, 'c');

    expect(await m.unselect(row(m, 'abs30').id), isTrue);
    expect(m.currentSource, 'plank30');
    expect(m.currentDay, 2);

    expect(await m.unselect(row(m, 'plank30').id), isTrue);
    expect(m.selected, isEmpty);
    expect(m.currentSource, 'demo');
    expect(m.currentDay, 1);
    expect(m.programTitle, 'Утренняя зарядка');
  });

  test('a renamed program is the user\'s work: it is removed only on purpose', () async {
    final m = await start();
    expect(await m.renameProgram('   '), isFalse);
    expect(m.selected, isEmpty);

    expect(await m.renameProgram('  Моя   зарядка  '), isTrue);
    expect(m.programTitle, 'Моя зарядка');
    expect(m.selected.single.name, 'Моя зарядка');
    expect(m.selected.single.current, isTrue);
    expect(m.selected.single.edited, isTrue);

    expect(await m.renameProgram('я' * 60), isTrue);
    expect(m.programTitle, 'я' * programNameMax);

    final id = m.selected.single.id;
    expect(await m.unselect(id), isFalse);
    expect(m.selected, hasLength(1));
    expect(await m.unselect(id, discardEdits: true), isTrue);
    expect(m.selected, isEmpty);
    expect(m.programTitle, 'Утренняя зарядка');
  });

  test('a preview shows what choosing the program would bring', () async {
    final m = await start();
    final plank = m.content.ready('plank30')!;
    final demo = m.content.ready('demo')!;

    var p = await m.previewCourse(plank);
    expect((p.saved, p.day, p.rounds), (false, 1, 2));
    expect(m.selected, isEmpty); // looking changes nothing

    train(m, 'a');
    p = await m.previewCourse(demo);
    expect((p.saved, p.day), (false, 2)); // the morning workout in progress

    await m.selectReady('plank30');
    train(m, 'b');
    train(m, 'c');
    m.store.put('rounds', 3);
    p = await m.previewCourse(plank);
    expect((p.saved, p.day, p.rounds), (true, 3, 3));
    p = await m.previewCourse(demo);
    expect((p.saved, p.day, p.rounds), (true, 2, 2));
    expect(minutesOf(p, m, 1), m.content.ready('demo')!.firstMin);
  });

  test('a workout interrupted before a switch is not offered afterwards', () async {
    final m = await start();
    m.saveCheckpoint(1, 0, {'step': 3});
    expect(m.resumeDay, 1);
    await m.selectReady('plank30');
    expect(m.resumeDay, isNull);
  });

  test('a program for children shows a child, any other an adult', () async {
    final m = await start();
    m.store.put('figure', 'f');
    await m.selectReady('kids30');
    expect(m.figure, 'g');
    await m.selectReady('plank30');
    expect(m.figure, 'f');
  });

  test('the selected programs survive a restart', () async {
    final dir = Directory.systemTemp.createTempSync('morning30-programs');
    addTearDown(() => dir.deleteSync(recursive: true));
    final path = '${dir.path}/app.db';
    var store = Store.open(path);
    var m = await start(store: store);
    train(m, 'a');
    await m.selectReady('plank30');
    await m.renameProgram('Планка по утрам');
    store.close();

    store = Store.open(path);
    addTearDown(store.close);
    m = await start(store: store);
    expect(m.programTitle, 'Планка по утрам');
    expect(m.currentSource, 'plank30');
    expect([for (final p in m.selected) (p.source, p.day, p.current)], [('demo', 2, false), ('plank30', 1, true)]);
  });

  group('the screen', () {
    Future<AppModel> open(WidgetTester tester) async {
      tester.view.physicalSize = const Size(402, 3200);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      late AppModel model;
      await tester.runAsync(() async {
        model = await start();
        // Everything the screen reads from the phone is read once, here.
        await model.content.exerciseTexts('ru');
        for (final p in model.content.programs) {
          await model.content.program(p.key);
        }
      });
      await tester.pumpWidget(MorningApp(model: model));
      return model;
    }

    /// The way to the catalog: the program's name on the day card, then the
    /// plus beside «Мои программы».
    Future<void> openCatalog(WidgetTester tester, AppModel m) async {
      await tester.tap(find.textContaining(m.programTitle, findRichText: true).first);
      await tester.pumpAndSettle();
      await tester.tap(find.bySemanticsLabel('Добавить программу'));
      await tester.pumpAndSettle();
    }

    testWidgets('the catalog filters, stars and opens a preview that starts the program', (tester) async {
      final m = await open(tester);
      await openCatalog(tester, m);

      // The section of the current program is open; nothing is selected yet.
      expect(find.text('Программы'), findsOneWidget);
      expect(find.text('ВЫБРАННЫЕ'), findsNothing);
      expect(find.text('Зарядка 50+'), findsOneWidget);
      expect(find.text('Планка за 30 дней'), findsNothing);

      await tester.tap(find.text('Похудение'));
      await tester.pump();
      expect(find.text('Похудеть за 30 дней'), findsOneWidget);
      expect(find.text('Гантели, резинка и кардио'), findsOneWidget);
      await tester.tap(find.text('Без прыжков'));
      await tester.tap(find.text('Без инвентаря'));
      await tester.pumpAndSettle();
      expect(find.text('Похудеть за 30 дней'), findsNothing);
      expect(find.text('Гантели, резинка и кардио'), findsNothing);
      expect(find.text('Ходьба дома'), findsOneWidget);

      // The star keeps a program without switching to it.
      await tester.tap(find.bySemanticsLabel('В выбранные').first);
      await tester.pumpAndSettle();
      expect(find.text('ВЫБРАННЫЕ'), findsOneWidget);
      expect(find.text('день 1'), findsOneWidget);
      expect(m.selected.single.source, 'homewalking');
      expect(m.currentSource, 'demo');
      expect(find.text('Похудение'), findsOneWidget); // the filters stay as chosen

      // A row opens the preview with the plan of the program's next day.
      await tester.tap(find.text('Кардио без прыжков'));
      await tester.pumpAndSettle();
      expect(find.text('ПЛАН НА 30 ДНЕЙ'), findsOneWidget);
      expect(find.textContaining('  ·  без прыжков  ·  '), findsOneWidget); // its facts, as one line
      expect(find.text('Разминка'), findsOneWidget);
      expect(find.textContaining('Основная часть · 2 круга'), findsOneWidget);
      expect(find.textContaining('День 1 · ≈ 13 мин'), findsOneWidget);

      // Another day is picked from the list of thirty.
      await tester.tap(find.text('День 1'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('День 4 · лёгкий день'));
      await tester.pumpAndSettle();
      expect(find.textContaining('День 4 · ≈'), findsOneWidget);

      await tester.tap(find.text('В выбранные'));
      await tester.pumpAndSettle();
      expect(find.text('Добавлена'), findsOneWidget);
      expect(m.selected, hasLength(2));

      // "Start" switches to the program and returns home.
      await tester.tap(find.text('Начать'));
      await tester.pumpAndSettle();
      expect(m.currentSource, 'nojumpcardio');
      expect(find.textContaining('Кардио без прыжков', findRichText: true), findsOneWidget);
      expect(find.text('Ходьба дома'), findsNothing);

      // The program screen lists both; a row switches and goes home.
      await tester.tap(find.textContaining('Кардио без прыжков', findRichText: true).first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Ходьба дома'));
      await tester.pumpAndSettle();
      expect(m.currentSource, 'homewalking');
      expect(find.text('МОИ ПРОГРАММЫ'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the current program is renamed in place and removed only after a question', (tester) async {
      final m = await open(tester);
      await m.selectReady('plank30');
      await tester.pump();
      await openCatalog(tester, m);
      expect(find.text('Сила'), findsOneWidget);

      await tester.tap(find.bySemanticsLabel('Переименовать'));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(EditableText), 'Планка по утрам');
      await tester.testTextInput.receiveAction(TextInputAction.done);
      await tester.pumpAndSettle();
      expect(m.programTitle, 'Планка по утрам');
      expect(find.byType(EditableText), findsNothing);
      expect(find.text('Планка по утрам'), findsOneWidget);

      // Its star in the catalog asks first: the name is the user's work.
      await tester.tap(find.bySemanticsLabel('Убрать из выбранных').last);
      await tester.pumpAndSettle();
      expect(find.text('Убрать «Планка по утрам»? Ваши изменения в ней пропадут.'), findsOneWidget);
      await tester.tap(find.text('Отмена'));
      await tester.pumpAndSettle();
      expect(m.selected, hasLength(1));

      await tester.tap(find.bySemanticsLabel('Убрать из выбранных').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Убрать'));
      await tester.pumpAndSettle();
      expect(m.selected, isEmpty);
      expect(m.currentSource, 'demo');
      expect(find.text('ВЫБРАННЫЕ'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    testWidgets('the plus opens the ready programs and leads back to the program', (tester) async {
      final m = await open(tester);
      await openCatalog(tester, m);
      expect(find.text('Программы'), findsOneWidget);
      expect(find.text('Зарядка 50+'), findsOneWidget);

      await tester.tap(find.bySemanticsLabel('Назад'));
      await tester.pumpAndSettle();
      expect(find.text('МОИ ПРОГРАММЫ'), findsOneWidget);
      expect(find.byType(ScreenHead), findsNothing);
      expect(tester.takeException(), isNull);
    });
  });
}

/// The whole minutes of a previewed day.
int minutesOf(CoursePreview p, AppModel m, int day) => (p.workout(m.content.library, day).estSec + 59) ~/ 60;
