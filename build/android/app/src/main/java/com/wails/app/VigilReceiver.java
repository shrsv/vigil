package com.wails.app;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

import org.json.JSONException;
import org.json.JSONObject;

/** The alarm, the notification buttons, and everything that drops the alarm. */
public class VigilReceiver extends BroadcastReceiver {
    static final String ALARM = "com.cachedthoughts.vigil.ALARM";
    static final String ANSWER = "com.cachedthoughts.vigil.ANSWER";
    static final String INSTALL = "com.cachedthoughts.vigil.INSTALL";

    @Override
    public void onReceive(Context context, Intent intent) {
        String action = intent.getAction();
        if (action == null) return;
        if (INSTALL.equals(action)) {
            VigilInstaller.result(context, intent);
            return;
        }
        String event = "refresh";
        String payload = "";
        if (ALARM.equals(action)) {
            event = "alarm";
            payload = Long.toString(intent.getLongExtra("due", 0));
        } else if (ANSWER.equals(action)) {
            event = "answer";
            try {
                payload = new JSONObject()
                        .put("slot", intent.getLongExtra("slot", 0))
                        .put("conscious", intent.getStringExtra("conscious"))
                        .toString();
            } catch (JSONException e) {
                return;
            }
        }
        // Holds the process until Go is done, which includes a short sync.
        PendingResult result = goAsync();
        VigilNative.send(event, payload, result::finish);
    }
}
