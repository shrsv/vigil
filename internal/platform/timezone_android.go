package platform

/*
#include <stdlib.h>
#include <sys/system_properties.h>
*/
import "C"

import (
	"log"
	"time"
	"unsafe"
)

// Go knows no time zone on Android and would use UTC for every slot.
func init() { RefreshTimezone() }

// RefreshTimezone sets time.Local to the zone the phone is set to.
func RefreshTimezone() {
	key := C.CString("persist.sys.timezone")
	defer C.free(unsafe.Pointer(key))
	var value [C.PROP_VALUE_MAX]C.char
	if C.__system_property_get(key, &value[0]) <= 0 {
		return
	}
	location, err := time.LoadLocation(C.GoString(&value[0]))
	if err != nil {
		log.Printf("time zone: %v", err)
		return
	}
	time.Local = location
}
