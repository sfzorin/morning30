package com.morning30.morning30

import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        // The old app opened morning30.com in the browser and kept its
        // sign-in there. An install that replaced it can fetch that sign-in
        // once (see AppModel.carryOverOldSignIn).
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "morning30/migration").setMethodCallHandler { call, result ->
            when (call.method) {
                // The old app's morning reminder time, "HH:MM" or "" (its Reminders.java).
                "oldReminder" -> result.success(getSharedPreferences("reminder", MODE_PRIVATE).getString("time", "") ?: "")
                "updated" -> {
                    val info = packageManager.getPackageInfo(packageName, 0)
                    result.success(info.firstInstallTime != info.lastUpdateTime)
                }
                else -> result.notImplemented()
            }
        }
    }
}
