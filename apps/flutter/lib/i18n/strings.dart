/// Interface strings in one language with English behind it, the same rules
/// as the server's internal/i18n.
library;

/// A language of the app.
class Language {
  const Language({required this.code, required this.name, required this.bcp47, this.rtl = false});

  factory Language.fromJson(Map<String, dynamic> j) => Language(
    code: j['code'] as String,
    name: j['name'] as String,
    bcp47: j['bcp47'] as String,
    rtl: j['rtl'] as bool? ?? false,
  );

  final String code;
  final String name;
  final String bcp47;
  final bool rtl;
}

/// The strings, month and weekday names of one locale file.
class LocaleData {
  const LocaleData({required this.ui, required this.months, required this.weekdays});

  factory LocaleData.fromJson(Map<String, dynamic> j) => LocaleData(
    ui: (j['ui'] as Map<String, dynamic>? ?? const {}).cast<String, String>(),
    months: (j['months'] as List? ?? const []).cast<String>(),
    weekdays: (j['weekdays'] as List? ?? const []).cast<String>(),
  );

  final Map<String, String> ui;
  final List<String> months;
  final List<String> weekdays;
}

class Strings {
  const Strings({required this.lang, required this.own, required this.english});

  final String lang;
  final LocaleData own;
  final LocaleData english;

  /// A string by key; English when the language lacks it, then the key.
  String t(String key) {
    final s = own.ui[key];
    if (s != null && s.isNotEmpty) return s;
    final en = english.ui[key];
    if (en != null && en.isNotEmpty) return en;
    return key;
  }

  /// Whether there is a string for [key].
  bool has(String key) => english.ui.containsKey(key) || own.ui.containsKey(key);

  /// A string with its %d and %s placeholders filled in order.
  String tf(String key, List<Object> args) => _format(t(key), args);

  /// A counted phrase in the plural form the language needs for [n].
  String tn(String key, int n) {
    var template = t(key);
    final variant = own.ui['$key|${pluralCategory(lang, n)}'];
    if (variant != null && variant.isNotEmpty) template = variant;
    if (!template.contains('%')) return template;
    return _format(template, [n]);
  }

  /// Upper case as the language writes it (Turkish keeps its dotted İ).
  String upper(String text) => (lang == 'tr' ? text.replaceAll('i', 'İ').replaceAll('ı', 'I') : text).toUpperCase();

  /// The name of month 1..12.
  String month(int m) => _word(own.months, english.months, m - 1);

  /// A day and its month, short: "7 дек", "Dec 7".
  String shortDate(DateTime d) {
    final months = t('fmt.months_short').split(',');
    final m = d.month <= months.length ? months[d.month - 1].trim() : '';
    return t('fmt.day_month').replaceAll('{d}', '${d.day}').replaceAll('{m}', m);
  }

  /// The short name of a weekday, Monday first (0..6).
  String weekday(int index) => _word(own.weekdays, english.weekdays, index);

  static String _word(List<String> own, List<String> english, int i) {
    if (i < 0) return '';
    if (i < own.length && own[i].isNotEmpty) return own[i];
    return i < english.length ? english[i] : '';
  }

  static final _placeholder = RegExp(r'%[ds%]');

  static String _format(String template, List<Object> args) {
    var next = 0;
    return template.replaceAllMapped(_placeholder, (m) {
      if (m[0] == '%%') return '%';
      return next < args.length ? '${args[next++]}' : m[0]!;
    });
  }
}

/// The CLDR plural category of a whole number.
String pluralCategory(String lang, int n) {
  if (n < 0) n = -n;
  final mod10 = n % 10, mod100 = n % 100;
  switch (lang) {
    case 'ru':
      if (mod10 == 1 && mod100 != 11) return 'one';
      if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'few';
      return 'many';
    case 'pl':
      if (n == 1) return 'one';
      if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'few';
      return 'many';
    case 'cs':
      if (n == 1) return 'one';
      if (n >= 2 && n <= 4) return 'few';
      return 'other';
    case 'ar':
      if (n == 0) return 'zero';
      if (n == 1) return 'one';
      if (n == 2) return 'two';
      if (mod100 >= 3 && mod100 <= 10) return 'few';
      if (mod100 >= 11) return 'many';
      return 'other';
  }
  return n == 1 ? 'one' : 'other';
}

const _aliases = {
  'no': 'nb',
  'nn': 'nb',
  'iw': 'he',
  'in': 'id',
  'pt-br': 'pt',
  'pt-pt': 'pt',
  'zh-hant': 'zh-hant',
  'zh-tw': 'zh-hant',
  'zh-hk': 'zh-hant',
  'zh-mo': 'zh-hant',
  'zh-hans': 'zh',
  'zh-cn': 'zh',
  'zh-sg': 'zh',
  'zh-my': 'zh',
};

/// Maps a language tag ("zh-Hant-TW", "pt_BR", "fr") to one of [codes], or
/// null when the app does not speak it.
String? matchLanguage(String tag, Set<String> codes) {
  tag = tag.trim().toLowerCase().replaceAll('_', '-');
  if (tag.isEmpty) return null;
  if (codes.contains(tag)) return tag;
  if (tag.startsWith('zh-')) {
    for (final part in tag.split('-').skip(1)) {
      final l = _aliases['zh-$part'];
      if (l != null) return l;
    }
    return 'zh';
  }
  if (_aliases[tag] case final l?) return l;
  final dash = tag.indexOf('-');
  final base = dash >= 0 ? tag.substring(0, dash) : tag;
  if (_aliases[base] case final l?) return l;
  return codes.contains(base) ? base : null;
}
