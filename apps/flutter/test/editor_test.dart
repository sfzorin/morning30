// The day editor's screen: the lists of a day or of the whole series, a
// row's tools, saving, leaving with unsaved changes, the program as a file —
// as on the site's /editor.
import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';
import 'package:morning30/ui/editor/editor_screen.dart';
import 'package:morning30/ui/theme.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

void main() {
  /// The app's state on the plank program, with everything the screen reads
  /// already loaded.
  Future<AppModel> load(WidgetTester tester) async {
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
    return model;
  }

  /// The editor reached the way a user reaches it.
  Future<AppModel> open(WidgetTester tester) async {
    final m = await load(tester);
    await tester.pumpWidget(MorningApp(model: m));
    await tester.tap(find.textContaining('Планка за 30 дней', findRichText: true).first);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Редактор по дням'));
    await tester.pumpAndSettle();
    return m;
  }

  List<String> ids(Iterable<dynamic> items) => [for (final it in items) it.id as String];

  double top(WidgetTester tester, String text) => tester.getTopLeft(find.text(text).first).dy;

  /// Opens the list of a field and picks [choice] from it.
  Future<void> pick(WidgetTester tester, Finder field, String choice) async {
    await tester.tap(field);
    await tester.pumpAndSettle();
    // The list builds only the rows near where it stands.
    await tester.scrollUntilVisible(find.text(choice), 200, scrollable: find.byType(Scrollable).last);
    await tester.tap(find.text(choice).last);
    await tester.pumpAndSettle();
  }

  testWidgets('shows a day by part and opens one row at a time', (tester) async {
    await open(tester);

    expect(find.text('Планка за 30 дней'), findsOneWidget);
    expect(find.text('День 1'), findsOneWidget);
    expect(find.text('Разминка'), findsOneWidget);
    expect(find.text('Основная часть · 2 круга'), findsOneWidget);
    expect(find.text('Заминка'), findsOneWidget);
    expect(find.text('＋ Добавить упражнение'), findsNWidgets(3));
    expect(find.text('× 6 на сторону'), findsOneWidget);
    expect(find.text('Заменить'), findsNothing);
    // Nothing to throw away yet, and a program can be brought in.
    expect(find.text('Отмена'), findsNothing);
    expect(find.text('Импортировать'), findsOneWidget);

    await tester.tap(find.text('Махи руками'));
    await tester.pump();
    expect(find.text('Заменить'), findsOneWidget);
    expect(find.text('Сколько · сек'), findsOneWidget);
    await tester.tap(find.text('Планка на локтях'));
    await tester.pump();
    expect(find.text('Заменить'), findsOneWidget);
    expect(find.text('Планка на локтях'), findsNWidgets(2)); // the row and what it can be replaced with

    expect(find.text('КАК ДЕЛАТЬ'), findsNothing);
    await tester.tap(find.text('Описание'));
    await tester.pump();
    expect(find.text('КАК ДЕЛАТЬ'), findsOneWidget);
    expect(find.text('Локти под плечами.'), findsOneWidget);

    await tester.tap(find.text('Планка на локтях').first);
    await tester.pump();
    expect(find.text('Заменить'), findsNothing);

    // Another day has its own main part.
    await pick(tester, find.text('День 1'), 'День 3');
    expect(find.text('День 1'), findsNothing);
    expect(find.text('День 3'), findsOneWidget);

    // Nothing was changed, so the way back asks nothing.
    await tester.tap(find.bySemanticsLabel('Закрыть'));
    await tester.pumpAndSettle();
    expect(find.text('Мои программы'), findsOneWidget); // back on the program screen
    expect(find.text('Заминка'), findsNothing);
  });

  testWidgets('moves, doses, adds, removes and replaces, and keeps it on Save', (tester) async {
    final m = await open(tester);
    final shared = ids(m.program.warmup);
    final arms = shared[1];

    await tester.tap(find.text('Махи руками'));
    await tester.pump();
    expect(top(tester, 'Круги плечами'), lessThan(top(tester, 'Махи руками')));
    await tester.tap(find.text('Вверх'));
    await tester.pump();
    expect(top(tester, 'Махи руками'), lessThan(top(tester, 'Круги плечами')));
    // The row moved with its tools open; now there is something to keep.
    expect(find.text('Заменить'), findsOneWidget);
    expect(find.text('Отмена'), findsOneWidget);
    expect(find.text('Импортировать'), findsNothing);
    expect(ids(m.program.warmupFor(0)), shared);

    // A dose still in the field is kept by Save too.
    await tester.enterText(find.byType(EditableText), '45');
    await tester.tap(find.text('Сохранить изменения'));
    await tester.pumpAndSettle();
    expect(find.text('Сохранено'), findsOneWidget);
    expect(find.text('45 сек'), findsOneWidget);
    expect(find.text('Отмена'), findsNothing);
    // Day 1 has its own warm-up now; the other days keep the shared one.
    expect(ids(m.program.warmupFor(0)), [arms, shared[0], ...shared.skip(2)]);
    expect(m.program.warmupFor(0).first.value, 45);
    expect(ids(m.program.warmup), shared);
    expect(ids(m.program.warmupFor(1)), shared);

    // A new exercise comes last, opened; taking it out again leaves the
    // program as it was kept.
    await pick(tester, find.text('＋ Добавить упражнение').first, 'Малые круги руками');
    expect(find.text('Малые круги руками'), findsNWidgets(2));
    expect(find.text('Сохранено'), findsNothing);
    expect(find.text('Отмена'), findsOneWidget);
    await tester.tap(find.text('Удалить'));
    await tester.pump();
    expect(find.text('Малые круги руками'), findsNothing);
    expect(find.text('Заменить'), findsNothing);
    expect(find.text('Отмена'), findsNothing);

    await tester.tap(find.text('Круги плечами'));
    await tester.pump();
    await pick(tester, find.text('Круги плечами').last, 'Малые круги руками');
    expect(find.text('Круги плечами'), findsNothing);
    expect(find.text('Малые круги руками'), findsNWidgets(2));
    expect(find.text('Заменить'), findsOneWidget);

    // Leaving now asks first: staying keeps the draft, leaving drops it.
    await tester.tap(find.bySemanticsLabel('Закрыть'));
    await tester.pump();
    expect(find.text('Выйти и отменить несохранённые изменения?'), findsOneWidget);
    await tester.tap(find.text('Отмена').last);
    await tester.pump();
    expect(find.text('Выйти и отменить несохранённые изменения?'), findsNothing);
    expect(find.text('Малые круги руками'), findsNWidgets(2));

    await tester.tap(find.text('Отмена'));
    await tester.pump();
    await tester.tap(find.text('Выйти'));
    await tester.pumpAndSettle();
    expect(find.text('Мои программы'), findsOneWidget); // back on the program screen
    expect(ids(m.program.warmupFor(0)), [arms, shared[0], ...shared.skip(2)]);
  });

  testWidgets('edits the warm-up the days share', (tester) async {
    final m = await open(tester);
    final shared = ids(m.program.warmup);

    await pick(tester, find.text('День 1'), 'Разминка (вся серия)');
    expect(find.text('Эта часть используется в днях без собственной версии.'), findsOneWidget);
    expect(find.text('Разминка'), findsOneWidget);
    expect(find.text('Основная часть · 2 круга'), findsNothing);
    expect(find.text('Заминка'), findsNothing);
    expect(find.text('＋ Добавить упражнение'), findsOneWidget);

    await tester.tap(find.text('Круги плечами'));
    await tester.pump();
    await tester.tap(find.text('Удалить'));
    await tester.pump();
    await tester.tap(find.text('Сохранить изменения'));
    await tester.pumpAndSettle();

    expect(find.text('Сохранено'), findsOneWidget);
    expect(ids(m.program.warmup), shared.skip(1));
    expect(ids(m.program.warmupFor(0)), shared.skip(1));
    expect(ids(m.program.warmupFor(29)), shared.skip(1));
  });

  testWidgets('hands the draft over as a file and takes a program in', (tester) async {
    final m = await load(tester);
    final other = jsonDecode(await tester.runAsync(() => m.content.programJson('homewalking')) as String);
    final file = jsonEncode((other as Map<String, dynamic>)..['name'] = 'Мой план');
    final handed = <String>[];
    await tester.pumpWidget(
      Directionality(
        textDirection: TextDirection.ltr,
        child: DefaultTextStyle(
          style: ts(16),
          child: MediaQuery(
            data: const MediaQueryData(size: Size(402, 2600)),
            child: Navigator(
              onGenerateRoute: (_) => PageRouteBuilder<void>(
                pageBuilder: (context, _, _) => EditorScreen(
                  model: m,
                  share: (json, origin) async {
                    expect(origin.width, greaterThan(100));
                    handed.add(json);
                  },
                  pick: () async => file,
                ),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    /// Taps and lets the model's work behind the tap finish.
    Future<void> tapAndWait(Finder what) async {
      await tester.runAsync(() async {
        await tester.tap(what);
        await Future<void>.delayed(const Duration(milliseconds: 30));
      });
      await tester.pumpAndSettle();
    }

    // The file holds the draft, unsaved changes included.
    await tester.tap(find.text('Махи руками'));
    await tester.pump();
    await tester.tap(find.text('Удалить'));
    await tester.pump();
    await tapAndWait(find.text('Скачать (JSON)'));
    final draft = jsonDecode(handed.single) as Map<String, dynamic>;
    expect(draft['name'], 'Планка за 30 дней');
    expect(ids(m.program.warmupFor(0)), hasLength(6));
    await tester.tap(find.text('Сохранить изменения'));
    await tester.pumpAndSettle();
    expect(ids(m.program.warmupFor(0)), hasLength(5));

    // What cannot be read is refused, and the program stays.
    await tester.tap(find.text('Импортировать'));
    await tester.pump();
    expect(find.text('Выбрать файл'), findsOneWidget);
    await tester.enterText(find.byType(EditableText), '{"days": 5}');
    await tapAndWait(find.text('Импортировать').last);
    expect(find.textContaining('Не удалось импортировать программу'), findsOneWidget);
    expect(m.programTitle, 'Планка за 30 дней');

    // A file fills the field; imported, it becomes the current program and
    // the editor shows it.
    await tapAndWait(find.text('Выбрать файл'));
    expect(tester.widget<EditableText>(find.byType(EditableText)).controller.text, file);
    await tapAndWait(find.text('Импортировать').last);
    expect(m.programTitle, 'Мой план');
    expect(find.text('Мой план'), findsOneWidget);
    expect(find.text('Выбрать файл'), findsNothing);
    expect(find.textContaining('Не удалось импортировать программу'), findsNothing);
    expect(find.text('Планка на локтях'), findsNothing);
    expect(m.selected.where((p) => p.current).single.name, 'Мой план');
  });
}
