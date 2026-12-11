# morning30 — the phone app

The app that runs entirely on the phone: it opens, shows the day and runs a
workout with no network. It replaces the earlier site wrappers in `../ios` and
`../android` under the same `com.morning30.app` store identifier, carrying over
existing sign-ins and morning reminders automatically.

## Content

Programs, exercises with their texts and pictures, and the interface strings
are defined once, in the server's Go code. The app carries a copy written by

```bash
./dev.sh app-content
```

run from the repository root. It fills `assets/content/` and
`test/fixtures/` (both ignored by git). Run it after any change to programs,
exercises or translations, and before the first build.

## Working on it

The app talks to `https://morning30.com`; to try it against `./dev.sh`
running locally, build with `--dart-define=MORNING30_SERVER=http://localhost:8080`.

```bash
flutter test
```

```bash
flutter build ios --simulator --debug
```

The tests rebuild every ready program's sessions and compare them with what
the server builds; they also replace and remove exercises and compare the
changed programs with the server's, replay the day editor's changes recorded
from the site's own editor (`editor.json`), read the same imported
programs the server accepts, repairs or refuses (`imports.json`), and list
the exercise library by section, search and "no jumps" as the server lists
it (`library.json`), and score the self-test — the index, the weight zones
and the recommended program — as the server does (`fitness.json`). So the
phone and the site cannot drift apart unnoticed.

## Layout

- `lib/content/` — programs, the exercise library, the session builder,
  the changes to a program (the same rules as `internal/content`) and the
  self-test's scoring (the same rules as `internal/fitness`).
- `lib/data/` — what the phone keeps: settings, the profile, workout days,
  receipts of finished workouts, self-test results.
- `lib/i18n/` — strings and plural forms for the 28 languages.
- `lib/sync/` — the account. `api.dart` talks to the server's `/api/app/*`
  (sign-in, sign-up, sync, sign-out, deleting the account, Google and Apple);
  `sync.dart` keeps the phone and the account the same: each part of the
  settings goes with the moment it changed and the later change wins, finished
  workouts and self-tests go once; the first sync of a new account takes what
  the phone has, the first sync of an account with its own history keeps the
  account's settings and adds the phone's workouts. `sign_in.dart` is what the
  sign-in needs from the phone: Apple's sheet, the browser for Google, and the
  sign-in of the site wrapper this app replaces (its cookie on iOS, the
  hand-over page on Android), so whoever updates from the wrapper stays
  signed in. Without an account nothing leaves the phone.
- `lib/workout/` — the workout itself: countdowns, voice cues, rest, the
  saved place of an interrupted workout (the same rules as
  `assets/player.js`). It knows nothing about widgets, so the tests run a
  whole workout in fake time.
- `lib/ui/` — screens: `auth/` (sign-in and sign-up, the site's login page), `home/`, `workout/`, `programs/` (catalog, program preview, selected programs), `program/`
  (the current program's name, difficulty, rounds and pauses, and its JSON file), `today/` (the day's exercises:
  replace, remove), `editor/` (the whole program day by day, with import), `library/` (the exercise library:
  search, sections, adding an exercise to the program), `settings/` ("About you", voice cues, language,
  name, the account — sign-up, sign-out, linking Google, deleting it — links and the reset), `fitness/` (the self-test with its timers, and the result with the weight
  scale and the recommended program), and `exercise/` (the exercise card and
  the choice of days, shared by screens); `select.dart` is the site's `<select>`. Sizes,
  colours and type repeat `assets/style.css`; `theme.dart` holds what Safari does to text and borders by itself
  (letter spacing, line heights, baseline, border widths), so a screen built from the stylesheet's numbers lands
  on the same pixels as the site.

The voice is the phone's own (`flutter_tts`), the cheer at the finish is
`audioplayers`, `wakelock_plus` keeps the screen on during a workout, and
`share_plus` hands a program's JSON to the system's share sheet, and
`file_selector` opens the system's file list to bring one in.
