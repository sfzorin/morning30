/// Building blocks shared by the screens.
library;

import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'icons.dart';
import 'theme.dart';

/// Makes its child respond to a tap, and shows the finger is on it: with
/// [shrink] the child dips a little, like the site's buttons (to [depth] of
/// its size); otherwise it fades for a moment. A [click] taps the phone
/// lightly, for choices. Without [onTap] it is inert.
class Pressable extends StatefulWidget {
  const Pressable({
    super.key,
    required this.child,
    this.onTap,
    this.shrink = false,
    this.depth = .96,
    this.click = false,
    this.label,
    this.decorate,
  });

  final Widget child;
  final VoidCallback? onTap;
  final bool shrink;
  final double depth;
  final bool click;

  /// Wraps the child in something that also answers the press, such as a
  /// glow that goes out while the finger is down.
  final Widget Function(Widget child, bool down)? decorate;

  /// Read by screen readers when the child has no text of its own.
  final String? label;

  @override
  State<Pressable> createState() => _PressableState();
}

class _PressableState extends State<Pressable> {
  bool _down = false;

  void _set(bool down) {
    if (down != _down) setState(() => _down = down);
  }

  void _tap() {
    if (widget.click) HapticFeedback.selectionClick();
    widget.onTap?.call();
  }

  @override
  Widget build(BuildContext context) {
    final live = widget.onTap != null;
    Widget child = widget.child;
    if (widget.decorate case final decorate?) child = decorate(child, _down && live);
    if (widget.shrink) {
      child = AnimatedScale(
        scale: _down && live ? widget.depth : 1,
        duration: const Duration(milliseconds: 80),
        curve: Curves.ease,
        child: child,
      );
    } else if (widget.decorate == null && live) {
      child = AnimatedOpacity(
        opacity: _down ? .6 : 1,
        duration: Duration(milliseconds: _down ? 40 : 160),
        child: child,
      );
    }
    return Semantics(
      button: true,
      enabled: live,
      label: widget.label,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: live ? _tap : null,
        onTapDown: live ? (_) => _set(true) : null,
        onTapUp: (_) => _set(false),
        onTapCancel: () => _set(false),
        child: child,
      ),
    );
  }
}

/// A box filled with a gradient at a CSS angle (0 points up, 90 to the
/// right), so its colours fall where the site's `linear-gradient` puts them.
class GradientBox extends StatelessWidget {
  const GradientBox({
    super.key,
    required this.angle,
    required this.colors,
    required this.radius,
    this.child,
    this.sheen = false,
  });

  final double angle;
  final List<Color> colors;
  final double radius;
  final Widget? child;

  /// A thin light along the top edge, as if lit from above.
  final bool sheen;

  @override
  Widget build(BuildContext context) => CustomPaint(
    painter: _GradientPainter(angle, colors, radius, sheen: sheen),
    child: child,
  );
}

class _GradientPainter extends CustomPainter {
  const _GradientPainter(this.angle, this.colors, this.radius, {this.sheen = false});

  final double angle;
  final List<Color> colors;
  final double radius;
  final bool sheen;

  @override
  void paint(Canvas canvas, Size size) {
    final a = angle * math.pi / 180;
    final dir = Offset(math.sin(a), -math.cos(a));
    final half = (size.width * dir.dx.abs() + size.height * dir.dy.abs()) / 2;
    final center = size.center(Offset.zero);
    final paint = Paint()..shader = ui.Gradient.linear(center - dir * half, center + dir * half, colors);
    final r = Radius.circular(math.min(radius, size.shortestSide / 2));
    canvas.drawRRect(RRect.fromRectAndRadius(Offset.zero & size, r), paint);
    if (sheen) {
      final edge = RRect.fromRectAndRadius((Offset.zero & size).deflate(.75), r);
      canvas.drawRRect(
        edge,
        Paint()
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1.5
          ..shader = ui.Gradient.linear(Offset.zero, Offset(0, size.height * .5), const [
            Color(0x66FFFFFF),
            Color(0x00FFFFFF),
          ]),
      );
    }
  }

  @override
  bool shouldRepaint(_GradientPainter old) =>
      old.angle != angle || old.radius != radius || old.sheen != sheen || !listEquals(old.colors, colors);
}

/// The corners of every button and filter: firm, not round. Buttons are
/// filled flat, with no sheen or glow.
const buttonRadius = 12.0;
const chipRadius = 8.0;
const buttonShape = RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(buttonRadius)));

/// The grey of a button, and of one being pressed.
const buttonGrey = Color(0xFF2A3850);
const buttonGreyDown = Color(0xFF34445F);

/// A coloured button's flat fill, a shade darker while pressed.
Widget _solid(Widget child, Color color, bool down) => AnimatedContainer(
  duration: Duration(milliseconds: down ? 60 : 180),
  decoration: ShapeDecoration(color: down ? Color.lerp(color, const Color(0xFF000000), .1) : color, shape: buttonShape),
  child: child,
);

/// The surface of the grey buttons. A round one is a little lighter at the
/// top with a thin rim; the others are filled flat. Both lighten while pressed.
class Raised extends StatelessWidget {
  const Raised({super.key, required this.child, this.down = false, this.circle = false});

  final Widget child;
  final bool down;
  final bool circle;

  @override
  Widget build(BuildContext context) {
    if (!circle) {
      return AnimatedContainer(
        duration: Duration(milliseconds: down ? 60 : 180),
        decoration: ShapeDecoration(color: down ? buttonGreyDown : buttonGrey, shape: buttonShape),
        child: child,
      );
    }
    final rim = BorderSide(color: down ? const Color(0xFF3D4F6B) : Palette.line);
    return AnimatedContainer(
      duration: Duration(milliseconds: down ? 60 : 180),
      decoration: ShapeDecoration(
        shape: CircleBorder(side: rim),
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: down ? const [Color(0xFF3A4C6E), Color(0xFF314260)] : const [Color(0xFF2E3C55), Color(0xFF243046)],
        ),
      ),
      child: child,
    );
  }
}

/// The wide orange button of a screen's main action.
class PrimaryButton extends StatelessWidget {
  const PrimaryButton({super.key, required this.label, this.onTap});

  final String label;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    shrink: true,
    decorate: (child, down) => _solid(child, accentColors.last, down),
    child: Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 28, vertical: 18),
      child: Text(
        label,
        textAlign: TextAlign.center,
        style: ts(20, weight: FontWeight.w800, color: Palette.onAccent),
      ),
    ),
  );
}

/// A button with a text label, the site's `.btn`: grey by default, filled
/// with the last of [colors] when they are given, or only outlined in the
/// [outline] colour. An [icon] stands before the label.
class AppButton extends StatelessWidget {
  const AppButton({
    super.key,
    required this.label,
    this.onTap,
    this.colors,
    this.outline,
    this.icon,
    this.padding = const EdgeInsets.symmetric(horizontal: 22, vertical: 14),
    this.size = 17,
    this.weight = FontWeight.w600,
    this.minWidth = 0,
    this.minHeight = 0,
    this.enabled = true,
    this.fill = Palette.card2,
    this.color,
    this.iconSize = 18,
    this.gap,
    this.faded = .3,
    this.iconColor,
  });

  /// The smaller button of confirmations and forms.
  const AppButton.small({
    super.key,
    required this.label,
    this.onTap,
    this.colors,
    this.outline,
    this.icon,
    this.fill = Palette.card2,
  }) : padding = const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
       size = 14,
       weight = FontWeight.w600,
       minWidth = 0,
       minHeight = 0,
       enabled = true,
       color = null,
       iconSize = 18,
       gap = null,
       faded = .3,
       iconColor = null;

  final String label;
  final VoidCallback? onTap;

  /// The colours of a primary button; it is filled with the last one.
  final List<Color>? colors;

  /// The colour of the border and the label of a button with no fill.
  final Color? outline;

  /// The name of an icon shown before the label.
  final String? icon;
  final EdgeInsets padding;
  final double size;
  final FontWeight weight;
  final double minWidth;

  /// The least height of the button; its label stays in the middle.
  final double minHeight;

  /// A disabled button is faded (to [faded]) and ignores taps.
  final bool enabled;
  final double faded;

  /// The colour of the label of a plain button, when not the usual one.
  final Color? color;

  /// The colour of the icon, when not the label's.
  final Color? iconColor;

  /// The size of the icon and the space between it and the label.
  final double iconSize;
  final double? gap;

  /// The colour of a plain button; one standing on a grey row is darker.
  final Color fill;

  @override
  Widget build(BuildContext context) {
    final color = this.color ?? outline ?? (colors == null ? Palette.fg : Palette.onAccent);
    final label = Text(
      this.label,
      textAlign: TextAlign.center,
      // An orange label stands bolder on its fill.
      style: ts(size, weight: colors == null ? weight : FontWeight.w800, color: color),
    );
    final Widget content = icon == null
        ? label
        : Row(
            mainAxisSize: MainAxisSize.min,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              AppIcon(icon!, size: iconSize, color: iconColor ?? color),
              SizedBox(width: gap ?? size * .4),
              Flexible(child: label),
            ],
          );
    final text = ConstrainedBox(
      constraints: BoxConstraints(minWidth: minWidth, minHeight: minHeight),
      child: Padding(
        padding: padding,
        child: minHeight > 0 ? Center(widthFactor: 1, heightFactor: 1, child: content) : content,
      ),
    );
    return Opacity(
      opacity: enabled ? 1 : faded,
      child: Pressable(
        onTap: enabled ? onTap : null,
        shrink: enabled,
        decorate: colors != null
            ? (child, down) => _solid(child, colors!.last, down)
            : outline == null && fill == Palette.card2
            ? (child, down) => Raised(down: down, child: child)
            : null,
        child: outline != null
            ? DecoratedBox(
                decoration: ShapeDecoration(
                  shape: RoundedRectangleBorder(
                    borderRadius: const BorderRadius.all(Radius.circular(buttonRadius)),
                    side: BorderSide(color: outline!),
                  ),
                ),
                child: Padding(padding: const EdgeInsets.all(1), child: text),
              )
            : colors == null
            ? fill == Palette.card2
                  // The surface comes from [Raised]; keep the rim's width.
                  ? text
                  : DecoratedBox(
                      decoration: ShapeDecoration(color: fill, shape: buttonShape),
                      child: text,
                    )
            : text,
      ),
    );
  }
}

/// The orange disc with a drawn check that marks a chosen thing. A thin ring
/// of [ring] keeps it apart from what it sits on.
class CheckBadge extends StatelessWidget {
  const CheckBadge({super.key, this.size = 22, this.ring = Palette.card2});

  final double size;
  final Color ring;

  @override
  Widget build(BuildContext context) => PopIn(
    child: Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: Palette.accent,
        shape: BoxShape.circle,
        border: Border.all(color: ring, width: 2.5),
        boxShadow: const [BoxShadow(color: Color(0x59000000), blurRadius: 6, offset: Offset(0, 2))],
      ),
      child: AppIcon('check', size: size * .56, color: Palette.onAccent, stroke: 3.4),
    ),
  );
}

/// Grows its child in with a small spring when it first appears; at once
/// when the phone asks for less motion.
class PopIn extends StatelessWidget {
  const PopIn({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (MediaQuery.maybeDisableAnimationsOf(context) ?? false) return child;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: .4, end: 1),
      duration: const Duration(milliseconds: 260),
      curve: Curves.easeOutBack,
      builder: (context, t, child) => Transform.scale(scale: t, child: child),
      child: child,
    );
  }
}

/// The round button that closes a screen, drawn like the way back.
class CloseCircle extends StatelessWidget {
  const CloseCircle({super.key, required this.onTap, required this.label});

  final VoidCallback onTap;
  final String label;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    label: label,
    shrink: true,
    decorate: (child, down) => Raised(circle: true, down: down, child: child),
    child: const SizedBox.square(
      dimension: 44,
      child: Center(child: AppIcon('close', size: 18, color: Palette.fg)),
    ),
  );
}

/// A round button holding one icon.
class RoundButton extends StatelessWidget {
  const RoundButton({super.key, required this.icon, required this.size, this.onTap, this.label});

  final Widget icon;
  final double size;
  final VoidCallback? onTap;
  final String? label;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    label: label,
    shrink: true,
    decorate: (child, down) => Raised(circle: true, down: down, child: child),
    child: SizedBox.square(
      dimension: size,
      child: Center(child: icon),
    ),
  );
}

/// The row at the top of a screen. It stays in place while the content
/// scrolls and paints the area under the status bar.
class TopBar extends StatelessWidget {
  const TopBar({super.key, required this.title, this.trailing});

  final String title;
  final Widget? trailing;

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
          child: SizedBox(
            height: 44,
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: ts(20, weight: FontWeight.w800),
                  ),
                ),
                if (trailing != null) ...[const SizedBox(width: 10), trailing!],
              ],
            ),
          ),
        ),
      ),
    ),
  );
}

/// The top row of an inner screen: the way back and the screen's name. Like
/// [TopBar] it stays in place and paints the area under the status bar.
class ScreenHead extends StatelessWidget {
  const ScreenHead({
    super.key,
    required this.title,
    required this.onBack,
    required this.backLabel,
    this.plain = false,
    this.sheet = false,
  });

  final String title;
  final VoidCallback onBack;
  final String backLabel;

  /// A bare arrow with no circle around it, the site's `.settings-head`.
  final bool plain;

  /// The head of a form laid over a screen, the site's `.sheet`: its name
  /// is a little smaller.
  final bool sheet;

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
                shrink: !plain,
                decorate: plain ? null : (child, down) => Raised(circle: true, down: down, child: child),
                child: const SizedBox.square(
                  dimension: 44,
                  child: Center(child: AppIcon('back', size: 20, color: Palette.fg)),
                ),
              ),
              SizedBox(width: plain ? 6 : 12),
              Expanded(
                child: Text(
                  title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  // Bold letters of this size stand a hair wider apart in Safari.
                  style: sheet ? ts(20, weight: FontWeight.w700, spacing: .065) : ts(22, weight: FontWeight.w700),
                ),
              ),
            ],
          ),
        ),
      ),
    ),
  );
}

/// The small heading above a section; the caller passes it in upper case.
class SectionTitle extends StatelessWidget {
  const SectionTitle(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) => Text(
    text,
    style: ts(14, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
  );
}

/// The small heading above a group of rows.
class GroupTitle extends StatelessWidget {
  const GroupTitle(this.text, {super.key, this.first = false});

  final String text;

  /// The first one stands closer to what is above it.
  final bool first;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.fromLTRB(2, first ? 8 : 16, 2, 6),
    child: Text(
      text,
      style: ts(12, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
    ),
  );
}

/// One choice of a row of filters: a dark plate, filled orange when chosen.
class AppChip extends StatelessWidget {
  const AppChip({super.key, required this.label, required this.on, required this.onTap});

  final String label;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    click: true,
    child: AnimatedContainer(
      duration: const Duration(milliseconds: 180),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: ShapeDecoration(
        color: on ? Palette.accent2 : Palette.card,
        shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(chipRadius))),
      ),
      child: Text(
        label,
        style: ts(14, weight: on ? FontWeight.w700 : FontWeight.w400, color: on ? Palette.onAccent : Palette.fg),
      ),
    ),
  );
}

/// A filter with a small switch before its name: a white knob that slides
/// over to an orange track when it is on.
class AppToggle extends StatelessWidget {
  const AppToggle({super.key, required this.label, required this.on, required this.onTap});

  final String label;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    toggled: on,
    child: Pressable(
      onTap: onTap,
      click: true,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          AnimatedContainer(
            duration: const Duration(milliseconds: 180),
            width: 36,
            height: 22,
            decoration: ShapeDecoration(
              color: on ? Palette.accent : Palette.card2,
              shape: StadiumBorder(side: BorderSide(color: on ? Palette.accent : Palette.line)),
            ),
            child: Stack(
              children: [
                AnimatedPositionedDirectional(
                  duration: const Duration(milliseconds: 220),
                  curve: Curves.easeOutBack,
                  start: on ? 16 : 2,
                  top: 2,
                  width: 18,
                  height: 18,
                  child: const DecoratedBox(
                    decoration: BoxDecoration(
                      color: Color(0xFFFFFFFF),
                      shape: BoxShape.circle,
                      boxShadow: [BoxShadow(color: Color(0x66000000), blurRadius: 3, offset: Offset(0, 1))],
                    ),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: 8),
          Flexible(child: Text(label, style: ts(14))),
        ],
      ),
    ),
  );
}

/// A one-line text field, the site's `.text-input`. What was typed is handed
/// to [onCommit] once, when the keyboard's "done" is pressed or the field is
/// left, and only if it differs from [initial].
/// What a field of a form holds.
enum FieldKind {
  text,
  givenName([AutofillHints.givenName]),
  email([AutofillHints.email]),
  password([AutofillHints.password], true),
  newPassword([AutofillHints.newPassword], true);

  const FieldKind([this.hints, this.secret = false]);

  final List<String>? hints;
  final bool secret;
}

class AppTextField extends StatefulWidget {
  const AppTextField({
    super.key,
    required this.initial,
    required this.onCommit,
    this.maxLength,
    this.label,
    this.autofocus = false,
    this.onLeave,
    this.onChanged,
    this.digits = false,
    this.placeholder,
    this.search = false,
    this.kind = FieldKind.text,
    this.padding = const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
  });

  final String initial;
  final ValueChanged<String> onCommit;
  final int? maxLength;
  final String? label;
  final bool autofocus;

  /// Called when the field is left, whether or not anything was typed.
  final VoidCallback? onLeave;

  /// Told what the field holds as it is typed.
  final ValueChanged<String>? onChanged;

  /// A field for a whole number: the keyboard has digits only, and a tap
  /// anywhere else leaves the field, since that keyboard has no "done".
  final bool digits;

  /// Shown, greyed, while the field is empty.
  final String? placeholder;

  /// A field to search with: the keyboard's key says so, and the first
  /// letter comes capital as in the browser's own search fields.
  final bool search;

  /// An address, a password or a name in a sign-in form: the keyboard and
  /// the phone's password manager know which.
  final FieldKind kind;
  final EdgeInsets padding;

  @override
  State<AppTextField> createState() => _AppTextFieldState();
}

class _AppTextFieldState extends State<AppTextField> {
  late final _text = TextEditingController(text: widget.initial);
  final _focus = FocusNode();
  final _editable = GlobalKey<EditableTextState>();
  bool _committed = false;

  /// Something was typed since the field was last kept.
  bool _typed = false;

  @override
  void initState() {
    super.initState();
    _focus.addListener(_focusChanged);
  }

  @override
  void didUpdateWidget(AppTextField old) {
    super.didUpdateWidget(old);
    // A value changed elsewhere (a sync, signing out) shows unless the
    // person is typing in the field.
    if (widget.initial != old.initial && !_focus.hasFocus && !_typed) _text.text = widget.initial;
  }

  void _focusChanged() {
    if (_focus.hasFocus) {
      _committed = false; // a field of a form is typed in again and again
    } else {
      _commit();
      widget.onLeave?.call();
    }
    if (mounted) setState(() {});
  }

  void _commit() {
    if (_committed || !_typed) return;
    _committed = true;
    _typed = false;
    if (_text.text != widget.initial) widget.onCommit(_text.text);
  }

  @override
  void dispose() {
    _focus.removeListener(_focusChanged);
    _commit(); // a field taken away while still focused keeps what was typed
    _focus.dispose();
    _text.dispose();
    super.dispose();
  }

  RenderEditable get _render => _editable.currentState!.renderEditable;

  @override
  Widget build(BuildContext context) {
    final focused = _focus.hasFocus;
    return Semantics(
      label: widget.label,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: (details) => _render.handleTapDown(details),
        onTap: () {
          _focus.requestFocus();
          _render.selectPosition(cause: SelectionChangedCause.tap);
          _editable.currentState!.requestKeyboard();
        },
        child: Stack(
          clipBehavior: Clip.none,
          children: [
            Container(
              padding: widget.padding,
              decoration: BoxDecoration(
                color: Palette.bg,
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: focused ? const Color(0x00000000) : Palette.line),
              ),
              child: Stack(
                children: [
                  if (widget.placeholder != null)
                    ListenableBuilder(
                      listenable: _text,
                      builder: (context, _) => _text.text.isEmpty
                          ? ExcludeSemantics(
                              child: Text(
                                widget.placeholder!,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                // Pale enough to read as an example, not as
                                // something already typed.
                                style: ts(16, color: Palette.muted.withValues(alpha: .45)),
                              ),
                            )
                          : const SizedBox(),
                    ),
                  EditableText(
                    key: _editable,
                    controller: _text,
                    focusNode: _focus,
                    autofocus: widget.autofocus,
                    style: ts(16),
                    cursorColor: Palette.accent,
                    backgroundCursorColor: Palette.muted,
                    selectionColor: Palette.accent.withValues(alpha: .35),
                    keyboardAppearance: Brightness.dark,
                    textInputAction: widget.search ? TextInputAction.search : TextInputAction.done,
                    textCapitalization: widget.search ? TextCapitalization.sentences : TextCapitalization.none,
                    keyboardType: widget.digits
                        ? TextInputType.number
                        : widget.kind == FieldKind.email
                        ? TextInputType.emailAddress
                        : TextInputType.text,
                    obscureText: widget.kind.secret,
                    autocorrect: widget.kind == FieldKind.text,
                    enableSuggestions: widget.kind == FieldKind.text,
                    autofillHints: widget.kind.hints,
                    rendererIgnoresPointer: true,
                    inputFormatters: [
                      if (widget.digits) FilteringTextInputFormatter.digitsOnly,
                      if (widget.maxLength != null) LengthLimitingTextInputFormatter(widget.maxLength),
                    ],
                    onChanged: (text) {
                      _typed = true;
                      widget.onChanged?.call(text);
                    },
                    onTapOutside: widget.digits ? (_) => _focus.unfocus() : null,
                    onSubmitted: (_) => _focus.unfocus(),
                  ),
                ],
              ),
            ),
            if (focused)
              // The focus ring sits just outside the field, as an outline does.
              Positioned(
                left: -2,
                top: -2,
                right: -2,
                bottom: -2,
                child: IgnorePointer(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(14),
                      border: Border.all(color: Palette.accent, width: 2),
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

/// Sets a text with the site's fractional `line-height`. The text engine
/// rounds every line to a whole pixel, so a paragraph with lines of 17.55
/// comes out with lines of 18, and it puts the letters of such a line at a
/// rounded height of its own; this moves each line to where Safari has it,
/// and takes the height the site's lines take.
class ExactLines extends SingleChildRenderObjectWidget {
  const ExactLines({super.key, required this.size, required this.height, required Widget super.child});

  /// The font size of the text and its `line-height`, as given to [ts].
  final double size;
  final double height;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderExactLines(size, height);

  @override
  void updateRenderObject(BuildContext context, covariant RenderObject renderObject) =>
      (renderObject as _RenderExactLines).set(size, height);
}

class _RenderExactLines extends RenderShiftedBox {
  _RenderExactLines(this._size, this._height) : super(null);

  double _size;
  double _height;
  void set(double size, double height) {
    if (size == _size && height == _height) return;
    _size = size;
    _height = height;
    markNeedsLayout();
  }

  /// The height of one line on the site, and the one the engine gives it.
  double get _line => _size * _height;
  double get _drawn => _line.roundToDouble();

  double _exact(double height) => (height / _drawn).round() * _line;

  @override
  double computeMinIntrinsicHeight(double width) => _exact(super.computeMinIntrinsicHeight(width));

  @override
  double computeMaxIntrinsicHeight(double width) => _exact(super.computeMaxIntrinsicHeight(width));

  @override
  Size computeDryLayout(BoxConstraints constraints) {
    final drawn = child!.getDryLayout(constraints.copyWith(minHeight: 0, maxHeight: double.infinity));
    return constraints.constrain(Size(drawn.width, _exact(drawn.height)));
  }

  @override
  void performLayout() {
    final child = this.child!;
    child.layout(constraints.copyWith(minHeight: 0, maxHeight: double.infinity), parentUsesSize: true);
    size = constraints.constrain(Size(child.size.width, _exact(child.size.height)));
    // Where the first line sits; the others follow in paint. The engine draws
    // the letters on a whole pixel, though it reports the fraction.
    final safari = safariBaseline(_size, _line);
    final engine = child.getDistanceToBaseline(TextBaseline.alphabetic, onlyReal: true);
    final shift = safari == null || engine == null ? 0.0 : safari - engine.roundToDouble();
    (child.parentData! as BoxParentData).offset = Offset(0, shift);
  }

  @override
  void paint(PaintingContext context, Offset offset) {
    final child = this.child!;
    final lines = (child.size.height / _drawn).round();
    if (lines <= 1) return super.paint(context, offset);
    final shift = (child.parentData! as BoxParentData).offset.dy;
    for (var i = 0; i < lines; i++) {
      // One line of the text at a time: the band the engine drew it in, moved
      // to its exact place. Nothing is cut above the first or below the last.
      final top = offset.dy + shift + i * _line;
      context.canvas
        ..save()
        ..clipRect(
          Rect.fromLTRB(
            offset.dx - 2,
            i == 0 ? top - _line : top,
            offset.dx + size.width + 2,
            i == lines - 1 ? top + _drawn + _line : top + _drawn,
          ),
        );
      context.paintChild(child, offset + Offset(0, shift + i * (_line - _drawn)));
      context.canvas.restore();
    }
  }
}
