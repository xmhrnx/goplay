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

// Playback kept by Wait shows as what the user asked for, and becomes it.
func TestWait(t *testing.T) {
	p, dir := newTestPlayer(t)
	p.SetPause(false)
	p.OnStartFile = p.Wait
	if err := p.h.Command("loadfile", filepath.Join(dir, "chapters.mkv")); err != nil {
		t.Fatal(err)
	}
	p.waitFor(t, "the first picture", func() bool { _, ready := p.Waiting(); return ready })
	if p.State.Gamma == "" || p.State.Paused || p.prop(t, "pause") != "yes" {
		t.Fatalf("waiting: gamma %q, shown paused %v, pause %s", p.State.Gamma, p.State.Paused, p.prop(t, "pause"))
	}
	p.TogglePause()
	if !p.State.Paused {
		t.Error("pausing while waiting doesn't show")
	}
	p.Continue()
	if v := p.prop(t, "pause"); v != "yes" {
		t.Errorf("paused while waiting, then pause is %s", v)
	}
	p.SetPause(false)
	p.waitFor(t, "playback", func() bool { return !p.State.Paused })

	// Video held while playing: it goes on from there, once it's back.
	p.Seek(5, true)
	p.waitFor(t, "the seek", func() bool { v, _ := p.h.Double("time-pos"); return v >= 5 })
	p.HoldVideo()
	p.RestoreVideo()
	p.waitFor(t, "the picture", func() bool { _, ready := p.Waiting(); return ready })
	if v, _ := p.h.Double("time-pos"); v < 4.9 || v > 6 {
		t.Errorf("at %v after holding at 5", v)
	}
	p.Continue()
	if v := p.prop(t, "pause"); v != "no" {
		t.Errorf("pause is %s after holding", v)
	}

	// A file that can't be opened leaves nothing waiting.
	if err := p.h.Command("loadfile", filepath.Join(dir, "missing.mkv")); err != nil {
		t.Fatal(err)
	}
	p.waitFor(t, "idle", func() bool { return p.State.Idle })
	if on, _ := p.Waiting(); on {
		t.Error("still waiting with nothing open")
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
