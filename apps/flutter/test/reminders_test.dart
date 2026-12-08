// The morning reminder: the moments it is set for, what it says, and that a
// phone which refuses notifications leaves it off.
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/reminders.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

class FakeReminders implements Reminders {
  FakeReminders({this.allowed = true, this.old = ''});

  final bool allowed;
  final String old;
  List<ReminderShot> planned = const [];
  String channel = '';
  int asked = 0;

  @override
  Future<bool> allow() async {
    asked++;
    return allowed;
  }

  @override
  Future<void> plan(List<ReminderShot> shots, {required String channel}) async {
    planned = shots;
    this.channel = channel;
  }

  @override
  Future<String> oldTime() async => old;
}

Future<AppModel> start(Reminders reminders, {DateTime? now}) async => AppModel.start(
  content: await Content.load(readContent),
  store: Store.memory(),
  deviceLanguages: ['ru'],
  now: () => now ?? DateTime(2026, 12, 8, 6),
  reminders: reminders,
);

void main() {
  test('the choices run from 05:00 to 11:00 every quarter of an hour', () {
    expect(reminderTimes.first, '05:00');
    expect(reminderTimes[1], '05:15');
    expect(reminderTimes.last, '11:00');
    expect(reminderTimes, hasLength(25));
  });

  test('a week of moments from now on, without today once it is done', () {
    final now = DateTime(2026, 12, 8, 6);
    final week = reminderMoments('07:30', now, doneToday: false);
    expect(week, hasLength(7));
    expect(week.first, DateTime(2026, 12, 8, 7, 30));
    expect(week.last, DateTime(2026, 12, 14, 7, 30));
    expect(reminderMoments('07:30', now, doneToday: true).first, DateTime(2026, 12, 9, 7, 30));
    // Past today's time, the first is tomorrow.
    expect(reminderMoments('05:00', now, doneToday: false).first, DateTime(2026, 12, 9, 5));
    expect(reminderMoments('', now, doneToday: false), isEmpty);
    expect(reminderMoments('25:00', now, doneToday: false), isEmpty);
  });

  test('picking a time asks for notifications and plans the week with the next day', () async {
    final phone = FakeReminders();
    final model = await start(phone);
    expect(model.reminderTime, '');

    await model.setReminderTime('07:30');
    expect(model.reminderTime, '07:30');
    expect(phone.asked, 1);
    expect(phone.planned, hasLength(7));
    expect(phone.planned.first.at, DateTime(2026, 12, 8, 7, 30));
    expect(phone.planned.first.title, 'Пора на зарядку');
    expect(phone.planned.first.body, 'День 1 · ≈ 14 мин');
    expect(phone.channel, 'Напоминание');

    // A finished workout drops today's reminder and names day 2.
    model.complete(eventId: 'first', day: 1, startedAt: 0);
    await Future<void>.delayed(Duration.zero);
    expect(phone.planned.first.at, DateTime(2026, 12, 9, 7, 30));
    expect(phone.planned.first.body, startsWith('День 2 · ≈ '));

    await model.setReminderTime('');
    expect(model.reminderTime, '');
    expect(phone.planned, isEmpty);
    expect(phone.asked, 1);
  });

  test('a phone that refuses notifications leaves the reminder off', () async {
    final phone = FakeReminders(allowed: false);
    final model = await start(phone);
    await model.setReminderTime('07:30');
    expect(model.reminderTime, '');
    expect(phone.planned, isEmpty);
  });

  test('the old app\'s reminder time is taken over once', () async {
    final phone = FakeReminders(old: '06:45');
    final model = await start(phone);
    await model.carryOverOldReminder();
    expect(model.reminderTime, '06:45');
    await model.setReminderTime('');
    await model.carryOverOldReminder();
    expect(model.reminderTime, '');
  });
}
