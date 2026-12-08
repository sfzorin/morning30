/// The program catalog with the user's selected programs on top, and the
/// preview of one program with its 30-day plan. It mirrors the site's
/// programs page (segments/pages/programs.gox): the name of a selected
/// program switches to it, the star adds or removes a program, a catalog row
/// opens its preview.
library;

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/content.dart';
import '../../content/models.dart';
import '../../content/workout.dart';
import '../../i18n/strings.dart';
import '../icons.dart';
import '../select.dart';
import '../theme.dart';
import '../widgets.dart';

/// Everything the preview of a ready program shows, read before it opens.
class ProgramPreview {
  const ProgramPreview({required this.ready, required this.course, required this.texts});

  final ReadyProgram ready;
  final CoursePreview course;
  final Map<String, ExerciseText> texts;

  static Future<ProgramPreview?> load(AppModel model, String key) async {
    final ready = model.content.ready(key);
    if (ready == null) return null;
    return ProgramPreview(
      ready: ready,
      course: await model.previewCourse(ready),
      texts: await model.content.exerciseTexts(model.lang),
    );
  }
}

class ProgramsScreen extends StatefulWidget {
  const ProgramsScreen({super.key, required this.model, this.course});

  final AppModel model;

  /// A program opened straight from the home screen: its preview is shown
  /// first and the way back leads home.
  final String? course;

  /// Opens the catalog, or the preview of [course] when one is given.
  static Future<void> open(BuildContext context, AppModel model, {String? course}) => Navigator.of(context).push(
    PageRouteBuilder<void>(
      pageBuilder: (context, _, _) => ProgramsScreen(model: model, course: course),
    ),
  );

  @override
  State<ProgramsScreen> createState() => _ProgramsScreenState();
}

class _ProgramsScreenState extends State<ProgramsScreen> {
  static const _startCategory = 'start';

  late String _category;
  bool _noJumps = false;
  bool _noEquipment = false;

  /// The program whose preview is open, and what it shows once that is read.
  ReadyProgram? _previewOf;
  ProgramPreview? _preview;
  bool _previewFromHome = false;
  bool _saved = false;
  int _day = 1;

  /// What a row of the lists is busy with: renaming the current program, or
  /// asking before a program with the user's changes is removed.
  bool _rename = false;
  int _confirmId = 0;
  String _confirmKey = '';

  bool _busy = false;

  AppModel get _model => widget.model;

  @override
  void initState() {
    super.initState();
    _category = _model.content.ready(_model.currentSource)?.category ?? _startCategory;
    if (_model.content.ready(widget.course ?? '') case final ready?) {
      _category = ready.category;
      _previewOf = ready;
      _previewFromHome = true;
      ProgramPreview.load(_model, ready.key).then((p) {
        if (mounted && p != null && _previewOf == ready) setState(() => _show(p));
      });
    }
  }

  void _show(ProgramPreview p) {
    _previewOf = p.ready;
    _preview = p;
    _saved = p.course.saved;
    _day = p.course.day;
  }

  /// Changes what the catalog shows. Any change closes a rename or a
  /// question left open in the lists.
  void _update({
    String? category,
    bool? noJumps,
    bool? noEquipment,
    bool rename = false,
    int confirmId = 0,
    String confirmKey = '',
  }) {
    if (!mounted) return;
    setState(() {
      _category = category ?? _category;
      _noJumps = noJumps ?? _noJumps;
      _noEquipment = noEquipment ?? _noEquipment;
      _rename = rename;
      _confirmId = confirmId;
      _confirmKey = confirmKey;
    });
  }

  /// Runs one change of the user's programs at a time.
  Future<void> _run(Future<void> Function() change) async {
    if (_busy) return;
    _busy = true;
    try {
      await change();
    } finally {
      _busy = false;
    }
  }

  Future<void> _openPreview(String key) => _run(() async {
    final p = await ProgramPreview.load(_model, key);
    if (p == null || !mounted) return;
    setState(() {
      _rename = false;
      _confirmId = 0;
      _confirmKey = '';
      _previewFromHome = false;
      _show(p);
    });
  });

  void _closePreview() {
    if (_previewFromHome) {
      Navigator.of(context).pop();
    } else {
      setState(() {
        _previewOf = null;
        _preview = null;
      });
    }
  }

  Future<void> _start(String key) => _run(() async {
    await _model.selectReady(key);
    // A started program is shown on the home screen, wherever the catalog
    // was opened from.
    if (mounted) Navigator.of(context).popUntil((route) => route.isFirst);
  });

  Future<void> _star(String key) => _run(() async {
    await _model.starReady(key);
    if (mounted) setState(() => _saved = true);
  });

  Future<void> _pick(int id) => _run(() async {
    await _model.selectById(id);
    _update();
  });

  Future<void> _unselect(SelectedProgram program, {String confirmKey = '', bool discardEdits = false}) =>
      _run(() async {
        if (program.edited && !discardEdits) {
          _update(confirmId: confirmKey.isEmpty ? program.id : 0, confirmKey: confirmKey);
          return;
        }
        await _model.unselect(program.id, discardEdits: discardEdits);
        _update();
      });

  Future<void> _toggleStar(ReadyProgram ready, SelectedProgram? mine) {
    if (mine != null) return _unselect(mine, confirmKey: ready.key);
    return _run(() async {
      await _model.starReady(ready.key);
      _update();
    });
  }

  Future<void> _renameTo(String name) async {
    await _model.renameProgram(name);
    _update();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final s = _model.strings;
      final previewOf = _previewOf;
      final preview = _preview;
      final insets = MediaQuery.paddingOf(context).bottom + MediaQuery.viewInsetsOf(context).bottom;
      return PopScope(
        // The system's "back" leaves a preview the same way its button does.
        canPop: previewOf == null || _previewFromHome,
        onPopInvokedWithResult: (didPop, _) {
          if (!didPop) _closePreview();
        },
        child: ColoredBox(
          color: Palette.bg,
          child: Column(
            children: [
              ScreenHead(
                title: previewOf == null ? s.t('programs.title') : previewOf.titleIn(_model.lang),
                backLabel: previewOf == null
                    ? s.t('workout.prev')
                    : _previewFromHome
                    ? s.t('nav.home')
                    : s.t('programs.title'),
                onBack: previewOf == null ? () => Navigator.of(context).maybePop() : _closePreview,
              ),
              Expanded(
                child: SingleChildScrollView(
                  // A preview always opens at its top.
                  key: ValueKey(previewOf?.key ?? ''),
                  padding: EdgeInsets.fromLTRB(16, 0, 16, 40 + insets),
                  child: Center(
                    child: ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: previewOf == null
                            ? _catalog(s)
                            : preview == null
                            ? const [] // being read from the phone: a frame or two
                            : _previewBody(s, preview),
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

  // ---- the catalog ----------------------------------------------------------

  List<Widget> _catalog(Strings s) {
    final content = _model.content;
    final lang = _model.lang;
    final selected = _model.selected;
    final starred = {
      for (final p in selected)
        if (p.source.isNotEmpty) p.source: p,
    };
    final shown = [
      for (final p in content.programs)
        if (p.inCategory(_category) && !(_noJumps && p.jumps) && !(_noEquipment && p.equipment)) p,
    ];
    return [
      if (selected.isNotEmpty) ...[
        _GroupTitle(s.upper(s.t('programs.selected'))),
        for (final (i, p) in selected.indexed)
          Padding(
            padding: EdgeInsets.only(top: i == 0 ? 0 : 6),
            child: _confirmId == p.id
                ? _confirmRow(s, p)
                : p.current && _rename
                ? _SelectedBox(
                    current: true,
                    child: AppTextField(
                      initial: p.name,
                      maxLength: programNameMax,
                      label: s.t('programs.rename'),
                      autofocus: true,
                      onCommit: _renameTo,
                    ),
                  )
                : _SelectedRow(
                    program: p,
                    day: s.tf('fmt.on_day', [p.day]),
                    renameLabel: s.t('programs.rename'),
                    unstarLabel: s.t('programs.unstar'),
                    onPick: () => _pick(p.id),
                    onRename: () => _update(rename: true),
                    onUnstar: () => _unselect(p),
                  ),
          ),
      ],
      Padding(
        // The gap under the header, or under the selected programs.
        padding: EdgeInsets.only(top: selected.isEmpty ? 8 : 6, bottom: 8),
        child: Wrap(
          spacing: 6,
          runSpacing: 6,
          children: [
            AppChip(
              label: s.t('programs.all'),
              on: _category.isEmpty,
              onTap: () => _update(category: ''),
            ),
            for (final c in content.categories)
              if (content.programs.any((p) => p.inCategory(c)))
                AppChip(
                  label: s.t('cat.$c'),
                  on: _category == c,
                  onTap: () => _update(category: c),
                ),
          ],
        ),
      ),
      Padding(
        padding: const EdgeInsets.only(bottom: 12),
        child: Wrap(
          spacing: 14,
          runSpacing: 14,
          children: [
            AppToggle(
              label: s.t('filter.nojumps'),
              on: _noJumps,
              onTap: () => _update(noJumps: !_noJumps),
            ),
            AppToggle(
              label: s.t('filter.noequipment'),
              on: _noEquipment,
              onTap: () => _update(noEquipment: !_noEquipment),
            ),
          ],
        ),
      ),
      for (final (i, p) in shown.indexed)
        Padding(
          padding: EdgeInsets.only(top: i == 0 ? 0 : 8),
          child: _confirmKey == p.key && starred[p.key] != null
              ? _confirmRow(s, starred[p.key]!)
              : _CatalogRow(
                  title: p.titleIn(lang),
                  minutes: s.tf('fmt.min_range', [p.firstMin, p.peakMin]),
                  about: p.aboutIn(lang),
                  tags: [if (p.jumps) s.t('tag.jumps'), if (p.equipment) s.t('tag.equipment')],
                  starred: starred.containsKey(p.key),
                  starLabel: s.t(starred.containsKey(p.key) ? 'programs.unstar' : 'programs.star'),
                  onOpen: () => _openPreview(p.key),
                  onStar: () => _toggleStar(p, starred[p.key]),
                ),
        ),
    ];
  }

  /// The question asked before a program with the user's changes is removed.
  Widget _confirmRow(Strings s, SelectedProgram program) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
    decoration: BoxDecoration(
      color: Palette.card,
      borderRadius: BorderRadius.circular(12),
      border: Border.all(color: Palette.danger, width: borderWidth(context, 1.5)),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(s.tf('programs.remove_confirm', [program.name]), style: ts(14)),
        const SizedBox(height: 8),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            AppButton.small(
              label: s.t('programs.remove'),
              outline: Palette.danger,
              onTap: () => _unselect(program, discardEdits: true),
            ),
            const SizedBox(width: 10),
            AppButton.small(label: s.t('settings.cancel'), onTap: _update),
          ],
        ),
      ],
    ),
  );

  // ---- the preview of one program ---------------------------------------------

  List<Widget> _previewBody(Strings s, ProgramPreview p) {
    final lang = _model.lang;
    final library = _model.content.library;
    final program = p.course.program;
    final first = (p.course.workout(library, 1).estSec + 59) ~/ 60;
    final peak = (p.course.workout(library, totalDays - 1).estSec + 59) ~/ 60;
    final jumps = program.uses(library, (d) => d.jumps);
    final equipment = program.uses(library, (d) => d.equipment);
    final w = p.course.workout(library, _day);
    return [
      Padding(
        padding: const EdgeInsets.only(top: 8, bottom: 16),
        child: Text(p.ready.aboutIn(lang), style: ts(15, height: 1.4)),
      ),
      Wrap(
        spacing: 6,
        runSpacing: 6,
        children: [
          _Pill('${s.tf('fmt.min_range', [first, peak])} ${s.t('landing.a_day')}'),
          _Pill(s.t(jumps ? 'tag.jumps' : 'tag.nojumps')),
          _Pill(s.t(equipment ? 'tag.equipment' : 'tag.noequipment')),
        ],
      ),
      Padding(
        padding: const EdgeInsets.only(top: 16),
        child: _PreviewActions(
          start: s.t('programs.start'),
          star: s.t('programs.star'),
          inSelected: s.t('programs.in_selected'),
          saved: _saved,
          onStart: () => _start(p.ready.key),
          onStar: () => _star(p.ready.key),
        ),
      ),
      _GroupTitle(s.upper(s.t('landing.plan'))),
      // The day whose session the plan shows.
      SelectField<int>(
        look: SelectLook.day,
        label: _dayLabel(s, _day),
        selected: _day,
        options: [for (var d = 1; d <= totalDays; d++) SelectOption(d, _dayLabel(s, d))],
        onPick: (d) => setState(() => _day = d),
      ),
      Padding(
        padding: const EdgeInsets.only(top: 17, bottom: 13),
        child: Text(
          '${s.tf('fmt.day', [w.day])} · ≈ ${s.tf('fmt.min', [(w.estSec + 59) ~/ 60])}',
          style: ts(13, color: Palette.muted),
        ),
      ),
      for (final (i, phase) in const [Slot.warmup, Slot.main, Slot.cooldown].indexed)
        Padding(
          padding: EdgeInsets.only(top: i == 0 ? 0 : 12),
          child: _Phase(
            title: phase == Slot.main
                ? '${s.t('workout.$phase')} · ${s.tn('fmt.rounds', _rounds(w))}'
                : s.t('workout.$phase'),
            color: switch (phase) {
              Slot.warmup => const Color(0xFF38BDF8),
              Slot.main => Palette.accent,
              _ => const Color(0xFF34D399),
            },
            rows: [
              for (final it in w.items)
                if (it.slot == phase && (phase != Slot.main || it.round == 1))
                  (p.texts[it.exerciseId]?.name ?? it.exerciseId, doseLabel(s, it.unit, it.value, it.perSide)),
            ],
          ),
        ),
      const SizedBox(height: 12),
    ];
  }

  static int _rounds(Workout w) {
    var rounds = 0;
    for (final it in w.items) {
      if (it.slot == Slot.main) rounds = math.max(rounds, it.round);
    }
    return rounds;
  }

  static String _dayLabel(Strings s, int day) =>
      s.tf('fmt.day', [day]) + (isRecoveryDay(day) ? ' · ${s.t('landing.light')}' : '');
}

/// How much of an exercise a list shows: "20 sec", "5 breaths", "× 8", with
/// "per side" where it applies.
String doseLabel(Strings s, String unit, int value, bool perSide) {
  final dose = switch (unit) {
    Unit.seconds => s.tf('fmt.sec', [value]),
    Unit.breaths => s.tn('fmt.breaths', value),
    _ => '× $value',
  };
  return perSide ? '$dose ${s.t('today.per_side')}' : dose;
}

/// The small heading above a group of rows.
class _GroupTitle extends StatelessWidget {
  const _GroupTitle(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(2, 16, 2, 6),
    child: Text(
      text,
      style: ts(12, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
    ),
  );
}

/// The frame of a selected program's row; the current one is outlined.
class _SelectedBox extends StatelessWidget {
  const _SelectedBox({required this.current, required this.child});

  final bool current;
  final Widget child;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsetsDirectional.fromSTEB(12, 6, 8, 6),
    decoration: BoxDecoration(
      color: current ? Palette.card2 : Palette.card,
      borderRadius: BorderRadius.circular(12),
      border: Border.all(color: current ? Palette.accent : const Color(0x00000000), width: borderWidth(context, 1.5)),
    ),
    child: child,
  );
}

class _SelectedRow extends StatelessWidget {
  const _SelectedRow({
    required this.program,
    required this.day,
    required this.renameLabel,
    required this.unstarLabel,
    required this.onPick,
    required this.onRename,
    required this.onUnstar,
  });

  final SelectedProgram program;
  final String day;
  final String renameLabel;
  final String unstarLabel;
  final VoidCallback onPick;
  final VoidCallback onRename;
  final VoidCallback onUnstar;

  @override
  Widget build(BuildContext context) => _SelectedBox(
    current: program.current,
    child: Row(
      children: [
        Expanded(
          child: Pressable(
            onTap: onPick,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 6),
              child: Align(
                alignment: AlignmentDirectional.centerStart,
                child: Text(program.name, style: ts(15, weight: FontWeight.w600)),
              ),
            ),
          ),
        ),
        const SizedBox(width: 8),
        if (program.current) ...[
          Pressable(
            onTap: onRename,
            label: renameLabel,
            child: const SizedBox(
              width: 32,
              height: 32,
              child: Center(child: AppIcon('edit', size: 20, color: Palette.muted)),
            ),
          ),
          const SizedBox(width: 8),
        ],
        Text(day, style: ts(13, color: Palette.muted)),
        const SizedBox(width: 8),
        _Star(on: true, label: unstarLabel, onTap: onUnstar),
      ],
    ),
  );
}

/// The star that adds a program to the selected ones or removes it.
class _Star extends StatelessWidget {
  const _Star({required this.on, required this.label, required this.onTap});

  final bool on;
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    label: label,
    child: SizedBox(
      width: 34,
      height: 34,
      child: Center(
        child: AppIcon('star', size: 20, color: on ? Palette.accent : Palette.muted, filled: on),
      ),
    ),
  );
}

/// A ready program in the catalog: its name, length and what it is for.
class _CatalogRow extends StatelessWidget {
  const _CatalogRow({
    required this.title,
    required this.minutes,
    required this.about,
    required this.tags,
    required this.starred,
    required this.starLabel,
    required this.onOpen,
    required this.onStar,
  });

  final String title;
  final String minutes;
  final String about;
  final List<String> tags;
  final bool starred;
  final String starLabel;
  final VoidCallback onOpen;
  final VoidCallback onStar;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsetsDirectional.fromSTEB(0, 4, 4, 4),
    decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(12)),
    child: Row(
      children: [
        Expanded(
          child: Pressable(
            onTap: onOpen,
            child: Padding(
              padding: const EdgeInsetsDirectional.fromSTEB(12, 8, 6, 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: Text(title, style: ts(15, weight: FontWeight.w700)),
                      ),
                      const SizedBox(width: 8),
                      Text(minutes, maxLines: 1, style: ts(13, color: Palette.muted)),
                    ],
                  ),
                  const SizedBox(height: 3),
                  ExactLines(
                    size: 13,
                    height: 1.35,
                    child: Text(about, style: ts(13, height: 1.35, color: Palette.muted)),
                  ),
                  if (tags.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.only(top: 5),
                      child: Wrap(
                        spacing: 6,
                        runSpacing: 6,
                        children: [
                          for (final tag in tags)
                            Container(
                              padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
                              decoration: BoxDecoration(color: Palette.card2, borderRadius: BorderRadius.circular(6)),
                              child: Text(tag, style: ts(12, color: const Color(0xFFFBBF24))),
                            ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),
        ),
        const SizedBox(width: 4),
        _Star(on: starred, label: starLabel, onTap: onStar),
      ],
    ),
  );
}

class _Pill extends StatelessWidget {
  const _Pill(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
    decoration: const ShapeDecoration(color: Palette.card, shape: StadiumBorder()),
    child: Text(text, style: ts(13)),
  );
}

/// "Start" and, beside it, the star that keeps the program for later. When
/// the two do not fit one line, the second moves under the first.
class _PreviewActions extends StatelessWidget {
  const _PreviewActions({
    required this.start,
    required this.star,
    required this.inSelected,
    required this.saved,
    required this.onStart,
    required this.onStar,
  });

  final String start;
  final String star;
  final String inSelected;
  final bool saved;
  final VoidCallback onStart;
  final VoidCallback onStar;

  static double _width(String text, TextStyle style, TextDirection direction) {
    final painter = TextPainter(
      text: TextSpan(text: text, style: style),
      textDirection: direction,
      maxLines: 1,
    )..layout();
    final width = painter.width;
    painter.dispose();
    return width;
  }

  @override
  Widget build(BuildContext context) {
    final direction = Directionality.of(context);
    final primary = AppButton(label: start, colors: accentColors, onTap: onStart);
    final second = saved
        ? Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
            decoration: const ShapeDecoration(color: Palette.card, shape: StadiumBorder()),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                const AppIcon('star', size: 14, color: Palette.accent, filled: true),
                Flexible(
                  child: Text(inSelected, style: ts(13, color: Palette.accent)),
                ),
              ],
            ),
          )
        : AppButton(label: star, icon: 'star', onTap: onStar);
    return LayoutBuilder(
      builder: (context, box) {
        final secondWidth = saved
            ? _width(inSelected, ts(13), direction) + 14 + 20
            : _width(star, ts(17, weight: FontWeight.w600), direction) + 18 + 17 * .4 + 44;
        final startWidth = _width(start, ts(17, weight: FontWeight.w600), direction) + 44;
        if (startWidth + 10 + secondWidth > box.maxWidth) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              primary,
              const SizedBox(height: 10),
              Align(alignment: AlignmentDirectional.centerStart, child: second),
            ],
          );
        }
        return Row(
          children: [
            Expanded(child: primary),
            const SizedBox(width: 10),
            second,
          ],
        );
      },
    );
  }
}

/// One part of a day's session: its exercises and how much of each.
class _Phase extends StatelessWidget {
  const _Phase({required this.title, required this.color, required this.rows});

  final String title;
  final Color color;
  final List<(String name, String dose)> rows;

  @override
  Widget build(BuildContext context) {
    final text = ts(16, height: 1.35);
    final dose = ts(
      16,
      height: 1.35,
      color: Palette.muted,
    ).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
      decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(12)),
      child: LayoutBuilder(
        builder: (context, box) => Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Text(
                title,
                style: ts(15, weight: FontWeight.w700, color: color),
              ),
            ),
            for (final (i, row) in rows.indexed)
              Container(
                padding: const EdgeInsets.symmetric(vertical: 7),
                decoration: i == 0
                    ? null
                    : const BoxDecoration(
                        border: Border(top: BorderSide(color: Palette.line)),
                      ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.baseline,
                  textBaseline: TextBaseline.alphabetic,
                  children: [
                    Expanded(
                      child: ExactLines(size: 16, height: 1.35, child: Text(row.$1, style: text)),
                    ),
                    const SizedBox(width: 10),
                    // The dose takes what it needs, up to two fifths of the row.
                    ConstrainedBox(
                      constraints: BoxConstraints(maxWidth: box.maxWidth * .4),
                      child: ExactLines(
                        size: 16,
                        height: 1.35,
                        child: Text(row.$2, textAlign: TextAlign.end, style: dose),
                      ),
                    ),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }
}
