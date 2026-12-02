package com.morning30.app;

import android.net.Uri;

/** Opens morning30.com full screen and tells the site it runs inside the Android app. */
public class LauncherActivity extends com.google.androidbrowserhelper.trusted.LauncherActivity {
    @Override
    protected Uri getLaunchingUrl() {
        Uri url = super.getLaunchingUrl();
        Uri home = Uri.parse(getString(R.string.launch_url));
        if (!home.getScheme().equals(url.getScheme()) || !home.getAuthority().equals(url.getAuthority())) {
            url = home;
        }
        Uri.Builder launch = url.buildUpon().appendQueryParameter("app", "android")
                .appendQueryParameter("confirmReminder", "1");
        if (url.getFragment() == null) {
            // Fragments are available to the app bridge without being sent to the server.
            launch.encodedFragment("reminder=" + Uri.encode(Reminders.time(this)));
        }
        return launch.build();
    }
}
