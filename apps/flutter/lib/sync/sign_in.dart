/// What signing in needs from the phone itself: the system's sign-in
/// browser, Sign in with Apple, and what the old app left behind. Tests
/// replace it.
library;

import 'dart:io' show Platform;

import 'package:flutter/services.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';
import 'package:sign_in_with_apple/sign_in_with_apple.dart';

/// The user closed the sign-in window: nothing to report.
class SignInCancelled implements Exception {
  const SignInCancelled();
}

class SignInDevices {
  const SignInDevices();

  static const _channel = MethodChannel('morning30/migration');

  /// The app's address scheme the server sends sign-ins back to.
  static const scheme = 'morning30-auth';

  /// "app" on the iPhone, "app-android" on Android: how the server answers.
  String get platform => Platform.isAndroid ? 'app-android' : 'app';

  /// Sign in with Apple is offered on the iPhone, as on the site.
  bool get apple => Platform.isIOS;

  /// Opens [page] in the system's sign-in browser and returns the address it
  /// came back to.
  Future<Uri> browser(Uri page) async {
    try {
      return Uri.parse(await FlutterWebAuth2.authenticate(url: page.toString(), callbackUrlScheme: scheme));
    } on PlatformException catch (e) {
      if (e.code == 'CANCELED') throw const SignInCancelled();
      rethrow;
    }
  }

  /// Apple's signed answer to [nonce].
  Future<({String identityToken, String code})> signInWithApple(String nonce) async {
    try {
      final c = await SignInWithApple.getAppleIDCredential(scopes: [AppleIDAuthorizationScopes.email], nonce: nonce);
      final token = c.identityToken;
      if (token == null) throw const SignInCancelled();
      return (identityToken: token, code: c.authorizationCode);
    } on SignInWithAppleAuthorizationException catch (e) {
      if (e.code == AuthorizationErrorCode.canceled) throw const SignInCancelled();
      rethrow;
    }
  }

  /// The session the old iPhone app kept in its web view, if it is there.
  Future<String?> oldAppSession() async {
    if (!Platform.isIOS) return null;
    try {
      return await _channel.invokeMethod<String>('oldSession');
    } on PlatformException {
      return null;
    } on MissingPluginException {
      return null;
    }
  }

  /// Whether this Android install replaced an earlier version of the app —
  /// the old one, which kept its sign-in in the browser.
  Future<bool> updatedOnAndroid() async {
    if (!Platform.isAndroid) return false;
    try {
      return await _channel.invokeMethod<bool>('updated') ?? false;
    } on PlatformException {
      return false;
    } on MissingPluginException {
      return false;
    }
  }
}
