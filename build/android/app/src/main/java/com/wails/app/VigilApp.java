package com.wails.app;

import android.app.Activity;
import android.app.Application;
import android.os.Bundle;

/** Prepares the Go library before any activity or receiver runs. */
public class VigilApp extends Application {
    static volatile Activity current;

    @Override
    public void onCreate() {
        super.onCreate();
        VigilNative.setup(this);
        registerActivityLifecycleCallbacks(new ActivityLifecycleCallbacks() {
            @Override public void onActivityResumed(Activity a) {
                current = a;
                VigilNative.send("foreground", "");
            }
            @Override public void onActivityDestroyed(Activity a) {
                if (current == a) current = null;
            }
            @Override public void onActivityCreated(Activity a, Bundle b) { current = a; }
            @Override public void onActivityStarted(Activity a) {}
            @Override public void onActivityPaused(Activity a) {}
            @Override public void onActivityStopped(Activity a) {}
            @Override public void onActivitySaveInstanceState(Activity a, Bundle b) {}
        });
    }
}
