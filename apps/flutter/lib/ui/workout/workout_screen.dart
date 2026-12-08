/// The workout: one exercise at a time with its picture, count or clock,
/// the rests between, the technique card and the finish. The same screen as
/// the site's player (segments/pages/workout.gox, assets/style.css); what
/// happens on it is decided by [WorkoutSession].
library;

import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import '../../app_model.dart';
import '../../content/models.dart';
import '../../content/workout.dart' show totalDays;
import '../../i18n/strings.dart';
import '../../workout/devices.dart';
import '../../workout/player_item.dart';
import '../../workout/session.dart';
import '../icons.dart';
import '../theme.dart';
import '../widgets.dart';
import '../fitness/fitness_screens.dart';
import 'celebration.dart';
import 'exercise_picture.dart';

/// The voice, sound, screen lock and clock a workout uses; tests replace them.
class WorkoutDevices {
  const WorkoutDevices({
    this.speaker,
    this.keepAwake = keepScreenOn,
    this.cheer = playCheer,
    this.beep = playBeep,
    this.buzz = buzzPhone,
    this.clock,
  });

  /// Makes the voice; null means the system's speech synthesis.
  final Speaker Function(void Function(String label) onProblem)? speaker;
  final void Function(bool on) keepAwake;
  final void Function() cheer;

  /// The short tone that ends a timed exercise of the self-test.
  final void Function() beep;

  /// The phone's vibration: light or firm.
  final void Function({required bool strong}) buzz;

  /// The time in milliseconds; null means the phone's clock.
  final int Function()? clock;
}

class WorkoutScreen extends StatefulWidget {
  const WorkoutScreen({super.key, required this.model, required this.day, this.devices = const WorkoutDevices()});

  final AppModel model;
  final int day;
  final WorkoutDevices devices;

  @override
  State<WorkoutScreen> createState() => _WorkoutScreenState();
}

class _Host implements SessionHost {
  _Host(this.model, this.day, this.devices) : position = model.position;

  final AppModel model;
  final int day;
  final WorkoutDevices devices;

  /// Where in the cycle the workout began; the result is recorded from here.
  final int position;

  @override
  Map<String, dynamic>? loadCheckpoint() => model.loadCheckpoint(day);

  @override
  void saveCheckpoint(Map<String, dynamic> state) => model.saveCheckpoint(day, position, state);

  @override
  void clearCheckpoint() => model.clearCheckpoint(day);

  @override
  int complete({required String eventId, required DateTime at}) {
    model.complete(eventId: eventId, day: day, startedAt: position, at: at);
    return model.streak;
  }

  @override
  void keepAwake(bool on) => devices.keepAwake(on);

  @override
  void cheer() => devices.cheer();

  @override
  void buzz({required bool strong}) => devices.buzz(strong: strong);
}

/// The accent of a part of the workout: blue warm-up, orange main part,
/// mint cool-down. Counters and primary buttons take it.
List<Color> slotColors(String? slot) => switch (slot) {
  Slot.warmup => const [Color(0xFF38BDF8), Color(0xFF0EA5E9)],
  Slot.cooldown => const [Color(0xFF34D399), Color(0xFF10B981)],
  _ => accentColors,
};

const _overlay = Color(0xF80F172A); // the page colour, 97% opaque
const _headHeight = 66.0;

class _WorkoutScreenState extends State<WorkoutScreen> with WidgetsBindingObserver {
  WorkoutSession? _session;
  SystemSpeaker? _systemSpeaker;
  bool _left = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _open();
  }

  Future<void> _open() async {
    final model = widget.model;
    final items = await model.playerItems(widget.day);
    if (!mounted) return;
    void onProblem(String label) => _session?.reportVoice(label);
    final Speaker speaker;
    if (widget.devices.speaker != null) {
      speaker = widget.devices.speaker!(onProblem);
    } else {
      speaker = _systemSpeaker = SystemSpeaker(
        language: model.content.language(model.lang).bcp47,
        onProblem: onProblem,
      );
    }
    final session = WorkoutSession(
      items: items,
      strings: model.strings,
      host: _Host(model, widget.day, widget.devices),
      speaker: speaker,
      voiceMode: model.voiceMode,
      name: model.name,
      fixedDifficulty: model.program.fixedDifficulty,
      selfManagedSides: model.program.selfManagedSides,
      level: model.level,
      reducedMotion: MediaQuery.disableAnimationsOf(context),
      nowMs: widget.devices.clock,
    );
    final state = WidgetsBinding.instance.lifecycleState;
    if (state != null && !_isVisible(state)) session.setVisible(false);
    session.start();
    setState(() => _session = session);
  }

  static bool _isVisible(AppLifecycleState state) =>
      state == AppLifecycleState.resumed || state == AppLifecycleState.inactive;

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) => _session?.setVisible(_isVisible(state));

  /// Stops the run before the screen goes, so that what it records reaches
  /// the home screen while it can still redraw.
  void _leave() {
    if (_left) return;
    _left = true;
    _session?.dispose();
    _systemSpeaker?.close();
    widget.model.refresh();
  }

  void _quit() {
    _leave();
    Navigator.of(context).pop();
  }

  void _retest() {
    _leave();
    FitnessTestScreen.open(context, widget.model, devices: widget.devices, fromSettings: false, replace: true);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    // Left by the system's "back": finish the same work after this frame.
    if (!_left) scheduleMicrotask(_leave);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final session = _session;
    return ColoredBox(
      color: Palette.bg,
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: maxContentWidth),
          child: CustomPaint(
            painter: const PlayerBackdrop(),
            child: session == null || _left
                ? const SizedBox.expand()
                : ListenableBuilder(listenable: session, builder: (context, _) => _player(context, session)),
          ),
        ),
      ),
    );
  }

  Widget _player(BuildContext context, WorkoutSession s) {
    final strings = widget.model.strings;
    final pad = MediaQuery.paddingOf(context);
    final size = MediaQuery.sizeOf(context);
    final top = math.max(8.0, pad.top);
    final sides = EdgeInsets.only(left: math.max(16, pad.left), right: math.max(16, pad.right));
    final short = size.height <= 700;
    final colors = slotColors(s.slot);
    final accent = colors.first;
    final item = s.current;

    return Stack(
      children: [
        Padding(
          padding: sides.copyWith(top: top, bottom: pad.bottom),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _Top(
                day: strings.tf('fmt.day', [widget.day]),
                session: s,
                accent: accent,
                quitLabel: strings.t('workout.quit'),
                onQuit: _quit,
              ),
              if (s.voiceProblemVisible) _VoiceStatus(strings.t(s.voiceProblem)),
              Expanded(
                child: s.stageVisible && item != null
                    ? _Stage(session: s, item: item, accent: accent, short: short, infoLabel: strings.t('info.how'))
                    : const SizedBox(),
              ),
              if (s.doneButtonVisible)
                AppButton(
                  label: strings.t('workout.done'),
                  colors: colors,
                  padding: EdgeInsets.symmetric(horizontal: 12, vertical: short ? 14 : 16),
                  onTap: s.done,
                ),
              if (s.controlsVisible)
                Padding(
                  padding: short ? const EdgeInsets.only(top: 8, bottom: 4) : const EdgeInsets.only(top: 12, bottom: 8),
                  child: Row(
                    children: [
                      Expanded(
                        child: AppButton(
                          label: strings.t('workout.prev'),
                          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                          onTap: s.back,
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: AppButton(
                          label: strings.t('workout.skip'),
                          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                          onTap: s.skip,
                        ),
                      ),
                    ],
                  ),
                ),
            ],
          ),
        ),
        if (s.restVisible)
          Positioned.fill(
            top: top + _headHeight,
            child: _Sheet(
              padding: sides.copyWith(top: 12, bottom: math.max(12, pad.bottom)),
              gap: size.height <= 520 ? 6 : 14,
              children: [
                // The picture of what comes next stands where the exercise
                // will show it, so the pose can be taken during the count.
                if (s.upNext case final up?)
                  _Picture(art: up.art, side: _pictureSide(context, short)),
                Text(
                  strings.upper(s.restTitle),
                  textAlign: TextAlign.center,
                  style: ts(20, color: Palette.muted, spacing: 1),
                ),
                Text(
                  s.restCount,
                  style: ts(
                    size.height <= 520 ? 48 : 88,
                    weight: FontWeight.w800,
                    color: accent,
                  ).copyWith(fontFeatures: const [ui.FontFeature.tabularFigures()]),
                ),
                Text(s.restNext, textAlign: TextAlign.center, style: ts(18)),
                // Easier or harder is chosen here, when the hands are free.
                if (!s.fixedDifficulty) _LevelRow(session: s, strings: strings, short: short),
                // The same two buttons as under the exercise, so nothing
                // jumps when the count gives way to it.
                Padding(
                  padding: const EdgeInsets.only(top: 4),
                  child: Row(
                    children: [
                      Expanded(
                        child: AppButton(
                          label: strings.t('workout.prev'),
                          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                          enabled: s.restBackEnabled,
                          onTap: s.back,
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: AppButton(
                          label: strings.t('workout.skip'),
                          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                          onTap: s.skipRest,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        if (s.finished)
          Positioned.fill(
            top: top + _headHeight,
            child: DoneOverlay(
              session: s,
              colors: colors,
              padding: EdgeInsets.only(
                left: math.max(24, pad.left),
                right: math.max(24, pad.right),
                top: 16,
                bottom: math.max(16, pad.bottom),
              ),
              homeLabel: strings.t('done.back_home'),
              onHome: _quit,
              retest: widget.day == totalDays
                  ? CourseEnd(
                      startIndex: switch (widget.model.fitnessIndexNow) {
                        final index? => strings.tf('fitness.start_index', [index]),
                        null => '',
                      },
                      label: strings.t('fitness.retest'),
                      onTap: _retest,
                    )
                  : null,
            ),
          ),
        if (s.resumeNeeded && !s.finished)
          Positioned.fill(
            top: top + _headHeight,
            child: _Sheet(
              padding: sides.copyWith(top: 12, bottom: math.max(12, pad.bottom)),
              gap: 14,
              children: [
                Padding(
                  padding: const EdgeInsets.only(bottom: 9.6),
                  child: Text(
                    strings.t('workout.resume_title'),
                    textAlign: TextAlign.center,
                    style: ts(24, weight: FontWeight.w700),
                  ),
                ),
                AppButton(label: strings.t('workout.resume'), colors: colors, minWidth: 220, onTap: s.resume),
                AppButton(label: strings.t('workout.restart'), minWidth: 220, onTap: s.restart),
              ],
            ),
          ),
        if (s.infoOpen && item != null)
          Positioned.fill(
            child: _InfoCard(session: s, item: item, accent: accent, strings: widget.model.strings),
          ),
      ],
    );
  }
}

/// The soft glow behind the top of the screen:
/// `radial-gradient(120% 60% at 50% 0%, #15233e, bg)`.
class PlayerBackdrop extends CustomPainter {
  const PlayerBackdrop();

  @override
  void paint(Canvas canvas, Size size) {
    canvas.drawRect(Offset.zero & size, Paint()..color = Palette.bg);
    canvas.save();
    canvas.translate(size.width / 2, 0);
    canvas.scale(size.width * 1.2, size.height * .6);
    canvas.drawCircle(
      Offset.zero,
      1,
      Paint()..shader = ui.Gradient.radial(Offset.zero, 1, const [Color(0xFF15233E), Palette.bg]),
    );
    canvas.restore();
  }

  @override
  bool shouldRepaint(PlayerBackdrop old) => false;
}

/// The row that never moves: leave, the day, the part, the step counter and
/// the three-colour progress bar.
class _Top extends StatelessWidget {
  const _Top({
    required this.day,
    required this.session,
    required this.accent,
    required this.quitLabel,
    required this.onQuit,
  });

  final String day;
  final WorkoutSession session;
  final Color accent;
  final String quitLabel;
  final VoidCallback onQuit;

  @override
  Widget build(BuildContext context) => SizedBox(
    height: _headHeight,
    child: Column(
      children: [
        SizedBox(
          height: 48,
          child: Row(
            children: [
              CloseCircle(onTap: onQuit, label: quitLabel),
              const SizedBox(width: 10),
              Text(day, style: ts(16, weight: FontWeight.w700)),
              const SizedBox(width: 8),
              Expanded(
                child: session.phaseText.isEmpty
                    ? const SizedBox()
                    : Align(
                        alignment: AlignmentDirectional.centerStart,
                        child: Container(
                          padding: const EdgeInsetsDirectional.only(start: 8),
                          decoration: const BoxDecoration(
                            border: BorderDirectional(start: BorderSide(color: Palette.line)),
                          ),
                          child: Text(
                            session.phaseText,
                            style: ts(13, color: session.slot == null ? Palette.muted : accent, height: 1.2),
                          ),
                        ),
                      ),
              ),
              const SizedBox(width: 8),
              if (session.indexText.isNotEmpty)
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                  decoration: const ShapeDecoration(
                    color: Palette.card,
                    shape: StadiumBorder(side: BorderSide(color: Palette.line)),
                  ),
                  child: Text(
                    session.indexText,
                    textDirection: TextDirection.ltr,
                    style: ts(
                      14,
                      weight: FontWeight.w700,
                      height: 1.2,
                    ).copyWith(fontFeatures: const [ui.FontFeature.tabularFigures()]),
                  ),
                ),
            ],
          ),
        ),
        const SizedBox(height: 2),
        AnimatedOpacity(
          opacity: session.frozen ? .4 : 1,
          duration: const Duration(milliseconds: 200),
          child: SizedBox(
            height: 8,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (n, seg) in session.bar.indexed) ...[
                  if (n > 0) const SizedBox(width: 3),
                  Expanded(
                    flex: seg.end - seg.start,
                    child: BarSegment(
                      color: slotColors(seg.slot).first,
                      filled: (session.donePosition - seg.start).clamp(0, seg.end - seg.start) / (seg.end - seg.start),
                      active: seg.slot == session.activeSlot,
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ],
    ),
  );
}

/// One part of the progress bar: dim, brighter while it is the current part,
/// and filling as its exercises are done.
class BarSegment extends StatelessWidget {
  const BarSegment({super.key, required this.color, required this.filled, required this.active});

  final Color color;
  final double filled;
  final bool active;

  @override
  Widget build(BuildContext context) => AnimatedContainer(
    duration: const Duration(milliseconds: 300),
    curve: Curves.ease,
    decoration: ShapeDecoration(
      color: color.withValues(alpha: active ? .42 : .16),
      shape: const StadiumBorder(),
      shadows: [BoxShadow(color: active ? color : color.withValues(alpha: 0), blurRadius: 5, spreadRadius: -1)],
    ),
    clipBehavior: Clip.antiAlias,
    child: AnimatedFractionallySizedBox(
      duration: const Duration(milliseconds: 400),
      curve: Curves.ease,
      alignment: AlignmentDirectional.centerStart,
      widthFactor: filled,
      child: DecoratedBox(
        decoration: ShapeDecoration(color: color, shape: const StadiumBorder()),
      ),
    ),
  );
}

class _VoiceStatus extends StatelessWidget {
  const _VoiceStatus(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Center(
    child: Container(
      margin: const EdgeInsets.symmetric(vertical: 6),
      padding: const EdgeInsets.all(8),
      constraints: const BoxConstraints(maxWidth: 442),
      decoration: BoxDecoration(color: Palette.card2, borderRadius: BorderRadius.circular(8)),
      child: Text(text, textAlign: TextAlign.center, style: ts(13, height: 1.4)),
    ),
  );
}

/// Easier or harder for the rest of this workout.
class _LevelRow extends StatelessWidget {
  const _LevelRow({required this.session, required this.strings, required this.short});

  final WorkoutSession session;
  final Strings strings;
  final bool short;

  @override
  Widget build(BuildContext context) => Padding(
    padding: short ? const EdgeInsets.only(top: 2) : const EdgeInsets.only(top: 4, bottom: 2),
    child: Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        _LevelButton(
          icon: 'minus',
          label: strings.t('workout.easier'),
          enabled: session.canEase,
          onTap: () => session.changeLevel(-1),
        ),
        const SizedBox(width: 16),
        ConstrainedBox(
          constraints: const BoxConstraints(minWidth: 117),
          child: Text(
            session.levelLabel,
            textAlign: TextAlign.center,
            style: ts(13, weight: FontWeight.w600, color: Palette.muted),
          ),
        ),
        const SizedBox(width: 16),
        _LevelButton(
          icon: 'plus',
          label: strings.t('workout.harder'),
          enabled: session.canHarden,
          onTap: () => session.changeLevel(1),
        ),
      ],
    ),
  );
}

class _LevelButton extends StatelessWidget {
  const _LevelButton({required this.icon, required this.label, required this.enabled, required this.onTap});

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
      click: true,
      label: label,
      decorate: (child, down) => Raised(circle: true, down: down, child: child),
      child: SizedBox.square(
        dimension: 40,
        child: Center(child: AppIcon(icon, color: Palette.fg)),
      ),
    ),
  );
}

/// The exercise itself: its picture, its name and the count or the clock.
class _Stage extends StatelessWidget {
  const _Stage({
    required this.session,
    required this.item,
    required this.accent,
    required this.short,
    required this.infoLabel,
  });

  final WorkoutSession session;
  final PlayerItem item;
  final Color accent;
  final bool short;
  final String infoLabel;

  @override
  Widget build(BuildContext context) {
    final screen = MediaQuery.sizeOf(context);
    final landscape = screen.width > screen.height && screen.height <= 520;

    Widget picture(double side) => Pressable(
      onTap: session.openInfo,
      label: item.name,
      child: SizedBox(
        width: side,
        height: side,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(22),
          child: Stack(
            fit: StackFit.expand,
            children: [
              ExercisePicture(art: item.art, frame: session.frameIndex),
              if (session.reactionDirection != null)
                _ReactionCue(direction: session.reactionDirection!, word: session.reactionWord),
            ],
          ),
        ),
      ),
    );
    final name = Pressable(
      onTap: session.openInfo,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10),
        child: Text(
          item.name,
          textAlign: TextAlign.center,
          style: ts(landscape ? 18 : 23, weight: FontWeight.w800, height: 1.15),
        ),
      ),
    );
    Widget value = Text(
      session.valueText,
      textAlign: TextAlign.center,
      style: ts(
        landscape ? 24 : 40,
        weight: FontWeight.w800,
        color: session.valuePrep ? Palette.ok : accent,
      ).copyWith(fontFeatures: const [ui.FontFeature.tabularFigures()]),
    );
    // A timed side: a ring around the seconds shows what is left at a glance.
    if (session.timeLeft case final left?) {
      // The last three seconds turn warm and beat with the phone's buzz.
      final last = (session.remainingMs ?? 1 << 30) <= 3000;
      if (last && !session.reducedMotion) {
        value = TweenAnimationBuilder<double>(
          key: ValueKey(session.valueText),
          tween: Tween(begin: 1.14, end: 1),
          duration: const Duration(milliseconds: 320),
          curve: Curves.easeOut,
          builder: (context, scale, child) => Transform.scale(scale: scale, child: child),
          child: value,
        );
      }
      value = _TimeRing(
        left: left,
        color: last ? Palette.accent : accent,
        size: landscape ? 64 : 104,
        still: session.reducedMotion,
        child: value,
      );
    }
    final readout = Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (session.sideCue != null)
          Text(
            session.sideCue!,
            style: ts(17, weight: FontWeight.w600, color: Palette.ok),
          ),
        value,
      ],
    );

    return LayoutBuilder(
      builder: (context, box) {
        final Widget content;
        if (landscape) {
          // A phone on its side: the picture beside the name and the count.
          final column = math.min(box.maxWidth * .25, 100.0);
          content = Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              SizedBox(
                width: column,
                child: Center(child: picture(math.min(screen.height * .24, column))),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Column(mainAxisSize: MainAxisSize.min, children: [name, const SizedBox(height: 2), readout]),
              ),
            ],
          );
        } else {
          final side = math.min(_pictureSide(context, short), box.maxWidth);
          final gap = SizedBox(height: short ? 6 : 12);
          content = Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [picture(side), gap, name, gap, readout],
          );
        }
        // Centred when it fits, scrolled from the top when it does not.
        Widget stage = SingleChildScrollView(
          physics: const ClampingScrollPhysics(),
          child: ConstrainedBox(
            constraints: BoxConstraints(minHeight: box.maxHeight, minWidth: box.maxWidth),
            child: Center(child: content),
          ),
        );
        if (session.frozen) {
          stage = Stack(
            alignment: Alignment.center,
            children: [
              Opacity(
                opacity: .8,
                child: ColorFiltered(colorFilter: _frost, child: stage),
              ),
              const _PauseMark(),
            ],
          );
        }
        return stage;
      },
    );
  }
}

/// The side of an exercise's picture on the stage and on the rest screen
/// before it: as wide as the phone allows, leaving room for the rest.
double _pictureSide(BuildContext context, bool short) {
  final screen = MediaQuery.sizeOf(context);
  return [screen.width - 72, 330.0, screen.height * (short ? .3 : .38)].reduce(math.min);
}

/// The still picture of the exercise coming next.
class _Picture extends StatelessWidget {
  const _Picture({required this.art, required this.side});

  final ArtFile? art;
  final double side;

  @override
  Widget build(BuildContext context) => SizedBox.square(
    dimension: side,
    child: ClipRRect(
      borderRadius: BorderRadius.circular(22),
      child: ExercisePicture(art: art, frame: 0),
    ),
  );
}

/// The seconds of a timed side inside a ring that empties as they run out.
/// The ring moves on smoothly between the whole seconds the session counts.
class _TimeRing extends StatelessWidget {
  const _TimeRing({
    required this.left,
    required this.color,
    required this.size,
    required this.still,
    required this.child,
  });

  final double left;
  final Color color;
  final double size;
  final bool still;
  final Widget child;

  @override
  Widget build(BuildContext context) => SizedBox.square(
    dimension: size,
    child: TweenAnimationBuilder<double>(
      tween: Tween(end: left),
      duration: still ? Duration.zero : const Duration(seconds: 1),
      builder: (context, value, child) => CustomPaint(
        painter: _RingPainter(value: value, color: color, width: size >= 90 ? 7 : 5),
        child: child,
      ),
      child: Center(child: child),
    ),
  );
}

class _RingPainter extends CustomPainter {
  const _RingPainter({required this.value, required this.color, required this.width});

  final double value;
  final Color color;
  final double width;

  @override
  void paint(Canvas canvas, Size size) {
    final rect = (Offset.zero & size).deflate(width / 2);
    final track = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..color = Palette.card2;
    canvas.drawArc(rect, 0, 2 * math.pi, false, track);
    if (value <= 0) return;
    final arc = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..strokeCap = StrokeCap.round
      ..color = color;
    final sweep = 2 * math.pi * value;
    canvas.drawArc(rect, -math.pi / 2, sweep, false, arc);
    // A bright head where the arc ends: where "now" is.
    final a = -math.pi / 2 + sweep;
    final head = rect.center + Offset(math.cos(a), math.sin(a)) * (rect.width / 2);
    canvas.drawCircle(
      head,
      width * .95,
      Paint()
        ..color = color.withValues(alpha: .7)
        ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 5),
    );
    canvas.drawCircle(head, width * .7, Paint()..color = const Color(0xFFFFFFFF));
  }

  @override
  bool shouldRepaint(_RingPainter old) => old.value != value || old.color != color || old.width != width;
}

/// `grayscale(.9) brightness(.5)`: the stage of a workout that is on hold.
const _frost = ColorFilter.matrix(<double>[
  0.14567, 0.32184, 0.03249, 0, 0, //
  0.09567, 0.37184, 0.03249, 0, 0, //
  0.09567, 0.32184, 0.08249, 0, 0, //
  0, 0, 0, 1, 0,
]);

class _PauseMark extends StatelessWidget {
  const _PauseMark();

  @override
  Widget build(BuildContext context) {
    Widget bar() => Container(
      width: 16,
      height: 56,
      decoration: BoxDecoration(color: const Color(0xEBBAE6FD), borderRadius: BorderRadius.circular(4.8)),
    );
    return IgnorePointer(
      child: SizedBox(
        width: 96,
        height: 96,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          textDirection: TextDirection.ltr,
          children: [bar(), const SizedBox(width: 16), bar()],
        ),
      ),
    );
  }
}

/// The signal of a reaction exercise, over the picture: an arrow and a word.
class _ReactionCue extends StatelessWidget {
  const _ReactionCue({required this.direction, required this.word});

  final String direction;
  final String word;

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    const ink = Color(0xFF172033);
    return ColoredBox(
      color: const Color(0xF5FFFFFF),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Transform.flip(
            flipX: direction == 'right',
            child: ReactionArrow(size: (width * .18).clamp(70, 112), color: ink),
          ),
          const SizedBox(height: 2),
          Text(
            word,
            style: ts((width * .05).clamp(20, 28), weight: FontWeight.w800, color: ink, height: 1.2),
          ),
        ],
      ),
    );
  }
}

/// A translucent sheet below the top row with its content in the middle:
/// the rest screen and the "on hold" screen.
class _Sheet extends StatelessWidget {
  const _Sheet({required this.padding, required this.gap, required this.children});

  final EdgeInsets padding;
  final double gap;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => ColoredBox(
    color: _overlay,
    child: LayoutBuilder(
      builder: (context, box) => SingleChildScrollView(
        physics: const ClampingScrollPhysics(),
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: box.maxHeight, minWidth: box.maxWidth),
          child: Padding(
            padding: padding,
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                for (final (n, child) in children.indexed) ...[if (n > 0) SizedBox(height: gap), child],
              ],
            ),
          ),
        ),
      ),
    ),
  );
}

/// The technique card: the movement, how to do it, what is right and wrong,
/// breathing, a warning, and the gentler exercise when there is one.
class _InfoCard extends StatelessWidget {
  const _InfoCard({required this.session, required this.item, required this.accent, required this.strings});

  final WorkoutSession session;
  final PlayerItem item;
  final Color accent;
  final Strings strings;

  @override
  Widget build(BuildContext context) {
    final pad = MediaQuery.paddingOf(context);
    final width = MediaQuery.sizeOf(context).width;
    final body = ts(14, height: 1.28);
    final warning = item.warning.trim(), safety = item.safety.trim();
    final caution = warning.isNotEmpty && safety.isNotEmpty && warning != safety
        ? '$warning $safety'
        : (warning.isNotEmpty ? warning : safety);

    Widget heading(String key) => Padding(
      padding: const EdgeInsets.only(bottom: 2),
      child: Text(
        strings.upper(strings.t(key)),
        style: ts(12, weight: FontWeight.w700, color: accent, spacing: .4),
      ),
    );
    Widget list(String key, List<String> lines, {bool numbered = false}) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        heading(key),
        for (final (n, line) in lines.indexed)
          Padding(
            // A line is 17.5 high on the site and a whole 18 here: the gap
            // between items makes up the difference.
            padding: const EdgeInsets.only(bottom: .5),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: 18,
                  child: numbered
                      ? Padding(
                          padding: const EdgeInsetsDirectional.only(end: 4),
                          child: Text('${n + 1}.', textAlign: TextAlign.end, style: ts(14, height: 1.25)),
                        )
                      : SizedBox(
                          height: 18,
                          child: Align(
                            alignment: const AlignmentDirectional(-.615, 0),
                            child: Container(
                              width: 5,
                              height: 5,
                              decoration: const BoxDecoration(color: Palette.fg, shape: BoxShape.circle),
                            ),
                          ),
                        ),
                ),
                Expanded(child: Text(line, style: ts(14, height: 1.25))),
              ],
            ),
          ),
      ],
    );
    Widget paragraph(String key, String text, {Color color = Palette.fg}) => Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        heading(key),
        Text(text, style: body.copyWith(color: color)),
      ],
    );

    final sections = <Widget>[
      Center(
        child: SizedBox.square(
          dimension: math.min(width * .64, 230),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(16),
            child: ExercisePicture(art: item.art, frame: session.frameIndex),
          ),
        ),
      ),
      Text(item.desc, style: body.copyWith(color: Palette.muted)),
      if (item.howTo.isNotEmpty) list('info.how', item.howTo, numbered: true),
      if (item.correct.isNotEmpty) list('info.correct', item.correct),
      if (item.wrong.isNotEmpty) list('info.wrong', item.wrong),
      if (item.breathing.isNotEmpty) paragraph('info.breathing', item.breathing),
      if (caution.isNotEmpty) paragraph('info.warning', caution, color: const Color(0xFFFBBF24)),
      if (item.replacement != null) AppButton(label: strings.t('info.replace'), onTap: session.replace),
    ];

    return ColoredBox(
      color: _overlay,
      child: Padding(
        padding: EdgeInsets.only(
          left: math.max(10, pad.left),
          top: math.max(10, pad.top),
          right: math.max(10, pad.right),
          bottom: math.max(10, pad.bottom),
        ),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 420),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(cardRadius),
              child: ColoredBox(
                color: Palette.card,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
                      decoration: const BoxDecoration(
                        border: Border(bottom: BorderSide(color: Palette.line)),
                      ),
                      child: Row(
                        children: [
                          Pressable(
                            onTap: session.closeInfo,
                            shrink: true,
                            label: strings.t('info.close'),
                            child: Container(
                              width: 44,
                              height: 44,
                              alignment: Alignment.center,
                              decoration: const ShapeDecoration(
                                color: Palette.card2,
                                shape: CircleBorder(side: BorderSide(color: Palette.line)),
                              ),
                              child: const AppIcon('back', color: Palette.fg),
                            ),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Text(item.name, style: ts(19, weight: FontWeight.w700)),
                          ),
                        ],
                      ),
                    ),
                    Flexible(
                      child: SingleChildScrollView(
                        physics: const ClampingScrollPhysics(),
                        padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            for (final (n, section) in sections.indexed) ...[
                              if (n > 0) const SizedBox(height: 8),
                              section,
                            ],
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
