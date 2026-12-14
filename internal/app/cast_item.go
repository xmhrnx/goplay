package app

import (
	"github.com/mehran9675/goplay/internal/cast"
	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

// castItem describes what's playing for a cast device.
func (a *App) castItem() cast.Item {
	st := &a.player.State
	item := cast.Item{
		Path:         st.Path,
		Title:        st.Title,
		Start:        st.Position,
		Duration:     st.Duration,
		AllowConvert: a.settings.Bool(settings.KeyCastConvert),
	}
	if v, ok := st.SelectedTrack(player.Video); ok {
		item.VideoCodec = v.Codec
	}
	if au, ok := st.SelectedTrack(player.Audio); ok {
		item.AudioCodec = au.Codec
	}
	if a.settings.Bool(settings.KeyCastSubtitles) {
		addCastSubtitles(&item, st)
	}
	return item
}

// addCastSubtitles adds the selected subtitle track, if any, to item.
func addCastSubtitles(item *cast.Item, st *player.State) {
	s, ok := st.SelectedTrack(player.Subtitle)
	if !ok {
		return
	}
	item.SubtitleLang = s.Lang
	if s.External {
		item.Subtitles = s.ExternalFilename
		return
	}
	item.Subtitles = "embedded"
	// The index among the file's own subtitle streams.
	n := 0
	for _, t := range st.TracksOf(player.Subtitle) {
		if t.ID == s.ID {
			break
		}
		if !t.External {
			n++
		}
	}
	item.SubtitleIndex = n
}
