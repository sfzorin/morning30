/// Colours, type and sizes of the app: the same values as the site's
/// stylesheet (assets/style.css), in logical pixels.
library;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

abstract final class Palette {
  static const bg = Color(0xFF0F172A);
  static const card = Color(0xFF1E293B);
  static const card2 = Color(0xFF273449);
  static const fg = Color(0xFFF1F5F9);
  static const muted = Color(0xFF94A3B8);
  static const accent = Color(0xFFFB923C);
  static const accent2 = Color(0xFFF97316);
  static const ok = Color(0xFF34D399);
  static const danger = Color(0xFFF87171);

  /// The yellow and the bright green of the zones of a fitness result.
  static const warn = Color(0xFFFBBF24);
  static const high = Color(0xFF10B981);
  static const line = Color(0xFF334155);

  /// Text on the orange buttons.
  static const onAccent = Color(0xFF1F1300);
}

/// The corner radius of cards.
const cardRadius = 18.0;

/// Content never grows wider than this, on a tablet or a desktop window.
const maxContentWidth = 480.0;

bool get _apple => defaultTargetPlatform == TargetPlatform.iOS || defaultTargetPlatform == TargetPlatform.macOS;

/// A text style of the app at a size in logical pixels.
///
/// On Apple devices the site is drawn by Safari with the system typeface,
/// which tightens or loosens the letters by size and gives each size its own
/// line height. Flutter does neither by itself, so both are applied here from
/// values measured in Safari; text then takes the same width and height as on
/// the site. [spacing] and [height] are the stylesheet's own `letter-spacing`
/// and `line-height`, when it sets them.
TextStyle ts(
  double size, {
  FontWeight weight = FontWeight.w400,
  Color color = Palette.fg,
  double spacing = 0,
  double? height,
}) {
  if (!_apple) {
    return TextStyle(
      fontSize: size,
      fontWeight: weight,
      color: color,
      letterSpacing: spacing == 0 ? null : spacing,
      height: height,
      leadingDistribution: TextLeadingDistribution.even,
      decoration: TextDecoration.none,
    );
  }
  return TextStyle(
    // The typeface has a cut for small text and one for headings.
    fontFamily: size < 20 ? 'CupertinoSystemText' : 'CupertinoSystemDisplay',
    fontSize: size,
    fontWeight: weight,
    color: color,
    letterSpacing: _tracking(size) + spacing,
    height: height ?? _safariLine(size) / size,
    leadingDistribution: TextLeadingDistribution.even,
    decoration: TextDecoration.none,
  );
}

/// Size to the spacing Safari adds between letters, in logical pixels.
const _trackingBySize = <(double, double)>[
  (10, .12),
  (11, .07),
  (12, 0),
  (13, -.08),
  (14, -.15),
  (15, -.23),
  (16, -.31),
  (17, -.43),
  (18, -.48), (19, -.52),
  // From here the heading cut of the typeface is used.
  (20, .20),
  (21, .21),
  (22, .245),
  (23, .23),
  (24, .26),
  (25, .29),
  (26, .32),
  (27, .34),
  (28, .38),
  (30, .40),
  (32, .40),
  (34, .38),
  (36, .37),
  (44, .37),
  (48, .35),
  (56, .30),
  (64, .22), (72, .10), (96, 0),
];

double _tracking(double size) {
  final t = _trackingBySize;
  if (size <= t.first.$1) return t.first.$2;
  for (var i = 1; i < t.length; i++) {
    final (s1, v1) = t[i];
    if (size > s1) continue;
    final (s0, v0) = t[i - 1];
    // The two cuts meet at 20: never blend the spacing of one into the other.
    if (s0 < 20 && s1 >= 20) return size < 20 ? v0 : v1;
    return v0 + (v1 - v0) * (size - s0) / (s1 - s0);
  }
  return t.last.$2;
}

/// The height Safari gives a line of text of each whole size from 10 to 40.
const _safariLines = [
  13,
  14,
  15,
  17,
  18,
  19,
  20,
  22,
  23,
  24,
  25,
  26,
  27,
  28,
  29,
  31,
  32,
  33,
  34,
  35,
  37,
  38,
  39,
  40,
  42,
  43,
  44,
  45,
  47,
  48,
  49,
];

double _safariLine(double size) {
  final whole = size.round();
  if (whole == size && whole >= 10 && whole <= 40) return _safariLines[whole - 10].toDouble();
  return (size * 1.193).roundToDouble() + 1;
}

/// How far below the top of a line of [line] logical pixels Safari draws the
/// letters' baseline for text of [size]: it takes the typeface's ascent and
/// descent rounded up to whole pixels, which is also where the line heights
/// above come from. Null where the site is not drawn by Safari.
double? safariBaseline(double size, double line) {
  if (!_apple) return null;
  final ascent = (size * 1950 / 2048).ceilToDouble();
  final descent = (size * 494 / 2048).ceilToDouble();
  return (line - ascent - descent) / 2 + ascent;
}

/// The orange gradient of primary buttons, drawn at 135 degrees.
const accentColors = [Palette.accent, Palette.accent2];

/// The width Safari draws a border of [width] CSS pixels with: whole device
/// pixels, rounded down, so 1.5 becomes 1⅓ on a 3× screen and 1 on a 2× one.
double borderWidth(BuildContext context, double width) {
  final ratio = MediaQuery.devicePixelRatioOf(context);
  final snapped = (width * ratio).floorToDouble() / ratio;
  return snapped > 0 ? snapped : width;
}
