/// The content the app carries inside itself, written by the server's own
/// code (cmd/appcontent): ready programs, the exercise library, languages.
library;

import 'dart:convert';

import '../i18n/strings.dart';
import 'fitness.dart';
import 'models.dart';

/// Reads one content file by its path inside the content folder.
typedef ContentReader = Future<String> Function(String path);

/// A ready program as the lists show it; its 30 days are read when needed.
class ReadyProgram {
  const ReadyProgram({
    required this.key,
    required this.category,
    required this.kids,
    required this.title,
    required this.about,
    required this.jumps,
    required this.equipment,
    required this.firstMin,
    required this.peakMin,
  });

  factory ReadyProgram.fromJson(Map<String, dynamic> j) => ReadyProgram(
    key: j['key'] as String,
    category: j['category'] as String,
    kids: j['kids'] as bool? ?? false,
    title: (j['title'] as Map<String, dynamic>).cast<String, String>(),
    about: (j['about'] as Map<String, dynamic>).cast<String, String>(),
    jumps: (j['tags'] as Map<String, dynamic>?)?['jumps'] as bool? ?? false,
    equipment: (j['tags'] as Map<String, dynamic>?)?['equipment'] as bool? ?? false,
    firstMin: j['firstMin'] as int,
    peakMin: j['peakMin'] as int,
  );

  final String key;
  final String category;
  final bool kids;
  final Map<String, String> title;
  final Map<String, String> about;

  /// Whether it has a jumping exercise, and whether it needs more than a mat.
  final bool jumps;
  final bool equipment;

  /// Session length on day 1 and on the peak day, with a newcomer's settings.
  final int firstMin;
  final int peakMin;

  /// Whether the catalog shows the program in a section; the empty category
  /// is the whole catalog.
  bool inCategory(String category) =>
      category.isEmpty || this.category == category || (key == 'kids30' && category == 'start');

  String titleIn(String lang) => _text(title, lang);
  String aboutIn(String lang) => _text(about, lang);

  static String _text(Map<String, String> m, String lang) {
    final s = m[lang];
    return s != null && s.isNotEmpty ? s : m['en'] ?? '';
  }
}

/// The exercises offered instead of one.
class Similar {
  final easier = <ExerciseDef>[];
  final same = <ExerciseDef>[];
  final harder = <ExerciseDef>[];
}

class Content {
  Content._(this._read, Map<String, dynamic> manifest, List<dynamic> exercises, this.fitness)
    : languages = [for (final l in manifest['languages'] as List) Language.fromJson(l as Map<String, dynamic>)],
      defaultProgram = manifest['defaultProgram'] as String,
      popular = (manifest['popular'] as List).cast<String>(),
      categories = (manifest['categories'] as List).cast<String>(),
      programs = [for (final p in manifest['programs'] as List) ReadyProgram.fromJson(p as Map<String, dynamic>)],
      libraryGroups = (manifest['libraryGroups'] as List).cast<String>(),
      library = {for (final e in exercises) (e as Map<String, dynamic>)['id'] as String: ExerciseDef.fromJson(e)};

  static Future<Content> load(ContentReader read) async {
    final manifest = jsonDecode(await read('manifest.json')) as Map<String, dynamic>;
    final exercises = jsonDecode(await read('exercises.json')) as List;
    final fitness = FitnessTables.fromJson(jsonDecode(await read('fitness.json')) as Map<String, dynamic>);
    return Content._(read, manifest, exercises, fitness);
  }

  final ContentReader _read;
  final List<Language> languages;
  final String defaultProgram;

  /// The programs offered on a newcomer's home screen.
  final List<String> popular;
  final List<String> categories;
  final List<ReadyProgram> programs;
  final Map<String, ExerciseDef> library;

  /// The sections of the library, in the order the library shows them.
  final List<String> libraryGroups;

  /// The reference values of the self-test and the weight zones.
  final FitnessTables fitness;

  final _programs = <String, Program>{};
  final _programJson = <String, String>{};
  final _locales = <String, LocaleData>{};
  final _texts = <String, Map<String, ExerciseText>>{};

  Set<String> get languageCodes => {for (final l in languages) l.code};

  Language language(String code) =>
      languages.firstWhere((l) => l.code == code, orElse: () => languages.firstWhere((l) => l.code == 'en'));

  ReadyProgram? ready(String key) {
    for (final p in programs) {
      if (p.key == key) return p;
    }
    return null;
  }

  /// What can stand in for an exercise: the others of its library section
  /// and part of the workout, split into easier, alike and harder.
  Similar similar(String id) {
    final base = library[id];
    final out = Similar();
    if (base == null) return out;
    for (final e in library.values) {
      if (e.id == id || e.group != base.group || e.slot != base.slot) continue;
      (e.difficulty < base.difficulty
              ? out.easier
              : e.difficulty > base.difficulty
              ? out.harder
              : out.same)
          .add(e);
    }
    return out;
  }

  /// The library as its screen lists it: one section or all of them (the
  /// empty [group]), only what has [query] in its name or its code, without
  /// the jumping exercises when [noJumps] is set. Section follows section;
  /// inside one the exercises keep the library's own order.
  List<ExerciseDef> libraryList(
    Map<String, ExerciseText> names, {
    String group = '',
    String query = '',
    bool noJumps = false,
  }) {
    final q = _lower(query.trim());
    final out = [
      for (final e in library.values)
        if ((group.isEmpty || e.group == group) &&
            !(noJumps && e.jumps) &&
            (q.isEmpty || _lower(names[e.id]?.name ?? '').contains(q) || _lower(e.id).contains(q)))
          e,
    ];
    // Sections are few, so gathering them one by one keeps the order inside.
    return [
      for (final g in libraryGroups)
        for (final e in out)
          if (e.group == g) e,
    ];
  }

  /// Small letters as the server makes them: one for one, so the dotted
  /// capital I of Turkish becomes a plain "i".
  static String _lower(String s) => s.replaceAll('\u0130', 'i').toLowerCase();

  /// A ready program as the server writes it: what a selected program
  /// starts as a copy of.
  Future<String> programJson(String key) async => _programJson[key] ??= await _read('programs/$key.json');

  /// The 30 days of a ready program.
  Future<Program> program(String key) async =>
      _programs[key] ??= Program.fromJson(jsonDecode(await programJson(key)) as Map<String, dynamic>);

  Future<LocaleData> locale(String code) async =>
      _locales[code] ??= LocaleData.fromJson(jsonDecode(await _read('i18n/$code.json')) as Map<String, dynamic>);

  /// The names, technique cards and spoken phrases of every exercise in a
  /// language; an exercise not yet translated arrives in English.
  Future<Map<String, ExerciseText>> exerciseTexts(String code) async => _texts[code] ??= {
    for (final e in (jsonDecode(await _read('exercises/$code.json')) as Map<String, dynamic>).entries)
      e.key: ExerciseText.fromJson(e.value as Map<String, dynamic>),
  };

  /// The strings of a language with English behind them.
  Future<Strings> strings(String code) async =>
      Strings(lang: code, own: await locale(code), english: await locale('en'));
}
