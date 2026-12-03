package main

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/system_properties.h>

static void copy_value(void *out, const char *name, const char *value, uint32_t serial) {
    (void)name;
    (void)serial;
    strncpy(out, value, PROP_VALUE_MAX - 1);
    ((char *)out)[PROP_VALUE_MAX - 1] = '\0';
}

static void read_value(const prop_info *property, char *value) {
    value[0] = '\0';
    if (property) __system_property_read_callback(property, copy_value, value);
}

static uint32_t wait_change(const prop_info *property, uint32_t old_serial) {
    uint32_t next = old_serial;
    __system_property_wait(property, old_serial, &next, NULL);
    return next;
}

static void capture_serial(void *out, const char *name, const char *value, uint32_t serial) {
    (void)name;
    (void)value;
    *(uint32_t *)out = serial;
}

static uint32_t property_serial(const prop_info *property) {
    uint32_t serial = 0;
    __system_property_read_callback(property, capture_serial, &serial);
    return serial;
}
*/
import "C"

import (
	"unsafe"
)

var runtimePropertyNames = [...]string{
	"persist.adb.tls_server.enable",
	"service.adb.tls.port",
	"init.svc.adbd",
	"service.adb.tcp.port",
	"persist.adb.tcp.port",
	"wifi.interface",
}

type androidProperty struct {
	name string
	key  *C.char
}

type propertySource struct {
	secure  bool
	watched []androidProperty
}

func newPropertySource(names ...string) *propertySource {
	key := C.CString("ro.adb.secure")
	secure := readProperty(C.__system_property_find(key)) == "1"
	C.free(unsafe.Pointer(key))
	source := &propertySource{secure: secure}
	for _, name := range names {
		source.watched = append(source.watched, androidProperty{name: name, key: C.CString(name)})
	}
	return source
}

func readProperty(info *C.prop_info) string {
	var value [C.PROP_VALUE_MAX]C.char
	C.read_value(info, &value[0])
	return C.GoString(&value[0])
}

func (source *propertySource) snapshot() map[string]string {
	values := make(map[string]string, len(source.watched))
	for _, property := range source.watched {
		values[property.name] = readProperty(C.__system_property_find(property.key))
	}
	return values
}

func (source *propertySource) watch(wake func()) {
	missing := make([]androidProperty, 0, len(source.watched))
	for _, property := range source.watched {
		if info := C.__system_property_find(property.key); info != nil {
			go watchProperty(info, wake)
		} else {
			missing = append(missing, property)
		}
	}
	if len(missing) != 0 {
		go watchMissing(missing, wake)
	}
}

// Property-specific waits stop unrelated system changes from waking a steady
// relay. A property not yet defined must use the global serial until it exists.
// These goroutines belong to the daemon process and block until process exit.
func watchProperty(info *C.prop_info, wake func()) {
	serial := C.property_serial(info)
	wake()
	for {
		serial = C.wait_change(info, serial)
		wake()
	}
}

// One shared waiter covers all not-yet-created properties. Unrelated property
// changes do not run route reconciliation unless one of these keys appears.
func watchMissing(missing []androidProperty, wake func()) {
	var serial C.uint32_t
	for len(missing) > 0 {
		remaining := missing[:0]
		for _, property := range missing {
			if info := C.__system_property_find(property.key); info != nil {
				go watchProperty(info, wake)
			} else {
				remaining = append(remaining, property)
			}
		}
		missing = remaining
		if len(missing) > 0 {
			serial = C.wait_change(nil, serial)
		}
	}
}
