import 'dart:ui';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';

import 'app_model.dart';
import 'content/content.dart';
import 'data/store.dart';
import 'reminders.dart';
import 'sync/api.dart';
import 'sync/sign_in.dart';
import 'sync/sync.dart';
import 'ui/auth/auth_screen.dart';
import 'ui/home/home_screen.dart';
import 'ui/theme.dart';
import 'ui/workout/workout_screen.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  // Everything is read from the phone: the content travels inside the app
  // and the progress lives in a file next to it.
  final content = await Content.load((path) => rootBundle.loadString('assets/content/$path'));
  final dir = await getApplicationSupportDirectory();
  final store = Store.open(p.join(dir.path, 'morning30.db'));
  const devices = SignInDevices();
  final model = await AppModel.start(
    content: content,
    store: store,
    deviceLanguages: [for (final l in PlatformDispatcher.instance.locales) l.toLanguageTag()],
    sync: Sync(
      store: store,
      api: Api(platform: devices.platform),
      tokens: SecureTokenStore(),
    ),
    signInDevices: devices,
    reminders: PhoneReminders(),
  );
  runApp(MorningApp(model: model));
  // The reminders are set again whenever the app comes and goes, so they
  // always name the day that is next.
  AppLifecycleListener(
    onResume: () {
      model.syncNow();
      model.planReminders();
    },
    onPause: model.planReminders,
  );
  await model.carryOverOldReminder();
  await model.planReminders();
  // The app is ready before the network answers: the account follows.
  await model.carryOverOldSignIn();
  await model.syncNow();
}

class MorningApp extends StatelessWidget {
  const MorningApp({super.key, required this.model, this.devices = const WorkoutDevices()});

  final AppModel model;

  /// The voice, sound and screen lock of a workout; tests replace them.
  final WorkoutDevices devices;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (context, _) => WidgetsApp(
      title: model.strings.t('app.name'),
      color: Palette.bg,
      debugShowCheckedModeBanner: false,
      textStyle: ts(16),
      pageRouteBuilder: <T>(RouteSettings settings, WidgetBuilder builder) =>
          PageRouteBuilder<T>(settings: settings, pageBuilder: (context, _, _) => builder(context)),
      builder: (context, child) => AnnotatedRegion<SystemUiOverlayStyle>(
        value: SystemUiOverlayStyle.light,
        child: Directionality(textDirection: model.rtl ? TextDirection.rtl : TextDirection.ltr, child: child!),
      ),
      home: ListenableBuilder(
        listenable: model,
        // Signing in or out swaps the first screen under whatever is open.
        builder: (context, _) => model.welcomed ? HomeScreen(model: model, devices: devices) : AuthScreen(model: model),
      ),
    ),
  );
}
