/// The steps of a workout as the player shows and speaks them: each exercise
/// with its texts, picture and the gentler exercise that may stand in for it.
/// Mirrors the payload the site's workout page builds (segments/pages/workout.gox).
library;

import '../content/models.dart';
import '../i18n/strings.dart';

class PlayerItem {
  const PlayerItem({
    required this.id,
    required this.unit,
    required this.value,
    required this.scale,
    required this.slot,
    required this.perSide,
    required this.round,
    required this.rest,
    required this.name,
    this.hint = '',
    this.warning = '',
    this.art,
    this.reaction,
    this.desc = '',
    this.howTo = const [],
    this.correct = const [],
    this.wrong = const [],
    this.breathing = '',
    this.safety = '',
    required this.voiceStart,
    this.voiceMid = const [],
    required this.voiceLast,
    required this.voiceFinish,
    this.replacement,
  });

  final String id;
  final String unit;

  /// The dose at difficulty 0; the player scales it when [scale] is set.
  final int value;
  final bool scale;
  final String slot;
  final bool perSide;
  final int round;

  /// Seconds of rest after this step.
  final int rest;
  final String name;
  final String hint;
  final String warning;
  final ArtFile? art;
  final Reaction? reaction;
  final String desc;
  final List<String> howTo;
  final List<String> correct;
  final List<String> wrong;
  final String breathing;
  final String safety;
  final String voiceStart;
  final List<String> voiceMid;
  final String voiceLast;
  final String voiceFinish;

  /// The exercise offered instead of this one, already in its place.
  final PlayerItem? replacement;
}

/// Turns a session built at difficulty 0 into the player's steps.
/// [figure] chooses whose pictures are shown ("m", "f", "b" or "g").
List<PlayerItem> buildPlayerItems({
  required Workout base,
  required Map<String, ExerciseDef> library,
  required Map<String, ExerciseText> texts,
  required Strings strings,
  required String figure,
}) {
  final go = strings.t('cue.go');
  final wellDone = strings.t('cue.well_done');
  final five = strings.t('cue.five');
  return [
    for (final it in base.items)
      () {
        final def = library[it.exerciseId];
        final text = texts[it.exerciseId] ?? const ExerciseText();
        final scale = it.slot == Slot.main && !base.fixedDifficulty;
        // An exercise without phrases of its own is led by the common ones.
        final own = text.voiceStart.isNotEmpty;
        final start = own ? text.voiceStart : '';
        final last = own ? text.voiceLast : '';
        final finish = own ? text.voiceFinish : '';

        PlayerItem? replacement;
        final other = def == null || def.replacement.isEmpty ? null : library[def.replacement];
        if (def != null && other != null) {
          final otherText = texts[other.id] ?? const ExerciseText();
          replacement = PlayerItem(
            id: other.id,
            unit: other.unit,
            value: convertValue(def.unit, other.unit, it.value),
            scale: scale,
            slot: it.slot,
            perSide: other.perSide,
            round: it.round,
            rest: it.rest,
            name: otherText.name.isEmpty ? other.id : otherText.name,
            hint: otherText.hint,
            warning: otherText.warning,
            art: other.art[figure],
            reaction: other.reaction,
            voiceStart: go,
            voiceLast: five,
            voiceFinish: wellDone,
          );
        }

        return PlayerItem(
          id: it.exerciseId,
          unit: it.unit,
          value: it.value,
          scale: scale,
          slot: it.slot,
          perSide: it.perSide,
          round: it.round,
          rest: it.rest,
          name: text.name.isEmpty ? it.exerciseId : text.name,
          hint: text.hint,
          warning: text.warning,
          art: def?.art[figure],
          reaction: def?.reaction,
          desc: text.desc,
          howTo: text.howTo,
          correct: text.correct,
          wrong: text.wrong,
          breathing: text.breathing,
          safety: text.safety,
          voiceStart: start.isEmpty ? go : start,
          voiceMid: own ? text.voiceMid : const [],
          voiceLast: last.isEmpty ? five : last,
          voiceFinish: finish.isEmpty ? wellDone : finish,
          replacement: replacement,
        );
      }(),
  ];
}
