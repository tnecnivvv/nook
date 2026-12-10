package tile

import (
	"reflect"
	"testing"

	"nook/internal/stack"
	"nook/internal/win"
)

var (
	monA = monitor{name: `\\.\DISPLAY1`, work: win.Rect{Right: 1920, Bottom: 1032}, dpi: 96, primary: true}
	monB = monitor{name: `\\.\DISPLAY2`, work: win.Rect{Left: 1920, Right: 4480, Bottom: 1392}, dpi: 144}
	mons = []monitor{monB, monA}
)

func TestSaved(t *testing.T) {
	tests := []struct {
		name string
		pos  stack.Pos
		x, y int32
		mon  string
	}{
		{"on the primary monitor", stack.Pos{Monitor: monA.name, X: 100, Y: 50}, 100, 50, monA.name},
		{"on a 150 % monitor", stack.Pos{Monitor: monB.name, X: 100, Y: 50}, 2070, 75, monB.name},
		{"monitor gone", stack.Pos{Monitor: `\\.\DISPLAY3`, X: 100, Y: 50}, 100, 50, monA.name},
		{"monitor gone, pulled into view", stack.Pos{Monitor: `\\.\DISPLAY3`, X: 2000, Y: 1200}, 1832, 944, monA.name},
		{"above and left of the work area", stack.Pos{Monitor: monA.name, X: -40, Y: -10}, 0, 0, monA.name},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, m := saved(tt.pos, mons)
			if x != tt.x || y != tt.y || m.name != tt.mon {
				t.Errorf("got %d, %d on %s, want %d, %d on %s", x, y, m.name, tt.x, tt.y, tt.mon)
			}
		})
	}
}

func TestDefaults(t *testing.T) {
	tests := []struct {
		name string
		n    int
		mon  monitor
		want map[int]win.Point
	}{
		{"column, then next column to the left", 9, monA, map[int]win.Point{0: {X: 1816, Y: 16}, 1: {X: 1816, Y: 152}, 6: {X: 1816, Y: 832}, 7: {X: 1686, Y: 16}, 8: {X: 1686, Y: 152}}},
		{"150 % monitor right of the primary", 2, monB, map[int]win.Point{0: {X: 4324, Y: 24}, 1: {X: 4324, Y: 228}}},
		{"work area smaller than a tile", 2, monitor{work: win.Rect{Right: 100, Bottom: 100}, dpi: 96}, map[int]win.Point{0: {X: 0, Y: 12}, 1: {X: 0, Y: 12}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pts := defaults(tt.n, tt.mon)
			if len(pts) != tt.n {
				t.Fatalf("got %d points, want %d", len(pts), tt.n)
			}
			for i, want := range tt.want {
				if pts[i] != want {
					t.Errorf("point %d = %v, want %v", i, pts[i], want)
				}
			}
		})
	}
}

func TestSpots(t *testing.T) {
	stacks := []*stack.Stack{
		{ID: "b2", Name: "games"},
		{ID: "a1"},
		{ID: "c3", Name: "Apps"},
		{ID: "d4", Name: "Games", Pos: &stack.Pos{Monitor: monB.name, X: 100, Y: 50}},
		{ID: "a0", Name: "Games"},
	}
	want := []spot{
		{x: 1816, y: 288, dpi: 96},
		{x: 1816, y: 424, dpi: 96},
		{x: 1816, y: 16, dpi: 96},
		{x: 2070, y: 75, dpi: 144},
		{x: 1816, y: 152, dpi: 96},
	}
	if got := spots(stacks, mons); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestClamp(t *testing.T) {
	work := win.Rect{Left: 1920, Top: 0, Right: 3840, Bottom: 1040}
	tests := []struct {
		name         string
		x, y         int32
		wantX, wantY int32
	}{
		{"inside", 2000, 500, 2000, 500},
		{"over the right and bottom edge", 3800, 1000, 3752, 952},
		{"left of the work area", 1000, -30, 1920, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if x, y := clamp(tt.x, tt.y, 88, work); x != tt.wantX || y != tt.wantY {
				t.Errorf("got %d, %d, want %d, %d", x, y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestToPos(t *testing.T) {
	tests := []struct {
		name string
		x, y int32
		mon  monitor
		want stack.Pos
	}{
		{"100 %", 100, 50, monA, stack.Pos{Monitor: monA.name, X: 100, Y: 50}},
		{"150 %", 2070, 75, monB, stack.Pos{Monitor: monB.name, X: 100, Y: 50}},
		{"150 %, rounded to whole dip", 2221, 10, monB, stack.Pos{Monitor: monB.name, X: 201, Y: 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toPos(tt.x, tt.y, tt.mon); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLabelRect(t *testing.T) {
	tests := []struct {
		name string
		x, y int32
		size int32
		dpi  uint32
		want win.Rect
	}{
		{"100 %", 1816, 16, 88, 96, win.Rect{Left: 1801, Top: 108, Right: 1919, Bottom: 148}},
		{"150 %", 2070, 75, 132, 144, win.Rect{Left: 2048, Top: 213, Right: 2225, Bottom: 273}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := labelRect(tt.x, tt.y, tt.size, tt.dpi); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
