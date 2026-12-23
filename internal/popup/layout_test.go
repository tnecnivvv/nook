package popup

import (
	"math"
	"slices"
	"testing"

	"nook/internal/d2d"
	"nook/internal/win"
)

func TestNewGrid(t *testing.T) {
	tests := []struct {
		n, lines          int
		cols, rows, shown int
		bottom            int
		w, h              float32
	}{
		{n: 1, lines: 1, cols: 2, rows: 1, shown: 1, bottom: 0, w: 240, h: 168},
		{n: 1, lines: 2, cols: 2, rows: 1, shown: 1, bottom: 0, w: 240, h: 184},
		{n: 4, lines: 2, cols: 2, rows: 2, shown: 2, bottom: 2, w: 240, h: 306},
		{n: 5, lines: 2, cols: 3, rows: 2, shown: 2, bottom: 3, w: 340, h: 306},
		{n: 9, lines: 2, cols: 3, rows: 3, shown: 3, bottom: 6, w: 340, h: 428},
		{n: 11, lines: 1, cols: 4, rows: 3, shown: 3, bottom: 8, w: 440, h: 412},
		{n: 11, lines: 2, cols: 4, rows: 3, shown: 3, bottom: 8, w: 440, h: 428},
		{n: 16, lines: 2, cols: 4, rows: 4, shown: 4, bottom: 12, w: 440, h: 550},
		{n: 20, lines: 2, cols: 4, rows: 5, shown: 4, bottom: 12, w: 440, h: 550},
	}
	for _, tt := range tests {
		g := newGrid(tt.n)
		g.lines = tt.lines
		w, h := g.size()
		if g.cols != tt.cols || g.rows != tt.rows || g.shown != tt.shown || g.bottom() != tt.bottom || w != tt.w || h != tt.h {
			t.Errorf("newGrid(%d) with %d lines = %d cols, %d rows, %d shown, bottom %d, %vx%v; want %d, %d, %d, %d, %vx%v",
				tt.n, tt.lines, g.cols, g.rows, g.shown, g.bottom(), w, h, tt.cols, tt.rows, tt.shown, tt.bottom, tt.w, tt.h)
		}
	}
	if g := newGrid(3); g.lines != 2 {
		t.Errorf("lines without measuring = %d, want 2", g.lines)
	}
}

func TestFit(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		h     float32
		shown int
		max   float32
	}{
		{"1920x1080 at 100 %", 16, 1032, 4, 0},
		{"just enough", 16, 550, 4, 0},
		{"one dip short", 16, 549, 3, 122},
		{"1920x1080 at 200 %", 16, 492, 3, 122},
		{"1366x768 at 150 %", 20, 464, 3, 244},
		{"few entries stay", 5, 464, 2, 0},
		{"smaller than one row", 16, 100, 1, 366},
	}
	for _, tt := range tests {
		g := newGrid(tt.n).fit(tt.h)
		if g.shown != tt.shown || g.maxScroll() != tt.max {
			t.Errorf("%s: %d rows, scrolls %v; want %d, %v", tt.name, g.shown, g.maxScroll(), tt.shown, tt.max)
		}
		if _, h := g.size(); h > tt.h && g.shown > 1 {
			t.Errorf("%s: %v dip high", tt.name, h)
		}
	}
}

func TestCells(t *testing.T) {
	g := newGrid(16)
	if p := g.plate(5); p.Left != 134 || p.Top != 178 || p.Right != 206 || p.Bottom != 250 {
		t.Errorf("plate(5) = %+v", p)
	}
	if ic := g.icon(5); ic.Left != 143 || ic.Top != 187 || ic.Right != 197 || ic.Bottom != 241 {
		t.Errorf("icon(5) = %+v", ic)
	}
	if l := g.label(5); l.Left != 122 || l.Top != 256 || l.Right != 218 || l.Bottom != 288 {
		t.Errorf("label(5) = %+v", l)
	}
	if m := newGrid(20).maxScroll(); m != 122 {
		t.Errorf("maxScroll of 20 = %v, want 122", m)
	}
	if m := g.maxScroll(); m != 0 {
		t.Errorf("maxScroll of 16 = %v, want 0", m)
	}
}

func TestRing(t *testing.T) {
	tests := []struct {
		n, lines, i int
		bottom      float32
	}{
		{n: 11, lines: 1, i: 0, bottom: 170},
		{n: 11, lines: 1, i: 8, bottom: 398},
		{n: 11, lines: 2, i: 8, bottom: 414},
		{n: 1, lines: 1, i: 0, bottom: 154},
	}
	for _, tt := range tests {
		g := newGrid(tt.n)
		g.lines = tt.lines
		r := g.ring(tt.i)
		if r.Bottom != tt.bottom {
			t.Errorf("ring(%d) of %d with %d lines ends at %v, want %v", tt.i, tt.n, tt.lines, r.Bottom, tt.bottom)
		}
		if c := g.clip(); r.Top-ringWidth/2 < c.Top || r.Bottom+ringWidth/2 > c.Bottom {
			t.Errorf("ring(%d) of %d with %d lines is cut: %v to %v in %v to %v", tt.i, tt.n, tt.lines, r.Top, r.Bottom, c.Top, c.Bottom)
		}
	}
}

func TestHint(t *testing.T) {
	g := newGrid(11)
	g.lines = 1
	if r := g.hint(8); r.Left != 24 || r.Top != 376 || r.Right != 116 || r.Bottom != 396 {
		t.Errorf("hint(8) = %+v", r)
	}
	if r, c := g.hint(8), g.clip(); r.Bottom > c.Bottom {
		t.Errorf("hint in the last row ends at %v, below %v", r.Bottom, c.Bottom)
	}
}

func TestSnap(t *testing.T) {
	g := newGrid(20)
	tests := []struct {
		i           int
		scroll      float32
		dpi         uint32
		top, bottom float32
	}{
		{i: 0, dpi: 120, top: 165, bottom: 190},
		{i: 4, dpi: 120, top: 318, bottom: 343},
		{i: 4, scroll: 61, dpi: 120, top: 241, bottom: 266},
		{i: 4, dpi: 96, top: 254, bottom: 274},
		{i: 4, dpi: 168, top: 445, bottom: 480},
	}
	for _, tt := range tests {
		r := snap(g.hint(tt.i), tt.scroll, tt.dpi)
		s := float32(tt.dpi) / 96
		if top, bottom := (r.Top-tt.scroll)*s, (r.Bottom-tt.scroll)*s; math.Abs(float64(top-tt.top)) > 0.001 || math.Abs(float64(bottom-tt.bottom)) > 0.001 {
			t.Errorf("hint(%d) scrolled by %v at %d dpi = %v to %v px, want %v to %v", tt.i, tt.scroll, tt.dpi, top, bottom, tt.top, tt.bottom)
		}
	}
}

func TestWhole(t *testing.T) {
	tests := []struct {
		v    float32
		dpi  uint32
		want float32
	}{
		{61, 96, 61},
		{61.4, 96, 61},
		{61, 120, 60.8},
		{61, 144, 61.333332},
		{122, 168, 122.28571},
	}
	for _, tt := range tests {
		if got := whole(tt.v, tt.dpi); math.Abs(float64(got-tt.want)) > 1e-4 {
			t.Errorf("whole(%v, %d) = %v, want %v", tt.v, tt.dpi, got, tt.want)
		}
	}
}

func TestAt(t *testing.T) {
	g := newGrid(20)
	tests := []struct {
		name         string
		x, y, scroll float32
		want         int
	}{
		{"first plate", 60, 70, 0, 0},
		{"first label", 60, 140, 0, 0},
		{"gap between plates", 110, 70, 0, -1},
		{"title zone", 60, 20, 0, -1},
		{"below the content", 60, 550, 0, -1},
		{"scrolled one row", 60, 70, 122, 4},
		{"fifth row after scrolling", 60, 500, 122, 16},
	}
	for _, tt := range tests {
		if got := g.at(tt.x, tt.y, tt.scroll); got != tt.want {
			t.Errorf("%s: at(%v, %v, %v) = %d, want %d", tt.name, tt.x, tt.y, tt.scroll, got, tt.want)
		}
	}
	if got := newGrid(18).at(380, 500, 122); got != -1 {
		t.Errorf("empty cell after the last entry = %d, want -1", got)
	}
}

func TestPlace(t *testing.T) {
	wide := win.Rect{Right: 2560, Bottom: 1392}
	small := win.Rect{Right: 600, Bottom: 800}
	tests := []struct {
		name  string
		tile  win.Rect
		work  win.Rect
		w, h  int32
		x, y  int32
		right bool
	}{
		{"tile at the right edge opens left", win.Rect{Left: 2480, Top: 10, Right: 2540, Bottom: 70}, wide, 550, 703, 1920, 10, false},
		{"tile at the left edge opens right", win.Rect{Left: 20, Top: 100, Right: 80, Bottom: 160}, wide, 550, 703, 90, 100, true},
		{"equal room opens right", win.Rect{Left: 1250, Top: 0, Right: 1310, Bottom: 60}, wide, 550, 703, 1320, 0, true},
		{"tile near the bottom moves up", win.Rect{Left: 2480, Top: 1300, Right: 2540, Bottom: 1360}, wide, 550, 703, 1920, 689, false},
		{"no room on either side moves over the tile", win.Rect{Left: 270, Top: 10, Right: 330, Bottom: 70}, small, 550, 300, 50, 10, true},
	}
	for _, tt := range tests {
		x, y, right := place(tt.tile, tt.work, tt.w, tt.h, 10)
		if x != tt.x || y != tt.y || right != tt.right {
			t.Errorf("%s: place = %d, %d, %v; want %d, %d, %v", tt.name, x, y, right, tt.x, tt.y, tt.right)
		}
	}
}

func TestAnchor(t *testing.T) {
	tile := win.Rect{Left: 2480, Top: 10, Right: 2540, Bottom: 70}
	if ax, ay := anchor(tile, 1920, 10, false, 440, 562, 120); ax != 440 || ay != 24 {
		t.Errorf("left of the tile = %v, %v; want 440, 24", ax, ay)
	}
	if ax, ay := anchor(tile, 2550, 10, true, 440, 562, 120); ax != 0 || ay != 24 {
		t.Errorf("right of the tile = %v, %v; want 0, 24", ax, ay)
	}
	low := win.Rect{Left: 2480, Top: 1300, Right: 2540, Bottom: 1360}
	if _, ay := anchor(low, 1920, 600, false, 440, 562, 120); ay != 562 {
		t.Errorf("tile below the panel: ay = %v, want 562", ay)
	}
}

func TestMove(t *testing.T) {
	tests := []struct {
		name               string
		i, n, cols, dx, dy int
		want               int
	}{
		{"nothing focused starts at the first", -1, 7, 3, 1, 0, 0},
		{"right", 0, 7, 3, 1, 0, 1},
		{"right at the row end goes on", 2, 7, 3, 1, 0, 3},
		{"right at the last stays", 6, 7, 3, 1, 0, 6},
		{"left at the first stays", 0, 7, 3, -1, 0, 0},
		{"down", 1, 7, 3, 0, 1, 4},
		{"down into a short last row", 5, 7, 3, 0, 1, 6},
		{"down from the last row stays", 6, 7, 3, 0, 1, 6},
		{"up", 4, 7, 3, 0, -1, 1},
		{"up from the first row stays", 1, 7, 3, 0, -1, 1},
	}
	for _, tt := range tests {
		if got := move(tt.i, tt.n, tt.cols, tt.dx, tt.dy); got != tt.want {
			t.Errorf("%s: move = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestPx(t *testing.T) {
	tests := []struct {
		dip  float32
		dpi  uint32
		want int32
	}{
		{54, 96, 54},
		{54, 120, 68}, // 67.5 rounds up
		{54, 144, 81},
		{8, 168, 14},
		{0, 120, 0},
	}
	for _, tt := range tests {
		if got := px(tt.dip, tt.dpi); got != tt.want {
			t.Errorf("px(%v, %d) = %d, want %d", tt.dip, tt.dpi, got, tt.want)
		}
	}
}

func TestInView(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		scroll   float32
		from, to int
	}{
		{"all rows fit", 11, 0, 0, 11},
		{"top", 22, 0, 0, 16},
		{"a little down", 22, 4, 0, 20},
		{"first row gone", 22, 122, 4, 20},
		{"half a row", 22, 183, 4, 22},
		{"end", 22, 244, 8, 22},
	}
	for _, tt := range tests {
		if from, to := newGrid(tt.n).inView(tt.scroll); from != tt.from || to != tt.to {
			t.Errorf("%s: %d to %d, want %d to %d", tt.name, from, to, tt.from, tt.to)
		}
	}
}

func TestRest(t *testing.T) {
	tests := []struct {
		name     string
		from, to int
		skip     []int
		want     []d2d.RectF
	}{
		{"nothing skipped", 0, 16, nil, []d2d.RectF{{Left: 20, Top: 50, Right: 420, Bottom: 538}}},
		{"scrolled", 4, 12, nil, []d2d.RectF{{Left: 20, Top: 172, Right: 420, Bottom: 416}}},
		{"middle", 0, 12, []int{5}, []d2d.RectF{
			{Left: 20, Top: 50, Right: 420, Bottom: 172},
			{Left: 20, Top: 172, Right: 120, Bottom: 294}, {Left: 220, Top: 172, Right: 420, Bottom: 294},
			{Left: 20, Top: 294, Right: 420, Bottom: 416},
		}},
		{"first and last of a row", 0, 4, []int{0, 3}, []d2d.RectF{{Left: 120, Top: 50, Right: 320, Bottom: 172}}},
		{"same column in two rows", 0, 8, []int{0, 4}, []d2d.RectF{{Left: 120, Top: 50, Right: 420, Bottom: 172}, {Left: 120, Top: 172, Right: 420, Bottom: 294}}},
		{"whole row", 0, 4, []int{0, 1, 2, 3}, nil},
	}
	for _, tt := range tests {
		got := newGrid(22).rest(tt.from, tt.to, func(i int) bool { return slices.Contains(tt.skip, i) })
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestBadgeStaysAboveName(t *testing.T) {
	g := newGrid(5)
	for i := range g.n {
		b, p, s := g.badge(i), g.plate(i), g.slot(i)
		if b.Right <= p.Right || b.Bottom <= p.Bottom || b.Right > s.Right {
			t.Errorf("badge %d at %v does not sit on the corner of plate %v in slot %v", i, b, p, s)
		}
		// the name is drawn from the picture, which must not hold a piece of the sign.
		if b.Bottom > g.nameSlot(i).Top {
			t.Errorf("badge %d ends at %v, below the top %v of the name", i, b.Bottom, g.nameSlot(i).Top)
		}
	}
}
