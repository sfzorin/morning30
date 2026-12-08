/// A field holding one choice out of a list, the site's `<select>`: a tap
/// opens the list next to the field.
library;

import 'dart:math' as math;

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import 'icons.dart';
import 'theme.dart';
import 'widgets.dart';

/// One line of the list: a choice, or the heading of a group of choices.
class SelectOption<T extends Object> {
  const SelectOption(T this.value, this.label);
  const SelectOption.heading(this.label) : value = null;

  final T? value;
  final String label;

  bool get heading => value == null;
}

/// How the closed field looks.
enum SelectLook {
  /// Grey with text of the page's size, the site's `.preview-day-select`.
  day,

  /// Dark with slightly smaller text, the site's `.lang-select`.
  plain,
}

class SelectField<T extends Object> extends StatelessWidget {
  const SelectField({
    super.key,
    required this.label,
    required this.options,
    required this.onPick,
    this.selected,
    this.look = SelectLook.plain,
    this.name,
  });

  /// What the closed field shows.
  final String label;
  final List<SelectOption<T>> options;
  final ValueChanged<T> onPick;
  final T? selected;
  final SelectLook look;

  /// Read by screen readers before the choice.
  final String? name;

  static const _chevron =
      '<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8" fill="none" '
      'stroke="#94a3b8" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">'
      '<path d="M1 1.5 6 6.5 11 1.5"/></svg>';

  Future<void> _open(BuildContext context) async {
    final box = context.findRenderObject()! as RenderBox;
    final anchor = box.localToGlobal(Offset.zero) & box.size;
    final picked = await Navigator.of(context).push(
      PageRouteBuilder<T>(
        opaque: false,
        barrierDismissible: true,
        barrierColor: const Color(0x8C000000),
        pageBuilder: (context, _, _) => _Menu<T>(anchor: anchor, options: options, selected: selected),
      ),
    );
    if (picked != null) onPick(picked);
  }

  @override
  Widget build(BuildContext context) {
    final day = look == SelectLook.day;
    return Semantics(
      label: name,
      child: Pressable(
        onTap: () => _open(context),
        child: Container(
          constraints: BoxConstraints(minHeight: day ? 44 : 0),
          padding: day
              ? const EdgeInsetsDirectional.fromSTEB(12, 6, 13, 6)
              : const EdgeInsetsDirectional.fromSTEB(14, 10, 13, 10),
          decoration: BoxDecoration(
            color: day ? Palette.card2 : Palette.bg,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: Palette.line),
          ),
          child: Row(
            children: [
              Expanded(
                child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: ts(day ? 16 : 15)),
              ),
              const SizedBox(width: 11),
              SvgPicture.string(_chevron, width: 12, height: 8, excludeFromSemantics: true),
            ],
          ),
        ),
      ),
    );
  }
}

/// The list of a field, opened next to it.
class _Menu<T extends Object> extends StatelessWidget {
  const _Menu({required this.anchor, required this.options, required this.selected});

  final Rect anchor;
  final List<SelectOption<T>> options;
  final T? selected;

  static const _row = 44.0;
  static const _heading = 34.0;

  double _extent(int i) => options[i].heading ? _heading : _row;

  @override
  Widget build(BuildContext context) {
    final screen = MediaQuery.sizeOf(context);
    final safe = MediaQuery.paddingOf(context);
    final below = screen.height - safe.bottom - 16 - (anchor.bottom + 6);
    final above = anchor.top - 6 - safe.top - 16;
    // Under the field when at least six choices fit there, else above it.
    final under = below >= _row * 6 || below >= above;
    var all = 0.0;
    var before = 0.0;
    for (var i = 0; i < options.length; i++) {
      if (options[i].value == selected && selected != null) before = all;
      all += _extent(i);
    }
    // Half a row at the edge shows that the list scrolls.
    final height = math.min(all, math.min(under ? below : above, _row * 8.5));
    final offset = (before - (height - _row) / 2).clamp(0.0, all - height);
    return Stack(
      children: [
        Positioned(
          left: anchor.left,
          width: anchor.width,
          top: under ? anchor.bottom + 6 : null,
          bottom: under ? null : screen.height - anchor.top + 6,
          height: height,
          child: Container(
            clipBehavior: Clip.antiAlias,
            decoration: BoxDecoration(
              color: Palette.card2,
              borderRadius: BorderRadius.circular(14),
              border: Border.all(color: Palette.line),
            ),
            child: ListView.builder(
              controller: ScrollController(initialScrollOffset: offset),
              padding: EdgeInsets.zero,
              itemExtentBuilder: (i, _) => i < options.length ? _extent(i) : null,
              itemCount: options.length,
              itemBuilder: (context, i) {
                final option = options[i];
                if (option.heading) {
                  return Padding(
                    padding: const EdgeInsets.fromLTRB(12, 8, 12, 0),
                    child: Align(
                      alignment: AlignmentDirectional.centerStart,
                      child: Text(
                        option.label,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: ts(12, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
                      ),
                    ),
                  );
                }
                final on = option.value == selected;
                final label = Text(
                  option.label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: ts(
                    16,
                    weight: on ? FontWeight.w700 : FontWeight.w400,
                    color: on ? Palette.accent : Palette.fg,
                  ),
                );
                return Pressable(
                  onTap: () => Navigator.of(context).pop(option.value),
                  click: true,
                  child: on
                      // The chosen line: a soft plate with a check at its end.
                      ? Padding(
                          padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 3),
                          child: DecoratedBox(
                            decoration: BoxDecoration(
                              color: Palette.accent.withValues(alpha: .14),
                              borderRadius: BorderRadius.circular(9),
                            ),
                            child: Padding(
                              padding: const EdgeInsets.symmetric(horizontal: 7),
                              child: Row(
                                children: [
                                  Expanded(child: label),
                                  const SizedBox(width: 8),
                                  const AppIcon('check', size: 18, color: Palette.accent, stroke: 2.6),
                                ],
                              ),
                            ),
                          ),
                        )
                      : Padding(
                          padding: const EdgeInsets.symmetric(horizontal: 12),
                          child: Align(alignment: AlignmentDirectional.centerStart, child: label),
                        ),
                );
              },
            ),
          ),
        ),
      ],
    );
  }
}
