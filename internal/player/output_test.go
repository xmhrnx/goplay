package player

import (
	"path/filepath"
	"testing"
)

func (p *Player) prop(t *testing.T, name string) string {
	t.Helper()
	v, ok := p.h.String(name)
	if !ok {
		t.Fatalf("no property %s", name)
	}
	return v
}

func TestHoldVideo(t *testing.T) {
	p, dir := newTestPlayer(t)
	if err := p.h.Command("loadfile", filepath.Join(dir, "chapters.mkv")); err != nil {
		t.Fatal(err)
	}
	p.waitFor(t, "a picture", func() bool { return p.State.Gamma != "" })
	for range 2 {
		p.HoldVideo()
		if !p.Held() || p.prop(t, "vid") != "no" {
			t.Fatalf("held: %v, vid %s", p.Held(), p.prop(t, "vid"))
		}
		p.RestoreVideo()
		if _, ok := p.State.SelectedTrack(Video); !ok || p.Held() {
			t.Fatalf("restored: held %v, tracks %+v", p.Held(), p.State.Tracks)
		}
	}
	if err := p.h.Command("stop"); err != nil {
		t.Fatal(err)
	}
	p.waitFor(t, "idle", func() bool { return p.State.Idle })
	if v := p.prop(t, "options/vid"); v != auto {
		t.Errorf("the next file's vid is %s", v)
	}
	p.HoldVideo()
	p.RestoreVideo()
	if v := p.prop(t, "options/vid"); v != auto {
		t.Errorf("vid is %s after holding with nothing open", v)
	}
}

func TestHDROutput(t *testing.T) {
	p, _ := newTestPlayer(t)
	p.setString(targetPeak, "300")
	before := map[string]string{}
	for _, name := range outputOptions {
		before[name] = p.prop(t, name)
	}
	p.SetHDROutput(1015.4)
	p.SetHDROutput(600.7)
	for name, want := range map[string]string{"target-trc": "pq", "target-prim": "bt.2020", targetPeak: "600"} {
		if v := p.prop(t, name); v != want {
			t.Errorf("%s is %s, want %s", name, v, want)
		}
	}
	p.SetSDROutput()
	for name, want := range before {
		if v := p.prop(t, name); v != want {
			t.Errorf("%s is %s after going back, want %s", name, v, want)
		}
	}
}
