//go:build linux && cgo && gtk3 && !server

package platform

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <gdk/gdkx.h>

static gboolean present_now(GtkWindow *window) {
	GdkWindow *gdk = gtk_widget_get_window(GTK_WIDGET(window));
	if (gdk == NULL) return FALSE;
	if (GDK_IS_X11_WINDOW(gdk)) {
		gtk_window_present_with_time(window, gdk_x11_get_server_time(gdk));
	} else {
		gtk_window_present(window);
	}
	return TRUE;
}
*/
import "C"

import "unsafe"

// ForceForeground gives a GTK window keyboard focus. X11 window managers refuse
// a request older than the last key press in another app, and a background app
// only has old times, so this asks with the X server's current time. It must
// run on the UI thread, and reports whether the request could be made.
func ForceForeground(window unsafe.Pointer) bool {
	return window != nil && C.present_now((*C.GtkWindow)(window)) != 0
}
