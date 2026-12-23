package glassmenu

import (
	"testing"

	"nook/internal/d2d"
	"nook/internal/win"
)

func TestRows(t *testing.T) {
	tests := []struct {
		r           rows
		top, height float32
	}{
		{r: rows{header: true, n: 1}, top: 45, height: 81},
		{r: rows{n: 1}, top: 4, height: 40},
		{r: rows{n: 2}, top: 4, height: 72},
		{r: rows{header: true, n: 2, lines: []int{1}}, top: 45, height: 122},
		{r: rows{n: 3, lines: []int{1, 2}}, top: 4, height: 122},
	}
	for _, tt := range tests {
		if top, height := tt.r.top(), tt.r.height(); top != tt.top || height != tt.height {
			t.Errorf("%+v: top %v, height %v; want %v, %v", tt.r, top, height, tt.top, tt.height)
		}
	}
}

func TestLines(t *testing.T) {
	r := rows{header: true, n: 3, lines: []int{1, 2}}
	for i, want := range []float32{45, 86, 127} {
		if got := r.rect(i).Top; got != want {
			t.Errorf("row %d at %v, want %v", i, got, want)
		}
		// the line lies in the middle of the 9 dip above its row.
		if got := r.line(i); got.Top != want-5 || got.Bottom != want-4 {
			t.Errorf("line above row %d from %v to %v, want %v to %v", i, got.Top, got.Bottom, want-5, want-4)
		}
	}
}

func TestAt(t *testing.T) {
	two, header := rows{n: 2}, rows{header: true, n: 1}
	lined := rows{n: 2, lines: []int{1}}
	tests := []struct {
		name string
		r    rows
		x, y float32
		want int
	}{
		{"first row", two, 100, 4, 0},
		{"last line of the first row", two, 100, 35.5, 0},
		{"second row", two, 100, 36, 1},
		{"padding above", two, 100, 3.5, none},
		{"padding below", two, 100, 68, none},
		{"padding left", two, 3.5, 20, none},
		{"padding right", two, 196, 20, none},
		{"outside while the button is held", two, -20, 20, none},
		{"header", header, 100, 20, none},
		{"row below the header", header, 100, 45, 0},
		{"row above a line", lined, 100, 35.5, 0},
		{"on a line", lined, 100, 40, none},
		{"row below a line", lined, 100, 45, 1},
	}
	for _, tt := range tests {
		if got := tt.r.at(tt.x, tt.y); got != tt.want {
			t.Errorf("%s: at(%v, %v) = %d, want %d", tt.name, tt.x, tt.y, got, tt.want)
		}
	}
}

func TestSwitch(t *testing.T) {
	r := rows{header: true, n: 3, lines: []int{2}, wide: true}
	if w := r.width(); w != 240 {
		t.Errorf("width %v", w)
	}
	row := r.rect(1)
	got := switchRect(row)
	if want := (d2d.RectF{Left: 184, Top: 83, Right: 224, Bottom: 103}); got != want {
		t.Errorf("switch at %v, want %v", got, want)
	}
	for on, left := range map[bool]float32{false: 188, true: 208} {
		if knob, want := knobRect(got, on), (d2d.RectF{Left: left, Top: 87, Right: left + 12, Bottom: 99}); knob != want {
			t.Errorf("knob at %v, want %v", knob, want)
		}
	}
	// the whole row counts for a click, also the switch.
	if i := r.at(204, 93); i != 1 {
		t.Errorf("row %d under the switch", i)
	}
}

func TestStep(t *testing.T) {
	tests := []struct{ n, i, d, want int }{
		{3, none, 1, 0},
		{3, none, -1, 2},
		{3, 0, 1, 1},
		{3, 2, 1, 0},
		{3, 0, -1, 2},
		{1, none, 1, 0},
		{1, none, -1, 0},
		{1, 0, 1, 0},
		{1, 0, -1, 0},
	}
	for _, tt := range tests {
		if got := (rows{n: tt.n}).step(tt.i, tt.d); got != tt.want {
			t.Errorf("step(%d, %d) with %d rows = %d, want %d", tt.i, tt.d, tt.n, got, tt.want)
		}
	}
}

func TestPlace(t *testing.T) {
	// the second one is a monitor to the left of the main one, so its coordinates are negative.
	work, left := win.Rect{Right: 1920, Bottom: 1032}, win.Rect{Left: -1920, Top: 100, Bottom: 1132}
	tests := []struct {
		name  string
		work  win.Rect
		p     win.Point
		above bool
		x, y  int32
	}{
		{"above the tray icon", work, win.Point{X: 1700, Y: 1060}, true, 1600, 943},
		{"above, right edge", work, win.Point{X: 1900, Y: 1060}, true, 1712, 943},
		{"above, left edge", work, win.Point{X: 10, Y: 1060}, true, 8, 943},
		{"above, taskbar at the top", work, win.Point{X: 1700, Y: 10}, true, 1600, 8},
		{"at the point", work, win.Point{X: 500, Y: 400}, false, 500, 400},
		{"at, right edge", work, win.Point{X: 1800, Y: 400}, false, 1600, 400},
		{"at, bottom edge", work, win.Point{X: 500, Y: 1000}, false, 500, 919},
		{"at, corner", work, win.Point{X: 1919, Y: 1031}, false, 1719, 950},
		{"at, point on the taskbar", work, win.Point{X: 500, Y: 1070}, false, 500, 951},
		{"at, second monitor", left, win.Point{X: -50, Y: 120}, false, -250, 120},
	}
	for _, tt := range tests {
		x, y := placeAt(tt.work, tt.p, 200, 81)
		if tt.above {
			x, y = placeAbove(tt.work, tt.p, 200, 81, 8)
		}
		if x != tt.x || y != tt.y {
			t.Errorf("%s: %d, %d; want %d, %d", tt.name, x, y, tt.x, tt.y)
		}
	}
}
