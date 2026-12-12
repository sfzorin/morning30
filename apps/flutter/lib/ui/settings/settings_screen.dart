/// The person's own settings: "About you", the fitness assessment, the voice,
/// the language and name, the links to the policy and support, and the
/// reset. It mirrors the site's settings page (segments/pages/settings.gox);
/// the workout settings live with each program.
library;

import 'dart:math' as math;

import 'package:flutter/widgets.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../app_model.dart';
import '../../reminders.dart';
import '../../content/fitness.dart';
import '../auth/auth_screen.dart';
import '../exercise/exercise_card.dart' show FigureTile;
import '../fitness/fitness_screens.dart';
import '../icons.dart';
import '../select.dart';
import '../theme.dart';
import '../widgets.dart';
import '../workout/workout_screen.dart' show WorkoutDevices;

/// Opens a page of the site in the phone's browser.
typedef OpenLink = Future<void> Function(Uri url);

/// Opens a page in the browser over the app.
Future<void> openInBrowser(Uri url) async {
  await launchUrl(url, mode: url.scheme == 'mailto' ? LaunchMode.externalApplication : LaunchMode.inAppBrowserView);
}

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.model,
    this.devices = const WorkoutDevices(),
    this.openLink = openInBrowser,
  });

  final AppModel model;

  /// The voice and sound of the self-test.
  final WorkoutDevices devices;
  final OpenLink openLink;

  static Future<void> open(BuildContext context, AppModel model, {WorkoutDevices devices = const WorkoutDevices()}) =>
      Navigator.of(context).push(
        PageRouteBuilder<void>(
          pageBuilder: (context, _, _) => SettingsScreen(model: model, devices: devices),
        ),
      );

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  /// The message about the last value of "About you" that was not kept.
  String? _problem;

  /// The action waiting for a yes: "reset" or "delete".
  String? _confirm;

  /// Why signing in or deleting the account did not work.
  String? _accountProblem;

  AppModel get _model => widget.model;

  void _number(String field, String text) => setState(() => _problem = _model.setProfileNumber(field, text));

  Future<void> _reset() async {
    await _model.resetProgress();
    if (mounted) Navigator.of(context).popUntil((route) => route.isFirst);
  }

  Future<void> _account(Future<String?> Function() action) async {
    setState(() => _accountProblem = null);
    final problem = await action();
    if (mounted) setState(() => _accountProblem = problem);
  }

  Future<void> _signOut() async {
    final navigator = Navigator.of(context);
    await _model.signOut();
    navigator.popUntil((route) => route.isFirst);
  }

  Future<void> _delete() async {
    final navigator = Navigator.of(context);
    final problem = await _model.deleteAccount();
    if (problem != null) {
      if (mounted) setState(() => _accountProblem = problem);
      return;
    }
    navigator.popUntil((route) => route.isFirst);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final m = _model;
      final s = m.strings;
      final insets = MediaQuery.paddingOf(context).bottom + MediaQuery.viewInsetsOf(context).bottom;
      final summary = m.fitnessSummary;
      final latest = m.fitness.$1;
      Uri site(String page) => Uri.parse('https://morning30.com/$page?lang=${m.lang}');
      return ColoredBox(
        color: Palette.bg,
        child: Column(
          children: [
            _Head(
              title: s.t('settings.title'),
              closeLabel: s.t('nav.close'),
              onClose: () => Navigator.of(context).maybePop(),
            ),
            Expanded(
              child: SingleChildScrollView(
                padding: EdgeInsets.fromLTRB(16, 16, 16, 40 + insets),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: maxContentWidth - 32),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        _Group(s.upper(s.t('fitness.about')), top: 4),
                        _ProfileCard(model: m, problem: _problem, onNumber: _number),
                        const SizedBox(height: 8),
                        _Assessment(
                          title: s.t('fitness.assessment'),
                          summary: summary,
                          index: latest?.index,
                          // Before the first test the button starts it; after, it opens
                          // the result, which shows what the form is made of and has
                          // its own way into the test.
                          start: s.t(latest == null ? 'fitness.retest' : 'fitness.details'),
                          onSummary: () => FitnessResultScreen.open(context, m, devices: widget.devices),
                          onStart: latest == null
                              ? () => FitnessTestScreen.open(context, m, devices: widget.devices)
                              : () => FitnessResultScreen.open(context, m, devices: widget.devices),
                        ),
                        const SizedBox(height: 8),
                        _Card(
                          children: [
                            _Row(
                              label: s.t('settings.voice'),
                              child: SelectField<String>(
                                name: s.t('settings.voice'),
                                label: s.t('voice.${m.voiceMode}'),
                                selected: m.voiceMode,
                                options: [
                                  for (final mode in const ['off', 'min', 'normal', 'detailed'])
                                    SelectOption(mode, s.t('voice.$mode')),
                                ],
                                onPick: m.setVoiceMode,
                              ),
                            ),
                            _Row(
                              label: s.t('settings.reminder'),
                              child: SelectField<String>(
                                name: s.t('settings.reminder'),
                                label: m.reminderTime.isEmpty ? s.t('settings.reminder_off') : m.reminderTime,
                                selected: m.reminderTime,
                                options: [
                                  SelectOption('', s.t('settings.reminder_off')),
                                  for (final t in reminderTimes) SelectOption(t, t),
                                ],
                                onPick: m.setReminderTime,
                              ),
                            ),
                          ],
                        ),
                        _Group(s.upper(s.t('settings.account')), top: 26, bottom: 14),
                        _Card(
                          children: [
                            _Row(
                              label: s.t('settings.language'),
                              child: SelectField<String>(
                                name: s.t('settings.language'),
                                label: m.content.language(m.lang).name,
                                selected: m.lang,
                                options: [for (final l in m.content.languages) SelectOption(l.code, l.name)],
                                onPick: m.setLanguage,
                              ),
                            ),
                            _Row(
                              label: s.t('auth.name'),
                              child: AppTextField(
                                initial: m.name,
                                maxLength: 40,
                                label: s.t('auth.name'),
                                onCommit: m.setName,
                              ),
                            ),
                            if (m.sync != null) ...[
                              _AccountRow(
                                model: m,
                                onRegister: () => AuthScreen.open(context, m, register: true),
                                onSignOut: _signOut,
                              ),
                              if (_signIns(m) case final buttons when buttons.isNotEmpty)
                                Padding(
                                  padding: const EdgeInsets.symmetric(vertical: 12),
                                  child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: buttons),
                                ),
                            ],
                            if (_accountProblem != null)
                              Padding(
                                padding: const EdgeInsets.symmetric(vertical: 12),
                                child: Text(_accountProblem!, style: ts(14, color: Palette.danger)),
                              ),
                          ],
                        ),
                        const SizedBox(height: 8),
                        _Card(
                          children: [
                            _LinkRow(label: s.t('app.privacy'), onTap: () => widget.openLink(site('privacy'))),
                            _LinkRow(label: s.t('app.support'), onTap: () => widget.openLink(site('support'))),
                            Padding(
                              padding: const EdgeInsets.symmetric(vertical: 13),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text('Dannie LT UAB', style: ts(15)),
                                  _LinkRow(label: 'info@dnn.cc', onTap: () => widget.openLink(Uri.parse('mailto:info@dnn.cc'))),
                                ],
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 22),
                        _Card(
                          children: [
                            Padding(
                              padding: const EdgeInsets.symmetric(vertical: 13),
                              child: _confirm != null
                                  ? Column(
                                      crossAxisAlignment: CrossAxisAlignment.start,
                                      children: [
                                        Text(s.t('settings.${_confirm}_confirm'), style: ts(14, color: Palette.danger)),
                                        const SizedBox(height: 8),
                                        Row(
                                          children: [
                                            AppButton.small(
                                              label: s.t('settings.${_confirm}_yes'),
                                              outline: Palette.danger,
                                              onTap: _confirm == 'delete' ? _delete : _reset,
                                            ),
                                            const SizedBox(width: 10),
                                            AppButton.small(
                                              label: s.t('settings.cancel'),
                                              onTap: () => setState(() => _confirm = null),
                                            ),
                                          ],
                                        ),
                                      ],
                                    )
                                  : Align(
                                      alignment: AlignmentDirectional.centerStart,
                                      child: Wrap(
                                        spacing: 8,
                                        runSpacing: 8,
                                        children: [
                                          AppButton.small(
                                            label: s.t('settings.reset'),
                                            outline: Palette.danger,
                                            onTap: () => setState(() => _confirm = 'reset'),
                                          ),
                                          if (m.account != null)
                                            AppButton.small(
                                              label: s.t('settings.delete_account'),
                                              outline: Palette.danger,
                                              onTap: () => setState(() => _confirm = 'delete'),
                                            ),
                                        ],
                                      ),
                                    ),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      );
    },
  );
}

/// Ways to sign in under the account row: Apple and Google for someone
/// without an account (or a guest of the old site), and adding Google to an
/// account that has no Google yet.
extension on _SettingsScreenState {
  List<Widget> _signIns(AppModel m) {
    final account = m.account;
    final s = m.strings;
    final guest = account == null || account.guest;
    return [
      if (guest && m.signInDevices.apple)
        Center(
          child: AppleButton(label: s.t('auth.apple'), onTap: () => _account(m.signInWithApple)),
        ),
      if (guest || !account.google) ...[
        if (guest && m.signInDevices.apple) const SizedBox(height: 12),
        Center(
          child: GoogleButton(
            label: s.t(guest ? 'auth.google' : 'auth.google_link'),
            onTap: () => _account(() => m.signInWithGoogle(link: !guest)),
          ),
        ),
      ],
    ];
  }
}

/// "Account": the way to sign up, or the address the person signed in with
/// and the way out.
class _AccountRow extends StatelessWidget {
  const _AccountRow({required this.model, required this.onRegister, required this.onSignOut});

  final AppModel model;
  final VoidCallback onRegister;
  final VoidCallback onSignOut;

  @override
  Widget build(BuildContext context) {
    final s = model.strings;
    final account = model.account;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 13),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 9),
            child: Text(s.t('settings.account'), style: ts(14, color: Palette.muted)),
          ),
          const SizedBox(width: 12),
          if (account == null || account.guest) ...[
            const Spacer(),
            AppButton.small(label: s.t('auth.register'), colors: accentColors, onTap: onRegister),
          ] else ...[
            Expanded(
              child: Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(
                  account.email.isEmpty || account.email.startsWith('apple:') ? 'Apple' : account.email,
                  textAlign: TextAlign.end,
                  style: ts(15),
                ),
              ),
            ),
            const SizedBox(width: 12),
            AppButton.small(label: s.t('nav.logout'), onTap: onSignOut),
          ],
        ],
      ),
    );
  }
}

/// The top row: the screen's name and the cross that closes it.
class _Head extends StatelessWidget {
  const _Head({required this.title, required this.closeLabel, required this.onClose});

  final String title;
  final String closeLabel;
  final VoidCallback onClose;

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
              Expanded(
                child: Text(
                  title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: ts(22, weight: FontWeight.w700),
                ),
              ),
              CloseCircle(onTap: onClose, label: closeLabel),
            ],
          ),
        ),
      ),
    ),
  );
}

/// The small upper-case heading above a card, the site's `.sgroup`.
class _Group extends StatelessWidget {
  const _Group(this.text, {required this.top, this.bottom = 6});

  final String text;
  final double top;
  final double bottom;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.fromLTRB(4, top, 4, bottom),
    child: Text(
      text,
      style: ts(12, weight: FontWeight.w700, spacing: .5, color: Palette.muted),
    ),
  );
}

/// A card of rows with a line between them, the site's `.settings-card`.
class _Card extends StatelessWidget {
  const _Card({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 2),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, child) in children.indexed) ...[
          if (i > 0) const SizedBox(height: 1, child: ColoredBox(color: Palette.line)),
          child,
        ],
      ],
    ),
  );
}

/// A setting's name and its field, which takes up to 58% of the row and
/// leaves the name its whole width.
class _Row extends StatelessWidget {
  const _Row({required this.label, required this.child});

  final String label;
  final Widget child;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 13),
    child: LayoutBuilder(
      builder: (context, box) => Row(
        children: [
          Text(label, style: ts(14, color: Palette.muted)),
          const SizedBox(width: 12),
          Expanded(
            child: LayoutBuilder(
              builder: (context, rest) => Align(
                alignment: AlignmentDirectional.centerEnd,
                child: SizedBox(width: math.min(rest.maxWidth, math.min(box.maxWidth * .58, 210)), child: child),
              ),
            ),
          ),
        ],
      ),
    ),
  );
}

/// A row that opens a page, the site's `.row-link`.
class _LinkRow extends StatelessWidget {
  const _LinkRow({required this.label, required this.onTap});

  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 13),
      child: Text(label, style: ts(15)),
    ),
  );
}

/// "About you": the year and month of birth, height and weight, the figure
/// and what troubles the person. Each change is kept at once.
class _ProfileCard extends StatelessWidget {
  const _ProfileCard({required this.model, required this.problem, required this.onNumber});

  final AppModel model;
  final String? problem;
  final void Function(String field, String text) onNumber;

  static const _figures = [('m', 'sex.male'), ('f', 'sex.female'), ('b', 'sex.boy'), ('g', 'sex.girl')];
  static const _concerns = {
    'back': 'fitness.c_back',
    'knees': 'fitness.c_knees',
    'pressure': 'fitness.c_pressure',
    'feet': 'fitness.c_feet',
  };

  @override
  Widget build(BuildContext context) {
    final m = model;
    final s = m.strings;
    final p = m.profile;
    Widget label(String text) => Padding(
      padding: const EdgeInsets.only(bottom: 6),
      child: Text(text, style: ts(13, color: Palette.muted)),
    );
    // An empty field shows, greyed, the kind of number it wants.
    Widget field(String name, int value, String a11y, String example) => AppTextField(
      key: ValueKey('profile-$name'),
      initial: value == 0 ? '' : '$value',
      digits: true,
      maxLength: 4,
      label: a11y,
      placeholder: example,
      onCommit: (text) => onNumber(name, text),
    );
    final year = field('birth_year', p.birthYear, s.t('fitness.birth_year'), '1985');
    final month = field('birth_month', p.birthMonth, s.t('fitness.birth_month'), '05');
    final height = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [label(s.t('fitness.height')), field('height', p.height, s.t('fitness.height'), '175')],
    );
    final weight = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [label(s.t('fitness.weight')), field('weight', p.weight, s.t('fitness.weight'), '70')],
    );
    return Container(
      decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          LayoutBuilder(
            builder: (context, box) {
              // Columns of 1.25, .75, 1 and 1 parts; on the narrowest
              // phones height and weight go under the date of birth.
              final narrow = MediaQuery.sizeOf(context).width <= 340;
              final part = narrow ? (box.maxWidth - 8) / 2 : (box.maxWidth - 24) / 4;
              final born = SizedBox(
                width: part * 2 + 8,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    label(s.t('fitness.birth')),
                    Row(
                      children: [
                        SizedBox(width: part * 1.25, child: year),
                        const SizedBox(width: 8),
                        SizedBox(width: part * .75, child: month),
                      ],
                    ),
                  ],
                ),
              );
              if (narrow) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    born,
                    const SizedBox(height: 8),
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        SizedBox(width: part * 1.25, child: height),
                        const SizedBox(width: 8),
                        SizedBox(width: part * .75, child: weight),
                      ],
                    ),
                  ],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  born,
                  const SizedBox(width: 8),
                  SizedBox(width: part, child: height),
                  const SizedBox(width: 8),
                  SizedBox(width: part, child: weight),
                ],
              );
            },
          ),
          const SizedBox(height: 16),
          Semantics(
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
                        selected: code == m.figure,
                        onTap: () => m.setFigure(code),
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          // A legend of its own stands 2 in from the edge, as the browser sets it.
          Padding(padding: const EdgeInsetsDirectional.only(start: 2), child: label(s.t('fitness.concerns'))),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final c in concernKeys)
                _Concern(label: s.t(_concerns[c]!), on: p.has(c), onTap: () => m.toggleConcern(c)),
            ],
          ),
          if (problem != null) ...[
            const SizedBox(height: 16),
            Semantics(
              liveRegion: true,
              child: Text(s.t(problem!), style: ts(14, color: Palette.danger)),
            ),
          ],
        ],
      ),
    );
  }
}

/// One thing that may trouble the person, the site's `.fit-chip`.
class _Concern extends StatelessWidget {
  const _Concern({required this.label, required this.on, required this.onTap});

  final String label;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    checked: on,
    child: Pressable(
      onTap: onTap,
      click: true,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 180),
        constraints: const BoxConstraints(minHeight: 44),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 5),
        // Chosen, the plate fills orange, like a chosen filter.
        decoration: ShapeDecoration(
          color: on ? Palette.accent2 : const Color(0x00000000),
          shape: RoundedRectangleBorder(
            borderRadius: const BorderRadius.all(Radius.circular(chipRadius)),
            side: BorderSide(color: on ? Palette.accent2 : Palette.line),
          ),
        ),
        child: Center(
          widthFactor: 1,
          child: Text(
            label,
            style: ts(16, weight: on ? FontWeight.w700 : FontWeight.w400, color: on ? Palette.onAccent : Palette.muted),
          ),
        ),
      ),
    ),
  );
}

/// The fitness assessment: the last result, which opens the whole of it,
/// and the way into the test. The button goes under the heading when they
/// do not fit side by side.
class _Assessment extends StatelessWidget {
  const _Assessment({
    required this.title,
    required this.summary,
    required this.index,
    required this.start,
    required this.onSummary,
    required this.onStart,
  });

  final String title;
  final String summary;

  /// The last index, drawn on its scale; null shows [summary] instead.
  final int? index;
  final String start;
  final VoidCallback onSummary;
  final VoidCallback onStart;

  @override
  Widget build(BuildContext context) {
    final heading = Text(title, style: ts(16, weight: FontWeight.w700));
    final button = AppButton(
      label: start,
      onTap: onStart,
      colors: accentColors,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
      size: 14,
      minHeight: 44,
    );
    // The index on its scale, or how many exercises were measured; either
    // opens the whole result.
    final last = index != null
        ? Pressable(
            onTap: onSummary,
            label: '$title · $summary',
            child: Padding(
              padding: const EdgeInsets.only(top: 10),
              child: FitnessIndexBar(index: index!),
            ),
          )
        : summary.isEmpty
        ? null
        : Pressable(
            onTap: onSummary,
            label: '$title · $summary',
            child: ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 44),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Flexible(
                    child: Text(summary, style: ts(14, color: Palette.accent)),
                  ),
                  const SizedBox(width: 4),
                  const AppIcon('next', size: 16, color: Palette.accent),
                ],
              ),
            ),
          );
    return Container(
      decoration: BoxDecoration(color: Palette.card, borderRadius: BorderRadius.circular(cardRadius)),
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          LayoutBuilder(
            builder: (context, box) {
              final painter = TextPainter(
                text: TextSpan(
                  text: start,
                  style: ts(14, weight: FontWeight.w600),
                ),
                textDirection: Directionality.of(context),
                textScaler: MediaQuery.textScalerOf(context),
              )..layout();
              final buttonWidth = painter.width + 32;
              painter.dispose();
              // The heading wants at least 10em of the row; else the button goes under it.
              if (box.maxWidth - buttonWidth - 12 >= 160) {
                return Row(
                  children: [
                    Expanded(child: heading),
                    const SizedBox(width: 12),
                    button,
                  ],
                );
              }
              return Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [heading, const SizedBox(height: 8), button],
              );
            },
          ),
          ?last,
        ],
      ),
    );
  }
}
