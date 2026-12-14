package mpv

/*
#include <stdlib.h>
#include <stdint.h>
#include <string.h>
#include <mpv/client.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"unsafe"
)

// SetString sets a property from its string form.
func (m *Handle) SetString(name, value string) error {
	cname, cvalue := C.CString(name), C.CString(value)
	defer C.free(unsafe.Pointer(cname))
	defer C.free(unsafe.Pointer(cvalue))
	return check(C.mpv_set_property_string(m.h, cname, cvalue))
}

// SetDouble sets a numeric property.
func (m *Handle) SetDouble(name string, v float64) error {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	cv := C.double(v)
	return check(C.mpv_set_property(m.h, cname, C.MPV_FORMAT_DOUBLE, unsafe.Pointer(&cv)))
}

// SetFlag sets a yes/no property.
func (m *Handle) SetFlag(name string, v bool) error {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	cv := C.int(0)
	if v {
		cv = 1
	}
	return check(C.mpv_set_property(m.h, cname, C.MPV_FORMAT_FLAG, unsafe.Pointer(&cv)))
}

// String reads a property as a string; ok is false if it is unavailable.
// Lists and maps read this way come back as JSON.
func (m *Handle) String(name string) (string, bool) {
	cv := m.propertyString(name)
	if cv == nil {
		return "", false
	}
	defer C.mpv_free(unsafe.Pointer(cv))
	return C.GoString(cv), true
}

// propertyString returns a buffer owned by the caller. Release it with mpv_free.
func (m *Handle) propertyString(name string) *C.char {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return C.mpv_get_property_string(m.h, cname)
}

// Double reads a numeric property; ok is false if it is unavailable.
func (m *Handle) Double(name string) (float64, bool) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var cv C.double
	if C.mpv_get_property(m.h, cname, C.MPV_FORMAT_DOUBLE, unsafe.Pointer(&cv)) < 0 {
		return 0, false
	}
	return float64(cv), true
}

// Int reads an integer property; ok is false if it is unavailable.
func (m *Handle) Int(name string) (int64, bool) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var cv C.int64_t
	if C.mpv_get_property(m.h, cname, C.MPV_FORMAT_INT64, unsafe.Pointer(&cv)) < 0 {
		return 0, false
	}
	return int64(cv), true
}

// Flag reads a yes/no property; ok is false if it is unavailable.
func (m *Handle) Flag(name string) (bool, bool) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var cv C.int
	if C.mpv_get_property(m.h, cname, C.MPV_FORMAT_FLAG, unsafe.Pointer(&cv)) < 0 {
		return false, false
	}
	return cv != 0, true
}

// ErrUnavailable is returned (wrapped) by JSON when the property has no
// value, such as a file's lists while nothing is loaded.
var ErrUnavailable = errors.New("property unavailable")

// JSON decodes a list or map property (track-list, chapter-list, ...)
// into v. It returns an error wrapping ErrUnavailable when the property
// has no value, and the decoding error when its JSON doesn't fit v.
func (m *Handle) JSON(name string, v any) error {
	cv := m.propertyString(name)
	if cv == nil {
		return fmt.Errorf("mpv: %s: %w", name, ErrUnavailable)
	}
	defer C.mpv_free(unsafe.Pointer(cv))
	// Decode before freeing mpv's buffer, avoiding two full copies of large
	// playlists. Unmarshal (including UnmarshalJSON) may not retain its input.
	data := unsafe.Slice((*byte)(unsafe.Pointer(cv)), C.strlen(cv))
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("mpv: %s: %w", name, err)
	}
	return nil
}

// Observe asks for EventPropertyChange events for name, delivered in
// format (FormatNone reports only that it changed). id is returned in
// the event's Reply.
func (m *Handle) Observe(id uint64, name string, format Format) error {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return check(C.mpv_observe_property(m.h, C.uint64_t(id), cname, C.mpv_format(format)))
}
