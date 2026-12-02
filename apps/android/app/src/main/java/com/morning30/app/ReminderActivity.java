package com.morning30.app;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.app.NotificationManager;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.widget.Toast;

/** Applies a confirmed reminder change and returns the saved value to Settings. */
public class ReminderActivity extends Activity {
    private static final int NOTIFICATIONS = 1;
    private String time;
    private String language;
    private boolean awaitingPermission;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        Uri uri = getIntent().getData();
        if (uri == null || !uri.isHierarchical() || !"morning30".equals(uri.getScheme())
                || !"reminder".equals(uri.getAuthority()) || uri.getQueryParameters("time").size() != 1) {
            finish();
            return;
        }
        time = uri.getQueryParameter("time");
        if (time == null || (!time.isEmpty() && !isOfferedTime(time))) {
            finish();
            return;
        }
        language = uri.getQueryParameter("lang");
        if (language != null && !language.matches("[A-Za-z]{2}(-[A-Za-z]{2,4}){0,2}")) language = null;
        awaitingPermission = state != null && state.getBoolean("awaitingPermission");
        if (awaitingPermission) return;

        new AlertDialog.Builder(this)
                .setTitle(time.isEmpty() ? getString(R.string.turn_off_reminder) : getString(R.string.set_reminder, time))
                .setPositiveButton(R.string.confirm, (dialog, which) -> confirmChange())
                .setNegativeButton(android.R.string.cancel, (dialog, which) -> finish())
                .setOnCancelListener(dialog -> finish())
                .show();
    }

    private static boolean isOfferedTime(String time) {
        int[] hm = Reminders.parse(time);
        if (hm == null) return false;
        int minutes = hm[0] * 60 + hm[1];
        return minutes >= 5 * 60 && minutes <= 11 * 60 && minutes % 15 == 0;
    }

    private void confirmChange() {
        if (!time.isEmpty() && Build.VERSION.SDK_INT >= 33
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            awaitingPermission = true;
            requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, NOTIFICATIONS);
            return;
        }
        applyChange();
    }

    @Override
    protected void onSaveInstanceState(Bundle state) {
        super.onSaveInstanceState(state);
        state.putBoolean("awaitingPermission", awaitingPermission);
    }

    @Override
    public void onRequestPermissionsResult(int code, String[] permissions, int[] results) {
        super.onRequestPermissionsResult(code, permissions, results);
        if (code != NOTIFICATIONS || !awaitingPermission) return;
        awaitingPermission = false;
        if (results.length > 0 && results[0] == PackageManager.PERMISSION_GRANTED) applyChange();
        else finish();
    }

    private void applyChange() {
        if (!time.isEmpty()) {
            Reminders.ensureChannel(this);
            NotificationManager manager = getSystemService(NotificationManager.class);
            if (!manager.areNotificationsEnabled()
                    || manager.getNotificationChannel(Reminders.channel()).getImportance() == NotificationManager.IMPORTANCE_NONE) {
                Toast.makeText(this, R.string.notifications_off, Toast.LENGTH_LONG).show();
                finish();
                return;
            }
        }
        Reminders.save(this, time, language);
        Reminders.schedule(this);
        // A distinct page URL makes a running Custom Tab reload Settings, including
        // when it was already displaying that page before the confirmation dialog.
        Uri settings = Uri.parse(getString(R.string.launch_url)).buildUpon()
                .path("/settings").appendQueryParameter("reminderChanged", "1").build();
        startActivity(new Intent(this, LauncherActivity.class).setAction(Intent.ACTION_VIEW).setData(settings));
        finish();
    }
}
