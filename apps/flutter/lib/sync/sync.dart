/// Keeps the phone and the account in step.
///
/// The phone is where the user trains; it never waits for the network. A
/// sync sends what changed — finished workouts and self-tests, and each part
/// of the account ([SyncUnit]) with the moment it changed — and writes in the
/// whole account the server answers with. On the server the later change of
/// a part wins, so an edit made on the site and another made offline on the
/// phone settle the same way wherever they are looked at. Workouts move the
/// cycle on the server just as they did on the phone.
///
/// The first sync after signing in decides what the account gets: an empty
/// account takes everything the phone has ("adopt"); one with its own history
/// takes the phone's workouts and tests, and the phone takes its settings and
/// programs ("merge").
library;

import 'dart:async';
import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../data/store.dart';
import 'api.dart';

/// Where the session token is kept.
abstract class TokenStore {
  Future<String?> read();
  Future<void> write(String? token);
}

/// The system's keychain (Keychain on the iPhone, the Keystore on Android).
class SecureTokenStore implements TokenStore {
  static const _storage = FlutterSecureStorage();
  static const _key = 'session';

  @override
  Future<String?> read() async {
    try {
      return await _storage.read(key: _key);
    } on Exception {
      return null;
    }
  }

  @override
  Future<void> write(String? token) =>
      token == null ? _storage.delete(key: _key) : _storage.write(key: _key, value: token);
}

class MemoryTokenStore implements TokenStore {
  MemoryTokenStore([this.token]);

  String? token;

  @override
  Future<String?> read() async => token;

  @override
  Future<void> write(String? token) async => this.token = token;
}

/// The account the phone is signed in to.
class Account {
  const Account({required this.email, required this.guest, required this.google, required this.apple});

  factory Account.fromJson(Map<String, dynamic> j) => Account(
    email: j['email'] as String? ?? '',
    guest: j['guest'] as bool? ?? false,
    google: j['google'] as bool? ?? false,
    apple: j['apple'] as bool? ?? false,
  );

  final String email;

  /// A guest of the old site, carried over from the old app.
  final bool guest;
  final bool google;
  final bool apple;

  Map<String, dynamic> toJson() => {'email': email, 'guest': guest, 'google': google, 'apple': apple};
}

class Sync {
  Sync({required this.store, required this.api, required this.tokens, this.delay = const Duration(seconds: 2)});

  final Store store;
  final Api api;
  final TokenStore tokens;

  /// How long changes gather before they are sent.
  final Duration delay;

  /// Called after the account was written into the store.
  void Function()? applied;

  String? _token;
  Timer? _timer;
  Future<void>? _running;
  bool _again = false;

  bool get signedIn => _token != null;
  String? get token => _token;

  Account? get account {
    final raw = store.text('account');
    if (raw == null || !signedIn) return null;
    return Account.fromJson(jsonDecode(raw) as Map<String, dynamic>);
  }

  /// Reads the session and begins to follow the store's changes.
  Future<void> start() async {
    _token = await tokens.read();
    store.onChange = _soon;
  }

  void _soon() {
    if (!signedIn) return;
    _timer?.cancel();
    _timer = Timer(delay, () => run().ignore());
  }

  void dispose() {
    _timer?.cancel();
    store.onChange = null;
  }

  /// Starts using a new session: the first sync joins the phone to it.
  Future<void> signedInWith(String token) async {
    _token = token;
    await tokens.write(token);
    store.remove('joined');
    await run();
  }

  /// Syncs now. Calls that come while a sync runs make it run once more.
  /// Throws [ApiError] when the server cannot be reached or refuses.
  Future<void> run() async {
    _timer?.cancel();
    if (_running != null) {
      _again = true;
      return _running;
    }
    final running = _loop();
    _running = running;
    try {
      await running;
    } finally {
      _running = null;
    }
  }

  Future<void> _loop() async {
    for (var i = 0; i < 4; i++) {
      _again = false;
      if (!signedIn) return;
      final settled = await _once();
      if (settled && !_again) return;
    }
  }

  /// One exchange. False when the phone changed meanwhile and the answer is
  /// already out of date.
  Future<bool> _once() async {
    final token = _token!;
    try {
      var mode = '';
      if (store.text('joined') != '1') {
        final probe = await api.sync(token, const {});
        mode = probe['empty'] == true ? 'adopt' : 'merge';
        if (mode == 'adopt') store.markHeldDirty();
      }
      final generation = store.generation;
      final waiting = store.dirtyUnits();
      final sent = _changes(mode);
      final state = await api.sync(token, sent.body);
      store.markSent(
        units: sent.units,
        resetAt: sent.resetAt,
        completions: sent.completions,
        tests: sent.tests,
        weights: sent.weights,
      );
      if (mode.isNotEmpty) {
        // The account's own settings now stand; nothing the phone had before
        // is waiting to be sent.
        store.markSent(units: waiting, resetAt: store.resetAt, completions: const [], tests: const []);
        store.put('joined', '1');
      }
      if (store.generation != generation) return false;
      _apply(state);
      applied?.call();
      return true;
    } on ApiError catch (e) {
      if (e.signedOut) await _forget();
      rethrow;
    }
  }

  ({
    Map<String, dynamic> body,
    Map<String, int> units,
    int resetAt,
    List<String> completions,
    List<String> tests,
    List<WeightEntry> weights,
  })
  _changes(String mode) {
    final history = mode.isNotEmpty;
    final units = mode == 'merge' ? <String, int>{} : store.dirtyUnits();
    final completions = store.unsentCompletions();
    final tests = store.unsentTests();
    final weights = store.unsentWeights();
    final resetAt = history ? 0 : store.resetAt;
    Map<String, dynamic> stamped(String unit, Object value) => {'value': value, 'at': units[unit]};
    final lang = store.text('lang');
    final body = <String, dynamic>{
      'mode': mode,
      'reset': resetAt,
      'completions': [
        for (final c in completions)
          {
            'eventId': c.eventId,
            'day': c.day,
            'position': c.position,
            'completedAt': c.completedAt,
            'completedOn': c.completedOn,
          },
      ],
      'activity': history ? store.activity().toList() : const <String>[],
      'tests': [
        for (final t in tests)
          {
            'id': t.clientId,
            'pushUps': t.pushUps,
            'squats': t.squats,
            'plankSec': t.plankSec,
            'pullUps': t.pullUps,
            'score': t.score,
            'weightPoints': t.weightPoints,
            'takenAt': t.takenAt,
          },
      ],
      'weights': [
        for (final w in weights) {'on': w.on, 'kg': w.kg},
      ],
      if (units.containsKey(SyncUnit.name)) 'name': stamped(SyncUnit.name, store.text('name') ?? ''),
      if (units.containsKey(SyncUnit.lang) && lang != null) 'lang': stamped(SyncUnit.lang, lang),
      if (units.containsKey(SyncUnit.voice)) 'voiceMode': stamped(SyncUnit.voice, store.text('voice_mode') ?? 'normal'),
      if (units.containsKey(SyncUnit.profile)) 'profile': stamped(SyncUnit.profile, _profile()),
      if (units.containsKey(SyncUnit.programs)) 'programs': stamped(SyncUnit.programs, _programs()),
    };
    return (
      body: body,
      units: units,
      resetAt: resetAt,
      completions: [for (final c in completions) c.eventId],
      tests: [for (final t in tests) t.clientId],
      weights: weights,
    );
  }

  Map<String, dynamic> _profile() {
    final figure = store.text('figure');
    return {
      'saved': store.text('profile') != null,
      'figure': const {'m', 'f', 'b', 'g'}.contains(figure) ? figure : 'm',
      'birthYear': store.number('birth_year', 0),
      'birthMonth': store.number('birth_month', 0),
      'height': store.number('height', 0),
      'weight': store.number('weight', 0),
      'concerns': store.text('concerns') ?? '',
    };
  }

  /// Rows the server has not seen yet go with negative ids, so they cannot
  /// be taken for its own rows; it gives them ids of its own.
  Map<String, dynamic> _programs() {
    final rows = store.programRows();
    int idOf(int id) => rows.firstWhere((r) => r.id == id, orElse: () => rows.first).server ? id : -id;
    final current = store.currentSelected;
    return {
      'current': current == 0 || rows.isEmpty ? 0 : idOf(current),
      'program': store.activeProgram,
      'position': store.position,
      'level': store.number('level', 0),
      'rounds': store.number('rounds', 2),
      'restWarmup': store.number('rest_warmup', 10),
      'restMain': store.number('rest_main', 20),
      'restCooldown': store.number('rest_cooldown', 10),
      'rows': [
        for (final r in rows)
          {
            'id': r.server ? r.id : -r.id,
            'source': r.source,
            'name': r.name,
            'program': r.program,
            'position': r.position,
            'level': r.level,
            'rounds': r.rounds,
            'restWarmup': r.restWarmup,
            'restMain': r.restMain,
            'restCooldown': r.restCooldown,
          },
      ],
    };
  }

  void _apply(Map<String, dynamic> s) {
    final profile = s['profile'] as Map<String, dynamic>;
    final programs = s['programs'] as Map<String, dynamic>;
    final tests = [for (final t in (s['tests'] as List? ?? const [])) t as Map<String, dynamic>]
      ..sort((a, b) => (a['takenAt'] as String).compareTo(b['takenAt'] as String));
    int n(Object? v) => (v as num?)?.toInt() ?? 0;
    store.put('account', jsonEncode(s['account']));
    store.applyAccount(
      name: s['name'] as String? ?? '',
      lang: (s['lang'] as String?)?.isEmpty ?? true ? null : s['lang'] as String,
      voiceMode: s['voiceMode'] as String? ?? 'normal',
      figure: profile['figure'] as String? ?? 'm',
      profile: profile['saved'] == true
          ? {
              'birth_year': n(profile['birthYear']),
              'birth_month': n(profile['birthMonth']),
              'height': n(profile['height']),
              'weight': n(profile['weight']),
            }
          : null,
      concerns: profile['concerns'] as String? ?? '',
      rows: [
        for (final r in (programs['rows'] as List? ?? const []).cast<Map<String, dynamic>>())
          SelectedRow(
            id: n(r['id']),
            source: r['source'] as String? ?? '',
            name: r['name'] as String? ?? '',
            program: r['program'] as String? ?? '',
            position: n(r['position']),
            level: n(r['level']),
            rounds: n(r['rounds']),
            restWarmup: (r['restWarmup'] as num?)?.toInt(),
            restMain: (r['restMain'] as num?)?.toInt(),
            restCooldown: (r['restCooldown'] as num?)?.toInt(),
            server: true,
          ),
      ],
      current: n(programs['current']),
      program: programs['program'] as String? ?? '',
      slotPosition: n(programs['position']),
      level: n(programs['level']),
      rounds: n(programs['rounds']),
      restWarmup: n(programs['restWarmup']),
      restMain: n(programs['restMain']),
      restCooldown: n(programs['restCooldown']),
      activity: {for (final d in (s['activity'] as List? ?? const [])) d as String},
      tests: [
        for (final t in tests)
          FitnessTestRow(
            id: 0,
            clientId: t['id'] as String,
            pushUps: n(t['pushUps']),
            squats: n(t['squats']),
            plankSec: n(t['plankSec']),
            pullUps: n(t['pullUps']),
            score: n(t['score']),
            weightPoints: n(t['weightPoints']),
            takenAt: t['takenAt'] as String,
          ),
      ],
      weights: [
        for (final w in (s['weights'] as List? ?? const []).cast<Map<String, dynamic>>())
          WeightEntry(w['on'] as String, n(w['kg'])),
      ],
    );
  }

  /// The session ended elsewhere: the phone keeps what it has, unsigned.
  Future<void> _forget() async {
    _token = null;
    await tokens.write(null);
    store.remove('account');
    store.remove('joined');
  }

  /// Sends what is left, ends the session and empties the phone.
  Future<void> signOut() async {
    final token = _token;
    if (token != null) {
      try {
        await run();
        await api.logout(token);
      } on ApiError {
        // Offline: the session expires on its own.
      }
    }
    _token = null;
    await tokens.write(null);
    store.wipe();
  }

  /// Deletes the account on the server, then everything on the phone.
  Future<void> deleteAccount() async {
    final token = _token;
    if (token != null) await api.deleteAccount(token);
    _token = null;
    await tokens.write(null);
    store.wipe();
  }
}
