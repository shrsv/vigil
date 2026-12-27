package com.wails.app;

import android.app.Activity;
import android.content.Context;
import android.content.res.Configuration;
import android.view.View;
import android.view.Window;
import android.view.inputmethod.InputMethodManager;

import androidx.core.graphics.Insets;
import androidx.core.view.ViewCompat;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsCompat;
import androidx.core.view.WindowInsetsControllerCompat;

/**
 * Keeps the page clear of the status bar, navigation bar, cutout and keyboard,
 * and colors the strips behind them to match the app's theme, which can differ
 * from the phone's.
 */
final class VigilBars {
    private static final int LIGHT = 0xFFFFFFFF;
    private static final int DARK = 0xFF0A0A0A; // --background in index.css

    static void fit(Activity activity) {
        View root = activity.findViewById(R.id.main_container);
        WindowCompat.setDecorFitsSystemWindows(activity.getWindow(), false);
        ViewCompat.setOnApplyWindowInsetsListener(root, (v, insets) -> {
            Insets in = insets.getInsets(WindowInsetsCompat.Type.systemBars()
                    | WindowInsetsCompat.Type.displayCutout() | WindowInsetsCompat.Type.ime());
            v.setPadding(in.left, in.top, in.right, in.bottom);
            return WindowInsetsCompat.CONSUMED;
        });
        int night = activity.getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK;
        paint(activity, prefs(activity).getBoolean("dark", night == Configuration.UI_MODE_NIGHT_YES));
    }

    /** Follows the theme the page is showing, and remembers it for the next start. */
    static void show(Activity activity, boolean dark) {
        prefs(activity).edit().putBoolean("dark", dark).apply();
        activity.runOnUiThread(() -> paint(activity, dark));
    }

    /** Opens the keyboard for the field the page has focused. */
    static void keyboard(Activity activity) {
        View page = activity.findViewById(R.id.webview);
        // Shortly after, so that on a cold start the window is ready for it.
        page.postDelayed(() -> {
            page.requestFocus();
            InputMethodManager input = activity.getSystemService(InputMethodManager.class);
            input.showSoftInput(page, InputMethodManager.SHOW_IMPLICIT);
        }, 300);
    }

    @SuppressWarnings("deprecation") // the colors apply before Android 15 only
    private static void paint(Activity activity, boolean dark) {
        Window window = activity.getWindow();
        int color = dark ? DARK : LIGHT;
        activity.findViewById(R.id.main_container).setBackgroundColor(color);
        window.setStatusBarColor(color);
        window.setNavigationBarColor(color);
        WindowInsetsControllerCompat bars = WindowCompat.getInsetsController(window, window.getDecorView());
        bars.setAppearanceLightStatusBars(!dark);
        bars.setAppearanceLightNavigationBars(!dark);
    }

    private static android.content.SharedPreferences prefs(Context context) {
        return context.getSharedPreferences("bars", Context.MODE_PRIVATE);
    }
}
