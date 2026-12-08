/// Everything that belongs to the current program: its name, difficulty,
/// rounds and pauses, and the ways into its exercises. It mirrors the site's
/// program page (the "program" mode of segments/pages/settings.gox).
library;

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/models.dart';
import '../../content/workout.dart';
import '../editor/editor_screen.dart';
import '../home/home_screen.dart' show levelLabel;
import '../icons.dart';
import '../library/library_screen.dart';
import '../programs/programs_screen.dart';
import '../theme.dart';
import '../today/today_screen.dart';
import '../widgets.dart';
import '../workout/workout_screen.dart' show WorkoutDevices;
import 'program_file.dart';

class ProgramScreen extends StatefulWidget {
  const ProgramScreen({
    super.key,
    required this.model,
    this.share = shareProgramFile,
    this.devices = const WorkoutDevices(),
  });

  final AppModel model;
  final ProgramFileShare share;

  /// The voice, sound and screen lock of a workout started from the day's list.
  final WorkoutDevices devices;

  static Future<void> open(BuildContext context, AppModel model, {WorkoutDevices devices = const WorkoutDevices()}) =>
      Navigator.of(context).push(
        PageRouteBuilder<void>(
          pageBuilder: (context, _, _) => ProgramScreen(model: model, devices: devices),
        ),
      );

  @override
  State<ProgramScreen> createState() => _ProgramScreenState();
}

class _ProgramScreenState extends State<ProgramScreen> {
  bool _rename = false;
  final _downloadRow = GlobalKey();

  AppModel get _model => widget.model;

  Future<void> _download() async {
    final box = _downloadRow.currentContext?.findRenderObject() as RenderBox?;
    final origin = box == null ? Rect.zero : box.localToGlobal(Offset.zero) & box.size;
    await widget.share(await _model.programFile(), origin);
  }

  /// Switches to another of the user's programs and goes home to its day.
  Future<void> _switchTo(int id) async {
    await _model.selectById(id);
    if (mounted) await Navigator.of(context).maybePop();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final m = _model;
      final s = m.strings;
      final rests = m.rests;
      String seconds(int v) => s.tf('fmt.sec', [v]);
      final insets = MediaQuery.paddingOf(context).bottom + MediaQuery.viewInsetsOf(context).bottom;
      return ColoredBox(
        color: Palette.bg,
        child: Column(
          children: [
            _Head(
              title: m.programTitle,
              backLabel: s.t('nav.home'),
              renameLabel: s.t('programs.rename'),
              renaming: _rename,
              onBack: () => Navigator.of(context).maybePop(),
              onRename: () => setState(() => _rename = true),
              onName: m.renameProgram,
              onLeave: () => setState(() => _rename = false),
            ),
            Expanded(
              child: SingleChildScrollView(
                padding: EdgeInsets.fromLTRB(16, 16, 16, 40 + insets),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(bottom: 10),
                          child: Text(
                            s.tf('program.day_of', [m.currentDay, totalDays, m.cycle]),
                            style: ts(14, color: Palette.muted),
                          ),
                        ),
                        _GroupTitle(s.upper(s.t('settings.group_training'))),
                        _Card(
                          children: [
                            // A program with prescribed doses is not scaled.
                            if (!m.program.fixedDifficulty)
                              _SliderRow(
                                label: s.t('settings.difficulty'),
                                value: m.level,
                                min: levelMin,
                                max: levelMax,
                                text: (v) => levelLabel(s, v),
                                onChanged: m.setLevel,
                              ),
                            _SliderRow(
                              label: s.t('settings.rounds'),
                              value: m.rounds,
                              min: roundsMin,
                              max: roundsMax,
                              text: (v) => '$v',
                              onChanged: m.setRounds,
                            ),
                            _SliderRow(
                              label: s.t('settings.rest_warmup'),
                              value: rests.warmup,
                              min: restMin(Slot.warmup),
                              max: restMax,
                              step: 5,
                              text: seconds,
                              onChanged: (v) => m.setRest(Slot.warmup, v),
                            ),
                            _SliderRow(
                              label: s.t('settings.rest_main'),
                              value: rests.main,
                              min: restMin(Slot.main),
                              max: restMax,
                              step: 5,
                              text: seconds,
                              onChanged: (v) => m.setRest(Slot.main, v),
                            ),
                            _SliderRow(
                              label: s.t('settings.rest_cooldown'),
                              value: rests.cooldown,
                              min: restMin(Slot.cooldown),
                              max: restMax,
                              step: 5,
                              text: seconds,
                              onChanged: (v) => m.setRest(Slot.cooldown, v),
                            ),
                          ],
                        ),
                        _GroupTitle(s.upper(s.t('program.exercises'))),
                        _Card(
                          children: [
                            _LinkRow(
                              label: s.t('program.day_list'),
                              value: '${m.workout(m.currentDay).items.length}',
                              arrow: true,
                              onTap: () => TodayScreen.open(context, m, devices: widget.devices),
                            ),
                            _LinkRow(
                              label: s.t('program.editor'),
                              arrow: true,
                              onTap: () => EditorScreen.open(context, m),
                            ),
                            _LinkRow(
                              label: s.t('library.title'),
                              arrow: true,
                              onTap: () => LibraryScreen.open(context, m),
                            ),
                            _LinkRow(key: _downloadRow, label: s.t('program.download'), onTap: _download),
                          ],
                        ),
                        _MineTitle(
                          text: s.upper(s.t('program.mine')),
                          addLabel: s.t('home.add_program'),
                          onAdd: () => ProgramsScreen.open(context, m),
                        ),
                        _Card(
                          children: [
                            // A newcomer's morning workout is not among the
                            // selected ones yet, but it is theirs all the same.
                            if (!m.selected.any((p) => p.current))
                              _ProgramRow(name: m.programTitle, day: s.tf('fmt.on_day', [m.currentDay]), current: true),
                            for (final p in m.selected)
                              _ProgramRow(
                                name: p.name,
                                day: s.tf('fmt.on_day', [p.day]),
                                current: p.current,
                                onTap: p.current ? null : () => _switchTo(p.id),
                              ),
                          ],
                        ),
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

/// The top row: the way back, the program's name and the pencil that turns
/// the name into a field.
class _Head extends StatelessWidget {
  const _Head({
    required this.title,
    required this.backLabel,
    required this.renameLabel,
    required this.renaming,
    required this.onBack,
    required this.onRename,
    required this.onName,
    required this.onLeave,
  });

  final String title;
  final String backLabel;
  final String renameLabel;
  final bool renaming;
  final VoidCallback onBack;
  final VoidCallback onRename;
  final ValueChanged<String> onName;
  final VoidCallback onLeave;

  @override
  Widget build(BuildContext context) => Container(
    decoration: const BoxDecoration(
      color: Palette.bg,
      border: Border(bottom: BorderSide(color: Palette.line)),
    ),
    padding: EdgeInsets.only(top: MediaQuery.paddingOf(context).top),
    child: Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: maxContentWidth),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
          child: Row(
            children: [
              Pressable(
                onTap: onBack,
                label: backLabel,
                child: const SizedBox(
                  width: 44,
                  height: 44,
                  child: Center(child: AppIcon('back', size: 20, color: Palette.fg)),
                ),
              ),
              SizedBox(width: renaming ? 10 : 6),
              if (renaming)
                Expanded(
                  child: AppTextField(
                    initial: title,
                    maxLength: programNameMax,
                    label: renameLabel,
                    autofocus: true,
                    onCommit: onName,
                    onLeave: onLeave,
                  ),
                )
              else ...[
                Expanded(
                  child: Text(
                    title,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: ts(22, weight: FontWeight.w700),
                  ),
                ),
                Pressable(
                  onTap: onRename,
                  label: renameLabel,
                  child: const SizedBox(
                    width: 32,
                    height: 32,
                    // The icon stands on the text's baseline, a little under the middle.
                    child: Center(
                      child: Padding(
                        padding: EdgeInsets.only(top: 4 / 3),
                        child: AppIcon('edit', size: 20, color: Palette.muted),
                      ),
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    ),
  );
}

/// The heading of the user's programs, with the plus that adds one from the
/// catalog. It is always there, so the list never moves under the finger.
class _MineTitle extends StatelessWidget {
  const _MineTitle({required this.text, required this.addLabel, required this.onAdd});

  final String text;
  final String addLabel;
  final VoidCallback onAdd;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsetsDirectional.fromSTEB(4, 16, 0, 6),
    child: Row(
      children: [
        Expanded(
          child: Text(
            text,
            style: ts(12, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
          ),
        ),
        RoundButton(
          size: 36,
          label: addLabel,
          onTap: onAdd,
          icon: const AppIcon('plus', size: 18, color: Palette.accent),
        ),
      ],
    ),
  );
}

/// One of the user's programs: its name, the day it is on, and a tick on the
/// current one. A tap on another switches to it.
class _ProgramRow extends StatelessWidget {
  const _ProgramRow({required this.name, required this.day, required this.current, this.onTap});

  final String name;
  final String day;
  final bool current;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 13),
      child: Row(
        children: [
          Expanded(
            child: Text(name, style: ts(15, weight: current ? FontWeight.w700 : FontWeight.w400)),
          ),
          const SizedBox(width: 10),
          Text(day, style: ts(14, color: Palette.muted)),
          const SizedBox(width: 10),
          SizedBox(width: 18, child: current ? const AppIcon('check', size: 18, color: Palette.accent) : null),
        ],
      ),
    ),
  );
}

/// The small heading above a card; the caller passes it in upper case.
class _GroupTitle extends StatelessWidget {
  const _GroupTitle(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(4, 26, 4, 14),
    child: Text(
      text,
      style: ts(12, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
    ),
  );
}

/// A card of rows with a line between them.
class _Card extends StatelessWidget {
  const _Card({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 2),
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

/// A row that leads somewhere: its name, and what it holds with an arrow.
class _LinkRow extends StatelessWidget {
  const _LinkRow({super.key, required this.label, this.value = '', this.arrow = false, this.onTap});

  final String label;
  final String value;
  final bool arrow;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 13),
      child: Row(
        children: [
          Expanded(child: Text(label, style: ts(15))),
          if (arrow) ...[
            const SizedBox(width: 10),
            Text.rich(
              TextSpan(
                text: value.isEmpty ? null : value,
                children: const [
                  WidgetSpan(
                    alignment: PlaceholderAlignment.middle,
                    child: AppIcon('next', size: 16, color: Palette.muted),
                  ),
                ],
              ),
              style: ts(14, color: Palette.muted),
            ),
          ],
        ],
      ),
    ),
  );
}

/// A setting chosen on a slider: its name, the chosen value and the slider.
/// The value follows the finger; [onChanged] is told once, when it is let go.
class _SliderRow extends StatefulWidget {
  const _SliderRow({
    required this.label,
    required this.value,
    required this.min,
    required this.max,
    required this.text,
    required this.onChanged,
    this.step = 1,
  });

  final String label;
  final int value;
  final int min;
  final int max;
  final int step;
  final String Function(int value) text;
  final ValueChanged<int> onChanged;

  @override
  State<_SliderRow> createState() => _SliderRowState();
}

class _SliderRowState extends State<_SliderRow> {
  /// The value under the finger while the slider is being moved.
  int? _moving;

  int get _steps => (widget.max - widget.min) ~/ widget.step;

  /// The value at a horizontal position of the slider, [width] wide.
  int _at(double x, double width) {
    var part = ((x - _SliderPainter.inset - _SliderPainter.thumb.width / 2) / (width - _SliderPainter.thumb.width))
        .clamp(0.0, 1.0);
    if (Directionality.of(context) == TextDirection.rtl) part = 1 - part;
    return widget.min + (part * _steps).round() * widget.step;
  }

  void _move(double x, double width) {
    final value = _at(x, width);
    if (value != (_moving ?? widget.value)) setState(() => _moving = value);
  }

  void _commit() {
    final value = _moving;
    if (value == null) return;
    setState(() => _moving = null);
    if (value != widget.value) widget.onChanged(value);
  }

  int _stepped(int by) => (widget.value + by * widget.step).clamp(widget.min, widget.max);

  void _step(int by) {
    final value = _stepped(by);
    if (value != widget.value) widget.onChanged(value);
  }

  @override
  Widget build(BuildContext context) {
    final value = _moving ?? widget.value;
    final part = (value - widget.min) / (widget.max - widget.min);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.only(top: 13),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Text(widget.label, style: ts(14, color: Palette.muted)),
              ),
              const SizedBox(width: 12),
              Text(
                widget.text(value),
                style: ts(16, weight: FontWeight.w700, color: Palette.accent),
              ),
            ],
          ),
        ),
        Semantics(
          slider: true,
          label: widget.label,
          value: widget.text(value),
          increasedValue: widget.text(_stepped(1)),
          decreasedValue: widget.text(_stepped(-1)),
          onIncrease: () => _step(1),
          onDecrease: () => _step(-1),
          child: LayoutBuilder(
            builder: (context, box) => GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTapDown: (d) => _move(d.localPosition.dx, box.maxWidth),
              onTapUp: (_) => _commit(),
              onTapCancel: _commit,
              onHorizontalDragStart: (d) => _move(d.localPosition.dx, box.maxWidth),
              onHorizontalDragUpdate: (d) => _move(d.localPosition.dx, box.maxWidth),
              onHorizontalDragEnd: (_) => _commit(),
              onHorizontalDragCancel: _commit,
              // The gap above the slider and the row's padding below it take
              // the touch too.
              child: CustomPaint(
                size: const Size(double.infinity, 41),
                painter: _SliderPainter(part: part, rtl: Directionality.of(context) == TextDirection.rtl),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

/// The slider as Safari draws one on an iPhone: a white-rimmed groove filled
/// up to a white oval thumb.
class _SliderPainter extends CustomPainter {
  const _SliderPainter({required this.part, required this.rtl});

  /// How far along the thumb is, 0..1.
  final double part;
  final bool rtl;

  /// Safari gives a slider a margin of 2 and the full width besides, so it
  /// stands 2 to the side of the row's content.
  static const inset = 2.0;
  static const thumb = Size(24, 16);
  static const _groove = 6.0;
  static const _empty = Color(0xFFE3E3E4);

  @override
  void paint(Canvas canvas, Size size) {
    const middle = 18.0; // 8 of gap, then half of the slider's 20
    final left = rtl ? -inset : inset;
    final along = rtl ? 1 - part : part;
    final x = left + thumb.width / 2 + along * (size.width - thumb.width);
    final groove = Rect.fromLTWH(left, middle - _groove / 2, size.width, _groove);
    final inner = groove.deflate(1);
    canvas.drawRRect(RRect.fromRectAndRadius(groove, const Radius.circular(_groove / 2)), Paint()..color = Palette.fg);
    canvas.save();
    canvas.clipRRect(RRect.fromRectAndRadius(inner, Radius.circular(inner.height / 2)));
    final filled = rtl
        ? Rect.fromLTRB(x, inner.top, inner.right, inner.bottom)
        : Rect.fromLTRB(inner.left, inner.top, x, inner.bottom);
    canvas.drawRect(inner, Paint()..color = _empty);
    canvas.drawRect(filled, Paint()..color = Palette.accent);
    canvas.restore();
    final oval = RRect.fromRectAndRadius(
      Rect.fromCenter(center: Offset(x, middle), width: thumb.width, height: thumb.height),
      Radius.circular(thumb.height / 2),
    );
    canvas.drawRRect(
      oval,
      Paint()
        ..color = const Color(0x40000000)
        ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 1.5),
    );
    canvas.drawRRect(oval, Paint()..color = const Color(0xFFFFFFFF));
  }

  @override
  bool shouldRepaint(_SliderPainter old) => old.part != part || old.rtl != rtl;
}
