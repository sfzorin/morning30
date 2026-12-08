/// The outline icons, the streak flame and the mark of the app, drawn from
/// the same shapes as the site (segments/pages/icons.gox, logo.gox).
library;

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

const _shapes = {
  'back': '<path d="M5 12h14"/><path d="M5 12l6 6"/><path d="M5 12l6-6"/>',
  'prev': '<path d="M15 6l-6 6 6 6"/>',
  'next': '<path d="M9 6l6 6-6 6"/>',
  'expand': '<path d="M6 9l6 6 6-6"/>',
  'to': '<path d="M5 12h14"/><path d="M13 6l6 6-6 6"/>',
  'check': '<path d="M5 12l5 5L20 7"/>',
  'up': '<path d="M12 19V5"/><path d="M6 11l6-6 6 6"/>',
  'down': '<path d="M12 5v14"/><path d="M6 13l6 6 6-6"/>',
  'close': '<path d="M18 6L6 18"/><path d="M6 6l12 12"/>',
  'plus': '<path d="M12 5v14"/><path d="M5 12h14"/>',
  'minus': '<path d="M5 12h14"/>',
  'edit': '<path d="M4 20h4L18.5 9.5a2.83 2.83 0 0 0-4-4L4 16v4"/><path d="M13.5 6.5l4 4"/>',
  'star': '<path d="M12 17.75l-6.17 3.25 1.18-6.88-5-4.87 6.9-1L12 2l3.09 6.25 6.9 1-5 4.87 1.18 6.88z"/>',
  'info': '<circle cx="12" cy="12" r="9"/><path d="M12 8h.01"/><path d="M11 12h1v4h1"/>',
  'replace': '<path d="M7 10h14l-4-4"/><path d="M17 14H3l4 4"/>',
  'sparkles':
      '<path d="M16 18a2 2 0 0 1 2 2a2 2 0 0 1 2-2a2 2 0 0 1-2-2a2 2 0 0 1-2 2"/>'
      '<path d="M16 6a2 2 0 0 1 2 2a2 2 0 0 1 2-2a2 2 0 0 1-2-2a2 2 0 0 1-2 2"/>'
      '<path d="M9 18a6 6 0 0 1 6-6a6 6 0 0 1-6-6a6 6 0 0 1-6 6a6 6 0 0 1 6 6"/>',
  'settings':
      '<path d="M4 6h8"/><path d="M16 6h4"/><circle cx="14" cy="6" r="2"/>'
      '<path d="M4 12h2"/><path d="M10 12h10"/><circle cx="8" cy="12" r="2"/>'
      '<path d="M4 18h11"/><path d="M19 18h1"/><circle cx="17" cy="18" r="2"/>',
};

/// Arrows that point the other way in right-to-left languages.
const _mirrored = {'back', 'prev', 'next', 'replace', 'to'};

String _hex(Color c) {
  final v = c.toARGB32() & 0xFFFFFF;
  return '#${v.toRadixString(16).padLeft(6, '0')}';
}

/// A small outline icon on a 24×24 grid.
class AppIcon extends StatelessWidget {
  const AppIcon(this.name, {super.key, this.size = 20, required this.color, this.filled = false, this.stroke = 2});

  final String name;
  final double size;
  final Color color;
  final bool filled;

  /// The width of the lines on the 24×24 grid.
  final double stroke;

  @override
  Widget build(BuildContext context) {
    final ink = _hex(color);
    final picture = SvgPicture.string(
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="${filled ? ink : 'none'}" '
      'stroke="$ink" stroke-width="$stroke" stroke-linecap="round" stroke-linejoin="round">${_shapes[name]}</svg>',
      width: size,
      height: size,
      excludeFromSemantics: true,
    );
    if (_mirrored.contains(name) && Directionality.of(context) == TextDirection.rtl) {
      return Transform.flip(flipX: true, child: picture);
    }
    return picture;
  }
}

/// The streak flame: three layers of fire.
class FlameMark extends StatelessWidget {
  const FlameMark({super.key, required this.size});

  final double size;

  static const _svg =
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">'
      '<path d="M12 1C14.5 5.5 20 8.5 20 15A8 8 0 0 1 4 15C4 11.5 5.8 9.4 7.4 7.8C7.6 10 8.6 11.4 9.8 12C9.4 8.4 10.2 4.2 12 1Z" fill="#ef4444"/>'
      '<path d="M12.4 7.5C14.2 10.3 17 12.2 17 16A5 5 0 0 1 7 16C7 14 8 12.6 9.2 11.6C9.5 13 10.2 13.8 11 14.2C10.9 12 11.3 9.6 12.4 7.5Z" fill="#fb923c"/>'
      '<path d="M12 13C13.4 14.4 14.4 15.6 14.4 17.2A2.4 2.4 0 0 1 9.6 17.2C9.6 15.8 10.6 14.5 12 13Z" fill="#fde047"/>'
      '</svg>';

  @override
  Widget build(BuildContext context) => SvgPicture.string(_svg, width: size, height: size, excludeFromSemantics: true);
}
