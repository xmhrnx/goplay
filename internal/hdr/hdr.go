// Package hdr puts mpv's HDR picture on a window's HDR surface.
//
// The surface takes linear light with BT.709 primaries. mpv can write
// that too, but what its 1.0 stands for changed between versions (the
// peak in 0.37, SDR white in 0.40), and it cuts colors down to BT.709. PQ
// with BT.2020 means one thing, in cd/m², and 10 bits hold it: mpv draws
// that to a texture, and a shader converts it.
package hdr

/*
#include <stdint.h>
#include <stdlib.h>
#include "convert.h"

extern void* goplayHDRGetProc(uintptr_t id, char* name);

static void* goplay_hdr_proc(void* ctx, const char* name) {
	return goplayHDRGetProc((uintptr_t)ctx, (char*)name);
}

static goplay_hdr* goplay_hdr_create(uintptr_t id, const char** err) {
	return goplay_hdr_new(goplay_hdr_proc, (void*)id, err);
}
*/
import "C"

import (
	"errors"
	"image"
	"runtime/cgo"
	"unsafe"
)

// TextureFormat is the OpenGL format of the texture mpv draws to:
// GL_RGB10_A2.
const TextureFormat = C.GOPLAY_HDR_FORMAT

// Converter copies a PQ, BT.2020 picture to a linear BT.709 surface. Its
// methods must be called on the thread where its GL context is current.
type Converter struct {
	c *C.goplay_hdr
}

// GetProc resolves an OpenGL function by name.
type GetProc func(name string) unsafe.Pointer

// NewConverter makes a converter in the current GL context, OpenGL 3.2
// or OpenGL ES 3.0 and later.
func NewConverter(getProc GetProc) (*Converter, error) {
	id := cgo.NewHandle(getProc)
	defer id.Delete()
	var msg *C.char
	c := C.goplay_hdr_create(C.uintptr_t(id), &msg)
	if c == nil {
		return nil, errors.New("hdr: " + C.GoString(msg))
	}
	return &Converter{c: c}, nil
}

//export goplayHDRGetProc
func goplayHDRGetProc(id C.uintptr_t, name *C.char) unsafe.Pointer {
	fn, ok := cgo.Handle(id).Value().(GetProc)
	if !ok {
		return nil
	}
	return fn(C.GoString(name))
}

// Framebuffer is the framebuffer to draw the PQ picture into, of size.
func (c *Converter) Framebuffer(size image.Point) (int, error) {
	fbo := C.goplay_hdr_framebuffer(c.c, C.int(size.X), C.int(size.Y))
	if fbo == 0 {
		return 0, errors.New("hdr: the graphics driver can't draw to a 10-bit texture")
	}
	return int(fbo), nil
}

// Draw converts the picture into framebuffer fbo. white is the
// brightness, in cd/m², that 1.0 stands for in it.
func (c *Converter) Draw(fbo int, white float64) {
	C.goplay_hdr_draw(c.c, C.uint(fbo), C.float(1/white))
}

// Free releases the converter's GL objects.
func (c *Converter) Free() {
	C.goplay_hdr_free(c.c)
	c.c = nil
}
