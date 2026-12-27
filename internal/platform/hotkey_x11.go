//go:build linux && cgo && !android

package platform

/*
#cgo pkg-config: x11 xi
#include <errno.h>
#include <poll.h>
#include <stdlib.h>
#include <unistd.h>
#include <X11/Xlib.h>
#include <X11/XKBlib.h>
#include <X11/extensions/XInput2.h>

// watch_open connects to the X server and asks for every key event. Raw events
// are only observed, so other apps still receive their keys.
static Display *watch_open(int *opcode) {
	int event, error, major = 2, minor = 1;
	Display *d = XOpenDisplay(NULL);
	if (d == NULL) return NULL;
	if (!XQueryExtension(d, "XInputExtension", opcode, &event, &error) ||
	    XIQueryVersion(d, &major, &minor) != Success) {
		XCloseDisplay(d);
		return NULL;
	}
	unsigned char bits[XIMaskLen(XI_RawKeyRelease)] = {0};
	XISetMask(bits, XI_RawKeyPress);
	XISetMask(bits, XI_RawKeyRelease);
	XIEventMask mask = {XIAllMasterDevices, sizeof(bits), bits};
	XISelectEvents(d, DefaultRootWindow(d), &mask, 1);
	XSync(d, False);
	return d;
}

// watch_next waits for a key event. It returns 1 with the event filled in, or
// 0 once something is written to the stop pipe or the connection breaks.
static int watch_next(Display *d, int opcode, int stop, unsigned long *sym, int *down, unsigned long *ms) {
	for (;;) {
		while (XPending(d) > 0) {
			XEvent e;
			XNextEvent(d, &e);
			if (e.type == MappingNotify) {
				XRefreshKeyboardMapping(&e.xmapping);
				continue;
			}
			if (e.type != GenericEvent || e.xcookie.extension != opcode || !XGetEventData(d, &e.xcookie)) continue;
			int type = e.xcookie.evtype;
			int found = type == XI_RawKeyPress || type == XI_RawKeyRelease;
			if (found) {
				XIRawEvent *raw = e.xcookie.data;
				*sym = XkbKeycodeToKeysym(d, raw->detail, 0, 0);
				*down = type == XI_RawKeyPress;
				*ms = raw->time;
			}
			XFreeEventData(d, &e.xcookie);
			if (found) return 1;
		}
		struct pollfd fds[2] = {{ConnectionNumber(d), POLLIN, 0}, {stop, POLLIN, 0}};
		if (poll(fds, 2, -1) < 0 && errno != EINTR) return 0;
		if (fds[1].revents || (fds[0].revents & (POLLERR | POLLHUP))) return 0;
	}
}
*/
import "C"

import (
	"errors"
	"os"
	"runtime"
)

// virtualKey translates an X11 keysym to the code DoubleTapKeys uses. Every
// other key becomes 0, so which one it was goes no further.
func virtualKey(keysym uint64) uint32 {
	switch keysym {
	case 0xffe1: // Shift_L
		return 0xA0
	case 0xffe2: // Shift_R
		return 0xA1
	case 0xffe3: // Control_L
		return 0xA2
	case 0xffe4: // Control_R
		return 0xA3
	}
	return 0
}

// WatchDoubleTap calls fn whenever key (see DoubleTapKeys) is tapped twice in
// any application. It needs an X11 session: Wayland lets no app see the keys
// typed in another.
func WatchDoubleTap(key string, fn func()) (stop func(), err error) {
	keys, ok := DoubleTapKeys[key]
	if !ok || os.Getenv("XDG_SESSION_TYPE") == "wayland" {
		return nil, ErrUnsupported
	}
	var opcode C.int
	display := C.watch_open(&opcode)
	if display == nil {
		return nil, errors.New("cannot watch the keyboard: no X11 display with XInput 2")
	}
	r, w, err := os.Pipe()
	if err != nil {
		C.XCloseDisplay(display)
		return nil, err
	}
	stopFd := C.int(r.Fd())
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		defer r.Close()
		defer C.XCloseDisplay(display)
		detector := TapDetector{Keys: keys}
		var sym, ms C.ulong
		var down C.int
		for C.watch_next(display, opcode, stopFd, &sym, &down, &ms) != 0 {
			if detector.Feed(virtualKey(uint64(sym)), down != 0, int64(ms)) {
				go fn()
			}
		}
	}()
	return func() {
		w.Close()
		<-done
	}, nil
}
