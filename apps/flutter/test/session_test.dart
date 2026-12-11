// A run through a workout with a clock the test moves by hand: what is on
// screen, what is said, and what survives leaving the app.
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/app_model.dart';
import 'package:morning30/content/content.dart';
import 'package:morning30/content/models.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/workout/player_item.dart';
import 'package:morning30/workout/session.dart';

Future<String> readContent(String path) => File('assets/content/$path').readAsString();

class Voice implements Speaker {
  final said = <String>[];

  @override
  void say(String text) => said.add(text);

  @override
  void stop() {}
}

class Host implements SessionHost {
  Map<String, dynamic>? saved;
  final finished = <(String, DateTime)>[];
  bool awake = false;
  int cheers = 0;

  @override
  Map<String, dynamic>? loadCheckpoint() =>
      saved == null ? null : jsonDecode(jsonEncode(saved)) as Map<String, dynamic>;

  @override
  void saveCheckpoint(Map<String, dynamic> state) => saved = jsonDecode(jsonEncode(state)) as Map<String, dynamic>;

  @override
  void clearCheckpoint() => saved = null;

  @override
  int complete({required String eventId, required DateTime at}) {
    finished.add((eventId, at));
    return finished.length;
  }

  @override
  void keepAwake(bool on) => awake = on;

  @override
  void cheer() => cheers++;

  final buzzes = <bool>[];

  @override
  void buzz({required bool strong}) => buzzes.add(strong);
}

void main() {
  late AppModel model;
  late List<PlayerItem> day1;

  setUpAll(() async {
    model = await AppModel.start(
      content: await Content.load(readContent),
      store: Store.memory(),
      deviceLanguages: ['ru'],
      now: () => DateTime(2026, 12, 7, 8),
    );
    day1 = await model.playerItems(1);
  });

  /// Runs [body] with a session whose clock is the fake one.
  void run(
    void Function(FakeAsync time, WorkoutSession s, Host host, Voice voice) body, {
    List<PlayerItem>? items,
    Host? host,
    String name = '',
    int level = 0,
    bool fixedDifficulty = false,
  }) {
    fakeAsync((time) {
      final h = host ?? Host(), voice = Voice();
      final s = WorkoutSession(
        items: items ?? day1,
        strings: model.strings,
        host: h,
        speaker: voice,
        name: name,
        level: level,
        fixedDifficulty: fixedDifficulty,
        nowMs: () => 1796600000000 + time.elapsed.inMilliseconds,
        random: Random(1),
      )..start();
      body(time, s, h, voice);
      if (!s.finished) s.dispose();
    });
  }

  void wait(FakeAsync time, int seconds) => time.elapse(Duration(seconds: seconds));

  test('the steps of day 1 carry their texts, pictures and replacements', () {
    expect(day1, hasLength(20));
    final first = day1.first;
    expect(first.name, 'Круги плечами');
    expect((first.unit, first.value, first.slot, first.scale, first.rest), (Unit.seconds, 15, Slot.warmup, false, 10));
    expect(first.art!.still, 'W01_m_still.webp');
    expect(first.howTo, hasLength(4));
    // Without phrases of its own an exercise is led by the common ones.
    expect((first.voiceStart, first.voiceLast, first.voiceFinish), ('Старт', 'Осталось пять', 'Молодец'));

    final squats = day1.firstWhere((it) => it.id == 'L10');
    expect(squats.scale, isTrue);
    expect(squats.replacement!.id, 'L01');
    expect(squats.replacement!.slot, Slot.main);
    expect(squats.replacement!.rest, squats.rest);
    expect(convertValue(Unit.seconds, Unit.reps, 20), 10);
    expect(convertValue(Unit.seconds, Unit.reps, 8), 6);
    expect(convertValue(Unit.reps, Unit.seconds, 5), 15);
    expect(convertValue(Unit.reps, Unit.breaths, 12), 5);
  });

  test('the get-ready screen shows what comes next, the clock fills a ring, and the phone buzzes', () {
    run((time, s, host, voice) {
      // Three light taps for 3, 2, 1 of the get-ready count.
      expect(s.upNext!.name, 'Круги плечами');
      expect(s.timeLeft, isNull);
      wait(time, 2);
      expect(host.buzzes, [false, false, false]);
      wait(time, 1);

      // A firm one as the exercise begins; its clock is full and runs down.
      expect(s.upNext, isNull);
      expect(host.buzzes.last, isTrue);
      expect(s.timeLeft, 1.0);
      wait(time, 3);
      expect(s.timeLeft, closeTo(12 / 15, 1e-9));
      host.buzzes.clear();
      wait(time, 11);
      // Light taps for the last three seconds of the exercise.
      expect(host.buzzes, [false, false, false]);
    });
  });

  test('a workout opens with three seconds to get ready, then counts the first exercise down', () {
    run((time, s, host, voice) {
      expect(s.restVisible, isTrue);
      expect((s.restTitle, s.restCount, s.restNext), ('Приготовься', '3', 'Далее: Круги плечами · 15″'));
      expect(s.restBackEnabled, isFalse);
      expect((s.phaseText, s.slot, s.indexText), ('Разминка', Slot.warmup, '1/20'));
      expect(host.awake, isTrue);
      wait(time, 2);
      expect(s.restCount, '1');
      expect(voice.said, ['3', '2', '1']);
      wait(time, 1);

      expect(s.restVisible, isFalse);
      expect((s.stageVisible, s.controlsVisible, s.doneButtonVisible), (true, true, false));
      expect((s.current!.name, s.valueText), ('Круги плечами', '15'));
      expect(voice.said.last, 'Старт');
      wait(time, 5);
      expect(s.valueText, '10');
      // Two tips on doing it right and one on what to avoid, spaced out.
      expect(voice.said.last, s.current!.correct.first);
      wait(time, 10);

      // A real rest names what comes next and speaks its last three seconds.
      expect(s.restVisible, isTrue);
      expect((s.restTitle, s.restCount, s.restNext), ('Отдых', '10', 'Далее: Махи руками · 20″'));
      expect(s.indexText, '2/20');
      expect(s.restBackEnabled, isTrue);
      wait(time, 1);
      expect(voice.said.sublist(voice.said.length - 2), ['Отдых', 'Следующее упражнение: Махи руками, 20 секунд']);
      wait(time, 9);
      expect(voice.said.sublist(voice.said.length - 4), ['3', '2', '1', 'Старт']);
      expect((s.current!.name, s.valueText, s.donePosition), ('Махи руками', '20', 1));
      wait(time, 10);
      expect(voice.said.last, 'Половина времени');
    });
  });

  test('repetitions wait for "Done"; skip, back and the rest buttons move between steps', () {
    run((time, s, host, voice) {
      s.skipRest(); // get ready
      s.skip(); // shoulder circles
      s.skipRest();
      s.skip(); // arm swings
      s.skipRest();
      expect((s.current!.name, s.valueText), ('Повороты корпуса стоя', '× 6 на каждую сторону'));
      expect(s.doneButtonVisible, isTrue);
      wait(time, 60);
      expect(s.doneButtonVisible, isTrue); // no clock runs for repetitions

      s.done();
      expect((s.restVisible, s.restNext), (true, 'Далее: Наклон с прямой спиной · × 8'));
      // "Back" on the rest screen returns to the exercise just left.
      s.back();
      expect((s.restVisible, s.current!.name), (false, 'Повороты корпуса стоя'));
      // "Back" on the stage gets ready for the one before.
      s.back();
      expect((s.restTitle, s.restNext), ('Приготовься', 'Далее: Махи руками · 20″'));
      wait(time, 3);
      expect((s.current!.name, s.valueText), ('Махи руками', '20'));
    });
  });

  test('the main part is counted in rounds and follows the difficulty', () {
    run((time, s, host, voice) {
      for (var n = 0; n < 6; n++) {
        s.skipRest();
        s.skip();
      }
      expect((s.restVisible, s.phaseText, s.slot, s.restCount), (true, 'Круг 1/2', Slot.main, '20'));
      s.skipRest();
      expect((s.current!.id, s.valueText, s.levelLabel), ('L06', '× 8', 'Сложность 0'));
      s.changeLevel(1);
      s.changeLevel(1);
      expect((s.valueText, s.levelLabel), ('× 10', 'Сложность +2'));
      s.changeLevel(1);
      s.changeLevel(1);
      expect((s.levelLabel, s.canHarden), ('Сложность +3', false));
      for (var n = 0; n < 6; n++) {
        s.changeLevel(-1);
      }
      expect((s.valueText, s.levelLabel, s.canEase), ('× 6', 'Сложность −3', false));
      expect(host.saved!['level'], -3);
    });
    // A program with fixed doses offers no such choice.
    run(
      (time, s, host, voice) {
        s.changeLevel(1);
        expect((s.level, s.canEase, s.canHarden), (0, false, false));
      },
      fixedDifficulty: true,
      level: 2,
    );
  });

  test('a timed exercise on two sides pauses to change sides', () {
    run((time, s, host, voice) {
      while (s.current!.id != 'CD02' || s.restVisible) {
        s.restVisible ? s.skipRest() : s.skip();
      }
      expect((s.valueText, s.sideCue, s.slot), ('25', null, Slot.cooldown));
      voice.said.clear();
      wait(time, 25);
      expect(voice.said.where((t) => t.length == 1), isEmpty); // the first side ends without a count
      expect((s.phase, s.sideCue, s.valueText, s.valuePrep), (Phase.sideChange, 'Смените сторону', '5', true));
      expect(voice.said.last, 'Смените сторону');
      expect(s.indexText, '18/20');
      // Five seconds to turn over; the last three are counted one a second.
      wait(time, 2);
      expect((voice.said.last, s.valueText), ('3', '3'));
      wait(time, 1);
      expect((voice.said.last, s.valueText), ('2', '2'));
      wait(time, 1);
      expect((voice.said.last, s.valueText), ('1', '1'));
      wait(time, 1);
      expect((s.phase, s.sideCue, s.valueText, s.valuePrep), (Phase.exercise, null, '25', false));
      wait(time, 25);
      expect(voice.said.sublist(voice.said.length - 3), ['3', '2', '1']);
      expect((s.restVisible, s.restNext), (true, 'Далее: Скручивание лёжа · 25″ на каждую сторону'));
    });
  });

  test('the technique card stops the clock, and a replacement takes the place of the exercise', () {
    run((time, s, host, voice) {
      wait(time, 5);
      expect(s.valueText, '13');
      s.openInfo();
      expect((s.infoOpen, s.paused), (true, true));
      final shown = s.frameIndex; // the movement keeps playing on the card
      wait(time, 1);
      expect(s.frameIndex, isNot(shown));
      wait(time, 30);
      s.closeInfo();
      expect((s.infoOpen, s.paused, s.valueText), (false, false, '13'));
      wait(time, 1);
      expect(s.valueText, '12');

      while (s.current!.id != 'L10' || s.restVisible) {
        s.restVisible ? s.skipRest() : s.skip();
      }
      s.openInfo();
      s.replace();
      expect((s.infoOpen, s.current!.id, s.doneButtonVisible), (false, 'L01', true));
      expect(host.saved!['swaps'], {'9': 'L01'});
    });
  });

  test('the technique card opens during get-ready and rest, pausing the countdown and allowing replacement', () {
    run((time, s, host, voice) {
      // 1 second into get-ready (2s left): open card for upcoming first exercise.
      wait(time, 1);
      expect((s.phase, s.restCount, s.infoItem!.name), (Phase.ready, '2', 'Круги плечами'));
      s.openInfo();
      expect((s.infoOpen, s.paused, s.restCount), (true, true, '2'));
      wait(time, 15);
      expect((s.phase, s.restCount), (Phase.ready, '2'));
      s.closeInfo();
      expect((s.infoOpen, s.paused, s.restCount), (false, false, '2'));
      wait(time, 2);
      expect((s.phase, s.current!.name), (Phase.exercise, 'Круги плечами'));

      // Advance to the rest right before L10 (index 9, replaceable by L01).
      while (!(s.restVisible && s.nextIndex == 9)) {
        s.restVisible ? s.skipRest() : s.skip();
      }
      final beforeCount = int.parse(s.restCount);
      wait(time, 2);
      final pausedCount = '${beforeCount - 2}';
      expect((s.phase, s.restCount, s.infoItem!.id), (Phase.rest, pausedCount, 'L10'));
      s.openInfo();
      wait(time, 20);
      expect(s.restCount, pausedCount);
      s.replace();
      expect((s.infoOpen, s.paused, s.phase, s.restCount, s.upNext!.id), (false, false, Phase.rest, pausedCount, 'L01'));
      expect(host.saved!['swaps'], {'9': 'L01'});
      wait(time, beforeCount - 2);
      expect((s.phase, s.current!.id), (Phase.exercise, 'L01'));
    });
  });

  test('leaving the app holds the workout until "Continue", even after the app was closed', () {
    final host = Host();
    run((time, s, h, voice) {
      wait(time, 8); // five seconds into shoulder circles
      expect(s.valueText, '10');
      s.setVisible(false);
      expect((s.resumeNeeded, s.frozen, s.paused, h.awake), (true, true, true, false));
      wait(time, 600);
      s.setVisible(true);
      expect((s.resumeNeeded, s.valueText), (true, '10'));
      s.done();
      s.skip();
      s.changeLevel(1);
      expect(s.valueText, '10'); // nothing moves while on hold
      s.resume();
      expect((s.resumeNeeded, s.frozen, h.awake, voice.said.last), (false, false, true, 'Старт'));
      wait(time, 4);
      expect(s.valueText, '6');
    }, host: host);
    expect((host.saved!['phase'], host.saved!['index'], host.saved!['remainingMs']), (Phase.exercise, 0, 6000));

    // The app was closed; the same workout is opened again.
    run((time, s, h, voice) {
      expect((s.resumeNeeded, s.frozen, s.current!.name, s.valueText), (true, true, 'Круги плечами', '6'));
      expect(voice.said, isEmpty);
      wait(time, 60);
      expect(s.valueText, '6');
      s.resume();
      wait(time, 6);
      expect((s.restVisible, s.restTitle), (true, 'Отдых'));
      s.setVisible(false);
      s.setVisible(true);
      s.restart();
      expect((s.resumeNeeded, s.restTitle, s.restCount, s.indexText), (false, 'Приготовься', '3', '1/20'));
    }, host: host);

    // A saved run that does not fit today's steps is not taken back.
    host.saved = {...host.saved!, 'index': 99};
    run((time, s, h, voice) {
      expect((s.resumeNeeded, s.restTitle), (false, 'Приготовься'));
    }, host: host);
  });

  test('the last exercise ends the workout: the result is recorded once and the crowd cheers', () {
    run((time, s, host, voice) {
      while (s.index < 19 || s.restVisible) {
        s.restVisible ? s.skipRest() : s.skip();
      }
      expect((s.current!.name, s.valueText), ('Поза ребёнка', '25'));
      voice.said.clear();
      wait(time, 25);
      expect(s.finished, isTrue);
      expect(host.finished, hasLength(1));
      expect(host.finished.single.$1, hasLength(32));
      expect((host.saved, host.awake, host.cheers), (null, false, 1));
      expect((s.phaseText, s.indexText, s.donePosition), ('День завершён', '20/20', 20));
      expect(
        (s.doneTitle, s.doneStreak, s.saveStatus),
        ('Саша, ты молодец!', '1 · Серия', 'Результат засчитан в серию'),
      );
      expect(s.doneEncouragement, isNotEmpty);
      expect(voice.said.sublist(voice.said.length - 4), ['3', '2', '1', 'Саша, Молодец']);
      wait(time, 60);
      s.skip();
      s.done();
      expect(host.finished, hasLength(1));
    }, name: 'Саша');
  });
}
