/// The self-test and its result. The test is the site's /test page
/// (segments/pages/fitness.gox with assets/fitness-test.js): push-ups,
/// squats in one minute, a plank hold and pull-ups, each entered on the
/// spot. The result is the site's /fitness page: the index, the results,
/// the weight among the WHO zones and the program to start with.
library;

import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/fitness.dart';
import '../../content/models.dart';
import '../../i18n/strings.dart';
import '../../workout/devices.dart';
import '../../workout/session.dart' show Speaker;
import '../home/home_screen.dart' show levelLabel;
import '../icons.dart';
import '../settings/settings_screen.dart';
import '../theme.dart';
import '../widgets.dart';
import '../workout/exercise_picture.dart';
import '../workout/workout_screen.dart';

/// The colour of the test's numbers and bar, the warm-up's blue.
const _blue = Color(0xFF38BDF8);

const _headHeight = 66.0;

/// One exercise of the test.
class _Step {
  const _Step(this.exercise, this.hint, {required this.kind, required this.max});

  /// The library exercise whose name and picture are shown.
  final String exercise;
  final String hint;

  /// count | minute | hold.
  final String kind;
  final int max;
}

Route<void> _route(Widget screen) => PageRouteBuilder<void>(pageBuilder: (context, _, _) => screen);

class FitnessTestScreen extends StatefulWidget {
  const FitnessTestScreen({
    super.key,
    required this.model,
    this.devices = const WorkoutDevices(),
    this.fromSettings = true,
  });

  final AppModel model;
  final WorkoutDevices devices;

  /// Opened from settings: the result leads back there.
  final bool fromSettings;

  static Future<void> open(
    BuildContext context,
    AppModel model, {
    WorkoutDevices devices = const WorkoutDevices(),
    bool fromSettings = true,
    bool replace = false,
  }) {
    final route = _route(FitnessTestScreen(model: model, devices: devices, fromSettings: fromSettings));
    final nav = Navigator.of(context);
    return replace ? nav.pushReplacement(route) : nav.push(route);
  }

  @override
  State<FitnessTestScreen> createState() => _FitnessTestScreenState();
}

class _FitnessTestScreenState extends State<FitnessTestScreen> {
  late final List<_Step> _steps;
  final _results = [-1, -1, -1, -1];
  final _value = TextEditingController();
  final _focus = FocusNode();
  Map<String, ExerciseText> _texts = const {};
  Speaker? _speaker;
  SystemSpeaker? _systemSpeaker;
  int _index = 0;
  Timer? _ticker;
  int _startedAt = 0;
  String _clock = '';
  bool _finished = false;

  AppModel get _model => widget.model;
  Strings get _s => _model.strings;
  _Step get _step => _steps[_index];
  bool get _running => _ticker != null;

  int _now() => widget.devices.clock?.call() ?? DateTime.now().millisecondsSinceEpoch;

  @override
  void initState() {
    super.initState();
    final max = _model.content.fitness.max;
    _steps = [
      _Step('P01', 'fitness.push_hint', kind: 'count', max: max[0]),
      _Step('L10', 'fitness.squat_hint', kind: 'minute', max: max[1]),
      _Step('C01', 'fitness.plank_hint', kind: 'hold', max: max[2]),
      _Step('PU06', 'fitness.pull_hint', kind: 'count', max: max[3]),
    ];
    if (_model.voiceMode != 'off') {
      if (widget.devices.speaker != null) {
        _speaker = widget.devices.speaker!((_) {});
      } else {
        _speaker = _systemSpeaker = SystemSpeaker(
          language: _model.content.language(_model.lang).bcp47,
          onProblem: (_) {},
        );
      }
    }
    _value.addListener(() => setState(() => _results[_index] = _entered));
    _load();
  }

  Future<void> _load() async {
    final texts = await _model.content.exerciseTexts(_model.lang);
    if (!mounted) return;
    setState(() => _texts = texts);
    _open(0);
  }

  String _name(_Step step) {
    final name = _texts[step.exercise]?.name ?? '';
    return name.isEmpty ? step.exercise : name;
  }

  /// The number in the field, or -1 when there is none.
  int get _entered {
    final v = int.tryParse(_value.text);
    return v == null || v < 0 || v > _step.max ? -1 : v;
  }

  void _say(String text) {
    _speaker?.stop();
    _speaker?.say(text);
  }

  void _open(int index) {
    _stopClock();
    setState(() {
      _index = index;
      final r = _results[index];
      _value.text = r >= 0 ? '$r' : '';
      _results[index] = r;
    });
    _say('${_name(_step)}. ${_s.t(_step.hint)}');
  }

  // ---- clocks ----

  void _stopClock() {
    if (_ticker == null) return;
    _ticker!.cancel();
    _ticker = null;
    widget.devices.keepAwake(false);
  }

  int get _elapsed => math.max(0, (_now() - _startedAt) ~/ 1000);

  String _mss(int sec) => '${sec ~/ 60}:${'${sec % 60}'.padLeft(2, '0')}';

  void _stopMeasurement(int seconds) {
    _stopClock();
    setState(() {
      if (_step.kind == 'hold') _value.text = '${math.min(seconds, _step.max)}';
    });
  }

  void _tick() {
    final limit = _step.kind == 'minute' ? 60 : _step.max;
    final seconds = _elapsed;
    if (seconds >= limit) {
      _stopMeasurement(limit);
      widget.devices.beep();
      _say(_s.t('fitness.stop'));
      return;
    }
    setState(() => _clock = _mss(_step.kind == 'minute' ? limit - seconds : seconds));
  }

  void _startClock() {
    _focus.unfocus();
    _startedAt = _now();
    _say(_s.t('cue.go'));
    widget.devices.keepAwake(true);
    _ticker = Timer.periodic(const Duration(milliseconds: 200), (_) => _tick());
    _tick();
  }

  void _toggleClock() {
    if (_running) {
      _stopMeasurement(_elapsed);
    } else {
      _startClock();
    }
  }

  // ---- flow ----

  void _record(int v) {
    _results[_index] = v;
    if (_index + 1 < _steps.length) {
      _open(_index + 1);
    } else {
      _finish();
    }
  }

  void _finish() {
    if (_finished) return;
    _finished = true;
    _stopClock();
    _speaker?.stop();
    final results = FitnessResults(_results[0], _results[1], _results[2], _results[3]);
    if (!results.done) {
      Navigator.of(context).pop();
      return;
    }
    _model.recordFitnessTest(results);
    FitnessResultScreen.open(
      context,
      _model,
      devices: widget.devices,
      fromSettings: widget.fromSettings,
      replace: true,
    );
  }

  void _adjust(int by) {
    _value.text = '${(math.max(0, _entered) + by).clamp(0, _step.max)}';
  }

  void _confirm() {
    if (_running || _value.text.isEmpty) return;
    _focus.unfocus();
    _record(_entered);
  }

  @override
  void dispose() {
    _ticker?.cancel();
    if (_ticker != null) widget.devices.keepAwake(false);
    _speaker?.stop();
    _systemSpeaker?.close();
    _value.dispose();
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final pad = MediaQuery.paddingOf(context);
    final keyboard = MediaQuery.viewInsetsOf(context).bottom;
    final sides = EdgeInsets.only(left: math.max(16, pad.left), right: math.max(16, pad.right));
    return ColoredBox(
      color: Palette.bg,
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: maxContentWidth),
          child: CustomPaint(
            painter: const PlayerBackdrop(),
            child: Padding(
              padding: sides.copyWith(top: math.max(8, pad.top), bottom: math.max(pad.bottom, keyboard)),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _top(),
                  Expanded(child: _texts.isEmpty ? const SizedBox() : _stage(context)),
                  _doneRow(),
                  _controls(),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _top() => SizedBox(
    height: _headHeight,
    child: Column(
      children: [
        SizedBox(
          height: 48,
          child: Row(
            children: [
              Pressable(
                onTap: () => Navigator.of(context).maybePop(),
                label: _s.t(widget.fromSettings ? 'nav.settings' : 'nav.home'),
                child: const SizedBox(
                  width: 44,
                  height: 44,
                  child: Center(child: AppIcon('back', size: 20, color: Palette.muted)),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(_s.t('fitness.test'), style: ts(13, color: Palette.muted)),
              ),
            ],
          ),
        ),
        const SizedBox(height: 2),
        SizedBox(
          height: 8,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (var i = 0; i < _steps.length; i++) ...[
                if (i > 0) const SizedBox(width: 3),
                Expanded(
                  child: BarSegment(color: _blue, filled: i < _index ? 1 : 0, active: i == _index),
                ),
              ],
            ],
          ),
        ),
      ],
    ),
  );

  Widget _stage(BuildContext context) {
    final screen = MediaQuery.sizeOf(context);
    final step = _step;
    final figure = _model.figure;
    final art = _model.content.library[step.exercise]?.art[figure];
    final number = ts(
      48,
      weight: FontWeight.w800,
      color: _blue,
    ).copyWith(fontFeatures: const [ui.FontFeature.tabularFigures()]);
    return LayoutBuilder(
      builder: (context, box) {
        final side = [screen.width * .6, 230.0, screen.height * .34, box.maxWidth].reduce(math.min);
        final children = <Widget>[
          SizedBox(
            width: side,
            height: side,
            child: ClipRRect(
              borderRadius: BorderRadius.circular(22),
              // The test shows the still of each exercise, as the site does.
              child: ExercisePicture(art: art == null ? null : ArtFile(still: art.still), frame: 0),
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 10),
            child: Text(
              _name(step),
              textAlign: TextAlign.center,
              style: ts(23, weight: FontWeight.w800, height: 1.15),
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: Text(
              _s.t(step.hint),
              textAlign: TextAlign.center,
              style: ts(16, color: Palette.muted),
            ),
          ),
          if (_running) Semantics(liveRegion: true, child: Text(_clock, style: number)) else _count(number),
        ];
        return SingleChildScrollView(
          physics: const ClampingScrollPhysics(),
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: ConstrainedBox(
            constraints: BoxConstraints(minHeight: math.max(0, box.maxHeight - 16), minWidth: box.maxWidth),
            child: Center(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  for (final (i, child) in children.indexed) ...[if (i > 0) const SizedBox(height: 8), child],
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  /// The result with a step down and a step up on its sides.
  Widget _count(TextStyle number) {
    final value = _entered;
    final digit = TextPainter(
      // CSS `ch` is the plain zero, measured without the tabular figures.
      text: TextSpan(
        text: '0',
        style: number.copyWith(fontFeatures: const []),
      ),
      textDirection: TextDirection.ltr,
      textScaler: MediaQuery.textScalerOf(context),
    )..layout();
    final width = digit.width * 5; // `width: 5ch` with border-box sizing on the site
    digit.dispose();
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        _StepButton(icon: 'minus', label: '−', enabled: value != 0, onTap: () => _adjust(-1)),
        const SizedBox(width: 12),
        Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: width,
              padding: const EdgeInsets.symmetric(horizontal: 4),
              decoration: BoxDecoration(
                color: Palette.card2,
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: Palette.line),
              ),
              child: Stack(
                alignment: Alignment.center,
                children: [
                  if (_value.text.isEmpty)
                    ExcludeSemantics(
                      child: Text('—', style: number.copyWith(color: const Color(0xFF5B6B82))),
                    ),
                  EditableText(
                    controller: _value,
                    focusNode: _focus,
                    style: number,
                    textAlign: TextAlign.center,
                    cursorColor: Palette.accent,
                    backgroundCursorColor: Palette.muted,
                    selectionColor: Palette.accent.withValues(alpha: .35),
                    keyboardAppearance: Brightness.dark,
                    keyboardType: TextInputType.number,
                    textInputAction: TextInputAction.done,
                    inputFormatters: [
                      FilteringTextInputFormatter.digitsOnly,
                      LengthLimitingTextInputFormatter('${_step.max}'.length),
                    ],
                    onTapOutside: (_) => _focus.unfocus(),
                    onSubmitted: (_) => _confirm(),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 2),
            Text(_s.t(_step.kind == 'hold' ? 'cue.seconds' : 'cue.reps'), style: ts(14, color: Palette.muted)),
          ],
        ),
        const SizedBox(width: 12),
        _StepButton(icon: 'plus', label: '+', enabled: value != _step.max, onTap: () => _adjust(1)),
      ],
    );
  }

  Widget _doneRow() {
    const padding = EdgeInsets.symmetric(horizontal: 8, vertical: 10);
    final buttons = <Widget>[
      if (_texts.isNotEmpty && _step.kind != 'count')
        AppButton(
          label: _s.t(_running ? 'fitness.stop' : 'fitness.start_timer'),
          padding: padding,
          minHeight: 44,
          onTap: _toggleClock,
        ),
      if (!_running)
        AppButton(
          label: _s.t('workout.done'),
          colors: accentColors,
          padding: padding,
          minHeight: 44,
          enabled: _value.text.isNotEmpty,
          faded: .45,
          onTap: _confirm,
        ),
    ];
    return Row(
      children: [
        for (final (i, b) in buttons.indexed) ...[if (i > 0) const SizedBox(width: 8), Expanded(child: b)],
      ],
    );
  }

  Widget _controls() {
    const padding = EdgeInsets.symmetric(horizontal: 12, vertical: 14);
    return Padding(
      padding: const EdgeInsets.only(top: 12, bottom: 8),
      child: Row(
        children: [
          Expanded(
            child: AppButton(
              label: _s.t('workout.prev'),
              padding: padding,
              enabled: _index > 0,
              faded: .45,
              onTap: () => _open(_index - 1),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: AppButton(label: _s.t('workout.skip'), padding: padding, onTap: () => _record(-1)),
          ),
        ],
      ),
    );
  }
}

/// One step down or up, the site's `.lvl-btn` at 44 points.
class _StepButton extends StatelessWidget {
  const _StepButton({required this.icon, required this.label, required this.enabled, required this.onTap});

  final String icon;
  final String label;
  final bool enabled;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Opacity(
    opacity: enabled ? 1 : .3,
    child: Pressable(
      onTap: enabled ? onTap : null,
      shrink: enabled,
      label: label,
      child: Container(
        width: 44,
        height: 44,
        alignment: Alignment.center,
        decoration: const ShapeDecoration(
          color: Palette.card2,
          shape: CircleBorder(side: BorderSide(color: Palette.line)),
        ),
        child: AppIcon(icon, size: 20, color: Palette.fg),
      ),
    ),
  );
}

// ---- the result ---------------------------------------------------------

class FitnessResultScreen extends StatefulWidget {
  const FitnessResultScreen({
    super.key,
    required this.model,
    this.devices = const WorkoutDevices(),
    this.fromSettings = true,
  });

  final AppModel model;
  final WorkoutDevices devices;

  /// Opened from settings: the way back and the profile lead there.
  final bool fromSettings;

  static Future<void> open(
    BuildContext context,
    AppModel model, {
    WorkoutDevices devices = const WorkoutDevices(),
    bool fromSettings = true,
    bool replace = false,
  }) {
    final route = _route(FitnessResultScreen(model: model, devices: devices, fromSettings: fromSettings));
    final nav = Navigator.of(context);
    return replace ? nav.pushReplacement(route) : nav.push(route);
  }

  @override
  State<FitnessResultScreen> createState() => _FitnessResultScreenState();
}

class _FitnessResultScreenState extends State<FitnessResultScreen> {
  String _planKey = '';
  Program? _planProgram;

  AppModel get _model => widget.model;

  void _loadPlan(String key) {
    if (key == _planKey) return;
    _planKey = key;
    _planProgram = null;
    _model.content.program(key).then((p) {
      if (mounted && key == _planKey) setState(() => _planProgram = p);
    });
  }

  /// "About you" in settings: back to it when the result was opened from
  /// there, else a new settings screen.
  void _profile() {
    if (widget.fromSettings) {
      Navigator.of(context).maybePop();
    } else {
      SettingsScreen.open(context, _model, devices: widget.devices);
    }
  }

  void _retest() => FitnessTestScreen.open(
    context,
    _model,
    devices: widget.devices,
    fromSettings: widget.fromSettings,
    replace: true,
  );

  Future<void> _start() async {
    final nav = Navigator.of(context);
    await _model.applyFitnessPlan();
    nav.popUntil((route) => route.isFirst);
    nav.push(_route(WorkoutScreen(model: _model, day: _model.currentDay, devices: widget.devices)));
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final m = _model;
      final s = m.strings;
      final (latest, previous) = m.fitness;
      final weight = m.profile.weightScale(m.content.fitness);
      final plan = m.fitnessPlan;
      final ready = m.content.ready(plan.program);
      _loadPlan(plan.program);
      final insets = MediaQuery.paddingOf(context).bottom;
      const big = EdgeInsets.symmetric(vertical: 15);
      String value(int v, {bool seconds = false}) {
        if (v < 0) return '—';
        return seconds ? '${v ~/ 60}:${'${v % 60}'.padLeft(2, '0')}' : '$v';
      }

      final children = <Widget>[];
      if (latest != null) {
        final r = latest.results;
        if (latest.index != null) {
          children.addAll([
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.baseline,
                textBaseline: TextBaseline.alphabetic,
                children: [
                  Text('${latest.index}', style: ts(56, weight: FontWeight.w800, height: 1)),
                  const SizedBox(width: 10),
                  Text(s.t('fitness.of100'), style: ts(16, color: Palette.muted)),
                  if (previous != null) ...[
                    const SizedBox(width: 10),
                    Text(s.tf('fitness.was', [previous.index!]), style: ts(16, color: Palette.muted)),
                  ],
                ],
              ),
            ),
            Padding(
              padding: const EdgeInsets.only(top: 4, bottom: 16),
              child: Text(
                s.t('fitness.level_${latest.level}'),
                style: ts(16, weight: FontWeight.w700, color: Palette.accent),
              ),
            ),
          ]);
        } else {
          children.addAll([
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text(
                s.tf('fitness.completed', [r.count]),
                style: ts(16, weight: FontWeight.w700, color: Palette.accent),
              ),
            ),
            Padding(
              padding: const EdgeInsets.only(top: 16),
              child: Text(s.t('fitness.index_requirements'), style: ts(16)),
            ),
            if (previous != null)
              Padding(
                padding: const EdgeInsets.only(top: 16),
                child: Text(s.tf('fitness.last_index', [previous.index!]), style: ts(16)),
              ),
            if (r.count == 4)
              Padding(
                padding: const EdgeInsets.only(top: 16),
                child: Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: AppButton(label: s.t('fitness.set_age'), onTap: _profile),
                ),
              ),
            const SizedBox(height: 16),
          ]);
        }
        children.add(
          _Card(
            children: [
              _ResultRow(label: s.t('fitness.r_push'), value: value(r.pushUps)),
              _ResultRow(label: s.t('fitness.r_squat'), value: value(r.squats)),
              _ResultRow(label: s.t('fitness.r_plank'), value: value(r.plankSec, seconds: true)),
              _ResultRow(label: s.t('fitness.r_pull'), value: value(r.pullUps)),
              // The weight counts in the index; without a height or a weight
              // the row leads to where they are entered.
              if (weight != null)
                _WeightRow(label: s.t('fitness.weight_row'), scale: weight, strings: s)
              else if (latest.index != null)
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: 13),
                  child: Row(
                    children: [
                      Text(s.t('fitness.weight_row'), style: ts(14, color: Palette.muted)),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Align(
                          alignment: AlignmentDirectional.centerEnd,
                          child: Pressable(
                            onTap: _profile,
                            child: ConstrainedBox(
                              constraints: const BoxConstraints(minHeight: 44),
                              child: Row(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  Flexible(
                                    child: Text(s.t('fitness.set_body'), style: ts(14, color: Palette.accent)),
                                  ),
                                  const SizedBox(width: 4),
                                  const AppIcon('next', size: 16, color: Palette.accent),
                                ],
                              ),
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
            ],
          ),
        );
      }
      children.add(
        Padding(
          padding: const EdgeInsets.only(top: 28),
          child: AppButton(label: s.t('fitness.retest'), padding: big, onTap: _retest),
        ),
      );
      if (ready != null) {
        final program = _planProgram;
        final meta = [
          if (program != null && !program.fixedDifficulty) '${s.t('settings.difficulty')} ${levelLabel(s, plan.level)}',
          s.tn('fmt.rounds', plan.rounds),
          s.tf('fmt.min_range', [ready.firstMin, ready.peakMin]),
        ].join(' · ');
        children.addAll([
          Container(
            margin: const EdgeInsets.only(top: 14),
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
            decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(ready.titleIn(m.lang), style: ts(16, weight: FontWeight.w700)),
                const SizedBox(height: 4),
                Text(program == null ? '' : meta, style: ts(14, color: Palette.muted)),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.only(top: 28),
            child: AppButton(label: s.t('home.start'), colors: accentColors, padding: big, onTap: _start),
          ),
        ]);
      }
      return ColoredBox(
        color: Palette.bg,
        child: Column(
          children: [
            ScreenHead(
              title: s.t('fitness.title'),
              backLabel: s.t(widget.fromSettings ? 'nav.settings' : 'nav.home'),
              onBack: () => Navigator.of(context).maybePop(),
            ),
            Expanded(
              child: SingleChildScrollView(
                padding: EdgeInsets.fromLTRB(16, 0, 16, 40 + insets),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                    child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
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

/// A card of rows with a line between them, the site's `.settings-card`.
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

class _ResultRow extends StatelessWidget {
  const _ResultRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 13),
    child: Row(
      children: [
        Expanded(
          child: Text(label, style: ts(14, color: Palette.muted)),
        ),
        const SizedBox(width: 12),
        Text(value, style: ts(16)),
      ],
    ),
  );
}

/// The weight and the five zones of the scale, with a mark where the person
/// is and the kilograms of the borders under it.
class _WeightRow extends StatelessWidget {
  const _WeightRow({required this.label, required this.scale, required this.strings});

  final String label;
  final WeightScale scale;
  final Strings strings;

  /// How much of the scale each zone takes, lightest first: the green one is
  /// the widest, the red ones show only how far a weight has gone.
  static const _shares = [12, 14, 34, 20, 20];
  static const _yellow = Color(0xFFFBBF24);
  static const _colors = [Palette.danger, _yellow, Palette.ok, _yellow, Palette.danger];

  @override
  Widget build(BuildContext context) {
    final zone = scale.zone - Zone.redLow;
    final start = _shares.take(zone).fold(0, (a, b) => a + b);
    // The mark keeps off the very edge of its zone, so the zone stays in sight.
    final at = (start + scale.within.clamp(.06, .94) * _shares[zone]) / 100;
    final rtl = Directionality.of(context) == TextDirection.rtl;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 13),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(label, style: ts(14, color: Palette.muted)),
              ),
              const SizedBox(width: 12),
              Text(strings.tf('fmt.kg', [scale.kg]), style: ts(16)),
            ],
          ),
          const SizedBox(height: 16),
          ExcludeSemantics(
            child: LayoutBuilder(
              builder: (context, box) {
                final w = box.maxWidth;
                double x(double part) => rtl ? w * (1 - part) : w * part;
                var border = 0;
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SizedBox(
                      height: 8,
                      child: Stack(
                        clipBehavior: Clip.none,
                        children: [
                          Positioned.fill(
                            child: Row(
                              crossAxisAlignment: CrossAxisAlignment.stretch,
                              children: [
                                for (var i = 0; i < 5; i++) ...[
                                  if (i > 0) const SizedBox(width: 3),
                                  Expanded(
                                    flex: _shares[i],
                                    child: DecoratedBox(
                                      decoration: ShapeDecoration(
                                        color: _colors[i].withValues(alpha: i == zone ? 1 : .3),
                                        shape: const StadiumBorder(),
                                      ),
                                    ),
                                  ),
                                ],
                              ],
                            ),
                          ),
                          Positioned(
                            left: x(at) - 9,
                            top: -5,
                            child: Container(
                              width: 18,
                              height: 18,
                              decoration: BoxDecoration(
                                color: Palette.fg,
                                shape: BoxShape.circle,
                                border: Border.all(color: Palette.card, width: 4),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.only(top: 7, bottom: 2),
                      child: SizedBox(
                        height: 16,
                        child: Stack(
                          clipBehavior: Clip.none,
                          children: [
                            for (final (i, kg) in scale.bounds.indexed)
                              Positioned(
                                left: x((border += _shares[i]) / 100),
                                top: 0,
                                child: FractionalTranslation(
                                  translation: const Offset(-.5, 0),
                                  child: Text(
                                    i == scale.bounds.length - 1 ? strings.tf('fmt.kg', [kg]) : '$kg',
                                    softWrap: false,
                                    style: ts(12, color: Palette.muted),
                                  ),
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                  ],
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}
