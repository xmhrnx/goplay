// Package settings holds the user's preferences: what each one is (the
// Defs table, which the settings dialog is built from), how it maps to
// mpv options, and the Store that persists the chosen values as JSON in
// the user's config folder.
//
// Anything not covered here can still be set in mpv.conf, which mpv
// loads from the same folder (see ConfigDir).
package settings

import "strings"

// Kind is how a setting is edited.
type Kind uint8

const (
	// Toggle is on/off, stored as "yes"/"no" (mpv's flag syntax).
	Toggle Kind = iota
	// Choice picks one of Choices.
	Choice
	// Range is a number between Min and Max in steps of Step.
	Range
	// Text is free text; Lines > 1 makes it a multi-line field.
	Text
)

// The values a Toggle setting stores: mpv's flag syntax.
const (
	Yes = "yes"
	No  = "no"
)

// Option is one value a Choice setting can take.
type Option struct {
	Label, Value string
}

// MPVOption is an mpv option name and value.
type MPVOption struct {
	Name, Value string
}

// Def describes a setting.
type Def struct {
	Key     string // storage key
	Section string // dialog tab
	Label   string
	// Help is a sentence under the label, for settings whose effect
	// isn't obvious from the name.
	Help    string
	Kind    Kind
	Default string
	Lines   int // Text: visible lines

	Options        []Option // Choice
	Min, Max, Step float64  // Range
	Unit           string   // Range: shown after the value, e.g. "%"

	// MPV is the mpv option the value is passed to unchanged; empty for
	// a setting the app handles itself or one with an MPVFunc.
	MPV string
	// MPVFunc maps the value to mpv options when it isn't a 1:1 option.
	MPVFunc func(value string) []MPVOption
	// Group joins this setting with others into one mpv option: each
	// member's GroupFunc returns a fragment (or ""), and the fragments
	// are joined with commas - the audio filter chain, say.
	Group     string
	GroupFunc func(value string) string
	// Restart marks a setting that only takes effect when goplay
	// starts (an option mpv reads once, at initialization).
	Restart bool
}

// MPVOptions is the mpv options the setting's value v sets.
func (d *Def) MPVOptions(v string) []MPVOption {
	switch {
	case d.MPVFunc != nil:
		return d.MPVFunc(v)
	case d.MPV != "":
		return []MPVOption{{d.MPV, v}}
	}
	return nil
}

// OptionIndex is the index of the Choice option with value v, or -1.
func (d *Def) OptionIndex(v string) int {
	for i, o := range d.Options {
		if o.Value == v {
			return i
		}
	}
	return -1
}

// Lookup finds a setting by key, or returns nil.
func Lookup(key string) *Def {
	for i := range Defs {
		if Defs[i].Key == key {
			return &Defs[i]
		}
	}
	return nil
}

// MPVOptions is every mpv option the current values set, in Defs order,
// then the grouped options: what to apply when mpv starts.
func (s *Store) MPVOptions() []MPVOption {
	var opts []MPVOption
	groups := map[string]bool{}
	for i := range Defs {
		if g := Defs[i].Group; g != "" {
			groups[g] = true
			continue
		}
		opts = append(opts, Defs[i].MPVOptions(s.Get(Defs[i].Key))...)
	}
	for g := range groups {
		opts = append(opts, s.GroupOption(g))
	}
	return opts
}

// GroupOption is the value of a grouped mpv option, built from every
// setting in the group.
func (s *Store) GroupOption(group string) MPVOption {
	var parts []string
	for i := range Defs {
		d := &Defs[i]
		if d.Group == group && d.GroupFunc != nil {
			if f := d.GroupFunc(s.Get(d.Key)); f != "" {
				parts = append(parts, f)
			}
		}
	}
	return MPVOption{group, strings.Join(parts, ",")}
}
