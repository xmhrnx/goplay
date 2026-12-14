package mpv

import (
	"runtime/cgo"
	"sync/atomic"
)

// Keep the handle valid until mpv has shut down. Replacing the callback
// can race a wakeup on a native thread that already received the handle.
type callback struct {
	id cgo.Handle
	fn atomic.Pointer[func()]
}

func (c *callback) set(fn func()) cgo.Handle {
	c.fn.Store(&fn)
	if c.id == 0 {
		c.id = cgo.NewHandle(c)
	}
	return c.id
}

func invoke(id cgo.Handle) {
	fn := *id.Value().(*callback).fn.Load()
	if fn != nil {
		fn()
	}
}

func (c *callback) free() {
	if c.id != 0 {
		c.id.Delete()
		c.id = 0
		c.fn.Store(nil)
	}
}
