package popup

import (
	"slices"
	"testing"
	"time"
)

func TestGlideAfterRemoval(t *testing.T) {
	tests := []struct {
		name     string
		n        int // entries before the removal
		gone, i  int
		scrolled float32 // how far the lost row scrolled the content back
		p        float64
		dx, dy   float32 // distance from the new place
	}{
		{"entry before the removed one stays", 7, 3, 2, 0, 0, 0, 0},
		{"next entry starts one column to the right", 7, 3, 3, 0, 0, 100, 0},
		{"first of the next row starts down left", 7, 1, 2, 0, 0, -200, 122},
		{"half way", 7, 3, 3, 0, 0.5, 12.5, 0},
		{"at the end all are in place", 7, 1, 2, 0, 1, 0, 0},
		{"a lost row moves the entries before it down", 17, 16, 5, 122, 0, 0, -122},
		{"a lost row and a new place cancel out in height", 17, 0, 15, 122, 0, -300, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Popup{g: newGrid(tt.n)}
			from := slices.Delete(p.spots(), tt.gone, tt.gone+1)
			for i := range from {
				from[i].y -= tt.scrolled
			}
			p.g = p.g.without()
			p.glide = &glide{from: from, p: tt.p}
			x, y := p.g.cell(tt.i)
			if at := p.spot(tt.i); at != (spot{x + tt.dx, y + tt.dy}) {
				t.Errorf("seen at %v, want %v, %v away from %v, %v", at, tt.dx, tt.dy, x, y)
			}
		})
	}
}

func TestGlideStep(t *testing.T) {
	m, now := glide{}, time.Now()
	if !m.step(now) || m.p != 0 {
		t.Errorf("first step: progress %v, want 0 and more to come", m.p)
	}
	if !m.step(now.Add(glideTime/2)) || !near(m.p, 0.5) {
		t.Errorf("half way: progress %v, want 0.5 and more to come", m.p)
	}
	if m.step(now.Add(2*glideTime)) || m.p != 1 {
		t.Errorf("past the end: progress %v, want 1 and done", m.p)
	}
}

func TestWithout(t *testing.T) {
	tests := []struct {
		n, removed  int
		rows, shown int
		maxScroll   float32
	}{
		{n: 5, removed: 1, rows: 2, shown: 2, maxScroll: 0},
		{n: 5, removed: 2, rows: 1, shown: 2, maxScroll: 0},
		{n: 17, removed: 0, rows: 5, shown: 4, maxScroll: 122},
		{n: 17, removed: 1, rows: 4, shown: 4, maxScroll: 0},
	}
	for _, tt := range tests {
		g := newGrid(tt.n)
		cols := g.cols
		w, h := g.size()
		for range tt.removed {
			g = g.without()
		}
		if g.n != tt.n-tt.removed || g.rows != tt.rows || g.shown != tt.shown || g.maxScroll() != tt.maxScroll {
			t.Errorf("%d without %d = %+v, scrolls %v; want %d rows, %d shown, scrolls %v", tt.n, tt.removed, g, g.maxScroll(), tt.rows, tt.shown, tt.maxScroll)
		}
		if gw, gh := g.size(); g.cols != cols || gw != w || gh != h {
			t.Errorf("%d without %d changed the panel to %d columns, %vx%v", tt.n, tt.removed, g.cols, gw, gh)
		}
	}
}

func TestFocusAfter(t *testing.T) {
	tests := []struct {
		name           string
		focus, gone, n int
		want           int
	}{
		{"no focus", -1, 2, 5, -1},
		{"before the removed one", 1, 2, 5, 1},
		{"on the removed one goes to the next", 2, 2, 5, 2},
		{"on the removed last one goes to the new last", 5, 5, 5, 4},
		{"behind the removed one", 4, 2, 5, 3},
	}
	for _, tt := range tests {
		if got := focusAfter(tt.focus, tt.gone, tt.n); got != tt.want {
			t.Errorf("%s: %d, want %d", tt.name, got, tt.want)
		}
	}
}
