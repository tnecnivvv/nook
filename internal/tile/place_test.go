package tile

import (
	"reflect"
	"testing"

	"nook/internal/desktop"
	"nook/internal/stack"
	"nook/internal/win"
)

var (
	monA = monitor{name: `\\.\DISPLAY1`, work: win.Rect{Right: 1920, Bottom: 1032}, dpi: 96, primary: true}
	monB = monitor{name: `\\.\DISPLAY2`, work: win.Rect{Left: 1920, Right: 4480, Bottom: 1392}, dpi: 144}
	mons = []monitor{monB, monA}
	// medium icons at 100 % without any icon on the desktop.
	layA = newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}}, monA)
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
		{"monitor gone, pulled into view", stack.Pos{Monitor: `\\.\DISPLAY3`, X: 2000, Y: 1200}, 1872, 984, monA.name},
		{"above and left of the work area", stack.Pos{Monitor: monA.name, X: -40, Y: -10}, 0, 0, monA.name},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, m := saved(tt.pos, mons, 48)
			if x != tt.x || y != tt.y || m.name != tt.mon {
				t.Errorf("got %d, %d on %s, want %d, %d on %s", x, y, m.name, tt.x, tt.y, tt.mon)
			}
		})
	}
}

func TestFreeSpots(t *testing.T) {
	// the measured desktop: icons in the three right columns and a few more elsewhere.
	icons := []win.Point{{X: 46, Y: 37}, {X: 2278, Y: 37}, {X: 2278, Y: 159}, {X: 2371, Y: 37}, {X: 2371, Y: 159}, {X: 2464, Y: 37},
		{X: 2464, Y: 159}, {X: 2464, Y: 281}, {X: 2464, Y: 1135}, {X: 2464, Y: 1257}, {X: 1627, Y: 647}}
	layV := newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 93, Y: 122}, Icons: icons}, monV)
	small := monitor{work: win.Rect{Right: 100, Bottom: 130}, dpi: 96, primary: true}
	tiny := monitor{work: win.Rect{Right: 60, Bottom: 60}, dpi: 96, primary: true}
	tests := []struct {
		name  string
		n     int
		mon   monitor
		lay   layout
		taken []win.Point
		want  map[int]win.Point
	}{
		{"measured desktop: right column below the icons, then one column left", 8, monV, layV, nil,
			map[int]win.Point{0: {X: 2434, Y: 373}, 3: {X: 2434, Y: 739}, 5: {X: 2434, Y: 983}, 6: {X: 2341, Y: 251}, 7: {X: 2341, Y: 373}}},
		{"a tile already there takes its cell", 1, monV, layV, []win.Point{{X: 2464, Y: 403}},
			map[int]win.Point{0: {X: 2434, Y: 495}}},
		{"no icons, 100 %", 11, monA, layA, nil,
			map[int]win.Point{0: {X: 1813, Y: 6}, 1: {X: 1813, Y: 104}, 9: {X: 1813, Y: 888}, 10: {X: 1738, Y: 6}}},
		{"grid from an icon on a monitor left of the primary", 1, monA,
			newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: -1883, Y: 30}}}, monA), nil,
			map[int]win.Point{0: {X: 1843, Y: 6}}},
		{"no free cell: first cell", 2, small, newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 37, Y: 30}}}, small), nil,
			map[int]win.Point{0: {X: 13, Y: 6}, 1: {X: 13, Y: 6}}},
		{"work area smaller than a cell", 1, tiny, newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}}, tiny), nil,
			map[int]win.Point{0: {X: 0, Y: 6}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pts := freeSpots(tt.n, tt.mon, tt.lay, tt.taken)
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
	lay := newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 1837, Y: 30}}}, monA)
	stacks := []*stack.Stack{
		{ID: "b2", Name: "games"},
		{ID: "a1"},
		{ID: "c3", Name: "Apps"},
		{ID: "d4", Name: "Games", Pos: &stack.Pos{Monitor: monB.name, X: 100, Y: 50}},
		{ID: "a0", Name: "Games"},
		{ID: "e5", Name: "Zed", Pos: &stack.Pos{Monitor: monA.name, X: 1813, Y: 104}},
	}
	// the icon takes the first cell and e5 the second, so the free stacks start in the third; d4 snaps into a cell on its 150 % monitor.
	want := []spot{
		{x: 1813, y: 398, dpi: 96},
		{x: 1813, y: 496, dpi: 96},
		{x: 1813, y: 202, dpi: 96},
		{x: 2053, y: 8, dpi: 144, pos: &stack.Pos{Monitor: monB.name, X: 89, Y: 5}},
		{x: 1813, y: 300, dpi: 96},
		{x: 1813, y: 104, dpi: 96},
	}
	if got := spots(stacks, mons, lay); !reflect.DeepEqual(got, want) {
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
		w, h float64
		want win.Rect
	}{
		{"100 %, as wide as the cell", 1813, 6, 48, 96, 75, 40, win.Rect{Left: 1800, Top: 56, Right: 1875, Bottom: 96}},
		{"125 %, measured cell", 2434, 373, 60, 120, 74.4, 40, win.Rect{Left: 2418, Top: 436, Right: 2511, Bottom: 486}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := labelRect(tt.x, tt.y, tt.size, tt.dpi, tt.w, tt.h); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSpotsSnap(t *testing.T) {
	// the icon takes the top right cell, x 1813, y 6.
	lay := newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 1837, Y: 30}}}, monA)
	small := monitor{name: `\\.\DISPLAY9`, work: win.Rect{Right: 100, Bottom: 130}, dpi: 96, primary: true}
	at := func(mon string, x, y int) *stack.Pos { return &stack.Pos{Monitor: mon, X: x, Y: y} }
	tests := []struct {
		name string
		pos  []*stack.Pos
		mons []monitor
		lay  layout
		want []spot
	}{
		{"off the grid: nearest cell, saved", []*stack.Pos{at(monA.name, 1700, 200)}, mons, lay,
			[]spot{{x: 1663, y: 202, dpi: 96, pos: at(monA.name, 1663, 202)}}},
		{"in its cell: stays, not saved", []*stack.Pos{at(monA.name, 1738, 202)}, mons, lay,
			[]spot{{x: 1738, y: 202, dpi: 96}}},
		{"on an icon: next cell", []*stack.Pos{at(monA.name, 1813, 6)}, mons, lay,
			[]spot{{x: 1738, y: 6, dpi: 96, pos: at(monA.name, 1738, 6)}}},
		{"two on one cell: the one in it keeps it", []*stack.Pos{at(monA.name, 1745, 210), at(monA.name, 1738, 202)}, mons, lay,
			[]spot{{x: 1813, y: 202, dpi: 96, pos: at(monA.name, 1813, 202)}, {x: 1738, y: 202, dpi: 96}}},
		{"monitor gone: snaps on the primary, keeps the saved monitor", []*stack.Pos{at(`\.\DISPLAY3`, 1700, 200)}, mons, lay,
			[]spot{{x: 1663, y: 202, dpi: 96}}},
		{"no free cell: stays where it was saved", []*stack.Pos{at(small.name, 20, 20)}, []monitor{small},
			newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 37, Y: 30}}}, small),
			[]spot{{x: 20, y: 20, dpi: 96}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stacks := make([]*stack.Stack, len(tt.pos))
			for i, p := range tt.pos {
				stacks[i] = &stack.Stack{ID: string(rune('a' + i)), Pos: p}
			}
			if got := spots(stacks, tt.mons, tt.lay); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSnap(t *testing.T) {
	// the icon takes the top right cell of monA; tiles there sit at x 13 + 75 * column and y 6 + 98 * row.
	lay := newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 1837, Y: 30}}}, monA)
	// one more icon on monB lines up the grid there.
	layB := newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 1837, Y: 30}, {X: 2136, Y: 92}}}, monA)
	tiny := monitor{work: win.Rect{Right: 60, Bottom: 60}, dpi: 96, primary: true}
	tests := []struct {
		name   string
		center win.Point
		mon    monitor
		lay    layout
		taken  []win.Point
		want   win.Point
		ok     bool
	}{
		{"center in a free cell", win.Point{X: 1754, Y: 224}, monA, lay, nil, win.Point{X: 1738, Y: 202}, true},
		{"cell taken by a tile: nearest neighbor", win.Point{X: 1754, Y: 224}, monA, lay, []win.Point{{X: 1762, Y: 226}}, win.Point{X: 1663, Y: 202}, true},
		{"on an icon: next cell", win.Point{X: 1844, Y: 34}, monA, lay, nil, win.Point{X: 1738, Y: 6}, true},
		{"between two cells: the nearer one", win.Point{X: 1724, Y: 30}, monA, lay, nil, win.Point{X: 1663, Y: 6}, true},
		{"below the last whole row: last row", win.Point{X: 1762, Y: 1024}, monA, lay, nil, win.Point{X: 1738, Y: 888}, true},
		{"150 % monitor without icons", win.Point{X: 2106, Y: 111}, monB, lay, nil, win.Point{X: 2053, Y: 8}, true},
		{"150 % monitor, grid through its icon, icon cell taken", win.Point{X: 2186, Y: 96}, monB, layB, nil, win.Point{X: 2213, Y: 56}, true},
		{"work area smaller than a cell", win.Point{X: 30, Y: 30}, tiny, newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}}, tiny), nil, win.Point{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := snap(tt.center, tt.mon, tt.lay, tt.taken)
			if got != tt.want || ok != tt.ok {
				t.Errorf("got %v, %v, want %v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
