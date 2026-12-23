package tile

import (
	"testing"

	"nook/internal/desktop"
	"nook/internal/stack"
	"nook/internal/win"
)

func TestNewSpot(t *testing.T) {
	scaled := monitor{name: monA.name, work: win.Rect{Right: 2560, Bottom: 1380}, dpi: 120, primary: true}
	layS := newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 93, Y: 122}}, scaled)
	icon := layA
	icon.icons = []win.Point{{X: 1837, Y: 30}}
	tests := []struct {
		name  string
		mon   monitor
		lay   layout
		taken []win.Point
		x, y  int32
	}{
		{"empty desktop", monA, layA, nil, 1813, 6},
		{"icon in the first cell", monA, icon, nil, 1813, 104},
		{"icon and a tile below it", monA, icon, []win.Point{{X: 1837, Y: 128}}, 1813, 202},
		{"125 %", scaled, layS, nil, 2434, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newSpot(tt.mon, tt.lay, tt.taken)
			if got.x != tt.x || got.y != tt.y || got.dpi != tt.mon.dpi {
				t.Errorf("got %d, %d at %d dpi, want %d, %d", got.x, got.y, got.dpi, tt.x, tt.y)
			}
			if got.pos == nil || got.pos.Monitor != tt.mon.name {
				t.Errorf("position to save = %v, want one on %s", got.pos, tt.mon.name)
			}
		})
	}
}

// new stacks stay in their cells when all tiles are placed again.
func TestNewSpotsStay(t *testing.T) {
	var stacks []*stack.Stack
	var taken []win.Point
	var want []win.Point
	for _, id := range []string{"c", "a", "b"} {
		at := newSpot(monA, layA, taken)
		stacks = append(stacks, &stack.Stack{ID: id, Pos: at.pos})
		taken = append(taken, at.center(layA))
		want = append(want, win.Point{X: at.x, Y: at.y})
	}
	for i, at := range spots(stacks, mons, layA) {
		if got := (win.Point{X: at.x, Y: at.y}); got != want[i] {
			t.Errorf("stack %d moved from %v to %v", i, want[i], got)
		}
	}
	if want[0] == want[1] || want[1] == want[2] {
		t.Errorf("stacks share a cell: %v", want)
	}
}
