// Signing in as the user meets it: the first screen of a newcomer, the
// account in settings, signing up from there, and signing out.
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/main.dart';
import 'package:morning30/sync/api.dart';
import 'package:morning30/sync/sync.dart';

import 'content_test.dart' show readContent;
import 'sync_test.dart' show account;

/// The server of these tests: one account, a@example.com with "secret".
MockClient server(List<String> calls) => MockClient((request) async {
  calls.add(request.url.path);
  final body = request.body.isEmpty ? <String, dynamic>{} : jsonDecode(request.body) as Map<String, dynamic>;
  http.Response json(Object value, [int status = 200]) =>
      http.Response(jsonEncode(value), status, headers: {'content-type': 'application/json'});
  switch (request.url.path) {
    case '/api/app/login':
      return body['password'] == 'secret' ? json({'token': 't1'}) : json({'error': 'auth.err_invalid'}, 401);
    case '/api/app/register':
      return json({'token': 't2'});
    case '/api/app/sync':
      return json(account(name: 'Аня'));
    case '/api/app/logout':
      return http.Response('', 204);
  }
  return json({'error': 'not_found'}, 404);
});

Future<AppModel> startWithAccounts(WidgetTester tester, List<String> calls, {Store? store}) async {
  late AppModel model;
  await tester.runAsync(() async {
    final s = store ?? Store.memory();
    model = await AppModel.start(
      content: await Content.load(readContent),
      store: s,
      deviceLanguages: ['ru-RU'],
      now: () => DateTime(2026, 12, 8, 8),
      sync: Sync(
        store: s,
        api: Api(platform: 'app', server: 'https://morning30.test', client: server(calls)),
        tokens: MemoryTokenStore(),
        delay: const Duration(milliseconds: 10),
      ),
    );
  });
  return model;
}

void main() {
  testWidgets('a newcomer can go on without an account', (tester) async {
    tester.view.physicalSize = const Size(402, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final calls = <String>[];
    final model = await startWithAccounts(tester, calls);
    await tester.pumpWidget(MorningApp(model: model));
    for (final text in [
      'morning30.com',
      'Вход',
      'Продолжить с Google',
      'Эл. почта',
      'Пароль',
      'Продолжить без регистрации',
    ]) {
      expect(find.text(text), findsWidgets, reason: text);
    }
    await tester.tap(find.text('Продолжить без регистрации'));
    await tester.pumpAndSettle();
    expect(find.text('Доброе утро!'), findsOneWidget);
    // Without an account nothing goes to the network.
    model.complete(eventId: 'local-receipt-000000000000000000001', day: 1, startedAt: 0);
    await tester.pump(const Duration(seconds: 1));
    expect(calls, isEmpty);
  });

  testWidgets('signing in shows the account in settings, and signing out returns to the first screen', (tester) async {
    tester.view.physicalSize = const Size(402, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final calls = <String>[];
    final model = await startWithAccounts(tester, calls);
    await tester.pumpWidget(MorningApp(model: model));

    Future<void> type(int field, String text) async {
      await tester.enterText(find.byType(EditableText).at(field), text);
      await tester.pump();
    }

    await tester.tap(find.text('Войти'));
    await tester.pump();
    expect(find.text(model.strings.t('auth.err_required')), findsOneWidget);
    await type(0, 'a@example.com');
    await type(1, 'wrong');
    await tester.tap(find.text('Войти'));
    await tester.pumpAndSettle();
    expect(find.text(model.strings.t('auth.err_invalid')), findsOneWidget);
    await type(1, 'secret');
    await tester.tap(find.text('Войти'));
    await tester.pumpAndSettle();
    expect(calls, containsAllInOrder(['/api/app/login', '/api/app/sync']));
    expect(find.text('Доброе утро, Аня!'), findsOneWidget);

    await tester.tap(find.bySemanticsLabel('Настройки'));
    await tester.pumpAndSettle();
    expect(find.text('a@example.com'), findsOneWidget);
    expect(find.text('Привязать аккаунт Google'), findsOneWidget);
    expect(find.text('Удалить аккаунт'), findsOneWidget);
    expect(find.text('Регистрация'), findsNothing);

    await tester.tap(find.text('Выйти'));
    await tester.pumpAndSettle();
    expect(calls.last, '/api/app/logout');
    expect(find.text('Продолжить без регистрации'), findsOneWidget);
    expect(model.name, '');
  });

  testWidgets('someone without an account signs up from settings and keeps what they did', (tester) async {
    tester.view.physicalSize = const Size(402, 1800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final calls = <String>[];
    final model = await startWithAccounts(tester, calls);
    model.continueWithoutAccount();
    await tester.pumpWidget(MorningApp(model: model));
    await tester.tap(find.bySemanticsLabel('Настройки'));
    await tester.pumpAndSettle();
    expect(find.text('Продолжить с Google'), findsOneWidget);
    expect(find.text('Удалить аккаунт'), findsNothing);

    await tester.tap(find.text('Регистрация'));
    await tester.pumpAndSettle();
    expect(find.text('Имя'), findsWidgets);
    expect(find.text('Продолжить без регистрации'), findsNothing);
    final fields = find.descendant(of: find.byType(AutofillGroup), matching: find.byType(EditableText));
    await tester.enterText(fields.at(0), 'Аня');
    await tester.enterText(fields.at(1), 'new@example.com');
    await tester.enterText(fields.at(2), 'secret');
    await tester.pump();
    await tester.tap(find.text('Создать аккаунт'));
    await tester.pumpAndSettle();
    expect(calls, containsAllInOrder(['/api/app/register', '/api/app/sync', '/api/app/sync']));
    // Back in settings, signed in.
    expect(find.text('Выйти'), findsOneWidget);
    await tester.pump(const Duration(seconds: 1));
  });
}
