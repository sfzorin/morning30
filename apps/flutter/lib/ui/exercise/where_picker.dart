/// The choice of days a change applies to: today, every day, or days picked
/// on a grid of the cycle (the site's `wherePicker`).
library;

import 'package:flutter/widgets.dart';

import '../../content/edit.dart';
import '../../content/workout.dart';
import '../../i18n/strings.dart';
import '../theme.dart';
import '../widgets.dart';

enum WhereMode { today, all, pick }

class Where {
  const Where({this.mode = WhereMode.today, this.picked = const {}});

  final WhereMode mode;

  /// The days marked on the grid; they are remembered while another mode
  /// is chosen.
  final Set<int> picked;

  /// The days a change touches when the cycle stands at [today].
  Days days(int today) => switch (mode) {
    WhereMode.today => Days.one(today),
    WhereMode.all => const Days.all(),
    WhereMode.pick => Days.only(picked.toList()..sort()),
  };
}

class WherePicker extends StatelessWidget {
  const WherePicker({super.key, required this.strings, required this.where, required this.onChanged});

  final Strings strings;
  final Where where;
  final ValueChanged<Where> onChanged;

  @override
  Widget build(BuildContext context) {
    final s = strings;
    const modes = [(WhereMode.today, 'days.today'), (WhereMode.all, 'days.all'), (WhereMode.pick, 'days.pick')];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SegRow(
          children: [
            for (final (mode, key) in modes)
              Seg(
                label: s.t(key),
                on: where.mode == mode,
                padding: 9,
                onTap: () => onChanged(Where(mode: mode, picked: where.picked)),
              ),
          ],
        ),
        if (where.mode == WhereMode.pick)
          for (var first = 1; first <= totalDays; first += 6)
            Padding(
              padding: EdgeInsets.only(top: first == 1 ? 8 : 6),
              child: SegRow(
                children: [
                  for (var d = first; d < first + 6; d++)
                    Seg(
                      label: '$d',
                      on: where.picked.contains(d),
                      padding: 8,
                      onTap: () => onChanged(
                        Where(
                          mode: WhereMode.pick,
                          picked: where.picked.contains(d) ? ({...where.picked}..remove(d)) : {...where.picked, d},
                        ),
                      ),
                    ),
                ],
              ),
            ),
      ],
    );
  }
}

/// Buttons of equal width side by side; all as tall as the tallest.
class SegRow extends StatelessWidget {
  const SegRow({super.key, required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => IntrinsicHeight(
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, child) in children.indexed) ...[if (i > 0) const SizedBox(width: 6), Expanded(child: child)],
      ],
    ),
  );
}

/// One choice of a row; the chosen one is outlined.
class Seg extends StatelessWidget {
  const Seg({super.key, required this.label, required this.on, required this.padding, required this.onTap});

  final String label;
  final bool on;
  final double padding;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Semantics(
      selected: on,
      child: Container(
        alignment: Alignment.center,
        padding: EdgeInsets.symmetric(vertical: padding, horizontal: padding == 9 ? 4 : 0),
        decoration: BoxDecoration(
          color: on ? Palette.card2 : Palette.card,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: on ? Palette.accent : Palette.line, width: on ? 2 : 1),
        ),
        child: Text(
          label,
          textAlign: TextAlign.center,
          style: ts(14, weight: on ? FontWeight.w700 : FontWeight.w400),
        ),
      ),
    ),
  );
}
