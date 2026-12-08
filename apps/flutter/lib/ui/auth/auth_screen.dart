/// Signing in and signing up, as on the site's sign-in page
/// (segments/pages/auth.gox): the sun, Apple and Google, the address and
/// password, and the way on without an account. It is the first screen of a
/// newcomer; signing up is also opened from settings.
library;

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../../app_model.dart';
import '../select.dart';
import '../settings/settings_screen.dart' show OpenLink, openInBrowser;
import '../theme.dart';
import '../widgets.dart';

class AuthScreen extends StatefulWidget {
  const AuthScreen({
    super.key,
    required this.model,
    this.register = false,
    this.back = false,
    this.openLink = openInBrowser,
  });

  final AppModel model;

  /// Signing up rather than signing in.
  final bool register;

  /// Opened from another screen: it has a way back and closes once the
  /// person signed in.
  final bool back;
  final OpenLink openLink;

  /// Opens signing in or up over the current screen.
  static Future<void> open(BuildContext context, AppModel model, {bool register = false}) => Navigator.of(context).push(
    PageRouteBuilder<void>(
      pageBuilder: (context, _, _) => AuthScreen(model: model, register: register, back: true),
    ),
  );

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> {
  late bool _register = widget.register;
  String _name = '';
  String _email = '';
  String _password = '';
  String? _problem;

  /// Which sign-in failed: its message stands under its button.
  String? _appleProblem;
  String? _googleProblem;
  bool _busy = false;

  AppModel get _model => widget.model;

  Future<void> _run(Future<String?> Function() signIn, void Function(String?) show) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _problem = _appleProblem = _googleProblem = null;
    });
    final problem = await signIn();
    if (!mounted) return;
    setState(() {
      _busy = false;
      show(problem);
    });
    if (problem == null && _model.account != null && widget.back) Navigator.of(context).pop();
  }

  void _submit() => _run(
    () => _register ? _model.register(_email, _password, _name) : _model.signInWithEmail(_email, _password),
    (p) => _problem = p,
  );

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: _model,
    builder: (context, _) {
      final m = _model;
      final s = m.strings;
      final title = s.t(_register ? 'auth.register' : 'auth.login');
      final head = widget.back || _register;
      Uri site(String page) => Uri.parse('https://morning30.com/$page?lang=${m.lang}');
      final card = _Card(
        children: [
          SizedBox(height: 64, child: SvgPicture.asset('assets/content/art/logo.svg', width: 64, height: 64)),
          Text(
            s.t('app.name'),
            textAlign: TextAlign.center,
            style: ts(28, weight: FontWeight.w800, spacing: -.5),
          ),
          const SizedBox(height: 11.2 - 2.8),
          Text(
            s.t('app.tagline'),
            textAlign: TextAlign.center,
            style: ts(14, color: Palette.muted),
          ),
          if (!head) ...[
            const SizedBox(height: 18),
            Text(
              title,
              textAlign: TextAlign.center,
              style: ts(20, weight: FontWeight.w700),
            ),
          ],
          SizedBox(height: head ? 14 : 12),
          if (m.signInDevices.apple) ...[
            Center(
              child: AppleButton(
                label: s.t('auth.apple'),
                onTap: () => _run(m.signInWithApple, (p) => _appleProblem = p),
              ),
            ),
            if (_appleProblem != null) _Problem(_appleProblem!),
            const SizedBox(height: 12),
          ],
          Center(
            child: GoogleButton(
              label: s.t('auth.google'),
              onTap: () => _run(m.signInWithGoogle, (p) => _googleProblem = p),
            ),
          ),
          if (_googleProblem != null) _Problem(_googleProblem!),
          const SizedBox(height: 12),
          AutofillGroup(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (_register) ...[
                  _Field(
                    label: s.t('auth.name'),
                    kind: FieldKind.givenName,
                    maxLength: 40,
                    onChanged: (v) => _name = v,
                  ),
                  const SizedBox(height: 14),
                ],
                _Field(label: s.t('auth.email'), kind: FieldKind.email, onChanged: (v) => _email = v),
                const SizedBox(height: 14),
                _Field(
                  label: s.t('auth.password'),
                  kind: _register ? FieldKind.newPassword : FieldKind.password,
                  onChanged: (v) => _password = v,
                ),
                if (_problem != null) ...[const SizedBox(height: 14), _Problem(_problem!)],
                const SizedBox(height: 14),
                AppButton(
                  label: s.t(_register ? 'auth.register_btn' : 'auth.login_btn'),
                  colors: accentColors,
                  onTap: _submit,
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          Text.rich(
            TextSpan(
              children: [
                TextSpan(text: '${s.t(_register ? 'auth.have_account' : 'auth.no_account')} '),
                WidgetSpan(
                  alignment: PlaceholderAlignment.baseline,
                  baseline: TextBaseline.alphabetic,
                  child: Pressable(
                    onTap: () => setState(() {
                      _register = !_register;
                      _problem = null;
                    }),
                    child: Text(s.t(_register ? 'auth.login' : 'auth.register'), style: ts(14, color: Palette.accent)),
                  ),
                ),
              ],
            ),
            textAlign: TextAlign.center,
            style: ts(14, color: Palette.muted),
          ),
          if (!widget.back) ...[
            const SizedBox(height: 14 + 16),
            Center(
              child: Pressable(
                onTap: m.continueWithoutAccount,
                child: Text(
                  s.t('auth.continue_guest'),
                  style: ts(
                    14,
                    color: Palette.muted,
                  ).copyWith(decoration: TextDecoration.underline, decorationColor: Palette.muted),
                ),
              ),
            ),
          ],
          for (final (key, page) in const [
            ('home.courses', ''),
            ('app.privacy', 'privacy'),
            ('app.support', 'support'),
          ]) ...[
            const SizedBox(height: 12),
            Pressable(
              onTap: () =>
                  widget.openLink(page.isEmpty ? Uri.parse('https://morning30.com/?lang=${m.lang}') : site(page)),
              child: Text(
                s.t(key),
                textAlign: TextAlign.center,
                style: ts(14, weight: FontWeight.w600, color: Palette.accent),
              ),
            ),
          ],
          const SizedBox(height: 18),
          SelectField<String>(
            name: s.t('settings.language'),
            label: m.content.language(m.lang).name,
            selected: m.lang,
            options: [for (final l in m.content.languages) SelectOption(l.code, l.name)],
            onPick: m.setLanguage,
          ),
        ],
      );
      final padding = MediaQuery.paddingOf(context);
      return ColoredBox(
        color: Palette.bg,
        child: Column(
          children: [
            if (head)
              ScreenHead(
                title: title,
                backLabel: s.t('workout.prev'),
                plain: true,
                onBack: () => widget.back ? Navigator.of(context).maybePop() : setState(() => _register = false),
              ),
            Expanded(
              child: LayoutBuilder(
                builder: (context, box) => SingleChildScrollView(
                  padding: EdgeInsets.fromLTRB(
                    head ? 16 : 24,
                    head ? 16 : 24 + padding.top,
                    head ? 16 : 24,
                    (head ? 16 : 24) + padding.bottom + MediaQuery.viewInsetsOf(context).bottom,
                  ),
                  child: ConstrainedBox(
                    constraints: BoxConstraints(
                      minHeight: box.maxHeight - (head ? 32 : 48 + padding.top + padding.bottom),
                    ),
                    child: Center(
                      child: ConstrainedBox(
                        constraints: const BoxConstraints(maxWidth: maxContentWidth - 48),
                        child: card,
                      ),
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

/// The site's `.auth-card`.
class _Card extends StatelessWidget {
  const _Card({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Container(
    width: double.infinity,
    padding: const EdgeInsets.symmetric(horizontal: 22, vertical: 28),
    decoration: BoxDecoration(
      color: Palette.card,
      borderRadius: BorderRadius.circular(24),
      boxShadow: const [BoxShadow(color: Color(0x66000000), offset: Offset(0, 20), blurRadius: 50)],
    ),
    child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
  );
}

/// A field of the form with its name above it.
class _Field extends StatelessWidget {
  const _Field({required this.label, required this.kind, required this.onChanged, this.maxLength});

  final String label;
  final FieldKind kind;
  final ValueChanged<String> onChanged;
  final int? maxLength;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Text(label, style: ts(14, color: Palette.muted)),
      const SizedBox(height: 6),
      AppTextField(
        initial: '',
        label: label,
        kind: kind,
        maxLength: maxLength,
        padding: const EdgeInsets.all(14),
        onChanged: onChanged,
        onCommit: onChanged,
      ),
    ],
  );
}

class _Problem extends StatelessWidget {
  const _Problem(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 8),
    child: Text(
      text,
      textAlign: TextAlign.center,
      style: ts(14, color: Palette.danger),
    ),
  );
}

/// Google's own neutral button, the site's `.google-btn`.
class GoogleButton extends StatelessWidget {
  const GoogleButton({super.key, required this.label, required this.onTap});

  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    child: Container(
      constraints: const BoxConstraints(minHeight: 40),
      padding: const EdgeInsetsDirectional.only(start: 2, end: 16),
      decoration: BoxDecoration(color: const Color(0xFFF2F2F2), borderRadius: BorderRadius.circular(20)),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Image.asset('assets/content/art/google-signin.png', width: 40, height: 40),
          Flexible(
            child: Text(
              label,
              style: const TextStyle(
                fontFamily: 'Arial',
                fontSize: 14,
                height: 1.3,
                fontWeight: FontWeight.w500,
                color: Color(0xFF1F1F1F),
                decoration: TextDecoration.none,
              ),
            ),
          ),
        ],
      ),
    ),
  );
}

/// The black "Continue with Apple" button of the site.
class AppleButton extends StatelessWidget {
  const AppleButton({super.key, required this.label, required this.onTap});

  final String label;
  final VoidCallback onTap;

  static const _logo =
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#fff" d="M16.365 1.43c0 1.14-.493 2.27-1.177 '
      '3.08-.744.9-1.99 1.57-2.987 1.57-.12 0-.23-.02-.3-.03-.01-.06-.04-.22-.04-.39 0-1.15.572-2.27 1.206-2.98.804-.94 2.142-1.64 '
      '3.248-1.68.03.13.05.28.05.43zm4.565 15.71c-.03.07-.463 1.58-1.518 3.12-.945 1.34-1.94 2.71-3.43 2.71-1.517 0-1.9-.88-3.63-.88'
      '-1.698 0-2.302.91-3.67.91-1.377 0-2.332-1.26-3.428-2.8-1.287-1.82-2.323-4.63-2.323-7.28 0-4.28 2.797-6.55 5.552-6.55 1.448 0 '
      '2.675.95 3.6.95.865 0 2.222-1.01 3.902-1.01.613 0 2.886.06 4.374 2.19-.13.09-2.383 1.37-2.383 4.19 0 3.26 2.854 4.42 2.955 '
      '4.45z"/></svg>';

  @override
  Widget build(BuildContext context) => Pressable(
    onTap: onTap,
    label: label,
    child: Container(
      width: 220,
      height: 44,
      decoration: BoxDecoration(color: const Color(0xFF000000), borderRadius: BorderRadius.circular(8)),
      alignment: Alignment.center,
      child: ExcludeSemantics(
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            SvgPicture.string(_logo, width: 15, height: 15),
            const SizedBox(width: 5),
            Text(
              label,
              style: ts(16, weight: FontWeight.w500, color: const Color(0xFFFFFFFF)),
            ),
          ],
        ),
      ),
    ),
  );
}
