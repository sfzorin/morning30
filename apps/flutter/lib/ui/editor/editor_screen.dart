/// The whole program, day by day (the site's /editor): the exercises of each
/// part of a day, or of the warm-up and cool-down the days share. A row
/// opens its tools: replace, dose, order, remove, description. Nothing is
/// kept until "Save"; leaving with unsaved changes asks first.
library;

import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/editor.dart';
import '../../content/models.dart';
import '../../content/workout.dart';
import '../../i18n/strings.dart';
import '../icons.dart';
import '../program/program_file.dart';
import '../programs/programs_screen.dart' show doseLabel;
import '../select.dart';
import '../theme.dart';
import '../widgets.dart';

class EditorScreen extends StatefulWidget {
  const EditorScreen({super.key, required this.model, this.share = shareProgramFile, this.pick = pickProgramFile});

  final AppModel model;
  final ProgramFileShare share;
  final ProgramFilePick pick;

  static Future<void> open(BuildContext context, AppModel model) =>
      Navigator.of(context).push(PageRouteBuilder<void>(pageBuilder: (context, _, _) => EditorScreen(model: model)));

  @override
  State<EditorScreen> createState() => _EditorScreenState();
}

class _EditorScreenState extends State<EditorScreen> {
  AppModel get _model => widget.model;

  /// The program as it is being edited and as it was last kept, as JSON.
  String? _draft;
  String? _original;
  Program? _program;

  /// What is on screen: a day, or one of the lists the days share.
  late int _day = _model.currentDay;
  String _scope = '';

  /// The row whose tools are open, as "list:index", and whether its
  /// description is unfolded.
  String? _open;
  bool _described = false;

  /// What the dose field holds while it differs from the row's dose.
  String? _typed;
  int _doseField = 0;

  /// The key of the message next to "Save".
  String? _status;

  bool _importing = false;
  String? _importError;
  final _importText = TextEditingController();
  final _importFocus = FocusNode();

  /// The question asked before leaving with unsaved changes.
  bool _asking = false;

  Map<String, ExerciseText>? _texts;
  String _textsLang = '';
  final _downloadKey = GlobalKey();

  @override
  void initState() {
    super.initState();
    _model.addListener(_readTexts);
    _readTexts();
    _load();
    _importFocus.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _model.removeListener(_readTexts);
    _importText.dispose();
    _importFocus.dispose();
    super.dispose();
  }

  Future<void> _readTexts() async {
    final lang = _model.lang;
    if (lang == _textsLang) return;
    _textsLang = lang;
    final texts = await _model.content.exerciseTexts(lang);
    if (mounted && lang == _model.lang) setState(() => _texts = texts);
  }

  /// Starts from the current program, on the day the user is at.
  Future<void> _load() async {
    final raw = await _model.programFile();
    if (!mounted) return;
    setState(() {
      _draft = _original = raw;
      _program = Program.fromJson(jsonDecode(raw) as Map<String, dynamic>);
      _day = _model.currentDay;
      _scope = '';
      _open = _status = _typed = _importError = null;
      _described = _importing = _asking = false;
      _importText.clear();
      _doseField++;
    });
  }

  bool get _changed => _draft != _original;

  List<ProgramItem> _items(String list) {
    final p = _program!;
    return switch (list) {
      EditorList.warmup => p.warmup,
      EditorList.cooldown => p.cooldown,
      EditorList.dayWarmup => p.warmupFor(_day - 1),
      EditorList.dayCooldown => p.cooldownFor(_day - 1),
      _ => p.days[_day - 1].items,
    };
  }

  static String _key(String list, int index) => '$list:$index';

  /// Takes a new draft; [open] is the row left open (null closes).
  void _take(String next, {required String? open}) {
    if (next != _draft) {
      _draft = next;
      _program = Program.fromJson(jsonDecode(next) as Map<String, dynamic>);
      _status = null;
    }
    if (open != _open) _described = false;
    _open = open;
    _typed = null;
    _doseField++;
  }

  /// Puts a dose still being typed into the draft, as leaving the field
  /// does. Every action starts with it.
  void _flush() {
    final typed = _typed;
    final open = _open;
    if (typed == null || open == null) return;
    final at = open.lastIndexOf(':');
    final value = int.tryParse(typed);
    final list = open.substring(0, at);
    final index = int.parse(open.substring(at + 1));
    _take(value == null ? _draft! : setValueAt(_draft!, _day, list, index, value), open: open);
  }

  void _act(VoidCallback action) => setState(() {
    _flush();
    action();
  });

  void _toggle(String list, int index) => _act(() {
    final key = _key(list, index);
    _take(_draft!, open: _open == key ? null : key);
  });

  void _view({int? day, String scope = ''}) => _act(() {
    if (day != null) _day = day;
    _scope = scope;
    _take(_draft!, open: null);
  });

  void _replace(String list, int index, String id) {
    final def = _model.content.library[id];
    if (def == null) return;
    _act(() => _take(replaceAt(_draft!, _day, list, index, def, _model.content.library), open: _open));
  }

  void _move(String list, int index, int by) => _act(() {
    final next = moveAt(_draft!, _day, list, index, by);
    _take(next, open: next == _draft ? _open : _key(list, index + by));
  });

  void _remove(String list, int index) => _act(() {
    final next = removeAt(_draft!, _day, list, index);
    _take(next, open: next == _draft ? _open : null);
  });

  void _add(String list, String id) {
    final def = _model.content.library[id];
    if (def == null) return;
    _act(() => _take(addTo(_draft!, _day, list, def), open: _key(list, _items(list).length)));
  }

  Future<void> _save() async {
    setState(_flush);
    final draft = _draft!;
    var status = 'settings.saved';
    if (draft != _original) {
      try {
        await _model.saveProgram(draft);
      } on Object {
        status = 'settings.save_failed';
      }
    }
    if (!mounted) return;
    setState(() {
      if (status == 'settings.saved') _original = draft;
      _status = status;
    });
  }

  Future<void> _download() async {
    setState(_flush);
    final box = _downloadKey.currentContext?.findRenderObject() as RenderBox?;
    await widget.share(_draft!, box == null ? Rect.zero : box.localToGlobal(Offset.zero) & box.size);
  }

  Future<void> _pickFile() async {
    final text = await widget.pick();
    if (text != null && mounted) setState(() => _importText.text = text);
  }

  Future<void> _import() async {
    setState(() => _importError = null);
    try {
      await _model.importProgram(_importText.text);
    } on FormatException {
      if (mounted) setState(() => _importError = 'settings.import_failed');
      return;
    }
    // The imported program is the current one now: the editor opens on it.
    if (mounted) await _load();
  }

  /// Leaves the editor; with unsaved changes it asks first.
  void _leave() {
    final typed = _typed;
    if (_changed || typed != null) {
      FocusManager.instance.primaryFocus?.unfocus();
      setState(() => _asking = true);
    } else {
      Navigator.of(context).pop();
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final s = _model.strings;
      final insets = MediaQuery.paddingOf(context).bottom + MediaQuery.viewInsetsOf(context).bottom;
      return PopScope(
        canPop: false,
        onPopInvokedWithResult: (didPop, _) {
          if (didPop) return;
          if (_asking) {
            setState(() => _asking = false);
          } else {
            _leave();
          }
        },
        child: ColoredBox(
          color: Palette.bg,
          child: Stack(
            children: [
              Column(
                children: [
                  ScreenHead(title: s.t('program.editor'), backLabel: s.t('nav.close'), plain: true, onBack: _leave),
                  Expanded(
                    child: SingleChildScrollView(
                      padding: EdgeInsets.fromLTRB(16, 16, 16, 40 + insets),
                      child: Center(
                        child: ConstrainedBox(
                          constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                          child: _program == null || _texts == null
                              ? const SizedBox(width: double.infinity)
                              : Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: _page(s)),
                        ),
                      ),
                    ),
                  ),
                ],
              ),
              if (_asking)
                _DiscardQuestion(
                  text: s.t('editor.discard'),
                  stay: s.t('settings.cancel'),
                  leave: s.t('workout.quit'),
                  onStay: () => setState(() => _asking = false),
                  onLeave: () => Navigator.of(context).pop(),
                ),
            ],
          ),
        ),
      );
    },
  );

  String _name(String id) {
    final name = _texts![id]?.name ?? '';
    return name.isEmpty ? id : name;
  }

  /// Every exercise by the part of the workout it is made for.
  List<SelectOption<String>> _exerciseOptions(Strings s) => [
    for (final slot in const [Slot.warmup, Slot.main, Slot.cooldown]) ...[
      SelectOption.heading(s.upper(s.t('workout.$slot'))),
      for (final def in _model.content.library.values)
        if (def.slot == slot) SelectOption(def.id, _name(def.id)),
    ],
  ];

  List<Widget> _page(Strings s) {
    final m = _model;
    final options = _exerciseOptions(s);
    final shared = _scope.isNotEmpty;
    return [
      Padding(
        padding: const EdgeInsets.only(bottom: 10),
        child: Text(m.programTitle, style: ts(14, color: Palette.muted)),
      ),
      SelectField<String>(
        look: SelectLook.day,
        name: s.t('home.day'),
        label: switch (_scope) {
          EditorList.warmup => s.t('settings.warmup_series'),
          EditorList.cooldown => s.t('settings.cooldown_series'),
          _ => s.tf('fmt.day', [_day]),
        },
        selected: shared ? _scope : '$_day',
        options: [
          for (var d = 1; d <= _program!.days.length; d++) SelectOption('$d', s.tf('fmt.day', [d])),
          SelectOption(EditorList.warmup, s.t('settings.warmup_series')),
          SelectOption(EditorList.cooldown, s.t('settings.cooldown_series')),
        ],
        onPick: (v) => int.tryParse(v) == null ? _view(scope: v) : _view(day: int.parse(v)),
      ),
      if (shared) ...[
        Padding(
          padding: const EdgeInsets.only(top: 17, bottom: 13),
          child: Text(s.t('editor.shared'), style: ts(13, color: Palette.muted)),
        ),
        _phase(s, _scope, options),
      ] else ...[
        const SizedBox(height: 16),
        _phase(s, EditorList.dayWarmup, options),
        const SizedBox(height: 12),
        _phase(s, EditorList.dayMain, options),
        const SizedBox(height: 12),
        _phase(s, EditorList.dayCooldown, options),
      ],
      _files(s),
      Padding(
        padding: const EdgeInsets.only(top: 16, bottom: 8),
        child: Wrap(
          spacing: 8,
          runSpacing: 8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            AppButton(label: s.t('settings.save_version'), colors: accentColors, onTap: _save),
            if (_changed) AppButton(label: s.t('settings.cancel'), onTap: _leave),
            if (_status != null) Semantics(liveRegion: true, child: Text(s.t(_status!), style: ts(16))),
          ],
        ),
      ),
    ];
  }

  /// One part of the workout: its exercises, each with its tools when
  /// open, and the field that adds another.
  Widget _phase(Strings s, String list, List<SelectOption<String>> options) {
    final m = _model;
    final slot = EditorList.slot(list);
    final items = _items(list);
    final fixed = _program!.fixedDifficulty;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
      decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(12)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.only(bottom: 6),
            child: Text(
              slot == Slot.main ? '${s.t('workout.$slot')} · ${s.tn('fmt.rounds', m.rounds)}' : s.t('workout.$slot'),
              style: ts(
                15,
                weight: FontWeight.w700,
                color: switch (slot) {
                  Slot.warmup => const Color(0xFF38BDF8),
                  Slot.main => Palette.accent,
                  _ => const Color(0xFF34D399),
                },
              ),
            ),
          ),
          for (final (i, it) in items.indexed) ...[
            if (i > 0) const SizedBox(height: 1, child: ColoredBox(color: Palette.line)),
            ..._row(s, list, i, it, items.length, slot, fixed, options),
          ],
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: SelectField<String>(
              name: s.t('settings.add_exercise'),
              label: '＋ ${s.t('settings.add_exercise')}',
              options: options,
              onPick: (id) => _add(list, id),
            ),
          ),
        ],
      ),
    );
  }

  List<Widget> _row(
    Strings s,
    String list,
    int i,
    ProgramItem it,
    int count,
    String slot,
    bool fixed,
    List<SelectOption<String>> options,
  ) {
    final m = _model;
    final open = _open == _key(list, i);
    // The library decides how a built-in exercise is measured; the level
    // scales the main part.
    final def = m.content.library[it.id];
    final unit = def?.unit ?? it.unit;
    final perSide = def?.perSide ?? it.perSide;
    final shown = slot == Slot.main && !fixed ? scaleValue(unit, it.value, m.level) : it.value;
    return [
      _ExerciseRow(
        name: _name(it.id),
        dose: doseLabel(s, unit, shown, perSide),
        open: open,
        onTap: () => _toggle(list, i),
      ),
      if (open)
        Container(
          margin: const EdgeInsets.only(bottom: 10),
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(color: Palette.bg, borderRadius: BorderRadius.circular(10)),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(s.t('today.replace'), style: ts(14, color: Palette.muted)),
              const SizedBox(height: 23),
              SelectField<String>(
                name: s.t('today.replace'),
                label: _name(it.id),
                selected: it.id,
                options: options,
                onPick: (id) => _replace(list, i, id),
              ),
              const SizedBox(height: 12),
              Text(
                '${s.t(shown != it.value ? 'editor.base_dose' : 'library.amount')} · ${_unitWord(s, unit, perSide)}',
                style: ts(14, color: Palette.muted),
              ),
              const SizedBox(height: 5),
              SizedBox(
                width: 144,
                child: AppTextField(
                  key: ValueKey('dose-$_doseField'),
                  initial: '${it.value}',
                  digits: true,
                  maxLength: 4,
                  label: s.t('library.amount'),
                  onCommit: (_) {},
                  onChanged: (text) => _typed = text == '${it.value}' ? null : text,
                  onLeave: () {
                    if (mounted && _typed != null) setState(_flush);
                  },
                ),
              ),
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  _tool(s.t('settings.move_up'), icon: 'up', enabled: i > 0, onTap: () => _move(list, i, -1)),
                  _tool(
                    s.t('settings.move_down'),
                    icon: 'down',
                    enabled: i + 1 < count,
                    onTap: () => _move(list, i, 1),
                  ),
                  _tool(
                    s.t('settings.remove'),
                    color: Palette.danger,
                    enabled: count > 1,
                    onTap: () => _remove(list, i),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              _Summary(
                label: s.t('settings.view'),
                open: _described,
                onTap: () => setState(() => _described = !_described),
              ),
              if (_described)
                _Description(strings: s, name: _name(it.id), text: _texts![it.id] ?? const ExerciseText()),
            ],
          ),
        ),
    ];
  }

  static Widget _tool(String label, {String? icon, Color? color, required bool enabled, required VoidCallback onTap}) =>
      AppButton(
        label: label,
        icon: icon,
        iconSize: 14,
        gap: 4,
        size: 14,
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
        minHeight: 44,
        color: color,
        enabled: enabled,
        faded: .45,
        onTap: onTap,
      );

  /// The word for what a dose is counted in, next to its field.
  static String _unitWord(Strings s, String unit, bool perSide) {
    final word = s.t(switch (unit) {
      Unit.seconds => 'workout.sec',
      Unit.breaths => 'workout.breaths',
      _ => 'workout.x_reps',
    });
    return perSide ? '$word /${s.t('workout.side')}' : word;
  }

  /// Under the lists: the draft as a file, and a program from a file or
  /// from pasted text in its place. Importing is offered only while nothing
  /// is unsaved.
  Widget _files(Strings s) {
    final download = AppButton(
      key: _downloadKey,
      label: s.t('settings.download'),
      size: 14,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
      minHeight: 44,
      onTap: _download,
    );
    final summary = _Summary(
      label: s.t('settings.import'),
      open: _importing,
      onTap: () => setState(() {
        _importing = !_importing;
        _importError = null;
      }),
    );
    return Container(
      margin: const EdgeInsets.only(top: 16),
      padding: const EdgeInsets.only(top: 8),
      decoration: const BoxDecoration(
        border: Border(top: BorderSide(color: Palette.line)),
      ),
      child: _changed
          ? Align(alignment: AlignmentDirectional.centerStart, child: download)
          : !_importing
          ? Wrap(
              spacing: 8,
              runSpacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [download, summary],
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Align(alignment: AlignmentDirectional.centerStart, child: download),
                const SizedBox(height: 8),
                summary,
                Padding(
                  padding: const EdgeInsets.only(top: 8, bottom: 4),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      _PasteField(
                        controller: _importText,
                        focus: _importFocus,
                        placeholder: s.t('settings.paste_program'),
                      ),
                      Padding(
                        // The field stands on a line of text, which leaves
                        // room under it for the letters' tails.
                        padding: const EdgeInsets.only(top: 17, bottom: 13),
                        child: Row(
                          children: [
                            // A long label gives way to the button, as the
                            // site's file field does.
                            Expanded(
                              child: Align(
                                alignment: AlignmentDirectional.centerStart,
                                child: _FileButton(label: s.t('settings.choose_file'), onTap: _pickFile),
                              ),
                            ),
                            const SizedBox(width: 10),
                            AppButton(
                              label: s.t('settings.import'),
                              colors: accentColors,
                              size: 14,
                              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
                              minHeight: 44,
                              onTap: _import,
                            ),
                          ],
                        ),
                      ),
                      if (_importError != null)
                        Semantics(
                          liveRegion: true,
                          child: Text(s.t(_importError!), style: ts(14, color: Palette.danger)),
                        ),
                    ],
                  ),
                ),
              ],
            ),
    );
  }
}

/// A row of a part: the exercise, its dose and the pencil that opens its
/// tools.
class _ExerciseRow extends StatelessWidget {
  const _ExerciseRow({required this.name, required this.dose, required this.open, required this.onTap});

  final String name;
  final String dose;
  final bool open;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    // The row is a button, and a button's text has the browser's own line
    // height, not the list's.
    final text = ts(16);
    return Pressable(
      onTap: onTap,
      child: Semantics(
        expanded: open,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 44),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 9),
            child: LayoutBuilder(
              builder: (context, box) => Row(
                children: [
                  Expanded(child: Text(name, style: text)),
                  const SizedBox(width: 10),
                  // The dose takes what it needs, up to 38% of the row.
                  ConstrainedBox(
                    constraints: BoxConstraints(maxWidth: box.maxWidth * .38),
                    child: Text(
                      dose,
                      textAlign: TextAlign.end,
                      style: text.copyWith(color: Palette.muted, fontFeatures: const [FontFeature.tabularFigures()]),
                    ),
                  ),
                  const SizedBox(width: 10),
                  AppIcon('edit', size: 16, color: open ? Palette.accent : Palette.muted),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// The line that unfolds what stands under it, with the browser's triangle.
class _Summary extends StatelessWidget {
  const _Summary({required this.label, required this.open, required this.onTap});

  final String label;
  final bool open;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Semantics(
      expanded: open,
      child: SizedBox(
        height: 44,
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            // The browser's triangle: ten pixels, a little narrower and
            // closer to the text when it points down.
            SizedBox(
              width: open ? 16 + 1 / 3 : 17,
              height: 10,
              child: Transform.translate(
                offset: const Offset(0, 1 / 3),
                child: CustomPaint(painter: _Triangle(open, Directionality.of(context))),
              ),
            ),
            Text(label, style: ts(16)),
          ],
        ),
      ),
    ),
  );
}

class _Triangle extends CustomPainter {
  const _Triangle(this.open, this.direction);

  final bool open;
  final TextDirection direction;

  @override
  void paint(Canvas canvas, Size size) {
    const side = 10.0;
    final rtl = direction == TextDirection.rtl;
    final path = Path();
    if (open) {
      const width = 29 / 3;
      final left = rtl ? size.width - 7 / 6 - width : 7 / 6;
      path
        ..moveTo(left, 0)
        ..lineTo(left + width, 0)
        ..lineTo(left + width / 2, side);
    } else if (rtl) {
      final right = size.width - 4 / 3;
      path
        ..moveTo(right, 0)
        ..lineTo(right, side)
        ..lineTo(right - side, side / 2);
    } else {
      path
        ..moveTo(4 / 3, 0)
        ..lineTo(4 / 3, side)
        ..lineTo(4 / 3 + side, side / 2);
    }
    canvas.drawPath(path..close(), Paint()..color = Palette.fg);
  }

  @override
  bool shouldRepaint(_Triangle old) => old.open != open || old.direction != direction;
}

/// What an exercise is and how it is done (the site's `exDetail`).
class _Description extends StatelessWidget {
  const _Description({required this.strings, required this.name, required this.text});

  final Strings strings;
  final String name;
  final ExerciseText text;

  @override
  Widget build(BuildContext context) {
    final s = strings;
    Widget section(String title, List<Widget> lines) => Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.only(bottom: 4),
            child: Text(
              s.upper(s.t(title)),
              style: ts(12, weight: FontWeight.w700, spacing: .4, color: Palette.accent),
            ),
          ),
          for (final (i, line) in lines.indexed)
            Padding(
              padding: EdgeInsets.only(top: i == 0 ? 0 : 2),
              child: line,
            ),
        ],
      ),
    );
    Widget line(String text) => ExactLines(size: 14, height: 1.35, child: Text(text, style: ts(14, height: 1.35)));
    Widget dotted(String text) => Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 18,
          // The ring of a list sits in the middle of the first line.
          child: Padding(
            padding: const EdgeInsetsDirectional.only(start: 4 / 3, top: (18.9 - 5.5) / 2 + .5),
            child: Align(
              alignment: AlignmentDirectional.topStart,
              child: Container(
                width: 5.5,
                height: 5.5,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  border: Border.all(color: Palette.fg),
                ),
              ),
            ),
          ),
        ),
        Expanded(child: line(text)),
      ],
    );
    Widget para(String text) => ExactLines(size: 14, height: 1.4, child: Text(text, style: ts(14, height: 1.4)));
    final lists = text.howTo.isNotEmpty || text.correct.isNotEmpty || text.wrong.isNotEmpty;
    final endsWithList = lists && text.breathing.isEmpty && text.safety.isEmpty;
    return Padding(
      padding: EdgeInsets.only(top: 6, bottom: endsWithList ? 14 : 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.only(bottom: 4),
            child: Text(name, style: ts(16, weight: FontWeight.w700)),
          ),
          if (text.desc.isNotEmpty)
            ExactLines(
              size: 14,
              height: 1.4,
              child: Text(text.desc, style: ts(14, height: 1.4, color: Palette.muted)),
            ),
          if (text.howTo.isNotEmpty) section('info.how', [for (final x in text.howTo) line(x)]),
          if (text.correct.isNotEmpty) section('info.correct', [for (final x in text.correct) dotted(x)]),
          if (text.wrong.isNotEmpty) section('info.wrong', [for (final x in text.wrong) dotted(x)]),
          if (text.breathing.isNotEmpty) section('info.breathing', [para(text.breathing)]),
          if (text.safety.isNotEmpty) section('info.warning', [para(text.safety)]),
        ],
      ),
    );
  }
}

/// The field a program's JSON is pasted into.
class _PasteField extends StatelessWidget {
  const _PasteField({required this.controller, required this.focus, required this.placeholder});

  final TextEditingController controller;
  final FocusNode focus;
  final String placeholder;

  static const _style = TextStyle(
    fontFamily: 'Menlo',
    fontSize: 13,
    height: 50 / 39,
    color: Palette.fg,
    decoration: TextDecoration.none,
  );

  @override
  Widget build(BuildContext context) => Semantics(
    label: placeholder,
    textField: true,
    child: GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: focus.requestFocus,
      child: Container(
        height: 73,
        padding: const EdgeInsets.all(10),
        decoration: BoxDecoration(
          color: Palette.bg,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: focus.hasFocus ? Palette.accent : Palette.line),
        ),
        child: Stack(
          children: [
            ListenableBuilder(
              listenable: controller,
              builder: (context, _) => controller.text.isEmpty
                  ? Text(placeholder, maxLines: 3, style: _style.copyWith(color: Palette.muted))
                  : const SizedBox.shrink(),
            ),
            EditableText(
              controller: controller,
              focusNode: focus,
              style: _style,
              cursorColor: Palette.accent,
              backgroundCursorColor: Palette.muted,
              selectionColor: Palette.accent.withValues(alpha: .35),
              keyboardAppearance: Brightness.dark,
              keyboardType: TextInputType.multiline,
              maxLines: null,
              expands: true,
              autocorrect: false,
              enableSuggestions: false,
              smartDashesType: SmartDashesType.disabled,
              smartQuotesType: SmartQuotesType.disabled,
              onTapOutside: (_) => focus.unfocus(),
              selectionControls: null,
              contextMenuBuilder: (context, state) =>
                  _PasteMenu(anchor: state.contextMenuAnchors.primaryAnchor, state: state),
            ),
          ],
        ),
      ),
    ),
  );
}

/// The one thing the paste field's menu does.
class _PasteMenu extends StatelessWidget {
  const _PasteMenu({required this.anchor, required this.state});

  final Offset anchor;
  final EditableTextState state;

  @override
  Widget build(BuildContext context) {
    final label = WidgetsLocalizations.of(context).pasteButtonLabel;
    return Stack(
      children: [
        Positioned(
          left: (anchor.dx - 50).clamp(8.0, MediaQuery.sizeOf(context).width - 108),
          top: (anchor.dy - 48).clamp(MediaQuery.paddingOf(context).top + 8, double.infinity),
          child: Pressable(
            onTap: () => state.pasteText(SelectionChangedCause.toolbar),
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
              decoration: BoxDecoration(
                color: Palette.card2,
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: Palette.line),
              ),
              child: Text(label, style: ts(14, weight: FontWeight.w600)),
            ),
          ),
        ),
      ],
    );
  }
}

/// The button that opens the system's file list.
class _FileButton extends StatelessWidget {
  const _FileButton({required this.label, required this.onTap});

  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: DecoratedBox(
      decoration: const ShapeDecoration(
        color: Palette.card2,
        shape: StadiumBorder(side: BorderSide(color: Palette.line)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 15, vertical: 9),
        child: Text(
          label,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: ts(13, weight: FontWeight.w600),
        ),
      ),
    ),
  );
}

/// The question asked before unsaved changes are lost, over a dimmed page.
class _DiscardQuestion extends StatelessWidget {
  const _DiscardQuestion({
    required this.text,
    required this.stay,
    required this.leave,
    required this.onStay,
    required this.onLeave,
  });

  final String text;
  final String stay;
  final String leave;
  final VoidCallback onStay;
  final VoidCallback onLeave;

  @override
  Widget build(BuildContext context) => Positioned.fill(
    child: GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: () {},
      child: ColoredBox(
        color: const Color(0xA6000000),
        child: Center(
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: Semantics(
              scopesRoute: true,
              explicitChildNodes: true,
              child: Container(
                width: 352,
                padding: const EdgeInsets.all(20),
                decoration: BoxDecoration(
                  color: Palette.card,
                  borderRadius: BorderRadius.circular(14),
                  border: Border.all(color: Palette.line),
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Padding(
                      padding: const EdgeInsets.only(bottom: 16),
                      child: Text(text, style: ts(18, weight: FontWeight.w600)),
                    ),
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: [
                        AppButton(label: stay, colors: accentColors, onTap: onStay),
                        AppButton(label: leave, onTap: onLeave),
                      ],
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
}
