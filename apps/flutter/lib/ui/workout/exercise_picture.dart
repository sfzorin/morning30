/// The picture of an exercise on its white card: a still, or one frame of
/// the strip that shows the movement.
library;

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../../content/models.dart';
import '../../workout/session.dart';

const _artFolder = 'assets/content/art/';

class ExercisePicture extends StatelessWidget {
  const ExercisePicture({super.key, required this.art, required this.frame});

  final ArtFile? art;

  /// Which square of the strip is shown, counted from the left.
  final int frame;

  @override
  Widget build(BuildContext context) {
    final art = this.art;
    final Widget picture;
    if (art == null) {
      picture = const SizedBox();
    } else if (!WorkoutSession.hasMotion(art)) {
      picture = Image.asset('$_artFolder${art.still}', fit: BoxFit.contain, excludeFromSemantics: true);
    } else {
      // The strip holds the frames side by side; the card is a window onto one.
      final n = art.frames;
      picture = LayoutBuilder(
        builder: (context, box) => ClipRect(
          child: OverflowBox(
            alignment: Alignment(-1 + 2 * (frame % n) / (n - 1), 0),
            minWidth: box.maxWidth * n,
            maxWidth: box.maxWidth * n,
            minHeight: box.maxHeight,
            maxHeight: box.maxHeight,
            child: Image.asset(
              '$_artFolder${art.strip}',
              fit: BoxFit.fill,
              gaplessPlayback: true,
              excludeFromSemantics: true,
              // A strip that cannot be read leaves the still in its place.
              errorBuilder: (context, _, _) => FractionallySizedBox(
                widthFactor: 1 / n,
                child: Image.asset('$_artFolder${art.still}', fit: BoxFit.contain, excludeFromSemantics: true),
              ),
            ),
          ),
        ),
      );
    }
    return ColoredBox(color: const Color(0xFFFFFFFF), child: picture);
  }
}

/// The arrow of a reaction signal; it points left until flipped.
class ReactionArrow extends StatelessWidget {
  const ReactionArrow({super.key, required this.size, required this.color});

  final double size;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final hex = '#${(color.toARGB32() & 0xFFFFFF).toRadixString(16).padLeft(6, '0')}';
    return SvgPicture.string(
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="$hex" '
      'stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">'
      '<path d="M19 12H5"/><path d="M11 18l-6-6 6-6"/></svg>',
      width: size,
      height: size,
      excludeFromSemantics: true,
    );
  }
}
