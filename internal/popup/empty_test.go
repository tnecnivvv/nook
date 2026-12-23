package popup

import "testing"

func TestEmptyGrid(t *testing.T) {
	g := newGrid(0).fit(1000)
	g.lines = 1
	if w, h := g.size(); w != 240 || h != 168 || g.cols != 2 || g.shown != 1 {
		t.Errorf("empty stack = %d cols, %d shown, %vx%v; want 2, 1, 240x168", g.cols, g.shown, w, h)
	}
	if from, to := g.inView(0); from != 0 || to != 0 {
		t.Errorf("in view %d to %d, want nothing", from, to)
	}
	if i := g.at(120, 100, 0); i != -1 {
		t.Errorf("a click hits entry %d", i)
	}
	if m := g.maxScroll(); m != 0 {
		t.Errorf("scrolls by %v", m)
	}
}
