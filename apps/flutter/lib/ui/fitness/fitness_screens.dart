/// The self-test and its result. The test is the site's /test page
/// (segments/pages/fitness.gox with assets/fitness-test.js): push-ups,
/// chair stands in 30 seconds, a plank hold and pull-ups, each entered on
/// the spot. The result is the site's /fitness page: the index, and each
/// result and the weight on a scale of zones.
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
  const _Step(this.exercise, this.hint, {required this.kind, required this.max, this.title, this.seconds = 0});

  /// The library exercise whose picture is shown, and its name unless
  /// [title] gives another.
  final String exercise;
  final String hint;
  final String? title;

  /// count | timed | hold.
  final String kind;
  final int max;

  /// How long a timed step counts.
  final int seconds;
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
      // Chair stands are not a library exercise: their own name, the squat's picture.
      _Step('L10', 'fitness.squat_hint', kind: 'timed', max: max[1], title: 'fitness.r_squat', seconds: 30),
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
    if (step.title != null) return _s.t(step.title!);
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
    final limit = _step.kind == 'timed' ? _step.seconds : _step.max;
    final seconds = _elapsed;
    if (seconds >= limit) {
      _stopMeasurement(limit);
      widget.devices.beep();
      _say(_s.t('fitness.stop'));
      return;
    }
    setState(() => _clock = _mss(_step.kind == 'timed' ? limit - seconds : seconds));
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
  AppModel get _model => widget.model;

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

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final m = _model;
      final s = m.strings;
      final (latest, previous) = m.fitness;
      final weight = m.profile.weightScale(m.content.fitness);
      final insets = MediaQuery.paddingOf(context).bottom;
      const big = EdgeInsets.symmetric(vertical: 15);
      String value(int v, {bool seconds = false}) {
        if (v < 0) return '—';
        return seconds ? '${v ~/ 60}:${'${v % 60}'.padLeft(2, '0')}' : '$v';
      }

      final children = <Widget>[];
      if (latest != null) {
        final r = latest.results;
        final scales = resultScales(m.profile, r, m.content.fitness);
        // Each scale opens into its history when there is more than one
        // point: every test, and every weight entered.
        final history = m.fitnessHistory;

        if (latest.index != null) {
          // The index on the same scale as in settings, then the scales it
          // is made of.
          children.add(
            Container(
              margin: const EdgeInsets.symmetric(vertical: 12),
              padding: const EdgeInsets.fromLTRB(16, 14, 16, 12),
              decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
              child: _Opens(
                history: _History(history.index, _indexBands, (v) => '$v', s),
                header: (arrow) => Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(s.t('fitness.index_name'), style: ts(16, weight: FontWeight.w700)),
                        ),
                        ?arrow,
                      ],
                    ),
                    FitnessIndexBar(index: latest.index!, big: true),
                  ],
                ),
              ),
            ),
          );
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
              // Each result on its scale; without an age there is nothing to
              // compare with, and a skipped exercise has no result.
              for (final (i, key) in const [
                'fitness.r_push',
                'fitness.r_squat',
                'fitness.r_plank',
                'fitness.r_pull',
              ].indexed)
                if (scales[i] case final scale?)
                  _ScaleRow(
                    label: s.t(key),
                    bar: _resultBar(scale, seconds: i == 2),
                    history: _History(
                      history.results[i],
                      _resultBands(scale.bounds),
                      (v) => i == 2 ? _mss(v) : '$v',
                      s,
                    ),
                  )
                else
                  _ResultRow(
                    label: s.t(key),
                    value: value(r.values[i], seconds: i == 2),
                  ),
              // The weight counts in the index; without a height or a weight
              // the row leads to where they are entered.
              if (weight != null)
                _ScaleRow(
                  label: s.t('fitness.weight_row'),
                  bar: _weightBar(weight, s),
                  history: _History(history.weight, _weightBands(weight.bounds), (v) => s.tf('fmt.kg', [v]), s),
                )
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

/// One scale: its zones, the one the person is in and how far through it,
/// the value written above the mark and the borders under it.
class _Bar {
  const _Bar({
    required this.shares,
    required this.colors,
    required this.zone,
    required this.within,
    required this.value,
    required this.borders,
  });

  final List<int> shares;
  final List<Color> colors;
  final int zone;
  final double within;
  final String value;
  final List<String> borders;
}

/// The weight among the five WHO zones: the green one is the widest, the
/// red ones show only how far a weight has gone.
_Bar _weightBar(WeightScale w, Strings s) => _Bar(
  shares: const [12, 14, 34, 20, 20],
  colors: const [Palette.danger, Palette.warn, Palette.ok, Palette.warn, Palette.danger],
  zone: w.zone - Zone.redLow,
  within: w.within,
  value: s.tf('fmt.kg', [w.kg]),
  borders: [
    for (final (i, kg) in w.bounds.indexed) i == w.bounds.length - 1 ? s.tf('fmt.kg', [kg]) : '$kg',
  ],
);

String _mss(int sec) => '${sec ~/ 60}:${'${sec % 60}'.padLeft(2, '0')}';

/// An exercise result among its zones, from under half the typical result
/// to above it.
_Bar _resultBar(ResultScale r, {required bool seconds}) {
  String text(int v) => seconds ? _mss(v) : '$v';
  return _Bar(
    shares: const [18, 20, 34, 28],
    colors: const [Palette.danger, Palette.warn, Palette.ok, Palette.high],
    zone: r.zone,
    within: r.within,
    value: text(r.value),
    borders: [for (final b in r.bounds) text(b)],
  );
}

/// The index among its levels, coloured as the zones of a result: low under
/// 35, fair, good from 55, great from 75 ([fitnessLevel]).
_Bar _indexBar(int index) {
  const borders = [35, 55, 75];
  var zone = 0, lo = 0, hi = 100;
  for (final (i, b) in borders.indexed) {
    if (index >= b) {
      zone = i + 1;
      lo = b;
    } else if (hi == 100) {
      hi = b;
    }
  }
  return _Bar(
    shares: const [35, 20, 20, 25],
    colors: const [Palette.danger, Palette.warn, Palette.ok, Palette.high],
    zone: zone,
    within: (index - lo) / (hi - lo),
    value: '$index',
    borders: [for (final b in borders) '$b'],
  );
}

/// The fitness index on its scale, the index written above the mark.
class FitnessIndexBar extends StatelessWidget {
  const FitnessIndexBar({super.key, required this.index, this.big = false});

  final int index;

  /// Large, as the index the results add up to.
  final bool big;

  @override
  Widget build(BuildContext context) => _ZoneBar(bar: _indexBar(index), big: big);
}

/// A result on its scale: the name, then the zones with the result above
/// the mark and the borders under it.
class _ScaleRow extends StatelessWidget {
  const _ScaleRow({required this.label, required this.bar, this.history});

  final String label;
  final _Bar bar;

  /// What the scale opens into, by its arrow.
  final _History? history;

  @override
  Widget build(BuildContext context) => _Opens(
    history: history,
    header: (arrow) => Padding(
      padding: const EdgeInsets.only(top: 8, bottom: 6),
      child: Row(
        children: [
          SizedBox(
            width: 96,
            child: Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text(label, style: ts(14, color: Palette.muted, height: 1.25)),
            ),
          ),
          const SizedBox(width: 14),
          Expanded(child: _ZoneBar(bar: bar)),
          if (arrow != null) ...[const SizedBox(width: 8), arrow],
        ],
      ),
    ),
  );
}

/// A zone of a scale, in the units of its values.
class _Band {
  const _Band(this.lo, this.hi, this.color);

  final double lo;
  final double hi;
  final Color color;
}

const _indexBands = [
  _Band(0, 35, Palette.danger),
  _Band(35, 55, Palette.warn),
  _Band(55, 75, Palette.ok),
  _Band(75, double.infinity, Palette.high),
];

List<_Band> _resultBands(List<int> b) => [
  _Band(0, b[0].toDouble(), Palette.danger),
  _Band(b[0].toDouble(), b[1].toDouble(), Palette.warn),
  _Band(b[1].toDouble(), b[2].toDouble(), Palette.ok),
  _Band(b[2].toDouble(), double.infinity, Palette.high),
];

List<_Band> _weightBands(List<int> b) => [
  _Band(0, b[0].toDouble(), Palette.danger),
  _Band(b[0].toDouble(), b[1].toDouble(), Palette.warn),
  _Band(b[1].toDouble(), b[2].toDouble(), Palette.ok),
  _Band(b[2].toDouble(), b[3].toDouble(), Palette.warn),
  _Band(b[3].toDouble(), double.infinity, Palette.danger),
];

/// Every measurement of one scale, with its zones and how a value and a
/// date are written.
class _History {
  _History(this.points, this.bands, this.format, Strings s) : dates = [for (final p in points) s.shortDate(p.at)];

  final List<HistoryPoint> points;
  final List<_Band> bands;
  final String Function(int) format;
  final List<String> dates;

  /// A change to show: two points or more.
  bool get shows => points.length >= 2;
}

/// A scale that, with a history, opens by its arrow into the chart of every
/// measurement, and closes again.
class _Opens extends StatefulWidget {
  const _Opens({required this.header, this.history});

  /// The scale, given the arrow to place, or null when there is no history.
  final Widget Function(Widget? arrow) header;
  final _History? history;

  @override
  State<_Opens> createState() => _OpensState();
}

class _OpensState extends State<_Opens> {
  bool _open = false;

  @override
  Widget build(BuildContext context) {
    final history = widget.history;
    if (history == null || !history.shows) return MergeSemantics(child: widget.header(null));
    final arrow = AnimatedRotation(
      turns: _open ? .5 : 0,
      duration: const Duration(milliseconds: 200),
      child: const AppIcon('expand', size: 20, color: Palette.muted),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          expanded: _open,
          child: Pressable(
            depth: .99,
            onTap: () => setState(() => _open = !_open),
            child: MergeSemantics(child: widget.header(arrow)),
          ),
        ),
        if (_open)
          Padding(
            padding: const EdgeInsets.only(top: 2, bottom: 10),
            child: _HistoryChart(history: history),
          ),
      ],
    );
  }
}

/// Each measurement a point at its date, time to scale, the zones as bands
/// behind the line; the newest point filled.
class _HistoryChart extends StatelessWidget {
  const _HistoryChart({required this.history});

  final _History history;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: SizedBox(
      height: 132,
      width: double.infinity,
      child: CustomPaint(painter: _ChartPainter(history, Directionality.of(context))),
    ),
  );
}

class _ChartPainter extends CustomPainter {
  _ChartPainter(this.history, this.direction);

  final _History history;
  final TextDirection direction;

  static const _padX = 18.0, _padTop = 24.0, _padBottom = 24.0;

  @override
  void paint(Canvas canvas, Size size) {
    final pts = history.points;
    final values = [for (final p in pts) p.value.toDouble()];
    final lo = values.reduce(math.min), hi = values.reduce(math.max);
    final pad = math.max((hi - lo) * .3, math.max(hi * .1, 1.0));
    final bottom = math.max(0.0, lo - pad), top = hi + pad;
    final innerW = size.width - 2 * _padX, innerH = size.height - _padTop - _padBottom;
    double y(double v) => _padTop + innerH * (1 - (v - bottom) / (top - bottom));
    final t0 = pts.first.at, t1 = pts.last.at;
    final span = t1.difference(t0).inSeconds;
    double x(int i) {
      final part = span <= 0 ? i / (pts.length - 1) : pts[i].at.difference(t0).inSeconds / span;
      return direction == TextDirection.rtl ? size.width - _padX - innerW * part : _padX + innerW * part;
    }

    Color colorOf(double v) =>
        history.bands.firstWhere((b) => v >= b.lo && v < b.hi, orElse: () => history.bands.last).color;
    for (final b in history.bands) {
      final from = math.max(b.lo, bottom), to = math.min(b.hi, top);
      if (to <= from) continue;
      canvas.drawRect(Rect.fromLTRB(0, y(to), size.width, y(from)), Paint()..color = b.color.withValues(alpha: .13));
    }
    final line = Path();
    for (var i = 0; i < pts.length; i++) {
      i == 0 ? line.moveTo(x(i), y(values[i])) : line.lineTo(x(i), y(values[i]));
    }
    canvas.drawPath(
      line,
      Paint()
        ..color = Palette.fg.withValues(alpha: .8)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..strokeJoin = StrokeJoin.round,
    );
    void label(String text, TextStyle style, double at, double top, int i) {
      final tp = TextPainter(
        text: TextSpan(text: text, style: style),
        textDirection: direction,
      )..layout();
      final first = i == 0, last = i == pts.length - 1;
      // The first and the last keep inside the chart.
      final ltr = direction == TextDirection.ltr;
      final left = first
          ? (ltr ? at : at - tp.width)
          : last
          ? (ltr ? at - tp.width : at)
          : at - tp.width / 2;
      tp.paint(canvas, Offset(left.clamp(0, size.width - tp.width).toDouble(), top));
    }

    // A value goes under its point where the line meets the point only from
    // above, so it does not sit on the line, when there is room above the dates.
    final ys = [for (final v in values) y(v)];
    bool below(int i) =>
        ys[i] + 20 <= size.height - _padBottom + 4 &&
        [i - 1, i + 1].every((j) => j < 0 || j >= ys.length || ys[j] < ys[i]);

    final lastX = x(pts.length - 1);
    var shownDate = double.negativeInfinity, shownValue = double.negativeInfinity;
    for (var i = 0; i < pts.length; i++) {
      final px = x(i), py = y(values[i]), last = i == pts.length - 1;
      final far = (px - lastX).abs();
      if (last || ((px - shownValue).abs() >= 36 && far >= 36)) {
        shownValue = px;
        label(history.format(pts[i].value), ts(12, weight: FontWeight.w700, color: colorOf(values[i])), px, below(i) ? py + 8 : py - 26, i);
      }
      if (i == 0 || last || ((px - shownDate).abs() >= 58 && far >= 58)) {
        shownDate = px;
        label(history.dates[i], ts(11, color: Palette.muted), px, size.height - 17, i);
      }
      canvas.drawCircle(Offset(px, py), last ? 6 : 4, Paint()..color = last ? Palette.fg : Palette.card);
      canvas.drawCircle(
        Offset(px, py),
        last ? 6 : 4,
        Paint()
          ..color = Palette.fg
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2,
      );
    }
  }

  @override
  bool shouldRepaint(_ChartPainter old) => old.history != history || old.direction != direction;
}

/// The zones of a scale with the value above the mark and the borders under
/// it. A border equal to the next one is left out: a zone no whole result
/// falls in.
class _ZoneBar extends StatelessWidget {
  const _ZoneBar({required this.bar, this.big = false});

  final _Bar bar;

  /// The index the results add up to: its number large, its scale bold.
  final bool big;

  @override
  Widget build(BuildContext context) {
    final total = bar.shares.fold(0, (a, b) => a + b);
    // The mark keeps off the very edge of its zone, so the zone stays in sight.
    double place(int zone, double within) =>
        (bar.shares.take(zone).fold(0, (a, b) => a + b) + within.clamp(.06, .94) * bar.shares[zone]) / total;
    final at = place(bar.zone, bar.within);
    final rtl = Directionality.of(context) == TextDirection.rtl;
    final color = bar.colors[bar.zone];
    return LayoutBuilder(
      builder: (context, box) {
        final w = box.maxWidth;
        double x(double part) => rtl ? w * (1 - part) : w * part;
        final valueWidth = big ? 96.0 : 64.0;
        final thick = big ? 12.0 : 8.0;
        final dot = big ? 24.0 : 16.0;
        final valueLeft = (x(at) - valueWidth / 2).clamp(0.0, math.max(0.0, w - valueWidth)).toDouble();
        var border = 0;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SizedBox(
              height: big ? 56 : 22,
              child: Stack(
                children: [
                  Positioned(
                    left: valueLeft,
                    width: valueWidth,
                    top: 0,
                    child: Text(
                      bar.value,
                      textAlign: TextAlign.center,
                      softWrap: false,
                      overflow: TextOverflow.visible,
                      style: big
                          ? ts(44, weight: FontWeight.w800, color: color, height: 1.2)
                          : ts(16, weight: FontWeight.w700, color: color),
                    ),
                  ),
                ],
              ),
            ),
            ExcludeSemantics(
              child: SizedBox(
                height: thick,
                child: Stack(
                  clipBehavior: Clip.none,
                  children: [
                    Positioned.fill(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          for (var i = 0; i < bar.shares.length; i++) ...[
                            if (i > 0) SizedBox(width: big ? 4 : 3),
                            Expanded(
                              flex: bar.shares[i],
                              child: DecoratedBox(
                                decoration: ShapeDecoration(
                                  color: bar.colors[i].withValues(alpha: i == bar.zone ? 1 : .3),
                                  shape: const StadiumBorder(),
                                ),
                              ),
                            ),
                          ],
                        ],
                      ),
                    ),
                    Positioned(
                      left: x(at) - dot / 2,
                      top: (thick - dot) / 2,
                      child: Container(
                        width: dot,
                        height: dot,
                        decoration: BoxDecoration(
                          color: Palette.fg,
                          shape: BoxShape.circle,
                          border: Border.all(color: Palette.card, width: big ? 4 : 3),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
            ExcludeSemantics(
              child: Padding(
                padding: EdgeInsets.only(top: big ? 8 : 6, bottom: 2),
                child: SizedBox(
                  height: big ? 16 : 14,
                  child: Stack(
                    clipBehavior: Clip.none,
                    children: [
                      for (final (i, text) in bar.borders.indexed)
                        if ((border += bar.shares[i]) > 0 &&
                            (i == bar.borders.length - 1 || text != bar.borders[i + 1]))
                          Positioned(
                            left: x(border / total),
                            top: 0,
                            child: FractionalTranslation(
                              translation: const Offset(-.5, 0),
                              child: Text(text, softWrap: false, style: ts(big ? 12 : 11, color: Palette.muted)),
                            ),
                          ),
                    ],
                  ),
                ),
              ),
            ),
          ],
        );
      },
    );
  }
}
