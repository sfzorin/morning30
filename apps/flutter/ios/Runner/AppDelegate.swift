import Flutter
import UIKit
import WebKit

@main
@objc class AppDelegate: FlutterAppDelegate, FlutterImplicitEngineDelegate {
  override func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
  ) -> Bool {
    return super.application(application, didFinishLaunchingWithOptions: launchOptions)
  }

  func didInitializeImplicitFlutterEngine(_ engineBridge: FlutterImplicitEngineBridge) {
    GeneratedPluginRegistrant.register(with: engineBridge.pluginRegistry)
    if let registrar = engineBridge.pluginRegistry.registrar(forPlugin: "Morning30Migration") {
      Migration.register(registrar.messenger())
    }
  }
}

/// What the old app (a web view of morning30.com with the same bundle id)
/// left behind: its sign-in, kept as the site's `session` cookie in the
/// web view's store, and its morning reminder time. The new app carries them
/// over once and needs no password.
enum Migration {
  /// A debug build of the old app ran against the server on this Mac.
  static func site(_ domain: String) -> Bool {
    #if DEBUG
      if domain == "localhost" { return true }
    #endif
    return domain == "morning30.com" || domain.hasSuffix(".morning30.com")
  }

  static func register(_ messenger: FlutterBinaryMessenger) {
    let channel = FlutterMethodChannel(name: "morning30/migration", binaryMessenger: messenger)
    channel.setMethodCallHandler { call, result in
      // The old app's morning reminder time, "HH:MM" or "" (Reminders.swift there).
      if call.method == "oldReminder" {
        result(UserDefaults.standard.string(forKey: "reminder.time") ?? "")
        return
      }
      guard call.method == "oldSession" else {
        result(FlutterMethodNotImplemented)
        return
      }
      WKWebsiteDataStore.default().httpCookieStore.getAllCookies { cookies in
        let session = cookies.first { cookie in
          cookie.name == "session" && site(cookie.domain) && !cookie.value.isEmpty
            && (cookie.expiresDate.map { $0 > Date() } ?? true)
        }
        result(session?.value)
      }
    }
  }
}
