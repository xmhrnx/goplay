package app

import (
	"strconv"

	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/slider"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"github.com/mehran9675/goplay/internal/settings"
)

// prefControl is one setting's row in the settings dialog: its label and
// help, and the switch, list, slider or field that changes it.
type prefControl struct {
	def  *settings.Def
	sw   *toggle.Switch
	sel  *dropdown.Select
	opts []settings.Option
	sl   *slider.Slider
	txt  *input.Input
}

// sync shows the stored value v, unless the control is in use.
func (c *prefControl) sync(v string) {
	switch {
	case c.sw != nil:
		c.sw.SetChecked(v == "yes")
	case c.sel != nil && !c.sel.Opened():
		i := 0
		for j, o := range c.opts {
			if o.Value == v {
				i = j
				break
			}
		}
		c.sel.SetSelected(i)
	case c.sl != nil && !c.sl.Dragging():
		f, _ := strconv.ParseFloat(v, 64)
		c.sl.SetValue(float32((f - c.def.Min) / (c.def.Max - c.def.Min)))
	case c.txt != nil && !c.txt.Focused() && c.txt.Text() != v:
		c.txt.SetText(v)
	}
}

func (c *prefControl) labels() []string {
	d, opts := c.def, c.opts
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.Label
		// Languages keep their own names; only Automatic is translated.
		if d.Key != settings.KeyLanguage || o.Value == "" {
			labels[i] = tr(o.Label)
		}
	}
	return labels
}

func (c *prefControl) selectOption(a *App, i int) {
	if i >= 0 && i < len(c.opts) {
		a.setSetting(c.def.Key, c.opts[i].Value)
	}
}

func newPrefControl(a *App, d *settings.Def, opts []settings.Option) *prefControl {
	c := &prefControl{def: d, opts: opts}
	switch d.Kind {
	case settings.Toggle:
		c.sw = c.toggleControl(a)
	case settings.Choice:
		c.sel = c.choiceControl(a)
	case settings.Range:
		c.sl = c.sliderControl(a)
	case settings.Text:
		if d.Lines > 1 {
			c.txt = c.multilineControl(a)
		} else {
			c.txt = c.textControl(a)
		}
	}
	return c
}

func toggleValue(on bool) string {
	if on {
		return "yes"
	}
	return "no"
}
