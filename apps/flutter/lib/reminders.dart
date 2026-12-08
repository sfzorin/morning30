/// The morning reminder: a notification at the time the user picked, made
/// and kept on the phone alone. Nothing about it goes to the server.
library;

import 'dart:io' show Platform;

import 'package:flutter/services.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:timezone/timezone.dart' as tz;

/// One notification to show at [at].
class ReminderShot {
  const ReminderShot({required this.at, required this.title, required this.body});

  final DateTime at;
  final String title;
  final String body;
}

/// What the reminder needs from the phone; tests replace it.
abstract interface class Reminders {
  /// Asks the phone to let the app show notifications; false when refused.
  Future<bool> allow();

  /// Replaces every waiting reminder with [shots], [channel] naming them in
  /// the phone's settings.
  Future<void> plan(List<ReminderShot> shots, {required String channel});

  /// The time the old app reminded at, "HH:MM", or "" when it did not.
  Future<String> oldTime();
}

/// No reminders: for tests and phones without notifications.
class NoReminders implements Reminders {
  const NoReminders();

  @override
  Future<bool> allow() async => false;

  @override
  Future<void> plan(List<ReminderShot> shots, {required String channel}) async {}

  @override
  Future<String> oldTime() async => '';
}

/// The phone's own notifications.
class PhoneReminders implements Reminders {
  PhoneReminders();

  final _plugin = FlutterLocalNotificationsPlugin();
  Future<void>? _ready;

  static const _migration = MethodChannel('morning30/migration');

  Future<void> _start() => _ready ??= _plugin
      .initialize(
        settings: const InitializationSettings(
          android: AndroidInitializationSettings('@mipmap/ic_launcher'),
          // Permission is asked when the user picks a time, not at launch.
          iOS: DarwinInitializationSettings(
            requestAlertPermission: false,
            requestBadgePermission: false,
            requestSoundPermission: false,
          ),
        ),
      )
      .then((_) {});

  @override
  Future<bool> allow() async {
    try {
      await _start();
      if (Platform.isIOS) {
        return await _plugin
                .resolvePlatformSpecificImplementation<IOSFlutterLocalNotificationsPlugin>()
                ?.requestPermissions(alert: true, sound: true) ??
            false;
      }
      if (Platform.isAndroid) {
        return await _plugin
                .resolvePlatformSpecificImplementation<AndroidFlutterLocalNotificationsPlugin>()
                ?.requestNotificationsPermission() ??
            false;
      }
    } on PlatformException {
      return false;
    }
    return false;
  }

  @override
  Future<void> plan(List<ReminderShot> shots, {required String channel}) async {
    try {
      await _start();
      // Also takes away the daily reminder the old app left with the system.
      await _plugin.cancelAllPendingNotifications();
      for (final (i, shot) in shots.indexed) {
        await _plugin.zonedSchedule(
          id: i + 1,
          // The local time was turned into an instant by the caller, with
          // the phone's own rules for summer time.
          scheduledDate: tz.TZDateTime.from(shot.at.toUtc(), tz.UTC),
          notificationDetails: NotificationDetails(
            android: AndroidNotificationDetails('reminder', channel, importance: Importance.high),
            iOS: const DarwinNotificationDetails(),
          ),
          // Inexact on purpose: no special alarm permission, and a minute
          // either way does not matter for a morning reminder.
          androidScheduleMode: AndroidScheduleMode.inexactAllowWhileIdle,
          title: shot.title,
          body: shot.body,
        );
      }
    } on PlatformException {
      // A phone that will not schedule simply does not remind.
    }
  }

  @override
  Future<String> oldTime() async {
    try {
      return await _migration.invokeMethod<String>('oldReminder') ?? '';
    } on PlatformException {
      return '';
    } on MissingPluginException {
      return '';
    }
  }
}

/// The times a reminder can be set to: 05:00 to 11:00 every 15 minutes, as
/// on the site.
final List<String> reminderTimes = [
  for (var m = 5 * 60; m <= 11 * 60; m += 15)
    '${(m ~/ 60).toString().padLeft(2, '0')}:${(m % 60).toString().padLeft(2, '0')}',
];

/// "HH:MM" as hours and minutes, or null when it is not a time.
(int, int)? parseTime(String time) {
  final m = RegExp(r'^(\d{2}):(\d{2})$').firstMatch(time);
  if (m == null) return null;
  final h = int.parse(m[1]!), min = int.parse(m[2]!);
  return h < 24 && min < 60 ? (h, min) : null;
}

/// The moments of the next [days] reminders at [time] after [now], leaving
/// out today when today's workout is already done.
List<DateTime> reminderMoments(String time, DateTime now, {required bool doneToday, int days = 7}) {
  final hm = parseTime(time);
  if (hm == null) return const [];
  final (h, m) = hm;
  return [
    for (var d = 0; d <= days; d++)
      if (DateTime(now.year, now.month, now.day + d, h, m) case final at
          when at.isAfter(now) && !(d == 0 && doneToday))
        at,
  ].take(days).toList();
}
