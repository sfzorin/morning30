/// The server's addresses for the app (internal/appapi and the sign-in
/// handlers of internal/googlelogin and internal/applelogin).
library;

import 'dart:convert';
import 'dart:io' show SocketException, HandshakeException;
import 'dart:async' show TimeoutException;

import 'package:http/http.dart' as http;

/// A refusal or a failure. [key] is the string to show: one of the site's
/// own messages (auth.err_invalid, auth.google_retry…), or "offline".
class ApiError implements Exception {
  const ApiError(this.key, [this.status = 0]);

  final String key;
  final int status;

  /// The session is gone: it expired, was signed out or the account deleted.
  bool get signedOut => status == 401 && key == 'sign_in_required';

  @override
  String toString() => 'ApiError($status, $key)';
}

/// The address of the app's server. A development build points elsewhere
/// with `--dart-define=MORNING30_SERVER=http://localhost:8080`.
const defaultServer = String.fromEnvironment('MORNING30_SERVER', defaultValue: 'https://morning30.com');

class Api {
  Api({required this.platform, String server = defaultServer, http.Client? client, this.lang = 'en'})
    : server = Uri.parse(server),
      _client = client ?? http.Client();

  /// "app" on the iPhone, "app-android" on Android.
  final String platform;
  final Uri server;
  final http.Client _client;

  /// The language of messages that come from the server.
  String lang;

  static const _timeout = Duration(seconds: 25);

  Map<String, String> _headers({String? token, String? cookie, bool json = true}) => {
    'X-Morning30-Auth': platform,
    'Accept-Language': lang,
    'User-Agent': 'morning30-app/1',
    'Content-Type': ?(json ? 'application/json' : null),
    'Authorization': ?(token == null ? null : 'Bearer $token'),
    'Cookie': ?cookie,
  };

  Future<http.Response> _send(Future<http.Response> Function() request) async {
    final http.Response response;
    try {
      response = await request().timeout(_timeout);
    } on SocketException {
      throw const ApiError('offline');
    } on HandshakeException {
      throw const ApiError('offline');
    } on TimeoutException {
      throw const ApiError('offline');
    } on http.ClientException {
      throw const ApiError('offline');
    }
    if (response.statusCode >= 400) {
      String key = 'try_again';
      try {
        final body = jsonDecode(utf8.decode(response.bodyBytes));
        if (body is Map && body['error'] is String) key = body['error'] as String;
      } on FormatException {
        // A page from a proxy: the server is not reachable as it should be.
      }
      throw ApiError(key, response.statusCode);
    }
    return response;
  }

  Future<Map<String, dynamic>> _post(String path, Object? body, {String? token}) async {
    final response = await _send(
      () => _client.post(
        server.resolve(path),
        headers: _headers(token: token),
        body: jsonEncode(body ?? {}),
      ),
    );
    if (response.statusCode == 204 || response.bodyBytes.isEmpty) return const {};
    return jsonDecode(utf8.decode(response.bodyBytes)) as Map<String, dynamic>;
  }

  Future<String> _token(String path, Object body, {String? token}) async =>
      (await _post(path, body, token: token))['token'] as String;

  Future<String> login(String email, String password, {String? token}) =>
      _token('/api/app/login', {'email': email, 'password': password}, token: token);

  /// [token] is a guest session the old app left; the guest becomes the account.
  Future<String> register(String email, String password, String name, String lang, {String? token}) =>
      _token('/api/app/register', {'email': email, 'password': password, 'name': name, 'lang': lang}, token: token);

  /// Sends the phone's changes and returns the whole account.
  Future<Map<String, dynamic>> sync(String token, Map<String, dynamic> changes) =>
      _post('/api/app/sync', changes, token: token);

  Future<void> logout(String token) => _post('/api/app/logout', null, token: token);

  Future<void> deleteAccount(String token) => _post('/api/app/delete', null, token: token);

  /// Redeems the code a browser handed over with the verifier only this app
  /// knows.
  Future<String> handoff(String code, String verifier) =>
      _token('/api/app/handoff', {'code': code, 'verifier': verifier});

  /// The address of the browser-side handoff for [challenge].
  Uri handoffUrl(String challenge) => server.resolve('/app/handoff').replace(queryParameters: {'challenge': challenge});

  /// The first cookie a response sets, as `name=value`: the sign-in's own
  /// flow cookie, which must come back with its finish.
  static String? _flowCookie(http.Response response) => response.headers['set-cookie']?.split(';').first;

  /// Starts Google's sign-in: the page to open and the flow cookie. [link]
  /// adds Google to the signed-in account.
  Future<({Uri page, String cookie})> googleStart({String? token, bool link = false}) async {
    final response = await _send(
      () => _client.get(
        server.resolve('/auth/google/start${link ? '?link=1' : ''}'),
        headers: _headers(token: token, json: false),
      ),
    );
    final cookie = _flowCookie(response);
    if (cookie == null) throw const ApiError('auth.google_retry');
    final page = (jsonDecode(response.body) as Map<String, dynamic>)['authorization_url'] as String;
    return (page: Uri.parse(page), cookie: cookie);
  }

  /// Finishes Google's sign-in with what the browser brought back.
  Future<String> googleFinish({String? token, required String cookie, required Uri callback}) async {
    final response = await _send(
      () => _client.post(
        server.resolve('/auth/google/ios/finish'),
        headers: {
          ..._headers(token: token, cookie: cookie, json: false),
          'Content-Type': 'application/x-www-form-urlencoded',
        },
        body: {
          'state': callback.queryParameters['state'] ?? '',
          'code': callback.queryParameters['code'] ?? '',
          'error': ?callback.queryParameters['error'],
        },
      ),
    );
    return (jsonDecode(response.body) as Map<String, dynamic>)['token'] as String;
  }

  /// Starts Sign in with Apple: the nonce Apple must sign and the flow cookie.
  Future<({String nonce, String cookie})> appleStart({String? token}) async {
    final response = await _send(
      () => _client.post(server.resolve('/auth/apple/start'), headers: _headers(token: token, json: false)),
    );
    final cookie = _flowCookie(response);
    if (cookie == null) throw const ApiError('auth.apple_retry');
    return (nonce: (jsonDecode(response.body) as Map<String, dynamic>)['nonce'] as String, cookie: cookie);
  }

  Future<String> appleFinish({
    String? token,
    required String cookie,
    required String identityToken,
    required String code,
  }) async {
    final response = await _send(
      () => _client.post(
        server.resolve('/auth/apple/finish'),
        headers: {
          ..._headers(token: token, cookie: cookie, json: false),
          'Content-Type': 'application/x-www-form-urlencoded',
        },
        body: {'identity_token': identityToken, 'code': code},
      ),
    );
    return (jsonDecode(response.body) as Map<String, dynamic>)['token'] as String;
  }
}
