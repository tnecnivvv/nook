package dialog

import (
	"math"

	"nook/internal/d2d"
)

// sizes in dip; distances to a text count from its capitals and its baseline, not from the line box around them.
const (
	width     = 344
	pad       = 24
	textGap   = 16
	buttonH   = 32
	buttonGap = 16
	buttonW   = (width - 2*pad - buttonGap) / 2
	textWidth = width - 2*pad
	titleSize = 20
	textSize  = 14
)

// measures of segoe ui variable in font sizes: the empty part of a line above the capitals and below the baseline, and how far the capitals sit below the middle of the line.
const (
	lineAbove = 0.379
	lineBelow = 0.251
	capsLow   = 0.064
)

// titleShift is the empty space left of the D every title starts with, in dip.
const titleShift = 1.6

// the two buttons from left to right, and none of them.
const (
	none         = -1
	actionButton = 0
	cancelButton = 1
)

// layout places the parts of a dialog whose title and text have these heights in dip, with the buttons and the window on whole pixels at dpi.
type layout struct {
	title, text float32
	dpi         uint32
}

func (l layout) titleRect() d2d.RectF {
	const top = pad - lineAbove*titleSize
	return d2d.RectF{Left: pad - titleShift, Top: top, Right: width - pad, Bottom: top + l.title}
}

func (l layout) textRect() d2d.RectF {
	top := l.titleRect().Bottom - lineBelow*titleSize + textGap - lineAbove*textSize
	return d2d.RectF{Left: pad, Top: top, Right: width - pad, Bottom: top + l.text}
}

func (l layout) button(i int) d2d.RectF {
	x := l.whole(float32(pad + i*(buttonW+buttonGap)))
	y := l.whole(l.textRect().Bottom - lineBelow*textSize + pad)
	return d2d.RectF{Left: x, Top: y, Right: x + l.whole(buttonW), Bottom: y + l.whole(buttonH)}
}

// label is the box for the text of button i, moved up so its capitals are in the middle of the button.
func (l layout) label(i int) d2d.RectF {
	r := l.button(i)
	r.Top -= capsLow * textSize
	r.Bottom -= capsLow * textSize
	return r
}

func (l layout) size() (w, h float32) {
	return width, l.button(cancelButton).Bottom + l.whole(pad)
}

// at returns the button under a point, or none.
func (l layout) at(x, y float32) int {
	for _, i := range []int{actionButton, cancelButton} {
		if r := l.button(i); x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom {
			return i
		}
	}
	return none
}

// whole returns the dip value closest to v that is a whole number of pixels.
func (l layout) whole(v float32) float32 {
	s := float64(l.dpi) / 96
	return float32(math.Round(float64(v)*s) / s)
}

// line returns the width of a line of v dip cut to whole pixels, at least one.
func (l layout) line(v float32) float32 {
	s := float64(l.dpi) / 96
	return float32(max(1, math.Floor(float64(v)*s)) / s)
}
