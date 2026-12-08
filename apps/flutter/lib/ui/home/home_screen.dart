/// The home screen: today's session, the ready programs, the streak with its
/// calendar, and the looping 30-day cycle. It mirrors the site's dashboard
/// (segments/pages/home.gox) and reads everything from the phone.
library;

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/models.dart';
import '../../content/workout.dart';
import '../../data/progress.dart';
import '../../i18n/strings.dart';
import '../icons.dart';
import '../program/program_screen.dart';
import '../programs/programs_screen.dart';
import '../settings/settings_screen.dart';
import '../theme.dart';
import '../today/today_screen.dart';
import '../widgets.dart';
import '../workout/workout_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.model, this.devices = const WorkoutDevices()});

  final AppModel model;
  final WorkoutDevices devices;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> with WidgetsBindingObserver {
  int _monthOffset = 0;

  /// The month calendar is folded into the streak row until asked for.
  bool _calendarOpen = false;
  late String _shownOn = dateKey(widget.model.today);
  Timer? _dateTimer;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    // A screen left open overnight moves to the new day by itself.
    _dateTimer = Timer.periodic(const Duration(minutes: 1), (_) => _refreshIfNewDay());
  }

  @override
  void dispose() {
    _dateTimer?.cancel();
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) _refreshIfNewDay();
  }

  void _refreshIfNewDay() {
    final today = dateKey(widget.model.today);
    if (today != _shownOn) setState(() => _shownOn = today);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.model,
    builder: (context, _) {
      final m = widget.model;
      final s = m.strings;
      _shownOn = dateKey(m.today);
      final greeting = '${s.t('home.morning')}${m.name.isEmpty ? '' : ', ${m.name}'}!';
      final load = m.cycleLoad();
      return ColoredBox(
        color: Palette.bg,
        child: Column(
          children: [
            TopBar(
              title: greeting,
              trailing: RoundButton(
                size: 44,
                label: s.t('nav.settings'),
                onTap: () => SettingsScreen.open(context, m, devices: widget.devices),
                icon: const AppIcon('settings', size: 22, color: Palette.fg),
              ),
            ),
            Expanded(
              child: SingleChildScrollView(
                padding: EdgeInsets.fromLTRB(16, 8, 16, 40 + MediaQuery.paddingOf(context).bottom),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        _Hero(model: m, devices: widget.devices),
                        _ReadyPrograms(model: m),
                        _StreakRow(
                          streak: m.streak,
                          label: s.t('home.streak'),
                          calendarLabel: s.t('home.calendar'),
                          strings: s,
                          today: m.today,
                          activity: m.activity,
                          open: _calendarOpen,
                          onTap: () => setState(() {
                            _calendarOpen = !_calendarOpen;
                            _monthOffset = 0;
                          }),
                        ),
                        if (_calendarOpen)
                          _MonthCalendar(
                            strings: s,
                            today: m.today,
                            activity: m.activity,
                            offset: _monthOffset,
                            onMove: (by) => setState(() => _monthOffset += by),
                          ),
                        _Cycle(strings: s, cycle: m.cycle, currentDay: m.currentDay, load: load),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      );
    },
  );
}

/// Today's session and the button that starts it.
class _Hero extends StatelessWidget {
  const _Hero({required this.model, required this.devices});

  final AppModel model;
  final WorkoutDevices devices;

  @override
  Widget build(BuildContext context) {
    final s = model.strings;
    final Workout w = model.workout(model.currentDay);
    final muted = ts(14, color: Palette.muted);
    // An interrupted workout replaces "Start" with one "Continue".
    final resumeDay = model.resumeDay;
    final startLabel = resumeDay != null
        ? s.t('home.continue')
        : model.doneToday
        ? s.t('home.repeat')
        : model.position > 0
        ? s.t('home.continue')
        : s.t('home.start');
    return Padding(
      padding: const EdgeInsets.only(bottom: 18),
      child: GradientBox(
        angle: 160,
        colors: const [Palette.card, Palette.card2],
        radius: cardRadius,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (model.doneToday)
                Container(
                  margin: const EdgeInsets.only(bottom: 12),
                  padding: const EdgeInsets.all(8),
                  decoration: BoxDecoration(
                    color: Palette.ok.withValues(alpha: .15),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: Text(
                    s.t('home.done_today'),
                    textAlign: TextAlign.center,
                    style: ts(16, weight: FontWeight.w600, color: Palette.ok),
                  ),
                ),
              Pressable(
                onTap: () => ProgramScreen.open(context, model, devices: devices),
                child: Padding(
                  padding: const EdgeInsets.only(bottom: 6),
                  child: Text.rich(
                    TextSpan(
                      text: model.programTitle,
                      children: const [
                        WidgetSpan(
                          alignment: PlaceholderAlignment.middle,
                          child: Padding(
                            padding: EdgeInsetsDirectional.only(start: 6),
                            child: AppIcon('settings', size: 16, color: Palette.muted),
                          ),
                        ),
                      ],
                    ),
                    textAlign: TextAlign.center,
                    style: ts(17, weight: FontWeight.w700),
                  ),
                ),
              ),
              Text(
                s.tf('fmt.day', [model.currentDay]),
                textAlign: TextAlign.center,
                style: ts(34, weight: FontWeight.w800, spacing: -1),
              ),
              Padding(
                padding: const EdgeInsets.only(top: 8, bottom: 4),
                child: Wrap(
                  alignment: WrapAlignment.center,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  spacing: 16,
                  runSpacing: 8,
                  children: [
                    Text('${s.t('home.rounds')}: ${w.mainRounds}', style: muted),
                    Pressable(
                      onTap: () => TodayScreen.open(context, model, devices: devices),
                      child: Text(
                        s.tn('fmt.exercises', w.items.length),
                        style: ts(14, weight: FontWeight.w600, color: Palette.accent),
                      ),
                    ),
                    Text('≈ ${s.tf('fmt.min', [minutes(w.estSec)])}', style: muted),
                    if (!w.fixedDifficulty && model.level != 0)
                      Text('${s.t('home.level')} ${levelLabel(s, model.level)}', style: muted),
                  ],
                ),
              ),
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: PrimaryButton(
                  label: startLabel,
                  onTap: () => Navigator.of(context).push(
                    PageRouteBuilder<void>(
                      pageBuilder: (context, _, _) =>
                          WorkoutScreen(model: model, day: resumeDay ?? model.currentDay, devices: devices),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The difficulty level as a percent, or the word for the usual one.
String levelLabel(Strings s, int level) {
  if (level == 0) return s.t('settings.level_base');
  return '${level > 0 ? '+' : ''}${level * 10}%';
}

/// Quick switching between programs. A newcomer sees the popular ready
/// programs and the way to all of them; someone with programs of their own
/// sees their other selected programs and a way to add one.
class _ReadyPrograms extends StatelessWidget {
  const _ReadyPrograms({required this.model});

  final AppModel model;

  @override
  Widget build(BuildContext context) {
    final s = model.strings;
    final List<Widget> cards;
    Widget? head;
    if (model.newcomer) {
      head = Row(
        crossAxisAlignment: CrossAxisAlignment.baseline,
        textBaseline: TextBaseline.alphabetic,
        children: [
          Expanded(child: SectionTitle(s.upper(s.t('home.programs_ready')))),
          const SizedBox(width: 10),
          Pressable(
            onTap: () => ProgramsScreen.open(context, model),
            child: Text(
              s.t('home.all_programs'),
              style: ts(14, weight: FontWeight.w600, color: Palette.accent),
            ),
          ),
        ],
      );
      cards = [
        for (final key in model.content.popular)
          if (model.content.ready(key) case final p?)
            _ProgramCard(
              title: p.titleIn(model.lang),
              meta: s.tf('fmt.min_range', [p.firstMin, p.peakMin]),
              current: key == model.currentSource,
              onTap: () => ProgramsScreen.open(context, model, course: key),
            ),
      ];
    } else {
      final others = [
        for (final p in model.selected)
          if (!p.current) p,
      ];
      if (others.isNotEmpty) head = SectionTitle(s.upper(s.t('home.switch')));
      cards = [
        for (final p in others)
          _ProgramCard(
            title: p.name,
            meta: s.tf('fmt.on_day', [p.day]),
            current: false,
            onTap: () => model.selectById(p.id),
          ),
        _AddCard(
          label: s.t('home.add_program'),
          alone: others.isEmpty,
          onTap: () => ProgramsScreen.open(context, model),
        ),
      ];
    }
    return Padding(
      padding: const EdgeInsets.only(bottom: 18),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (head != null) Padding(padding: const EdgeInsets.only(bottom: 8), child: head),
          if (cards.length == 1)
            Align(alignment: AlignmentDirectional.centerStart, child: cards.single)
          else
            for (var i = 0; i < cards.length; i += 2)
              Padding(
                padding: EdgeInsets.only(top: i == 0 ? 0 : 10),
                child: IntrinsicHeight(
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Expanded(child: cards[i]),
                      const SizedBox(width: 10),
                      Expanded(child: i + 1 < cards.length ? cards[i + 1] : const SizedBox()),
                    ],
                  ),
                ),
              ),
        ],
      ),
    );
  }
}

class _ProgramCard extends StatelessWidget {
  const _ProgramCard({required this.title, required this.meta, required this.current, required this.onTap});

  final String title;
  final String meta;
  final bool current;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    shrink: true,
    depth: .97,
    child: Container(
      constraints: const BoxConstraints(minHeight: 76),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
      decoration: BoxDecoration(
        color: current ? Palette.card2 : Palette.card,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: current ? Palette.accent : const Color(0x00000000), width: 2),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          ExactLines(
            size: 15,
            height: 1.25,
            child: Text(title, style: ts(15, weight: FontWeight.w700, height: 1.25)),
          ),
          const SizedBox(height: 4),
          Text(meta, style: ts(13, color: Palette.muted)),
        ],
      ),
    ),
  );
}

/// The dashed card that leads to the catalog. [alone], with no other card
/// beside it, it shrinks to one compact line.
class _AddCard extends StatelessWidget {
  const _AddCard({required this.label, required this.alone, required this.onTap});

  final String label;
  final bool alone;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    const icon = AppIcon('plus', size: 22, color: Palette.accent);
    final text = ExactLines(
      size: 15,
      height: 1.25,
      child: Text(
        label,
        style: ts(15, weight: FontWeight.w700, height: 1.25, color: Palette.accent),
      ),
    );
    final border = borderWidth(context, 1.5);
    return Pressable(
      onTap: onTap,
      shrink: true,
      depth: .97,
      child: CustomPaint(
        painter: _DashedFrame(color: Palette.line, width: border, radius: 14),
        child: alone
            ? Container(
                constraints: const BoxConstraints(minHeight: 44),
                padding: EdgeInsets.symmetric(horizontal: 12 + border, vertical: 8 + border),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    icon,
                    const SizedBox(width: 8),
                    Flexible(child: text),
                  ],
                ),
              )
            : Container(
                constraints: const BoxConstraints(minHeight: 76),
                padding: EdgeInsets.symmetric(horizontal: 14 + border, vertical: 12 + border),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [icon, const SizedBox(height: 6), text],
                ),
              ),
      ),
    );
  }
}

/// A dashed outline with round corners, as the stylesheet's dashed border.
class _DashedFrame extends CustomPainter {
  const _DashedFrame({required this.color, required this.width, required this.radius});

  final Color color;
  final double width;
  final double radius;

  @override
  void paint(Canvas canvas, Size size) {
    final box = (Offset.zero & size).deflate(width / 2);
    final r = radius - width / 2;
    final corner = Radius.circular(r);
    // Drawn clockwise from the start of the top edge.
    final frame = Path()
      ..moveTo(box.left + r, box.top)
      ..lineTo(box.right - r, box.top)
      ..arcToPoint(Offset(box.right, box.top + r), radius: corner)
      ..lineTo(box.right, box.bottom - r)
      ..arcToPoint(Offset(box.right - r, box.bottom), radius: corner)
      ..lineTo(box.left + r, box.bottom)
      ..arcToPoint(Offset(box.left, box.bottom - r), radius: corner)
      ..lineTo(box.left, box.top + r)
      ..arcToPoint(Offset(box.left + r, box.top), radius: corner);
    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..color = color;
    for (final metric in frame.computeMetrics()) {
      // Dashes and gaps three times as long as the line is thick, evened
      // out so that a whole number of them goes round, as Safari draws them.
      final count = (metric.length / (width * 6)).round();
      final step = metric.length / count;
      for (var i = 0; i < count; i++) {
        canvas.drawPath(metric.extractPath((i + .5) * step, (i + 1) * step), paint);
      }
    }
  }

  @override
  bool shouldRepaint(_DashedFrame old) => old.color != color || old.width != width || old.radius != radius;
}

/// The streak, and beside it this week with a flame on each day of a
/// workout. A tap unfolds the month calendar under it, and folds it again.
class _StreakRow extends StatelessWidget {
  const _StreakRow({
    required this.streak,
    required this.label,
    required this.calendarLabel,
    required this.strings,
    required this.today,
    required this.activity,
    required this.open,
    required this.onTap,
  });

  final int streak;
  final String label;
  final String calendarLabel;
  final Strings strings;
  final DateTime today;
  final Set<String> activity;
  final bool open;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    expanded: open,
    label: calendarLabel,
    child: Pressable(
      onTap: onTap,
      child: Container(
        margin: EdgeInsets.only(bottom: open ? 10 : 18),
        padding: const EdgeInsetsDirectional.fromSTEB(18, 14, 14, 14),
        decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
        child: Row(
          children: [
            const FlameMark(size: 30),
            const SizedBox(width: 10),
            // The flame says what the number is; the word is left to
            // screen readers.
            Semantics(label: label, child: Text('$streak', style: ts(30, weight: FontWeight.w800))),
            if (!open) ...[
              const Spacer(),
              _Week(strings: strings, today: today, activity: activity),
            ],
          ],
        ),
      ),
    ),
  );
}

/// Monday to Sunday of this week: a flame for a day with a workout, the
/// date otherwise, and a ring around today.
class _Week extends StatelessWidget {
  const _Week({required this.strings, required this.today, required this.activity});

  final Strings strings;
  final DateTime today;
  final Set<String> activity;

  @override
  Widget build(BuildContext context) {
    final monday = DateTime(today.year, today.month, today.day - (today.weekday - 1));
    final todayKey = dateKey(today);
    return ExcludeSemantics(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (var i = 0; i < 7; i++)
            Builder(
              builder: (context) {
                final date = DateTime(monday.year, monday.month, monday.day + i);
                final key = dateKey(date);
                final isToday = key == todayKey;
                final color = isToday
                    ? Palette.fg
                    : key.compareTo(todayKey) > 0
                    ? const Color(0xFF64748B)
                    : const Color(0xFFCBD5E1);
                return Padding(
                  padding: EdgeInsetsDirectional.only(start: i == 0 ? 0 : 3),
                  child: Column(
                    children: [
                      Text(strings.weekday(i), style: ts(10, color: Palette.muted)),
                      const SizedBox(height: 3),
                      Container(
                        width: 27,
                        height: 27,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          border: isToday ? Border.all(color: Palette.accent, width: 2) : null,
                        ),
                        child: activity.contains(key)
                            ? const FlameMark(size: 14)
                            : Text(
                                '${date.day}',
                                style: ts(12, weight: FontWeight.w600, height: 1, color: color),
                              ),
                      ),
                    ],
                  ),
                );
              },
            ),
        ],
      ),
    );
  }
}

/// A month of the habit calendar: a flame under each day with a workout and
/// a ring around today.
class _MonthCalendar extends StatelessWidget {
  const _MonthCalendar({
    required this.strings,
    required this.today,
    required this.activity,
    required this.offset,
    required this.onMove,
  });

  final Strings strings;
  final DateTime today;
  final Set<String> activity;
  final int offset;
  final ValueChanged<int> onMove;

  @override
  Widget build(BuildContext context) {
    final first = DateTime(today.year, today.month + offset, 1);
    final daysIn = DateTime(first.year, first.month + 1, 0).day;
    final lead = first.weekday - 1; // Monday first
    final todayKey = dateKey(today);
    final cells = <Widget>[
      for (var b = 0; b < lead; b++) const SizedBox(height: 44),
      for (var d = 1; d <= daysIn; d++)
        _DayCell(day: d, date: dateKey(DateTime(first.year, first.month, d)), today: todayKey, activity: activity),
    ];
    while (cells.length % 7 != 0) {
      cells.add(const SizedBox(height: 44));
    }
    return Container(
      margin: const EdgeInsets.only(bottom: 18),
      padding: const EdgeInsets.fromLTRB(10, 14, 10, 10),
      decoration: BoxDecoration(color: Palette.card.withValues(alpha: .55), borderRadius: BorderRadius.circular(16)),
      child: Column(
        children: [
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                RoundButton(
                  size: 34,
                  onTap: () => onMove(-1),
                  icon: const AppIcon('prev', size: 20, color: Palette.fg),
                ),
                Text('${strings.month(first.month)} ${first.year}', style: ts(16, weight: FontWeight.w700)),
                RoundButton(
                  size: 34,
                  onTap: () => onMove(1),
                  icon: const AppIcon('next', size: 20, color: Palette.fg),
                ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.only(bottom: 4),
            child: _Columns(
              gap: 4,
              children: [
                for (var wd = 0; wd < 7; wd++)
                  Text(
                    strings.weekday(wd),
                    textAlign: TextAlign.center,
                    style: ts(11, color: Palette.muted),
                  ),
              ],
            ),
          ),
          for (var i = 0; i < cells.length; i += 7)
            Padding(
              padding: EdgeInsets.only(top: i == 0 ? 0 : 2),
              child: _Columns(gap: 2, children: cells.sublist(i, i + 7)),
            ),
        ],
      ),
    );
  }
}

/// Children side by side in equal columns.
class _Columns extends StatelessWidget {
  const _Columns({required this.gap, required this.children});

  final double gap;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Row(
    children: [
      for (var i = 0; i < children.length; i++) ...[if (i > 0) SizedBox(width: gap), Expanded(child: children[i])],
    ],
  );
}

class _DayCell extends StatelessWidget {
  const _DayCell({required this.day, required this.date, required this.today, required this.activity});

  final int day;
  final String date;
  final String today;
  final Set<String> activity;

  @override
  Widget build(BuildContext context) {
    final isToday = date == today;
    final color = isToday
        ? Palette.fg
        : date.compareTo(today) > 0
        ? const Color(0xFF64748B)
        : const Color(0xFFCBD5E1);
    return SizedBox(
      height: 44,
      child: Center(
        child: Container(
          width: 40,
          height: 40,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            border: isToday ? Border.all(color: Palette.accent, width: 2) : null,
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                '$day',
                style: ts(14, weight: FontWeight.w600, height: 1, color: color),
              ),
              const SizedBox(height: 1),
              SizedBox(width: 12, height: 12, child: activity.contains(date) ? const FlameMark(size: 12) : null),
            ],
          ),
        ),
      ),
    );
  }
}

/// The 30 days of the program: what is behind, today, and how long each day
/// ahead takes, the lighter ones in green.
class _Cycle extends StatelessWidget {
  const _Cycle({required this.strings, required this.cycle, required this.currentDay, required this.load});

  final Strings strings;
  final int cycle;
  final int currentDay;
  final List<int> load;

  @override
  Widget build(BuildContext context) {
    // Compare what the grid shows: days with the same minutes look the same.
    final shown = [for (final sec in load) minutes(sec)];
    final light = lightDays(shown);
    return Padding(
      padding: const EdgeInsets.only(bottom: 24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.only(bottom: 5.6),
            child: SectionTitle(strings.upper(strings.tf('fmt.cycle', [cycle]))),
          ),
          for (var row = 0; row < totalDays; row += 6)
            Padding(
              padding: EdgeInsets.only(top: row == 0 ? 0 : 8),
              child: _Columns(
                gap: 8,
                children: [
                  for (var d = row + 1; d <= row + 6; d++)
                    _CycleCell(
                      day: d,
                      minutes: strings.tf('fmt.min', [shown[d - 1]]),
                      done: d < currentDay,
                      current: d == currentDay,
                      light: light.contains(d),
                    ),
                ],
              ),
            ),
          if (light.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 10),
              child: Row(
                children: [
                  Container(
                    width: 10,
                    height: 10,
                    decoration: BoxDecoration(color: Palette.ok, borderRadius: BorderRadius.circular(3)),
                  ),
                  const SizedBox(width: 6),
                  Text(strings.t('landing.light'), style: ts(12, color: Palette.ok)),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

class _CycleCell extends StatelessWidget {
  const _CycleCell({
    required this.day,
    required this.minutes,
    required this.done,
    required this.current,
    required this.light,
  });

  final int day;
  final String minutes;
  final bool done;
  final bool current;
  final bool light;

  @override
  Widget build(BuildContext context) {
    final green = light && !done;
    final number = green
        ? Palette.ok
        : done
        ? const Color(0xFF64748B)
        : Palette.fg;
    final small = green
        ? Palette.ok
        : done
        ? const Color(0xFF475569)
        : Palette.muted;
    return Pressable(
      child: AspectRatio(
        aspectRatio: 1,
        child: Stack(
          clipBehavior: Clip.none,
          children: [
            Positioned.fill(
              child: DecoratedBox(
                // Today is ringed inside its own tile, so it keeps the size
                // of the others, and glows a little.
                decoration: BoxDecoration(
                  color: done
                      ? Palette.card.withValues(alpha: .45)
                      : current
                      ? const Color(0xFF2A3650)
                      : Palette.card,
                  borderRadius: BorderRadius.circular(12),
                  border: current ? Border.all(color: Palette.accent, width: 2) : null,
                  boxShadow: current ? [BoxShadow(color: Palette.accent.withValues(alpha: .3), blurRadius: 14)] : null,
                ),
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Text(
                      '$day',
                      style: ts(15, weight: FontWeight.w700, color: number),
                    ),
                    Text(
                      minutes,
                      maxLines: 1,
                      style: ts(11, weight: FontWeight.w500, height: 1.1, color: small),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
