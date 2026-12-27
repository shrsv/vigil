package com.wails.app;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.util.Log;

import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/** The bridge to Vigil's own Go code (bridge_android.go). */
public final class VigilNative {
    private static final String TAG = "Vigil";
    /** One thread, so events are handled in the order they arrive. */
    private static final ExecutorService worker = Executors.newSingleThreadExecutor();
    private static Context app;

    static {
        System.loadLibrary("wails");
    }

    private VigilNative() {}

    static void setup(Context context) {
        app = context.getApplicationContext();
        nativeSetup(bytes(app.getFilesDir().getAbsolutePath()), bytes(app.getCacheDir().getAbsolutePath()));
    }

    /** Hands an event to Go and carries out the answer, off the main thread. */
    static void send(String event, String payload, Runnable done) {
        worker.execute(() -> {
            try {
                String plan = text(nativeHandle(bytes(event), bytes(payload)));
                VigilPhone.apply(app, plan);
            } catch (Throwable e) {
                Log.e(TAG, "handling " + event, e);
            } finally {
                if (done != null) done.run();
            }
        });
    }

    static void send(String event, String payload) {
        send(event, payload, null);
    }

    /** Called from Go. */
    @SuppressWarnings("unused")
    static byte[] call(byte[] name, byte[] payload) {
        String result = "";
        try {
            String arg = text(payload);
            switch (text(name)) {
                case "apply":
                    VigilPhone.apply(app, arg);
                    break;
                case "askPermission":
                    VigilPhone.askPermission();
                    break;
                case "health":
                    result = VigilPhone.health(app);
                    break;
                case "openSetting":
                    VigilPhone.openSetting(app, arg);
                    break;
                case "bars":
                    Activity activity = VigilApp.current;
                    if (activity != null) VigilBars.show(activity, arg.equals("dark"));
                    break;
                case "keyboard":
                    Activity shown = VigilApp.current;
                    if (shown != null) VigilBars.keyboard(shown);
                    break;
                case "install":
                    result = VigilInstaller.install(app, arg);
                    break;
                case "openURL":
                    app.startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(arg))
                            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
                    break;
                default:
                    Log.w(TAG, "unknown call " + text(name));
            }
        } catch (Exception e) {
            Log.e(TAG, "call from Go failed", e);
        }
        return bytes(result);
    }

    private static byte[] bytes(String s) {
        return s.getBytes(StandardCharsets.UTF_8);
    }

    private static String text(byte[] b) {
        return new String(b, StandardCharsets.UTF_8);
    }

    private static native void nativeSetup(byte[] filesDir, byte[] cacheDir);
    private static native byte[] nativeHandle(byte[] event, byte[] payload);
}
