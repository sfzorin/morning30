/// Calendar arithmetic of the habit: dates, the streak and the place in the
/// looping 30-day cycle. The rules are the server's (internal/db).
library;

import '../content/workout.dart';

/// A local calendar date as YYYY-MM-DD.
String dateKey(DateTime d) =>
    '${d.year.toString().padLeft(4, '0')}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

/// Consecutive days with a workout, ending today or yesterday.
int streakOf(Set<String> done, DateTime today) {
  var cursor = DateTime(today.year, today.month, today.day);
  if (!done.contains(dateKey(cursor))) {
    cursor = DateTime(cursor.year, cursor.month, cursor.day - 1);
    if (!done.contains(dateKey(cursor))) return 0;
  }
  var streak = 0;
  while (done.contains(dateKey(cursor))) {
    streak++;
    cursor = DateTime(cursor.year, cursor.month, cursor.day - 1);
  }
  return streak;
}

/// The program day (1..30) of a position: how many sessions were completed.
int dayOf(int position) => position % totalDays + 1;

/// The cycle number (from 1) of a position.
int cycleOf(int position) => position ~/ totalDays + 1;

/// Where finishing [day] leads from the position the workout started at.
/// The current day or a later one moves the cycle on to the day after it; an
/// earlier day is a replay and changes nothing.
int positionAfter(int position, int day) => day >= dayOf(position) ? position - position % totalDays + day : position;
