/// An exercise in full: its picture for any of the four figures, what it is
/// for, how to do it, what is right and the usual mistakes (the site's
/// `exerciseCard`).
library;

import 'package:flutter/widgets.dart';

import '../../content/models.dart';
import '../../i18n/strings.dart';
import '../theme.dart';
import '../widgets.dart';

const artFolder = 'assets/content/art/';
const _figures = [('m', 'sex.male'), ('f', 'sex.female'), ('b', 'sex.boy'), ('g', 'sex.girl')];

class ExerciseCard extends StatelessWidget {
  const ExerciseCard({
    super.key,
    required this.strings,
    required this.def,
    required this.text,
    required this.figure,
    required this.onFigure,
  });

  final Strings strings;
  final ExerciseDef? def;
  final ExerciseText text;

  /// Whose picture is shown; choosing another here changes only what this
  /// screen shows.
  final String figure;
  final ValueChanged<String> onFigure;

  @override
  Widget build(BuildContext context) {
    final s = strings;
    final art = def?.art[figure];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (art != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(14),
              child: ColoredBox(
                color: Palette.card,
                child: LayoutBuilder(
                  builder: (context, box) => SizedBox(
                    height: box.maxWidth < 260 ? box.maxWidth : 260,
                    child: Image.asset(
                      '$artFolder${art.still}',
                      fit: BoxFit.contain,
                      semanticLabel: text.name,
                      gaplessPlayback: true,
                    ),
                  ),
                ),
              ),
            ),
          ),
        Padding(
          padding: EdgeInsets.only(top: art == null ? 2 : 0, bottom: 14),
          child: Semantics(
            label: s.t('settings.sex'),
            container: true,
            child: IntrinsicHeight(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (i, (code, name)) in _figures.indexed) ...[
                    if (i > 0) const SizedBox(width: 7),
                    Expanded(
                      child: FigureTile(
                        figure: code,
                        name: s.t(name),
                        selected: code == figure,
                        onTap: () => onFigure(code),
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
        if (text.desc.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 16),
            child: Text(text.desc, style: ts(15, height: 1.4)),
          ),
        if (text.howTo.isNotEmpty)
          _Section(
            title: s.upper(s.t('library.howto')),
            // A numbered list keeps the browser's own margins around it.
            gap: 16,
            children: [for (final (i, line) in text.howTo.indexed) _Line(marker: '${i + 1}.', indent: 40, text: line)],
          ),
        if (text.correct.isNotEmpty)
          _Section(
            title: s.upper(s.t('library.correct')),
            between: 4,
            children: [for (final line in text.correct) _Line(indent: 18, text: line, color: Palette.ok)],
          ),
        if (text.wrong.isNotEmpty)
          _Section(
            title: s.upper(s.t('library.mistakes')),
            between: 4,
            children: [for (final line in text.wrong) _Line(indent: 18, text: line, color: const Color(0xFFFBBF24))],
          ),
      ],
    );
  }
}

/// One of the four figures: a man, a woman, a boy or a girl.
class FigureTile extends StatelessWidget {
  const FigureTile({super.key, required this.figure, required this.name, required this.selected, required this.onTap});

  final String figure;
  final String name;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Semantics(
      selected: selected,
      child: Container(
        padding: const EdgeInsets.all(3),
        decoration: BoxDecoration(
          color: Palette.card2,
          borderRadius: BorderRadius.circular(13),
          border: Border.all(color: selected ? Palette.accent : const Color(0x00000000), width: 2),
        ),
        child: Column(
          children: [
            AspectRatio(
              aspectRatio: 1,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: ColoredBox(
                  color: const Color(0xFFFFFFFF),
                  child: Stack(
                    fit: StackFit.expand,
                    children: [
                      Image.asset(
                        'assets/content/characters/$figure-front.webp',
                        fit: BoxFit.contain,
                        excludeFromSemantics: true,
                      ),
                      if (selected)
                        PositionedDirectional(
                          top: 4,
                          end: 4,
                          child: Container(
                            width: 18,
                            height: 18,
                            alignment: Alignment.center,
                            decoration: const BoxDecoration(color: Palette.accent, shape: BoxShape.circle),
                            child: ExcludeSemantics(
                              child: Text(
                                '✓',
                                style: ts(12, weight: FontWeight.w800, color: Palette.onAccent),
                              ),
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ),
            Expanded(
              child: Center(
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(1, 6, 1, 4),
                  child: ExactLines(
                    size: 12,
                    height: 1.2,
                    child: Text(
                      name,
                      textAlign: TextAlign.center,
                      style: ts(
                        12,
                        weight: FontWeight.w600,
                        height: 1.2,
                      ).copyWith(fontVariations: const [FontVariation('wght', 650)]),
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    ),
  );
}

/// A titled list of the card.
class _Section extends StatelessWidget {
  const _Section({required this.title, required this.children, this.gap = 6, this.between = 0});

  final String title;
  final List<Widget> children;

  /// The space under the title, and between the lines of the list.
  final double gap;
  final double between;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 16),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: EdgeInsets.only(bottom: gap),
          child: Text(
            title,
            style: ts(13, weight: FontWeight.w700, spacing: .6, color: Palette.muted),
          ),
        ),
        for (final (i, child) in children.indexed)
          Padding(
            padding: EdgeInsets.only(top: i == 0 ? 0 : between),
            child: child,
          ),
      ],
    ),
  );
}

/// A line of a list with its number, or with a dot when it has none.
class _Line extends StatelessWidget {
  const _Line({required this.text, required this.indent, this.marker, this.color = Palette.fg});

  final String text;
  final double indent;
  final String? marker;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final style = ts(15, height: 1.35, color: color);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: indent,
          child: marker != null
              ? Padding(
                  padding: const EdgeInsetsDirectional.only(end: 4),
                  child: ExactLines(
                    size: 15,
                    height: 1.35,
                    // The browser numbers a list with digits of one width.
                    child: Text(
                      marker!,
                      textAlign: TextAlign.end,
                      style: style.copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
                    ),
                  ),
                )
              : Padding(
                  // The dot of a list sits in the middle of the first line.
                  padding: const EdgeInsetsDirectional.only(start: 1, top: (20.25 - 5.5) / 2 + .5),
                  child: Align(
                    alignment: AlignmentDirectional.topStart,
                    child: SizedBox(
                      width: 5.5,
                      height: 5.5,
                      child: DecoratedBox(
                        decoration: BoxDecoration(color: color, shape: BoxShape.circle),
                      ),
                    ),
                  ),
                ),
        ),
        Expanded(
          child: ExactLines(size: 15, height: 1.35, child: Text(text, style: style)),
        ),
      ],
    );
  }
}
