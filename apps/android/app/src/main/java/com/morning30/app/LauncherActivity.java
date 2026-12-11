package com.morning30.app;

import android.net.Uri;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;

import androidx.browser.customtabs.CustomTabsCallback;
import androidx.browser.customtabs.CustomTabsIntent;

import com.google.androidbrowserhelper.trusted.TwaLauncher;

/**
 * Opens morning30.com full screen and tells the site it runs inside the Android app.
 *
 * <p>The launch waits for the browser to answer, and the library waits without a
 * limit: a browser that is being updated or has hung leaves the logo on screen
 * for good. While this screen stays in front, the wait is therefore limited:
 * first the browser is asked again, then the site opens in an ordinary browser tab.
 */
public class LauncherActivity extends com.google.androidbrowserhelper.trusted.LauncherActivity {
    private static final String TAG = "Morning30Launch";
    /** How long the logo may stay in front before the launch is tried another way. */
    private static final long LAUNCH_TIMEOUT_MS = 8000;

    private final Handler handler = new Handler(Looper.getMainLooper());
    private final Runnable watchdog = this::recoverStuckLaunch;
    private TwaLauncher launcher;
    private int recoveries;
    private boolean openedInTab;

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

    @Override
    protected TwaLauncher createTwaLauncher() {
        launcher = super.createTwaLauncher();
        return launcher;
    }

    @Override
    protected CustomTabsCallback getCustomTabsCallback() {
        // The library's default QualityEnforcer closes the browser window and throws
        // an uncaught RuntimeException whenever Digital Asset Links verification times
        // out (~30 s when Google APIs are blocked) or a page load hits a transient error.
        return new CustomTabsCallback();
    }

    // The browser covers this screen as soon as it takes over, which pauses it:
    // the logo is stuck only while this screen is still the one in front.
    @Override
    protected void onResume() {
        super.onResume();
        handler.removeCallbacks(watchdog);
        if (!openedInTab && !isFinishing()) {
            handler.postDelayed(watchdog, LAUNCH_TIMEOUT_MS);
        }
    }

    @Override
    protected void onPause() {
        handler.removeCallbacks(watchdog);
        super.onPause();
    }

    @Override
    protected void onRestart() {
        super.onRestart();
        if (openedInTab) {
            finish(); // back from the browser tab: leave the app instead of showing the logo again
        }
    }

    @Override
    protected void onDestroy() {
        handler.removeCallbacks(watchdog);
        super.onDestroy();
    }

    private void recoverStuckLaunch() {
        if (isFinishing() || isDestroyed() || launcher == null) {
            return;
        }
        // A late answer to the abandoned attempt must not open a second window.
        launcher.destroy();
        if (recoveries++ == 0) {
            Log.w(TAG, "The browser did not answer; asking again");
            launchTwa();
            handler.postDelayed(watchdog, LAUNCH_TIMEOUT_MS);
            return;
        }
        String browser = launcher.getProviderPackage();
        if (browser == null) {
            return;
        }
        Log.w(TAG, "The browser did not answer; opening a browser tab");
        try {
            // Without a package the link would come straight back to this app.
            CustomTabsIntent tab = new CustomTabsIntent.Builder().build();
            tab.intent.setPackage(browser);
            tab.launchUrl(this, getLaunchingUrl());
            openedInTab = true;
        } catch (RuntimeException e) {
            Log.w(TAG, "Could not open a browser tab", e);
        }
    }
}
