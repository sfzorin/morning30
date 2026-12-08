/// The finish of a workout: the trophy, a word of praise, the streak,
/// fireworks and confetti. The same picture as the site's done screen
/// (segments/pages/logo.gox, assets/player.js).
library;

import 'dart:math' as math;

import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../../workout/session.dart';
import '../icons.dart';
import '../theme.dart';
import '../widgets.dart';

/// What the finish of the course's last day adds: the index the course
/// began with, and the test that shows how far the person has come.
class CourseEnd {
  const CourseEnd({required this.startIndex, required this.label, required this.onTap});

  /// "At the start of the course: N of 100", or empty without a test.
  final String startIndex;
  final String label;
  final VoidCallback onTap;
}

class DoneOverlay extends StatelessWidget {
  const DoneOverlay({
    super.key,
    required this.session,
    required this.colors,
    required this.padding,
    required this.homeLabel,
    required this.onHome,
    this.retest,
  });

  final WorkoutSession session;

  /// The accent gradient of the part the workout ended in.
  final List<Color> colors;
  final EdgeInsets padding;
  final String homeLabel;
  final VoidCallback onHome;

  /// The last day of the 30-day course offers the self-test again.
  final CourseEnd? retest;

  @override
  Widget build(BuildContext context) {
    final still = MediaQuery.disableAnimationsOf(context);
    return ClipRect(
      child: GradientBox(
        angle: 160,
        colors: const [Color(0xFF15233E), Palette.bg],
        radius: 0,
        child: Stack(
          fit: StackFit.expand,
          children: [
            if (session.celebrated && !still) const IgnorePointer(child: Fireworks()),
            if (session.celebrated) const IgnorePointer(child: Confetti()),
            LayoutBuilder(
              builder: (context, box) => SingleChildScrollView(
                physics: const ClampingScrollPhysics(),
                child: ConstrainedBox(
                  constraints: BoxConstraints(minHeight: box.maxHeight, minWidth: box.maxWidth),
                  child: Padding(
                    padding: padding,
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Trophy(still: still),
                        const SizedBox(height: 14),
                        Text(
                          session.doneTitle,
                          textAlign: TextAlign.center,
                          style: ts(30, weight: FontWeight.w800),
                        ),
                        const SizedBox(height: 14),
                        ConstrainedBox(
                          constraints: const BoxConstraints(maxWidth: 324),
                          child: Text(
                            session.doneEncouragement,
                            textAlign: TextAlign.center,
                            style: ts(18, weight: FontWeight.w600, color: colors.first),
                          ),
                        ),
                        const SizedBox(height: 14),
                        Container(
                          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 8),
                          decoration: const ShapeDecoration(color: Palette.card2, shape: StadiumBorder()),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              const FlameMark(size: 22),
                              const SizedBox(width: 6),
                              Text(session.doneStreak, style: ts(20, weight: FontWeight.w700)),
                            ],
                          ),
                        ),
                        if (retest case final end?) ...[
                          if (end.startIndex.isNotEmpty) ...[
                            const SizedBox(height: 20),
                            Text(
                              end.startIndex,
                              textAlign: TextAlign.center,
                              style: ts(15, color: Palette.muted),
                            ),
                          ],
                          const SizedBox(height: 26),
                          AppButton(
                            label: end.label,
                            colors: colors,
                            minWidth: (box.maxWidth - padding.horizontal) * .6,
                            onTap: end.onTap,
                          ),
                          const SizedBox(height: 14),
                        ] else
                          const SizedBox(height: 32),
                        AppButton(
                          label: homeLabel,
                          colors: retest == null ? colors : null,
                          minWidth: (box.maxWidth - padding.horizontal) * .6,
                          onTap: onHome,
                        ),
                        const SizedBox(height: 30),
                        ConstrainedBox(
                          constraints: const BoxConstraints(maxWidth: 448),
                          child: Text(
                            session.saveStatus,
                            textAlign: TextAlign.center,
                            style: ts(16, color: Palette.muted, height: 1.5),
                          ),
                        ),
                        const SizedBox(height: 16),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

String _f2(double v) => v.toStringAsFixed(2);

final String _raysSvg = () {
  final b = StringBuffer('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 170 170">');
  for (var i = 0; i < 30; i++) {
    final a = i * 12 * math.pi / 180;
    final faint = i.isOdd;
    b.write(
      '<line x1="${_f2(85 + 50 * math.cos(a))}" y1="${_f2(88 + 50 * math.sin(a))}" '
      'x2="${_f2(85 + 82 * math.cos(a))}" y2="${_f2(88 + 82 * math.sin(a))}" stroke="#fbbf24" '
      'stroke-opacity="${faint ? '0.10' : '0.22'}" stroke-width="${faint ? 4 : 7}" stroke-linecap="round"/>',
    );
  }
  b.write('</svg>');
  return b.toString();
}();

const _cupSvg =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 170 170"><g transform="translate(85 88)">'
    '<path d="M-44 -46 C-66 -46 -70 -16 -42 -4" fill="none" stroke="#d97706" stroke-width="9" stroke-linecap="round"/>'
    '<path d="M44 -46 C66 -46 70 -16 42 -4" fill="none" stroke="#b45309" stroke-width="9" stroke-linecap="round"/>'
    '<path d="M-44 -50 H44 C44 -12 30 10 0 14 C-30 10 -44 -12 -44 -50Z" fill="#fbbf24"/>'
    '<path d="M0 -50 H44 C44 -12 30 10 0 14Z" fill="#f59e0b"/>'
    '<path d="M-34 -44 C-34 -24 -28 -10 -16 0" fill="none" stroke="#fef3c7" stroke-width="5" stroke-linecap="round" opacity=".9"/>'
    '<rect x="-48" y="-56" width="96" height="10" rx="5" fill="#fcd34d"/>'
    '<rect x="0" y="-56" width="48" height="10" rx="5" fill="#fbbf24"/>'
    '<path d="M0 -38 L5 -27 L17 -26 L8 -18 L11 -6 L0 -12 L-11 -6 L-8 -18 L-17 -26 L-5 -27Z" fill="#fff7d6"/>'
    '<path d="M-7 14 H7 L10 32 H-10Z" fill="#d97706"/>'
    '<path d="M0 14 H7 L10 32 H0Z" fill="#b45309"/>'
    '<rect x="-26" y="32" width="52" height="11" rx="3" fill="#f59e0b"/>'
    '<rect x="0" y="32" width="26" height="11" rx="3" fill="#d97706"/>'
    '<rect x="-34" y="43" width="68" height="14" rx="4" fill="#92400e"/>'
    '<rect x="-20" y="47" width="40" height="5" rx="2" fill="#fbbf24" opacity=".85"/>'
    '</g></svg>';

/// A twinkle: its box inside the 170-point trophy, its star and its delay.
const _twinkles = [
  (
    Rect.fromLTWH(24, 36, 20, 20),
    '<path d="M34 36 L36.5 43.5 L44 46 L36.5 48.5 L34 56 L31.5 48.5 L24 46 L31.5 43.5Z" fill="#ffffff"/>',
    0.0,
  ),
  (
    Rect.fromLTWH(130, 56, 16, 16),
    '<path d="M138 56 L140 62 L146 64 L140 66 L138 72 L136 66 L130 64 L136 62Z" fill="#fde68a"/>',
    .5,
  ),
  (
    Rect.fromLTWH(122, 20, 12, 12),
    '<path d="M128 20 L129.5 24.5 L134 26 L129.5 27.5 L128 32 L126.5 27.5 L122 26 L126.5 24.5Z" fill="#ffffff"/>',
    1.0,
  ),
];

/// The gold cup with a star, slowly turning rays behind it and a few
/// twinkles. It pops in; with [still] nothing moves.
class Trophy extends StatefulWidget {
  const Trophy({super.key, this.still = false});

  final bool still;

  @override
  State<Trophy> createState() => _TrophyState();
}

class _TrophyState extends State<Trophy> with TickerProviderStateMixin {
  late final _pop = AnimationController(vsync: this, duration: const Duration(milliseconds: 700));
  late final _rays = AnimationController(vsync: this, duration: const Duration(seconds: 18));
  late final _twinkle = AnimationController(vsync: this, duration: const Duration(milliseconds: 1600));

  @override
  void initState() {
    super.initState();
    if (widget.still) {
      _pop.value = 1;
    } else {
      _pop.forward();
      _rays.repeat();
      _twinkle.repeat();
    }
  }

  @override
  void dispose() {
    _pop.dispose();
    _rays.dispose();
    _twinkle.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final pop = CurvedAnimation(parent: _pop, curve: const Cubic(.2, 1.6, .4, 1));
    return AnimatedBuilder(
      animation: pop,
      builder: (context, child) => Transform(
        alignment: Alignment.center,
        transform: Matrix4.rotationZ(-12 * math.pi / 180 * (1 - pop.value))..scaleByDouble(pop.value, pop.value, 1, 1),
        child: child,
      ),
      child: SizedBox(
        width: 170,
        height: 170,
        child: Stack(
          textDirection: TextDirection.ltr,
          children: [
            RotationTransition(turns: _rays, child: SvgPicture.string(_raysSvg, width: 170, height: 170)),
            SvgPicture.string(_cupSvg, width: 170, height: 170),
            for (final (box, star, delay) in _twinkles)
              Positioned.fromRect(
                rect: box,
                child: AnimatedBuilder(
                  animation: _twinkle,
                  builder: (context, child) {
                    if (widget.still) return child!;
                    // Faint and small, full at the middle of the beat, faint again.
                    final since = (_twinkle.lastElapsedDuration?.inMilliseconds ?? 0) / 1000 - delay;
                    if (since < 0) return const SizedBox();
                    final beat = since % 1.6 / 1.6;
                    final up = Curves.easeInOut.transform(beat < .5 ? beat * 2 : (1 - beat) * 2);
                    return Opacity(
                      opacity: up,
                      child: Transform.scale(scale: .4 + .6 * up, child: child),
                    );
                  },
                  child: SvgPicture.string(
                    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="${box.left} ${box.top} ${box.width} ${box.height}">$star</svg>',
                    width: box.width,
                    height: box.height,
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _Rocket {
  _Rocket(this.x, this.y, this.vx, this.vy, this.top, this.kind, this.colors);

  double x, y, vx, vy;
  final double top;
  final String kind;
  final (Color, Color) colors;
}

class _Spark {
  _Spark(this.x, this.y, this.vx, this.vy, this.life, this.decay, this.gravity, this.color, this.width, this.glitter);

  double x, y, vx, vy, life;
  final double decay, gravity, width;
  final Color color;
  final bool glitter;
}

/// A stroke left on the sky; it fades frame by frame, which is what draws the
/// glowing tails behind rockets and sparks.
class _Mark {
  _Mark(this.from, this.to, this.color, this.width, this.alpha);

  final Offset from, to;
  final Color color;
  final double width;
  double alpha;
}

/// About four seconds of rockets and a finale of five at once, silent; the
/// sound is the crowd. Bursts are a coloured peony, a ring or a slow golden
/// willow, and some sparks glitter.
class Fireworks extends StatefulWidget {
  const Fireworks({super.key});

  @override
  State<Fireworks> createState() => _FireworksState();
}

class _FireworksState extends State<Fireworks> with SingleTickerProviderStateMixin {
  static const _palette = [
    (Color(0xFFFF4D6D), Color(0xFFFFD6E0)),
    (Color(0xFF4DABF7), Color(0xFFD0EBFF)),
    (Color(0xFF69DB7C), Color(0xFFD3F9D8)),
    (Color(0xFFFFD43B), Color(0xFFFFF3BF)),
    (Color(0xFFB197FC), Color(0xFFE5DBFF)),
    (Color(0xFFFF922B), Color(0xFFFFE8CC)),
  ];
  static const _kinds = ['peony', 'ring', 'willow', 'peony', 'glitter'];
  static const _step = 1000 / 60; // the sparks were tuned at 60 frames a second

  final _random = math.Random();
  final _plan = <(double, String)>[];
  final _rockets = <_Rocket>[];
  final _sparks = <_Spark>[];
  final _marks = <_Mark>[];
  final _repaint = ValueNotifier(0);
  late final Ticker _ticker;
  Size _size = Size.zero;
  double _simulated = 0;
  bool _over = false;

  @override
  void initState() {
    super.initState();
    for (var t = 150.0; t < 3300; t += 380 + _random.nextDouble() * 220) {
      _plan.add((t, _kinds[_random.nextInt(_kinds.length)]));
    }
    for (var f = 0; f < 5; f++) {
      _plan.add((3500.0 + f * 90, f.isOdd ? 'willow' : 'peony'));
    }
    _ticker = createTicker(_frame)..start();
  }

  @override
  void dispose() {
    _ticker.dispose();
    _repaint.dispose();
    super.dispose();
  }

  void _frame(Duration elapsed) {
    if (_size.isEmpty) return;
    final now = elapsed.inMicroseconds / 1000;
    // Catch up in whole steps, but never replay a long stall.
    if (now - _simulated > 250) _simulated = now - 250;
    while (_simulated + _step <= now) {
      _simulated += _step;
      _advance(_simulated);
    }
    _repaint.value++;
    if (now >= 9000 || (_plan.isEmpty && _rockets.isEmpty && _sparks.isEmpty && _marks.isEmpty)) {
      _ticker.stop();
      setState(() => _over = true);
    }
  }

  void _spark(
    double x,
    double y,
    double vx,
    double vy,
    double life,
    double decay,
    double g,
    Color c,
    double w,
    bool glitter,
  ) => _sparks.add(_Spark(x, y, vx, vy, life, decay, g, c, w, glitter));

  void _burst(_Rocket r) {
    final willow = r.kind == 'willow', ring = r.kind == 'ring';
    final n = willow ? 90 : (ring ? 70 : 120);
    for (var k = 0; k < n; k++) {
      final a = k / n * math.pi * 2 + _random.nextDouble() * .05;
      final speed = ring ? 6.2 : (willow ? 1.5 + _random.nextDouble() * 4 : 2 + _random.nextDouble() * 6);
      final color = willow
          ? (_random.nextDouble() < .5 ? const Color(0xFFFFD43B) : const Color(0xFFFFA94D))
          : (_random.nextDouble() < .8 ? r.colors.$1 : r.colors.$2);
      _spark(
        r.x,
        r.y,
        math.cos(a) * speed,
        math.sin(a) * speed,
        1,
        willow ? .006 : .012 + _random.nextDouble() * .006,
        willow ? .05 : .075,
        color,
        willow ? 2.2 : 2.8,
        r.kind == 'glitter' || _random.nextDouble() < .15,
      );
    }
    for (var k = 0; k < 14; k++) {
      // the white flash at the centre
      final b = _random.nextDouble() * math.pi * 2, s = _random.nextDouble() * 1.5;
      _spark(r.x, r.y, math.cos(b) * s, math.sin(b) * s, .7, .03, 0, const Color(0xFFFFFFFF), 5, false);
    }
  }

  void _advance(double now) {
    final w = _size.width, h = _size.height;
    while (_plan.isNotEmpty && _plan.first.$1 <= now) {
      final kind = _plan.removeAt(0).$2;
      _rockets.add(
        _Rocket(
          w * (.15 + _random.nextDouble() * .7),
          h,
          (_random.nextDouble() - .5) * 1.6,
          -(13.5 + _random.nextDouble() * 4),
          h * (.1 + _random.nextDouble() * .28),
          kind,
          _palette[_random.nextInt(_palette.length)],
        ),
      );
    }
    // Everything drawn so far loses a fifth of its light.
    _marks.removeWhere((m) => (m.alpha *= .8) < .05);
    _rockets.removeWhere((r) {
      final from = Offset(r.x, r.y + 5);
      r.x += r.vx;
      r.y += r.vy;
      r.vy += .16;
      _marks.add(_Mark(from, Offset(r.x, r.y), const Color(0xFFFFECC8), 1.5, .9));
      if (_random.nextDouble() < .6) {
        _spark(
          r.x,
          r.y + 3,
          _random.nextDouble() - .5,
          _random.nextDouble(),
          .5,
          .05,
          .05,
          const Color(0xFFFFD8A8),
          2,
          false,
        );
      }
      if (r.y <= r.top || r.vy >= 0) {
        _burst(r);
        return true;
      }
      return false;
    });
    _sparks.removeWhere((p) {
      final from = Offset(p.x, p.y);
      p.x += p.vx;
      p.y += p.vy;
      p.vx *= .982;
      p.vy = p.vy * .982 + p.gravity;
      p.life -= p.decay;
      if (p.life <= 0) return true;
      final dim = p.glitter && _random.nextDouble() < .5;
      _marks.add(
        _Mark(
          from,
          Offset(p.x, p.y),
          p.color,
          p.width * math.max(.4, p.life) / 2,
          math.min(1, p.life) * (dim ? .15 : 1),
        ),
      );
      return false;
    });
  }

  @override
  Widget build(BuildContext context) => _over
      ? const SizedBox()
      : LayoutBuilder(
          builder: (context, box) {
            _size = box.biggest;
            return CustomPaint(size: Size.infinite, painter: _FireworksPainter(this, _repaint));
          },
        );
}

class _FireworksPainter extends CustomPainter {
  _FireworksPainter(this.show, Listenable repaint) : super(repaint: repaint);

  final _FireworksState show;

  @override
  void paint(Canvas canvas, Size size) {
    // Overlapping sparks add up to a glow.
    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..blendMode = BlendMode.plus;
    canvas.saveLayer(Offset.zero & size, Paint());
    for (final m in show._marks) {
      paint
        ..color = m.color.withValues(alpha: m.alpha)
        ..strokeWidth = m.width;
      canvas.drawLine(m.from, m.to, paint);
    }
    canvas.restore();
  }

  @override
  bool shouldRepaint(_FireworksPainter old) => false;
}

/// Sixty paper pieces falling once from the top edge.
class Confetti extends StatefulWidget {
  const Confetti({super.key});

  @override
  State<Confetti> createState() => _ConfettiState();
}

class _ConfettiState extends State<Confetti> with SingleTickerProviderStateMixin {
  static const _colors = [
    Color(0xFFFBBF24),
    Color(0xFFF472B6),
    Color(0xFF34D399),
    Color(0xFF60A5FA),
    Color(0xFFF87171),
  ];

  late final _fall = AnimationController(vsync: this, duration: const Duration(milliseconds: 2800))..forward();
  late final List<(double left, double delay, double turn)> _pieces = () {
    final r = math.Random();
    return [for (var n = 0; n < 60; n++) (r.nextDouble(), r.nextDouble() * .6, r.nextDouble() * 360)];
  }();

  @override
  void dispose() {
    _fall.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => CustomPaint(
    size: Size.infinite,
    painter: _ConfettiPainter(_fall, _pieces, _colors, MediaQuery.sizeOf(context).height),
  );
}

class _ConfettiPainter extends CustomPainter {
  _ConfettiPainter(this.fall, this.pieces, this.colors, this.screenHeight) : super(repaint: fall);

  final Animation<double> fall;
  final List<(double, double, double)> pieces;
  final List<Color> colors;
  final double screenHeight;

  @override
  void paint(Canvas canvas, Size size) {
    final seconds = fall.value * 2.8;
    for (final (n, (left, delay, turn)) in pieces.indexed) {
      final p = ((seconds - delay) / 2.2).clamp(0.0, 1.0);
      if (p >= 1) continue;
      canvas.save();
      canvas.translate(left * size.width + 5, -12 + 7 + p * screenHeight * 1.2);
      canvas.rotate((turn + (540 - turn) * p) * math.pi / 180);
      canvas.drawRRect(
        RRect.fromRectAndRadius(const Rect.fromLTWH(-5, -7, 10, 14), const Radius.circular(2)),
        Paint()..color = colors[n % colors.length].withValues(alpha: .9 * (1 - p)),
      );
      canvas.restore();
    }
  }

  @override
  bool shouldRepaint(_ConfettiPainter old) => false;
}
