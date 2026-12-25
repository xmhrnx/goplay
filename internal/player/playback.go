package player

import (
	"math"
	"strconv"
)

// Playback.

// TogglePause pauses or resumes; at the end of the file it replays.
func (p *Player) TogglePause() {
	if p.wait.on {
		p.SetPause(!p.wait.paused)
		return
	}
	if p.State.EOF && p.State.Paused {
		p.command("seek", "0", "absolute")
		p.setFlag("pause", false)
		return
	}
	p.command("cycle", "pause")
}

// SetPause pauses or resumes.
func (p *Player) SetPause(paused bool) {
	if p.wait.on {
		p.wait.paused, p.State.Paused = paused, paused
		return
	}
	p.setFlag("pause", paused)
}

// Seek jumps to t seconds; exact seeks land on the exact frame (slower).
func (p *Player) Seek(t float64, exact bool) {
	mode := "absolute+keyframes"
	if exact {
		mode = "absolute+exact"
	}
	p.command("seek", ftoa(t), mode)
}

// SeekBy moves by d seconds.
func (p *Player) SeekBy(d float64) { p.command("seek", ftoa(d), "relative") }

// SeekFraction jumps to a fraction [0, 1] of the duration.
func (p *Player) SeekFraction(f float64, exact bool) {
	if p.State.Duration > 0 {
		p.Seek(math.Max(0, math.Min(1, f))*p.State.Duration, exact)
	}
}

// FrameStep advances one frame, or goes back one; both pause.
func (p *Player) FrameStep(back bool) {
	if back {
		p.command("frame-back-step")
	} else {
		p.command("frame-step")
	}
}

// SetSpeed sets the playback speed (1 is normal).
func (p *Player) SetSpeed(s float64) { p.setDouble("speed", math.Max(0.01, math.Min(100, s))) }

// Chapters.

// ChapterBy moves d chapters (negative goes back).
func (p *Player) ChapterBy(d int) { p.command("add", "chapter", strconv.Itoa(d)) }

// SetChapter jumps to chapter i.
func (p *Player) SetChapter(i int) { p.setString("chapter", strconv.Itoa(i)) }

// SetEdition plays the edition (a disc's title) with the given ID,
// reopening the file. It stays chosen until something else is opened
// (unlike a track, an edition can't be set for one file: reopening ends
// the file, which would undo it).
func (p *Player) SetEdition(id int) { p.setString("edition", strconv.Itoa(id)) }

// A-B loop and repeat.

// CycleABLoop sets point A, then B, then clears the loop.
func (p *Player) CycleABLoop() { p.command("ab-loop") }

// ClearABLoop removes the A-B loop.
func (p *Player) ClearABLoop() {
	p.setString("ab-loop-a", "no")
	p.setString("ab-loop-b", "no")
}

// SetLoopFile repeats the current file.
func (p *Player) SetLoopFile(on bool) { p.setString("loop-file", infOrNo(on)) }

// SetLoopPlaylist repeats the playlist.
func (p *Player) SetLoopPlaylist(on bool) { p.setString("loop-playlist", infOrNo(on)) }
