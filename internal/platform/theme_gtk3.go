//go:build linux && cgo && gtk3 && !server

package platform

/*
#cgo pkg-config: gtk+-3.0
#include <string.h>
#include <gtk/gtk.h>

static int color_scheme; // from the desktop portal: 0 unknown, 1 dark, 2 light

static void update_dark(void) {
	GtkSettings *settings = gtk_settings_get_default();
	if (settings == NULL) return;
	gboolean dark = color_scheme == 1;
	if (color_scheme == 0) {
		gchar *name = NULL;
		g_object_get(settings, "gtk-theme-name", &name, NULL);
		if (name != NULL) {
			gchar *lower = g_ascii_strdown(name, -1);
			dark = strstr(lower, "dark") != NULL;
			g_free(lower);
			g_free(name);
		}
	}
	g_object_set(settings, "gtk-application-prefer-dark-theme", dark, NULL);
}

static void set_color_scheme(int scheme) {
	static gboolean watching = FALSE;
	color_scheme = scheme;
	GtkSettings *settings = gtk_settings_get_default();
	if (!watching && settings != NULL) {
		g_signal_connect(settings, "notify::gtk-theme-name", G_CALLBACK(update_dark), NULL);
		watching = TRUE;
	}
	update_dark();
}
*/
import "C"

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	portalName      = "org.freedesktop.portal.Desktop"
	portalPath      = "/org/freedesktop/portal/desktop"
	portalSettings  = "org.freedesktop.portal.Settings"
	appearanceSpace = "org.freedesktop.appearance"
	schemeKey       = "color-scheme"
)

// FollowDarkTheme tells the web view when the desktop is dark. On its own it
// knows only themes whose name ends in "-dark", which misses the likes of
// Mint-Y-Dark-Purple. onUI must run its argument on the UI thread. It returns
// only if the session bus goes away.
func FollowDarkTheme(onUI func(func())) {
	apply := func(scheme uint32) { onUI(func() { C.set_color_scheme(C.int(scheme)) }) }
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		apply(0)
		return
	}
	defer conn.Close()
	changes := make(chan *dbus.Signal, 8)
	conn.Signal(changes)
	_ = conn.AddMatchSignal(dbus.WithMatchInterface(portalSettings),
		dbus.WithMatchMember("SettingChanged"), dbus.WithMatchArg(0, appearanceSpace))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	var value dbus.Variant
	err = conn.Object(portalName, portalPath).
		CallWithContext(ctx, portalSettings+".Read", 0, appearanceSpace, schemeKey).Store(&value)
	cancel()
	if err != nil {
		apply(0)
	} else {
		apply(schemeOf(value))
	}
	for change := range changes {
		if len(change.Body) != 3 || change.Body[1] != schemeKey {
			continue
		}
		if value, ok := change.Body[2].(dbus.Variant); ok {
			apply(schemeOf(value))
		}
	}
}

// schemeOf unwraps the answer, which some portals put in two variants.
func schemeOf(v dbus.Variant) uint32 {
	for {
		inner, ok := v.Value().(dbus.Variant)
		if !ok {
			break
		}
		v = inner
	}
	scheme, _ := v.Value().(uint32)
	return scheme
}
