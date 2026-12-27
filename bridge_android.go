package main

/*
#include <jni.h>
#include <stdlib.h>

void vigil_setup(JNIEnv *env, jclass cls);
char *vigil_string(JNIEnv *env, jbyteArray bytes);
jbyteArray vigil_bytes(JNIEnv *env, const char *s);
char *vigil_call(const char *name, const char *payload);
*/
import "C"

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"github.com/shrsv/vigil/internal/mobile"
	"github.com/shrsv/vigil/internal/platform"
)

// The two directions between Go and com.wails.app.VigilNative. Text crosses as
// UTF-8 bytes: Java's own string calls would mangle emoji.

//export Java_com_wails_app_VigilNative_nativeSetup
func Java_com_wails_app_VigilNative_nativeSetup(env *C.JNIEnv, class C.jclass, files, cache C.jbyteArray) {
	// Android sets neither, and both the app and its background handlers need
	// them before anything opens a file.
	os.Setenv("HOME", fromJava(env, files))
	os.Setenv("TMPDIR", fromJava(env, cache))
	C.vigil_setup(env, class)
}

//export Java_com_wails_app_VigilNative_nativeHandle
func Java_com_wails_app_VigilNative_nativeHandle(env *C.JNIEnv, class C.jclass, event, payload C.jbyteArray) C.jbyteArray {
	out := C.CString(handle(fromJava(env, event), fromJava(env, payload)))
	defer C.free(unsafe.Pointer(out))
	return C.vigil_bytes(env, out)
}

func fromJava(env *C.JNIEnv, bytes C.jbyteArray) string {
	s := C.vigil_string(env, bytes)
	defer C.free(unsafe.Pointer(s))
	return C.GoString(s)
}

// hostCall asks the Java side to do something, and returns its answer.
func hostCall(name, payload string) string {
	// The thread attached to Java must be the one that makes the call.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cName, cPayload := C.CString(name), C.CString(payload)
	defer C.free(unsafe.Pointer(cName))
	defer C.free(unsafe.Pointer(cPayload))
	out := C.vigil_call(cName, cPayload)
	defer C.free(unsafe.Pointer(out))
	return C.GoString(out)
}

var openBackgroundLog = sync.OnceFunc(func() { openLog() })

// handle deals with what Android woke us for. The UI may or may not be running.
func handle(event, payload string) (result string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("handling %s: %v", event, r)
			result = "{}"
		}
	}()
	openBackgroundLog()
	v := running.Load()
	switch event {
	case "open":
		slot, _ := strconv.ParseInt(payload, 10, 64)
		if v != nil {
			v.showQuickAt(slot)
		} else {
			pendingOpen.Store(slot + 1)
		}
		return "{}"
	case "foreground":
		if v != nil {
			v.requestSync()
			v.app.Event.Emit("changed")
		}
		return "{}"
	}

	db, client, err := openCore()
	if err != nil {
		log.Printf("opening database: %v", err)
		return "{}"
	}
	ctx := context.Background()
	if event == "link" {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := client.CompleteSignIn(ctx, payload); err != nil {
			log.Printf("sign-in: %v", err)
		}
		if v != nil {
			v.requestSync()
			v.app.Event.Emit("sync")
		}
		return "{}"
	}

	if event == mobile.Refresh {
		platform.RefreshTimezone() // it may be why we were woken
	}
	core := mobile.Core{Store: db, Sync: func(ctx context.Context) error {
		_, err := client.Sync(ctx)
		return err
	}}
	plan, err := core.Handle(ctx, now(), event, payload)
	if err != nil {
		log.Printf("handling %s: %v", event, err)
	}
	if v != nil {
		v.app.Event.Emit("changed")
		v.app.Event.Emit("sync")
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return "{}"
	}
	return string(raw)
}
