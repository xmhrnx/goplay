package mpv

import "testing"

func TestReplaceCallback(t *testing.T) {
	var c callback
	defer c.free()
	n := 0
	id := c.set(func() { n++ })
	invoke(id)
	c.set(func() { n += 10 })
	invoke(id)
	c.set(nil)
	invoke(id)
	if n != 11 {
		t.Fatalf("callback total = %d, want 11", n)
	}
}
