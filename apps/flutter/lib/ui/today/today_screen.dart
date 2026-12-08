/// The exercises of the user's next day, by part of the workout (the site's
/// /today). Each exercise opens a menu: its card, replace it with a similar
/// one, or take it out.
library;

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/edit.dart';
import '../../content/models.dart';
import '../../content/workout.dart';
import '../../i18n/strings.dart';
import '../exercise/exercise_card.dart';
import '../exercise/where_picker.dart';
import '../icons.dart';
import '../library/library_screen.dart';
import '../programs/programs_screen.dart' show doseLabel;
import '../theme.dart';
import '../widgets.dart';
import '../workout/workout_screen.dart';

class TodayScreen extends StatefulWidget {
  const TodayScreen({super.key, required this.model, this.devices = const WorkoutDevices()});

  final AppModel model;

  /// The voice, sound and screen lock of the workout started from here.
  final WorkoutDevices devices;

  static Future<void> open(BuildContext context, AppModel model, {WorkoutDevices devices = const WorkoutDevices()}) =>
      Navigator.of(context).push(
        PageRouteBuilder<void>(
          pageBuilder: (context, _, _) => TodayScreen(model: model, devices: devices),
        ),
      );

  @override
  State<TodayScreen> createState() => _TodayScreenState();
}

class _TodayScreenState extends State<TodayScreen> {
  AppModel get _model => widget.model;

  /// The names and cards of the exercises in the language on screen.
  Map<String, ExerciseText>? _texts;
  String _textsLang = '';

  /// The row whose menu is open, as "part:index".
  String? _open;

  /// The exercise whose card is shown, or the one being replaced.
  String? _card;
  String? _replace;

  /// The exercise the user is about to take out, as "part:id".
  String? _remove;
  Where _where = const Where();

  /// The key of the message about a change that was not made.
  String? _error;

  /// Whose picture a card shows; it starts as the user's own figure.
  late String _figure = _model.figure;

  @override
  void initState() {
    super.initState();
    _model.addListener(_readTexts);
    _readTexts();
  }

  @override
  void dispose() {
    _model.removeListener(_readTexts);
    super.dispose();
  }

  Future<void> _readTexts() async {
    final lang = _model.lang;
    if (lang == _textsLang) return;
    _textsLang = lang;
    final texts = await _model.content.exerciseTexts(lang);
    if (mounted && lang == _model.lang) setState(() => _texts = texts);
  }

  /// Back to the list as it opens: nothing chosen, no message.
  void _toList({String? error, Where where = const Where()}) => setState(() {
    _open = _card = _replace = _remove = null;
    _error = error;
    _where = where;
  });

  Future<void> _removeFrom(String id, String part, Days days) async {
    try {
      await _model.removeExercise(id, part, days);
      if (mounted) _toList();
    } on EditFailure catch (e) {
      if (mounted) {
        _toList(error: e.error == EditError.emptyPart ? 'today.part_empty' : 'today.edit_failed', where: _where);
      }
    }
  }

  Future<void> _replaceWith(String to) async {
    try {
      await _model.replaceExercise(_replace!, to, _where.days(_model.currentDay));
      if (mounted) _toList();
    } on EditFailure {
      if (mounted) setState(() => _error = 'today.edit_failed');
    }
  }

  void _start() {
    final m = _model;
    Navigator.of(context).pushAndRemoveUntil(
      PageRouteBuilder<void>(
        pageBuilder: (context, _, _) =>
            WorkoutScreen(model: m, day: m.resumeDay ?? m.currentDay, devices: widget.devices),
      ),
      (route) => route.isFirst,
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final m = _model;
      final s = m.strings;
      final texts = _texts;
      String name(String id) {
        final own = texts?[id]?.name ?? '';
        return own.isEmpty ? id : own;
      }

      final card = _card;
      final replace = _replace;
      final nested = card != null || replace != null;
      final insets = MediaQuery.paddingOf(context).bottom + MediaQuery.viewInsetsOf(context).bottom;
      return PopScope(
        // The system's "back" closes a card the same way its button does.
        canPop: !nested,
        onPopInvokedWithResult: (didPop, _) {
          if (!didPop) _toList(where: _where);
        },
        child: ColoredBox(
          color: Palette.bg,
          child: Column(
            children: [
              ScreenHead(
                title: card != null
                    ? name(card)
                    : replace != null
                    ? '${s.t('today.replace')}: ${name(replace)}'
                    : '${s.tf('fmt.day', [m.currentDay])} · ${m.programTitle}',
                backLabel: nested ? s.t('nav.close') : s.t('workout.prev'),
                onBack: nested ? () => _toList(where: _where) : () => Navigator.of(context).maybePop(),
              ),
              Expanded(
                child: SingleChildScrollView(
                  // A card and the list of replacements open at their top.
                  key: ValueKey('${card ?? ''}/${replace ?? ''}'),
                  padding: EdgeInsets.fromLTRB(16, 8, 16, 40 + insets),
                  child: Center(
                    child: ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                      child: texts == null
                          ? const SizedBox() // being read from the phone: a frame or two
                          : card != null
                          ? ExerciseCard(
                              strings: s,
                              def: m.content.library[card],
                              text: texts[card] ?? const ExerciseText(),
                              figure: _figure,
                              onFigure: (figure) => setState(() => _figure = figure),
                            )
                          : Column(
                              crossAxisAlignment: CrossAxisAlignment.stretch,
                              children: replace != null ? _replacements(s, replace, name) : _list(s, name),
                            ),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      );
    },
  );

  // ---- the day ----------------------------------------------------------------

  List<Widget> _list(Strings s, String Function(String id) name) {
    final m = _model;
    final day = m.currentDay;
    final w = m.workout(day);
    const parts = [
      (Slot.warmup, 'workout.warmup', Color(0xFF38BDF8)),
      (Slot.main, 'workout.main', Palette.accent),
      (Slot.cooldown, 'workout.cooldown', Palette.ok),
    ];
    final error = _error;
    return [
      Padding(
        padding: const EdgeInsets.only(bottom: 14),
        child: Text(
          '${s.tn('fmt.exercises', w.items.length)} · ≈ ${s.tf('fmt.min', [minutes(w.estSec)])}',
          style: ts(14, color: Palette.muted),
        ),
      ),
      if (error != null)
        Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: Semantics(
            liveRegion: true,
            child: Text(s.t(error), style: ts(14, color: Palette.danger)),
          ),
        ),
      for (final (part, title, color) in parts)
        Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: _Part(
            title: part == Slot.main ? '${s.t(title)} · ${s.tn('fmt.rounds', w.mainRounds)}' : s.t(title),
            color: color,
            children: _rows(s, w, part, name),
          ),
        ),
      Padding(
        padding: const EdgeInsets.fromLTRB(2, 8, 2, 4),
        child: Align(
          alignment: AlignmentDirectional.centerStart,
          child: Pressable(
            onTap: () => LibraryScreen.open(context, _model),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                const AppIcon('plus', size: 18, color: Palette.accent),
                const SizedBox(width: 6),
                Flexible(
                  child: Text(
                    s.t('today.add'),
                    style: ts(16, weight: FontWeight.w600, color: Palette.accent),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
      Padding(
        padding: const EdgeInsets.only(top: 18),
        child: PrimaryButton(label: s.t('home.start'), onTap: _start),
      ),
    ];
  }

  /// The exercises of one part, each followed by its menu when it is open.
  List<Widget> _rows(Strings s, Workout w, String part, String Function(String id) name) {
    final day = _model.currentDay;
    final rows = <Widget>[];
    var index = 0;
    var afterRow = false;
    for (final it in w.items) {
      // The main part is listed once, however many times it runs.
      if (it.slot != part || (part == Slot.main && it.round > 1)) continue;
      final key = '$part:${index++}';
      final open = _open == key;
      rows.add(
        _ExerciseRow(
          name: name(it.exerciseId),
          dose: doseLabel(s, it.unit, it.value, it.perSide),
          open: open,
          line: afterRow,
          onTap: () => setState(() {
            _open = open ? null : key;
            _remove = null;
            _error = null;
          }),
        ),
      );
      afterRow = !open;
      if (!open) continue;
      final asking = _remove == '$part:${it.exerciseId}';
      rows.add(
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: _Menu(
            children: [
              _MenuItem(
                icon: 'info',
                label: s.t('today.card'),
                onTap: () => setState(() {
                  _card = it.exerciseId;
                  _open = _remove = _error = null;
                }),
              ),
              _MenuItem(
                icon: 'replace',
                label: s.t('today.replace'),
                onTap: () => setState(() {
                  _replace = it.exerciseId;
                  _open = _remove = _error = null;
                  _where = const Where();
                }),
              ),
              if (asking)
                _RemoveAsk(
                  question: s.t('today.remove_where'),
                  today: s.t('days.today'),
                  all: s.t('days.all'),
                  onToday: () => _removeFrom(it.exerciseId, part, Days.one(day)),
                  onAll: () => _removeFrom(it.exerciseId, part, const Days.all()),
                )
              else
                _MenuItem(
                  icon: 'close',
                  label: s.t('today.remove'),
                  color: Palette.danger,
                  onTap: () => setState(() {
                    _remove = '$part:${it.exerciseId}';
                    _error = null;
                  }),
                ),
            ],
          ),
        ),
      );
    }
    return rows;
  }

  // ---- what to do instead -------------------------------------------------------

  List<Widget> _replacements(Strings s, String id, String Function(String id) name) {
    final similar = _model.content.similar(id);
    final groups = [
      ('replace.easier', similar.easier),
      ('replace.same', similar.same),
      ('replace.harder', similar.harder),
    ];
    final figure = _model.figure;
    final error = _error;
    return [
      GroupTitle(s.upper(s.t('replace.where')), first: true),
      WherePicker(strings: s, where: _where, onChanged: (where) => setState(() => _where = where)),
      if (error != null)
        Padding(
          padding: const EdgeInsets.only(top: 6),
          child: Semantics(
            liveRegion: true,
            child: Text(s.t(error), style: ts(14, color: Palette.danger)),
          ),
        ),
      for (final (title, list) in groups)
        if (list.isNotEmpty) ...[
          GroupTitle(s.upper(s.t(title))),
          for (final (i, e) in list.indexed)
            Padding(
              padding: EdgeInsets.only(top: i == 0 ? 0 : 6),
              child: _Replacement(
                name: name(e.id),
                art: e.art[figure],
                pick: s.t('replace.pick'),
                onPick: () => _replaceWith(e.id),
              ),
            ),
        ],
    ];
  }
}

/// A part of the workout: its name in its own colour and its exercises.
class _Part extends StatelessWidget {
  const _Part({required this.title, required this.color, required this.children});

  final String title;
  final Color color;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
    decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(12)),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Text(
            title,
            style: ts(15, weight: FontWeight.w700, color: color),
          ),
        ),
        ...children,
      ],
    ),
  );
}

/// An exercise with its dose; a tap opens or closes its menu.
class _ExerciseRow extends StatelessWidget {
  const _ExerciseRow({
    required this.name,
    required this.dose,
    required this.open,
    required this.line,
    required this.onTap,
  });

  final String name;
  final String dose;
  final bool open;

  /// A line separates it from the exercise above.
  final bool line;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = open ? Palette.accent : Palette.fg;
    return Pressable(
      onTap: onTap,
      child: Semantics(
        expanded: open,
        child: Container(
          constraints: const BoxConstraints(minHeight: 44),
          padding: const EdgeInsets.symmetric(vertical: 7),
          decoration: line
              ? const BoxDecoration(
                  border: Border(top: BorderSide(color: Palette.line)),
                )
              : null,
          child: LayoutBuilder(
            builder: (context, box) => Row(
              children: [
                Expanded(
                  child: ExactLines(
                    size: 15,
                    height: 1.35,
                    child: Text(
                      name,
                      style: ts(15, weight: FontWeight.w600, height: 1.35, color: color),
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                // The dose takes what it needs, up to about a third of the row.
                ConstrainedBox(
                  constraints: BoxConstraints(maxWidth: box.maxWidth * .35),
                  child: ExactLines(
                    size: 15,
                    height: 1.35,
                    child: Text(
                      dose,
                      textAlign: TextAlign.end,
                      style: ts(
                        15,
                        weight: FontWeight.w500,
                        height: 1.35,
                        color: Palette.muted,
                      ).copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                SizedBox(
                  width: 18,
                  child: Align(
                    alignment: AlignmentDirectional.centerStart,
                    child: AppIcon('edit', size: 16, color: open ? Palette.accent : Palette.muted),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// The framed list of what can be done with an exercise.
class _Menu extends StatelessWidget {
  const _Menu({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    clipBehavior: Clip.antiAlias,
    decoration: BoxDecoration(
      color: Palette.card,
      borderRadius: BorderRadius.circular(12),
      border: Border.all(color: Palette.line),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, child) in children.indexed) ...[
          if (i > 0) const SizedBox(height: 1, child: ColoredBox(color: Palette.line)),
          child,
        ],
      ],
    ),
  );
}

class _MenuItem extends StatelessWidget {
  const _MenuItem({required this.icon, required this.label, required this.onTap, this.color = Palette.fg});

  final String icon;
  final String label;
  final VoidCallback onTap;
  final Color color;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
      child: Row(
        children: [
          AppIcon(icon, size: 20, color: color),
          const SizedBox(width: 10),
          Expanded(
            child: Text(label, style: ts(15, color: color)),
          ),
        ],
      ),
    ),
  );
}

/// "Remove from:" with the two answers, in place of the menu's last line.
class _RemoveAsk extends StatelessWidget {
  const _RemoveAsk({
    required this.question,
    required this.today,
    required this.all,
    required this.onToday,
    required this.onAll,
  });

  final String question;
  final String today;
  final String all;
  final VoidCallback onToday;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
    child: Wrap(
      spacing: 8,
      runSpacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(question, style: ts(14, color: Palette.muted)),
        for (final (label, onTap) in [(today, onToday), (all, onAll)])
          AppButton(
            label: label,
            onTap: onTap,
            outline: Palette.danger,
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
            size: 14,
            weight: FontWeight.w400,
          ),
      ],
    ),
  );
}

/// An exercise offered instead of another, with the button that takes it.
class _Replacement extends StatelessWidget {
  const _Replacement({required this.name, required this.art, required this.pick, required this.onPick});

  final String name;
  final ArtFile? art;
  final String pick;
  final VoidCallback onPick;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
    decoration: BoxDecoration(
      color: Palette.card2,
      borderRadius: BorderRadius.circular(12),
      border: Border.all(color: Palette.line),
    ),
    child: Row(
      children: [
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: Container(
            width: 44,
            height: 44,
            color: Palette.bg,
            child: art == null
                ? null
                : Image.asset('$artFolder${art!.still}', fit: BoxFit.contain, excludeFromSemantics: true),
          ),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Text(name, style: ts(15, weight: FontWeight.w600)),
        ),
        const SizedBox(width: 12),
        AppButton.small(label: pick, onTap: onPick, fill: Palette.bg),
      ],
    ),
  );
}
