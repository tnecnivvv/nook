package dialog

import (
	"math"
	"testing"

	"nook/internal/d2d"
)

// near reports whether two rects are the same up to float rounding.
func near(a, b d2d.RectF) bool {
	for _, d := range []float32{a.Left - b.Left, a.Top - b.Top, a.Right - b.Right, a.Bottom - b.Bottom} {
		if math.Abs(float64(d)) > 0.01 {
			return false
		}
	}
	return true
}

func TestLayout(t *testing.T) {
	tests := []struct {
		name           string
		l              layout
		height         float32
		action, cancel d2d.RectF
	}{
		{"one line each at 100 %", layout{title: 26.6, text: 18.62, dpi: 96}, 144,
			d2d.RectF{Left: 24, Top: 88, Right: 164, Bottom: 120}, d2d.RectF{Left: 180, Top: 88, Right: 320, Bottom: 120}},
		{"one line each at 125 %", layout{title: 26.6, text: 18.62, dpi: 120}, 144,
			d2d.RectF{Left: 24, Top: 88, Right: 164, Bottom: 120}, d2d.RectF{Left: 180, Top: 88, Right: 320, Bottom: 120}},
		{"title on two lines at 125 %", layout{title: 53.2, text: 18.62, dpi: 120}, 170.4,
			d2d.RectF{Left: 24, Top: 114.4, Right: 164, Bottom: 146.4}, d2d.RectF{Left: 180, Top: 114.4, Right: 320, Bottom: 146.4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if w, h := tt.l.size(); w != width || math.Abs(float64(h-tt.height)) > 0.01 {
				t.Errorf("size = %vx%v, want %vx%v", w, h, width, tt.height)
			}
			if a, c := tt.l.button(actionButton), tt.l.button(cancelButton); !near(a, tt.action) || !near(c, tt.cancel) {
				t.Errorf("buttons = %+v, %+v; want %+v, %+v", a, c, tt.action, tt.cancel)
			}
		})
	}
}

// the space around the letters is the same at the top as at the sides, and the title and the text keep their distance.
func TestTextPlaces(t *testing.T) {
	l := layout{title: 26.6, text: 18.62, dpi: 96}
	title, text := l.titleRect(), l.textRect()
	if got := title.Top + lineAbove*titleSize; math.Abs(float64(got-pad)) > 0.01 {
		t.Errorf("title capitals start at %v, want %v", got, pad)
	}
	baseline := title.Bottom - lineBelow*titleSize
	if got := text.Top + lineAbove*textSize - baseline; math.Abs(float64(got-textGap)) > 0.01 {
		t.Errorf("text is %v below the title, want %v", got, textGap)
	}
}

func TestWholePixels(t *testing.T) {
	for _, dpi := range []uint32{96, 120, 144, 168, 192} {
		l := layout{title: 53.2, text: 18.62, dpi: dpi}
		_, h := l.size()
		b, c := l.button(actionButton), l.button(cancelButton)
		for _, v := range []float32{b.Left, b.Top, b.Right, b.Bottom, c.Left, c.Right, h, l.line(1), l.line(2)} {
			p := float64(v) * float64(dpi) / 96
			if p < 1 || math.Abs(p-math.Round(p)) > 0.01 {
				t.Errorf("dpi %d: %v dip is %v pixels, want whole pixels", dpi, v, p)
			}
		}
	}
}

func TestAt(t *testing.T) {
	l := layout{title: 26.6, text: 18.62, dpi: 96}
	tests := []struct {
		name string
		x, y float32
		want int
	}{
		{"action", 100, 100, actionButton},
		{"first pixel of the action", 24, 88, actionButton},
		{"cancel", 250, 100, cancelButton},
		{"gap between them", 172, 100, none},
		{"below", 100, 120, none},
		{"text", 100, 60, none},
		{"outside while the button is held", -5, 100, none},
	}
	for _, tt := range tests {
		if got := l.at(tt.x, tt.y); got != tt.want {
			t.Errorf("%s: at(%v, %v) = %d, want %d", tt.name, tt.x, tt.y, got, tt.want)
		}
	}
}
