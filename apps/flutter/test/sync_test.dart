// Sync as the server sees it: what the phone sends when it joins an account
// and afterwards, and what it does with the account that comes back. The
// server's side of the same exchange is tested in internal/db/appsync_test.go
// and internal/appapi.
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/sync/api.dart';
import 'package:morning30/sync/sync.dart';

/// An account as the server returns it.
Map<String, dynamic> account({
  bool empty = false,
  String name = '',
  String lang = 'ru',
  List<Map<String, dynamic>> rows = const [],
  int current = 0,
  String program = '',
  int position = 0,
  List<String> activity = const [],
  List<Map<String, dynamic>> tests = const [],
  List<Map<String, dynamic>> weights = const [],
  Map<String, dynamic>? profile,
}) => {
  'account': {'email': 'a@example.com', 'guest': false, 'google': false, 'apple': false},
  'name': name,
  'lang': lang,
  'voiceMode': 'normal',
  'profile': profile ?? {'saved': false, 'figure': 'm'},
  'programs': {
    'current': current,
    'program': program,
    'position': position,
    'level': 0,
    'rounds': 2,
    'restWarmup': 10,
    'restMain': 20,
    'restCooldown': 10,
    'rows': rows,
  },
  'activity': activity,
  'tests': tests,
  'weights': weights,
  'empty': empty,
};

/// A server that answers each sync from [answer] and keeps what was sent.
class FakeServer {
  FakeServer(this.answer);

  Map<String, dynamic> Function(Map<String, dynamic> sent, int call) answer;
  final sent = <Map<String, dynamic>>[];
  final tokens = <String?>[];
  int status = 200;

  /// Runs while a request is on its way, as if the user did something then.
  void Function()? during;

  late final client = MockClient((request) async {
    tokens.add(request.headers['Authorization']);
    if (status != 200) return http.Response(jsonEncode({'error': 'sign_in_required'}), status);
    final body = jsonDecode(request.body) as Map<String, dynamic>;
    sent.add(body);
    during?.call();
    during = null;
    return http.Response(jsonEncode(answer(body, sent.length)), 200, headers: {'content-type': 'application/json'});
  });
}

Future<(Sync, Store, FakeServer, MemoryTokenStore)> start(
  Map<String, dynamic> Function(Map<String, dynamic>, int) answer, {
  void Function(Store)? before,
}) async {
  final store = Store.memory();
  before?.call(store);
  final server = FakeServer(answer);
  final tokens = MemoryTokenStore();
  final sync = Sync(
    store: store,
    api: Api(platform: 'app', server: 'https://morning30.test', client: server.client),
    tokens: tokens,
    delay: Duration.zero,
  );
  await sync.start();
  return (sync, store, server, tokens);
}

const plank = '{"name":"Plank","days":[]}';

/// Someone who used the app for a while without an account.
void usedWithoutAccount(Store store) {
  store.put('name', 'Аня');
  store.put('lang', 'ru');
  final id = store.addSelected(source: 'plank30', name: 'Plank', program: plank);
  store.switchSelected(id);
  store.complete(
    const Completion(
      eventId: 'phone-receipt-00000000000000000001',
      day: 1,
      position: 0,
      completedAt: '2026-12-05T07:00:00.000Z',
      completedOn: '2026-12-05',
    ),
  );
  store.addFitnessTest(
    const FitnessTestRow(
      id: 0,
      pushUps: 10,
      squats: 20,
      plankSec: 30,
      pullUps: 4,
      score: 40,
      weightPoints: 0,
      takenAt: '2026-12-06T07:00:00Z',
    ),
  );
  store.logWeight(const WeightEntry('2026-12-06', 61));
}

void main() {
  test('an empty account takes everything the phone has', () async {
    String? testId;
    final (sync, store, server, tokens) = await start(
      (sent, call) => call == 1
          ? account(empty: true)
          : account(
              name: 'Аня',
              rows: [
                {
                  'id': 41,
                  'source': 'plank30',
                  'name': 'Plank',
                  'program': plank,
                  'position': 1,
                  'level': 0,
                  'rounds': 2,
                },
              ],
              current: 41,
              program: plank,
              position: 1,
              activity: ['2026-12-05'],
              tests: [
                {
                  'id': testId ??= (sent['tests'] as List).single['id'] as String,
                  'pushUps': 10,
                  'squats': 20,
                  'plankSec': 30,
                  'pullUps': 4,
                  'score': 40,
                  'weightPoints': 0,
                  'takenAt': '2026-12-06T07:00:00Z',
                },
              ],
              weights: [
                {'on': '2026-11-06', 'kg': 63},
                {'on': '2026-12-06', 'kg': 61},
              ],
            ),
      before: usedWithoutAccount,
    );
    await sync.signedInWith('token-1');

    expect(tokens.token, 'token-1');
    expect(server.tokens, everyElement('Bearer token-1'));
    // The first request only asks what the account holds.
    expect(server.sent.first, isEmpty);
    final adopt = server.sent[1];
    expect(adopt['mode'], 'adopt');
    expect((adopt['name'] as Map)['value'], 'Аня');
    expect((adopt['lang'] as Map)['value'], 'ru');
    expect(adopt.keys, contains('programs'));
    // What the phone never set stays the account's.
    expect(adopt.keys, isNot(contains('voiceMode')));
    expect(adopt.keys, isNot(contains('profile')));
    expect(adopt['activity'], ['2026-12-05']);
    expect(adopt['weights'], [
      {'on': '2026-12-06', 'kg': 61},
    ]);
    expect((adopt['completions'] as List).single['eventId'], 'phone-receipt-00000000000000000001');
    final programs = (adopt['programs'] as Map)['value'] as Map;
    // A row the server has not seen goes with a negative id.
    expect((programs['rows'] as List).single['id'], lessThan(0));
    expect(programs['current'], (programs['rows'] as List).single['id']);
    expect(programs['position'], 1);

    // The account came back: the server's ids, nothing left to send.
    expect(store.programRows().single.id, 41);
    expect(store.programRows().single.server, isTrue);
    expect(store.currentSelected, 41);
    expect(store.dirtyUnits(), isEmpty);
    expect(store.unsentCompletions(), isEmpty);
    expect(store.unsentTests(), isEmpty);
    expect(store.unsentWeights(), isEmpty);
    // Weights entered on the site come with the account.
    expect([for (final w in store.weightLog()) '${w.on} ${w.kg}'], ['2026-11-06 63', '2026-12-06 61']);
    expect(sync.account?.email, 'a@example.com');

    // The next sync sends nothing that has not changed.
    await sync.run();
    final next = server.sent.last;
    expect(next['mode'], '');
    expect(next.keys, isNot(contains('name')));
    expect(next['completions'], isEmpty);
  });

  test('a new phone keeps the name of an account that has no history yet', () async {
    // Signed up on the site, or in the old app this one replaces: a name,
    // nothing done yet.
    final (sync, store, server, _) = await start((sent, call) => account(empty: call == 1, name: 'Миграция'));
    await sync.signedInWith('token');
    final adopt = server.sent[1];
    expect(adopt['mode'], 'adopt');
    expect(adopt.keys, isNot(contains('name')));
    expect(adopt.keys, isNot(contains('lang')));
    expect(adopt.keys, isNot(contains('programs')));
    expect(store.text('name'), 'Миграция');
    expect(store.dirtyUnits(), isEmpty);
  });

  test("an account with its own history takes the phone's workouts and keeps its settings", () async {
    final (sync, store, server, _) = await start(
      (sent, call) => account(name: 'Account', position: 12, activity: ['2026-11-01', '2026-12-05']),
      before: usedWithoutAccount,
    );
    await sync.signedInWith('token');
    final merge = server.sent[1];
    expect(merge['mode'], 'merge');
    expect(merge.keys, isNot(contains('name')));
    expect(merge.keys, isNot(contains('programs')));
    expect(merge['completions'], hasLength(1));
    expect(merge['tests'], hasLength(1));
    expect(store.text('name'), 'Account');
    expect(store.position, 12);
    expect(store.programRows(), isEmpty);
    expect(store.currentSelected, 0);
    expect(store.dirtyUnits(), isEmpty);
    expect(store.activity(), {'2026-11-01', '2026-12-05'});
  });

  test('later syncs send each changed part with the moment it changed', () async {
    var name = '';
    final (sync, store, server, _) = await start((sent, call) => account(name: name));
    await sync.signedInWith('token');
    final before = DateTime.now().millisecondsSinceEpoch;
    store.put('name', 'Новое');
    store.put('voice_mode', 'min');
    name = 'Новое';
    await sync.run();
    final sent = server.sent.last;
    expect(sent['mode'], '');
    expect((sent['name'] as Map)['value'], 'Новое');
    expect((sent['name'] as Map)['at'], greaterThanOrEqualTo(before));
    expect((sent['voiceMode'] as Map)['value'], 'min');
    expect(sent.keys, isNot(contains('profile')));
    expect(sent.keys, isNot(contains('programs')));
  });

  test('starting over is sent once', () async {
    final (sync, store, server, _) = await start((sent, call) => account());
    await sync.signedInWith('token');
    store.resetProgress();
    await sync.run();
    expect(server.sent.last['reset'], greaterThan(0));
    await sync.run();
    expect(server.sent.last['reset'], 0);
  });

  test('a change made while the server answers is sent again before the answer is used', () async {
    final (sync, store, server, _) = await start((sent, call) => account(name: 'Server'));
    await sync.signedInWith('token');
    final calls = server.sent.length;
    server.during = () => store.put('name', 'Typed meanwhile');
    store.put('voice_mode', 'off');
    await sync.run();
    expect(server.sent.length, calls + 2);
    expect((server.sent.last['name'] as Map)['value'], 'Typed meanwhile');
  });

  test('a session that ended elsewhere leaves the phone as it is, signed out', () async {
    final (sync, store, server, tokens) = await start((sent, call) => account(), before: usedWithoutAccount);
    await sync.signedInWith('token');
    server.status = 401;
    store.put('name', 'Offline');
    await expectLater(sync.run(), throwsA(isA<ApiError>().having((e) => e.signedOut, 'signedOut', isTrue)));
    expect(sync.signedIn, isFalse);
    expect(tokens.token, isNull);
    expect(sync.account, isNull);
    expect(store.text('name'), 'Offline');
  });

  test('signing out empties the phone', () async {
    final (sync, store, _, tokens) = await start((sent, call) => account(name: 'Аня'), before: usedWithoutAccount);
    await sync.signedInWith('token');
    await sync.signOut();
    expect(tokens.token, isNull);
    expect(store.text('name'), isNull);
    expect(store.activity(), isEmpty);
    expect(store.programRows(), isEmpty);
  });
}
