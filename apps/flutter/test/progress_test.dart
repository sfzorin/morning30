import 'package:flutter_test/flutter_test.dart';
import 'package:morning30/data/progress.dart';
import 'package:morning30/data/store.dart';
import 'package:morning30/i18n/strings.dart';

void main() {
  test('the streak counts back from today or yesterday', () {
    final today = DateTime(2026, 3, 2);
    expect(streakOf({}, today), 0);
    expect(streakOf({'2026-03-02'}, today), 1);
    expect(streakOf({'2026-03-01', '2026-02-28', '2026-02-27'}, today), 3); // not yet today
    expect(streakOf({'2026-03-02', '2026-03-01', '2026-02-27'}, today), 2); // a gap ends it
    expect(streakOf({'2026-02-28'}, today), 0); // two days ago
  });

  test('finishing a day moves the cycle; a replay does not', () {
    expect(positionAfter(0, 1), 1);
    expect(positionAfter(0, 5), 5); // jumped ahead in the grid
    expect(positionAfter(4, 2), 4); // replayed an earlier day
    expect(positionAfter(29, 30), 30); // the cycle ends
    expect(positionAfter(35, 10), 40); // stays in the second cycle
    expect([dayOf(30), cycleOf(30)], [1, 2]);
  });

  test('a receipt is recorded once and only from the position it started at', () {
    final store = Store.memory();
    Completion c(String id, int day, int position, String on) =>
        Completion(eventId: id, day: day, position: position, completedAt: '${on}T06:00:00Z', completedOn: on);

    store.complete(c('a', 1, 0, '2026-03-01'));
    expect(
      [store.position, store.activity()],
      [
        1,
        {'2026-03-01'},
      ],
    );
    store.complete(c('a', 1, 0, '2026-03-01')); // the same receipt again
    expect(store.position, 1);
    store.complete(c('b', 1, 0, '2026-03-02')); // began before the first one finished
    expect([store.position, store.activity().length], [1, 2]);
    store.complete(c('c', 2, 1, '2026-03-02'));
    expect([store.position, store.activity().length], [2, 2]);
    store.close();
  });

  test('settings survive as text and fall back when absent', () {
    final store = Store.memory();
    expect([store.text('lang'), store.number('level', 0)], [null, 0]);
    store.put('lang', 'ru');
    store.put('level', -2);
    store.put('lang', 'de');
    expect([store.text('lang'), store.number('level', 0)], ['de', -2]);
    store.close();
  });

  test('device languages map to the languages the app speaks', () {
    const codes = {'en', 'ru', 'pt', 'zh', 'zh-hant', 'nb', 'he', 'id'};
    expect(matchLanguage('ru_RU', codes), 'ru');
    expect(matchLanguage('pt-BR', codes), 'pt');
    expect(matchLanguage('zh-Hant-TW', codes), 'zh-hant');
    expect(matchLanguage('zh-Hans-CN', codes), 'zh');
    expect(matchLanguage('no', codes), 'nb');
    expect(matchLanguage('iw-IL', codes), 'he');
    expect(matchLanguage('xx', codes), null);
  });
}
