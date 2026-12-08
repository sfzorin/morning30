// The day's exercises: the list by part, each exercise's menu, its card,
// replacing and removing, by the same rules as the site's /today.
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/models.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

void main() {
  /// The app on the plank program, with the day's list open.
  Future<AppModel> open(WidgetTester tester) async {
    tester.view.physicalSize = const Size(402, 2400);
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
    await tester.tap(find.textContaining('упражнений'));
    await tester.pumpAndSettle();
    return model;
  }

  List<String> mainIds(AppModel m, int day) => [for (final it in m.program.days[day - 1].items) it.id];

  testWidgets('lists the day by part and opens one menu at a time', (tester) async {
    final m = await open(tester);
    final w = m.workout(1);

    expect(find.text('День 1 · Планка за 30 дней'), findsOneWidget);
    expect(find.text('${w.items.length} упражнений · ≈ 12 мин'), findsOneWidget);
    expect(find.text('Разминка'), findsOneWidget);
    expect(find.text('Основная часть · 2 круга'), findsOneWidget);
    expect(find.text('Заминка'), findsOneWidget);
    // The main part is listed once, though it runs twice.
    expect(find.text('Планка на локтях'), findsOneWidget);
    expect(find.text('× 6 на сторону'), findsOneWidget);

    await tester.tap(find.text('Планка на локтях'));
    await tester.pump();
    expect(find.text('Карточка упражнения'), findsOneWidget);
    await tester.tap(find.text('Кобра (удержание)'));
    await tester.pump();
    expect(find.text('Карточка упражнения'), findsOneWidget);
    await tester.tap(find.text('Кобра (удержание)'));
    await tester.pump();
    expect(find.text('Карточка упражнения'), findsNothing);

    // The way back leads to where the list was opened from.
    await tester.tap(find.bySemanticsLabel('Назад'));
    await tester.pumpAndSettle();
    expect(find.text('Разминка'), findsNothing);
    expect(find.text('Сегодня выполнено!'), findsNothing);
    expect(find.textContaining('упражнений'), findsOneWidget);
  });

  testWidgets('shows an exercise in full for any of the four figures', (tester) async {
    await open(tester);
    await tester.tap(find.text('Планка на локтях'));
    await tester.pump();
    await tester.tap(find.text('Карточка упражнения'));
    await tester.pumpAndSettle();

    expect(find.text('Разминка'), findsNothing);
    expect(find.text('КАК ДЕЛАТЬ'), findsOneWidget);
    expect(find.text('ПРАВИЛЬНО'), findsOneWidget);
    expect(find.text('ОШИБКИ'), findsOneWidget);
    expect(find.text('1.'), findsOneWidget);
    expect(find.text('Локти под плечами.'), findsOneWidget);

    Finder picture(String figure) => find.byWidgetPredicate(
      (w) =>
          w is Image && w.image is AssetImage && (w.image as AssetImage).assetName.endsWith('C01_${figure}_still.webp'),
    );
    expect(picture('m'), findsOneWidget);
    await tester.tap(find.text('Девочка'));
    await tester.pump();
    expect(picture('g'), findsOneWidget);
    expect(picture('m'), findsNothing);

    await tester.tap(find.bySemanticsLabel('Закрыть'));
    await tester.pumpAndSettle();
    expect(find.text('Разминка'), findsOneWidget);
    expect(find.text('Карточка упражнения'), findsNothing);
  });

  testWidgets('replaces an exercise today, or on the days picked', (tester) async {
    final m = await open(tester);
    final everyDay = [for (var d = 1; d <= 30; d++) mainIds(m, d)];
    final easier = m.content.similar('C01').easier.first.id;

    await tester.tap(find.text('Планка на локтях'));
    await tester.pump();
    await tester.tap(find.text('Заменить'));
    await tester.pumpAndSettle();
    expect(find.text('Заменить: Планка на локтях'), findsOneWidget);
    expect(find.text('ГДЕ ЗАМЕНИТЬ'), findsOneWidget);
    expect(find.text('ЛЕГЧЕ'), findsOneWidget);
    expect(find.text('ПОХОЖЕ'), findsOneWidget);
    expect(find.text('СЛОЖНЕЕ'), findsOneWidget);
    expect(find.text('30'), findsNothing);

    // With nothing picked the program stays as it was, and says so.
    await tester.tap(find.text('Выбрать').first);
    await tester.pump();
    expect(find.text('30'), findsOneWidget);
    await tester.tap(find.text('Выбрать').at(1));
    await tester.pumpAndSettle();
    expect(find.text('Не получилось изменить программу. Попробуйте ещё раз.'), findsOneWidget);
    expect(mainIds(m, 1), everyDay[0]);

    await tester.tap(find.text('3'));
    await tester.pump();
    await tester.tap(find.text('1'));
    await tester.pump();
    await tester.tap(find.text('Выбрать').at(1));
    await tester.pumpAndSettle();

    // Back on the list, with the new exercise in its place.
    expect(find.text('Заменить: Планка на локтях'), findsNothing);
    expect(find.text('Основная часть · 2 круга'), findsOneWidget);
    expect(find.text('Планка на локтях'), findsNothing);
    expect(mainIds(m, 1).first, easier);
    for (var d = 1; d <= 30; d++) {
      final want = d == 1 || d == 3 ? [for (final id in everyDay[d - 1]) id == 'C01' ? easier : id] : everyDay[d - 1];
      expect(mainIds(m, d), want, reason: 'day $d');
    }
  });

  testWidgets('removes an exercise after asking where, but never the last of a part', (tester) async {
    final m = await open(tester);
    final before = [for (final it in m.program.cooldown) it.id];

    await tester.tap(find.text('Поза ребёнка'));
    await tester.pump();
    await tester.tap(find.text('Убрать'));
    await tester.pump();
    expect(find.text('Убрать:'), findsOneWidget);
    expect(find.text('Убрать'), findsNothing);
    await tester.tap(find.text('Сегодня'));
    await tester.pumpAndSettle();

    expect(find.text('Поза ребёнка'), findsNothing);
    expect(find.text('Убрать:'), findsNothing);
    expect([for (final it in m.program.cooldownFor(0)) it.id], before.where((id) => id != 'CD07'));
    expect([for (final it in m.program.cooldownFor(1)) it.id], before);

    // Take out the rest of today's cool-down; the last one stays.
    final rest = [for (final it in m.program.cooldownFor(0)) it.id];
    final texts = await m.content.exerciseTexts('ru');
    for (final id in rest) {
      await tester.tap(find.text(texts[id]!.name));
      await tester.pump();
      await tester.tap(find.text('Убрать'));
      await tester.pump();
      await tester.tap(find.text('Все дни'));
      await tester.pumpAndSettle();
    }
    expect(find.text('Это последнее упражнение в этой части дня — его нельзя убрать.'), findsOneWidget);
    expect(find.text('Убрать:'), findsNothing);
    expect([for (final it in m.program.cooldownFor(0)) it.id], [rest.last]);
    expect(find.text(texts[rest.last]!.name), findsOneWidget);
    expect(m.workout(1).items.where((it) => it.slot == Slot.cooldown), hasLength(1));
  });
}
