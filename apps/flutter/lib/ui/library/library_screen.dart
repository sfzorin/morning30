/// The exercise library (the site's /library): every exercise by section,
/// with a search and filters. An exercise opens its card; the plus adds it
/// to a part of the current program on the days chosen.
library;

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/edit.dart';
import '../../content/models.dart';
import '../../i18n/strings.dart';
import '../exercise/exercise_card.dart';
import '../exercise/where_picker.dart';
import '../icons.dart';
import '../programs/programs_screen.dart' show doseLabel;
import '../theme.dart';
import '../widgets.dart';

class LibraryScreen extends StatefulWidget {
  const LibraryScreen({super.key, required this.model});

  final AppModel model;

  static Future<void> open(BuildContext context, AppModel model) =>
      Navigator.of(context).push(PageRouteBuilder<void>(pageBuilder: (context, _, _) => LibraryScreen(model: model)));

  @override
  State<LibraryScreen> createState() => _LibraryScreenState();
}

class _LibraryScreenState extends State<LibraryScreen> {
  AppModel get _model => widget.model;

  /// The names and cards of the exercises in the language on screen.
  Map<String, ExerciseText>? _texts;
  String _textsLang = '';

  // What the list is narrowed to.
  String _query = '';
  String _group = '';
  bool _noJumps = false;

  /// The exercise whose card is shown, and the one being added; the form
  /// opened from a card goes back to that card.
  String? _card;
  String? _add;

  // The form: where the exercise goes and how much of it.
  String _part = Slot.main;
  Where _where = const Where();
  int _value = 0;

  /// The key of the message about an exercise that was not added.
  String? _error;

  /// The name of the exercise just added.
  String? _done;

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

  /// Narrows the list; a message about the last exercise added goes away.
  void _filter({String? query, String? group, bool? noJumps}) => setState(() {
    _query = query ?? _query;
    _group = group ?? _group;
    _noJumps = noJumps ?? _noJumps;
    _done = null;
  });

  /// The list, or the card the form was opened from; filters stay.
  void _close({bool card = false}) => setState(() {
    if (!card) _card = null;
    _add = null;
    _error = null;
    _done = null;
  });

  void _startAdd(String id) {
    final def = _model.content.library[id];
    if (def == null) return;
    setState(() {
      _add = id;
      _part = const {Slot.warmup, Slot.main, Slot.cooldown}.contains(def.slot) ? def.slot : Slot.main;
      _where = const Where();
      _value = defaultValue(def.unit);
      _error = null;
      _done = null;
    });
  }

  Future<void> _addIt(String name) async {
    try {
      await _model.addExercise(_add!, _part, _where.days(_model.currentDay), _value);
      if (mounted) {
        setState(() {
          _card = _add = _error = null;
          _done = name;
        });
      }
    } on EditFailure catch (e) {
      if (mounted) {
        setState(() => _error = e.error == EditError.noDays ? 'library.no_days' : 'today.edit_failed');
      }
    }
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
      final add = _add;
      final nested = card != null || add != null;
      void back() => add != null ? _close(card: true) : _close();
      final insets = MediaQuery.paddingOf(context).bottom + MediaQuery.viewInsetsOf(context).bottom;
      final side = math.max(16.0, (MediaQuery.sizeOf(context).width - maxContentWidth) / 2 + 16);
      final padding = EdgeInsets.fromLTRB(side, 8, side, 32 + insets);
      return PopScope(
        // The system's "back" closes a card or the form as their button does.
        canPop: !nested,
        onPopInvokedWithResult: (didPop, _) {
          if (!didPop) back();
        },
        child: ColoredBox(
          color: Palette.bg,
          child: Column(
            children: [
              ScreenHead(
                title: add != null
                    ? name(add)
                    : card != null
                    ? name(card)
                    : s.t('library.title'),
                sheet: add != null,
                backLabel: card != null && add == null ? s.t('nav.close') : s.t('workout.prev'),
                onBack: nested ? back : () => Navigator.of(context).maybePop(),
              ),
              Expanded(
                child: texts == null
                    ? const SizedBox() // being read from the phone: a frame or two
                    : add != null
                    ? SingleChildScrollView(
                        key: const ValueKey('add'),
                        padding: padding,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: _form(s, m.content.library[add]!, name(add)),
                        ),
                      )
                    : card != null
                    ? SingleChildScrollView(
                        key: ValueKey('card $card'),
                        padding: padding,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            ExerciseCard(
                              strings: s,
                              def: m.content.library[card],
                              text: texts[card] ?? const ExerciseText(),
                              figure: _figure,
                              onFigure: (figure) => setState(() => _figure = figure),
                            ),
                            // The card's last list already keeps the button's distance.
                            AppButton(
                              label: s.t('library.add_to_program'),
                              icon: 'plus',
                              gap: 0,
                              colors: accentColors,
                              onTap: () => _startAdd(card),
                            ),
                          ],
                        ),
                      )
                    : _list(s, texts, name, padding),
              ),
            ],
          ),
        ),
      );
    },
  );

  // ---- the list -----------------------------------------------------------------

  Widget _list(Strings s, Map<String, ExerciseText> texts, String Function(String id) name, EdgeInsets padding) {
    final m = _model;
    final content = m.content;
    final found = content.libraryList(texts, group: _group, query: _query, noJumps: _noJumps);
    // A row is a section's heading or an exercise.
    final rows = <Object>[];
    var group = '';
    for (final e in found) {
      if (_group.isEmpty && e.group != group) {
        group = e.group;
        rows.add(group);
      }
      rows.add(e);
    }
    final figure = m.figure;
    final done = _done;
    return ListView.builder(
      key: const ValueKey('list'),
      padding: padding,
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      itemCount: rows.length + 1,
      itemBuilder: (context, i) {
        if (i == 0) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (done != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Semantics(
                    liveRegion: true,
                    child: Text(s.tf('library.added', [done, m.programTitle]), style: ts(14, color: Palette.ok)),
                  ),
                ),
              Padding(
                padding: const EdgeInsets.only(top: 4, bottom: 10),
                child: AppTextField(
                  initial: _query,
                  label: s.t('library.search'),
                  placeholder: s.t('library.search'),
                  search: true,
                  onChanged: (text) => _filter(query: text),
                  onCommit: (_) {},
                ),
              ),
              Padding(
                padding: const EdgeInsets.only(top: 6, bottom: 8),
                child: Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    AppChip(
                      label: s.t('programs.all'),
                      on: _group.isEmpty,
                      onTap: () => _filter(group: ''),
                    ),
                    for (final g in content.libraryGroups)
                      if (content.library.values.any((e) => e.group == g))
                        AppChip(
                          label: s.t('grp.$g'),
                          on: _group == g,
                          onTap: () => _filter(group: g),
                        ),
                  ],
                ),
              ),
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: AppToggle(
                    label: s.t('filter.nojumps'),
                    on: _noJumps,
                    onTap: () => _filter(noJumps: !_noJumps),
                  ),
                ),
              ),
              if (found.isEmpty) Text(s.t('library.nothing'), style: ts(14, color: Palette.muted)),
            ],
          );
        }
        final row = rows[i - 1];
        if (row is String) {
          // Rows stand 6 apart, and a heading keeps its own space as well.
          return Padding(
            padding: EdgeInsets.only(top: i == 1 ? 0 : 6, bottom: 6),
            child: GroupTitle(s.upper(s.t('grp.$row'))),
          );
        }
        final e = row as ExerciseDef;
        return Padding(
          padding: EdgeInsets.only(top: i == 1 || rows[i - 2] is String ? 0 : 6),
          child: _LibraryRow(
            name: name(e.id),
            art: e.art[figure],
            addLabel: s.t('library.add_to_program'),
            onOpen: () => setState(() {
              _card = e.id;
              _figure = m.figure;
              _done = null;
            }),
            onAdd: () => _startAdd(e.id),
          ),
        );
      },
    );
  }

  // ---- adding an exercise -----------------------------------------------------------

  List<Widget> _form(Strings s, ExerciseDef def, String name) {
    const parts = [(Slot.warmup, 'workout.warmup'), (Slot.main, 'workout.main'), (Slot.cooldown, 'workout.cooldown')];
    final step = def.unit == Unit.seconds ? 5 : 1;
    final error = _error;
    void change(VoidCallback what) => setState(() {
      what();
      _error = null;
    });
    return [
      Text(s.tf('library.into', [_model.programTitle]), style: ts(14, color: Palette.muted)),
      GroupTitle(s.upper(s.t('library.part'))),
      SegRow(
        children: [
          for (final (part, key) in parts)
            Seg(label: s.t(key), on: _part == part, padding: 9, onTap: () => change(() => _part = part)),
        ],
      ),
      GroupTitle(s.upper(s.t('library.days'))),
      WherePicker(strings: s, where: _where, onChanged: (where) => change(() => _where = where)),
      GroupTitle(s.upper(s.t('library.amount'))),
      Container(
        padding: const EdgeInsets.all(6),
        decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(12)),
        child: Row(
          children: [
            RoundButton(
              icon: _stepIcon('minus'),
              size: 40,
              label: '−',
              onTap: () => change(() {
                if (_value - step >= 1) _value -= step;
              }),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Text(
                doseLabel(s, def.unit, _value, def.perSide),
                textAlign: TextAlign.center,
                style: ts(15, weight: FontWeight.w700),
              ),
            ),
            const SizedBox(width: 12),
            RoundButton(icon: _stepIcon('plus'), size: 40, label: '+', onTap: () => change(() => _value += step)),
          ],
        ),
      ),
      if (error != null)
        Semantics(
          liveRegion: true,
          child: Text(s.t(error), style: ts(14, color: Palette.danger)),
        ),
      Padding(
        padding: const EdgeInsets.only(top: 16, bottom: 6),
        child: Row(
          children: [
            Expanded(
              child: AppButton(label: s.t('library.add'), colors: accentColors, onTap: () => _addIt(name)),
            ),
            const SizedBox(width: 10),
            AppButton(label: s.t('settings.cancel'), onTap: () => _close(card: true)),
          ],
        ),
      ),
    ];
  }
}

/// The sign on a button of the amount; the site holds it as a letter, a
/// little under the middle.
Widget _stepIcon(String name) => Transform.translate(
  offset: const Offset(0, 5 / 3),
  child: AppIcon(name, size: 20, color: Palette.accent),
);

/// An exercise of the library: a tap on it opens its card, the plus adds it
/// to the program.
class _LibraryRow extends StatelessWidget {
  const _LibraryRow({
    required this.name,
    required this.art,
    required this.addLabel,
    required this.onOpen,
    required this.onAdd,
  });

  final String name;
  final ArtFile? art;
  final String addLabel;
  final VoidCallback onOpen;
  final VoidCallback onAdd;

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
        Expanded(
          child: Pressable(
            onTap: onOpen,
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
                        : Image.asset(
                            '$artFolder${art!.still}',
                            fit: BoxFit.contain,
                            // The list is long: keep each picture as small as it is shown.
                            cacheWidth: 132,
                            excludeFromSemantics: true,
                          ),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(name, style: ts(15, weight: FontWeight.w600)),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(width: 12),
        Pressable(
          onTap: onAdd,
          label: addLabel,
          child: Container(
            width: 34,
            height: 34,
            alignment: Alignment.center,
            decoration: const BoxDecoration(color: Palette.bg, shape: BoxShape.circle),
            // The site's button holds its icon as a letter, a little under the middle.
            child: Transform.translate(
              offset: const Offset(0, 5 / 3),
              child: const AppIcon('plus', size: 20, color: Palette.accent),
            ),
          ),
        ),
      ],
    ),
  );
}
