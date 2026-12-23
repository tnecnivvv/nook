package glassmenu

import (
	"nook/internal/d2d"
	"nook/internal/theme"
)

// sizes of a switch in dip, like the ones in the windows settings.
const (
	switchWidth  = 40
	switchHeight = 20
	knobSize     = 12
)

// switchRect is where the switch of a row lies, at its right end.
func switchRect(row d2d.RectF) d2d.RectF {
	top := (row.Top + row.Bottom - switchHeight) / 2
	right := row.Right - inset
	return d2d.RectF{Left: right - switchWidth, Top: top, Right: right, Bottom: top + switchHeight}
}

// knobRect is the round knob in a switch, on the right when it is on.
func knobRect(r d2d.RectF, on bool) d2d.RectF {
	const gap = (switchHeight - knobSize) / 2
	left := r.Left + gap
	if on {
		left = r.Right - gap - knobSize
	}
	return d2d.RectF{Left: left, Top: r.Top + gap, Right: left + knobSize, Bottom: r.Top + gap + knobSize}
}

// paintSwitch draws the switch of a row.
func (m *Menu) paintSwitch(row d2d.RectF, on bool, p palette) {
	t, r := m.gfx.target, switchRect(row)
	knob := p.knobOff
	if on {
		c := theme.Accent(m.dark)
		t.FillRoundedRect(r, switchHeight/2, d2d.ColorF{R: float32(c.R) / 255, G: float32(c.G) / 255, B: float32(c.B) / 255, A: 1})
		knob = p.knobOn
	} else {
		// half a dip inside, so the outline is sharp.
		edge := d2d.RectF{Left: r.Left + 0.5, Top: r.Top + 0.5, Right: r.Right - 0.5, Bottom: r.Bottom - 0.5}
		t.DrawRoundedRect(edge, (switchHeight-1)/2.0, 1, p.outline)
	}
	t.FillRoundedRect(knobRect(r, on), knobSize/2, knob)
}

// readSwitches asks every switch for its state.
func (m *Menu) readSwitches() {
	m.on = make([]bool, len(m.items))
	for i, it := range m.items {
		m.on[i] = it.On != nil && it.On()
	}
}
