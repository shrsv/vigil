package com.wails.app;

import android.Manifest;
import android.app.Activity;
import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.PowerManager;
import android.provider.Settings;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** Notifications, the slot alarm and the system pages about them. */
final class VigilPhone {
    private static final String SOUND = "slots";
    private static final String SILENT = "slots_silent";
    private static final String PREFS = "vigil";
    private static final String NEXT_ALARM = "nextAlarm";

    private VigilPhone() {}

    /** Carries out a Plan (internal/mobile); anything else is ignored. */
    static void apply(Context context, String json) throws JSONException {
        if (json.isEmpty()) return;
        JSONObject plan = new JSONObject(json);
        if (!plan.has("nextAlarm")) return;
        NotificationManager nm = context.getSystemService(NotificationManager.class);
        JSONArray cancel = plan.optJSONArray("cancel");
        for (int i = 0; cancel != null && i < cancel.length(); i++) {
            nm.cancel(cancel.getString(i), 0);
        }
        JSONArray post = plan.optJSONArray("post");
        for (int i = 0; post != null && i < post.length(); i++) {
            post(context, nm, post.getJSONObject(i));
        }
        long next = plan.getLong("nextAlarm");
        if (next >= 0) schedule(context, next);
    }

    private static void schedule(Context context, long at) {
        AlarmManager alarms = context.getSystemService(AlarmManager.class);
        Intent intent = new Intent(context, VigilReceiver.class).setAction(VigilReceiver.ALARM)
                .putExtra("due", at);
        PendingIntent pending = PendingIntent.getBroadcast(context, 0, intent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        prefs(context).edit().putLong(NEXT_ALARM, at).apply();
        if (at == 0) {
            alarms.cancel(pending);
        } else if (exactAllowed(alarms)) {
            alarms.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pending);
        } else {
            alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, pending);
        }
    }

    private static void post(Context context, NotificationManager nm, JSONObject note) throws JSONException {
        boolean silent = note.optBoolean("silent");
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel channel = new NotificationChannel(silent ? SILENT : SOUND,
                    silent ? "Slot prompts (silent)" : "Slot prompts",
                    silent ? NotificationManager.IMPORTANCE_LOW : NotificationManager.IMPORTANCE_HIGH);
            nm.createNotificationChannel(channel);
        }
        String tag = note.getString("tag");
        long slot = note.optLong("slot");

        Intent open = new Intent(context, MainActivity.class)
                .setData(Uri.parse("vigil://slot/" + Math.max(0, slot)))
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP);
        Notification.Builder builder = Build.VERSION.SDK_INT >= 26
                ? new Notification.Builder(context, silent ? SILENT : SOUND)
                : new Notification.Builder(context);
        builder.setSmallIcon(R.drawable.ic_stat_vigil)
                .setContentTitle(note.getString("title"))
                .setAutoCancel(true)
                .setContentIntent(PendingIntent.getActivity(context, tag.hashCode(), open,
                        PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE));
        String body = note.optString("body");
        if (!body.isEmpty()) builder.setContentText(body);
        if (note.optBoolean("actions")) {
            builder.addAction(answer(context, tag, slot, "yes", "Yes"));
            builder.addAction(answer(context, tag, slot, "kind_of", "Kind of"));
            builder.addAction(answer(context, tag, slot, "no", "No"));
        }
        nm.notify(tag, 0, builder.build());
    }

    private static Notification.Action answer(Context context, String tag, long slot, String value, String label) {
        // The data makes each button's intent distinct, or they would share one.
        Intent intent = new Intent(context, VigilReceiver.class).setAction(VigilReceiver.ANSWER)
                .setData(Uri.parse("vigil://answer/" + slot + "/" + value))
                .putExtra("slot", slot)
                .putExtra("conscious", value);
        PendingIntent pending = PendingIntent.getBroadcast(context, 0, intent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Action.Builder(null, label, pending).build();
    }

    static void askPermission() {
        Activity activity = VigilApp.current;
        if (activity == null || Build.VERSION.SDK_INT < 33) return;
        if (activity.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS)
                != PackageManager.PERMISSION_GRANTED) {
            activity.runOnUiThread(() -> activity.requestPermissions(
                    new String[]{Manifest.permission.POST_NOTIFICATIONS}, 1001));
        }
    }

    private static boolean exactAllowed(AlarmManager alarms) {
        return Build.VERSION.SDK_INT < 31 || alarms.canScheduleExactAlarms();
    }

    static String health(Context context) throws JSONException {
        PowerManager power = context.getSystemService(PowerManager.class);
        return new JSONObject()
                .put("notifications", context.getSystemService(NotificationManager.class).areNotificationsEnabled())
                .put("exactAlarms", exactAllowed(context.getSystemService(AlarmManager.class)))
                .put("unrestricted", power.isIgnoringBatteryOptimizations(context.getPackageName()))
                .put("maker", Build.MANUFACTURER)
                .put("nextAlarm", prefs(context).getLong(NEXT_ALARM, 0))
                .toString();
    }

    /** Where each maker keeps "may this app start by itself". */
    private static final String[][] AUTOSTART = {
            {"com.miui.securitycenter", "com.miui.permcenter.autostart.AutoStartManagementActivity"},
            {"com.coloros.safecenter", "com.coloros.safecenter.permission.startup.StartupAppListActivity"},
            {"com.oplus.safecenter", "com.oplus.safecenter.permission.startup.StartupAppListActivity"},
            {"com.vivo.permissionmanager", "com.vivo.permissionmanager.activity.BgStartUpManagerActivity"},
            {"com.oneplus.security", "com.oneplus.security.chainlaunch.view.ChainLaunchAppListActivity"},
            {"com.huawei.systemmanager", "com.huawei.systemmanager.startupmgr.ui.StartupNormalAppListActivity"},
    };

    static void openSetting(Context context, String name) {
        String pkg = context.getPackageName();
        Uri self = Uri.parse("package:" + pkg);
        switch (name) {
            case "notifications":
                if (Build.VERSION.SDK_INT >= 26) {
                    start(context, new Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS)
                            .putExtra(Settings.EXTRA_APP_PACKAGE, pkg));
                    return;
                }
                break;
            case "alarms":
                if (Build.VERSION.SDK_INT >= 31
                        && start(context, new Intent(Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM, self))) return;
                break;
            case "battery":
                if (start(context, new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, self))) return;
                break;
            case "autostart":
                for (String[] page : AUTOSTART) {
                    if (start(context, new Intent().setComponent(new ComponentName(page[0], page[1])))) return;
                }
                break;
            default:
                return;
        }
        start(context, new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, self));
    }

    private static boolean start(Context context, Intent intent) {
        try {
            context.startActivity(intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            return true;
        } catch (RuntimeException e) {
            return false;
        }
    }

    private static SharedPreferences prefs(Context context) {
        return context.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }
}
