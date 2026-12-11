package tile

import (
	"reflect"
	"testing"

	"nook/internal/desktop"
	"nook/internal/win"
)

// monV is the primary monitor of the measured desktop: 2560 x 1440 at 125 % with the taskbar at the bottom.
var monV = monitor{name: `\\.\DISPLAY1`, work: win.Rect{Right: 2560, Bottom: 1380}, dpi: 120, primary: true}

func TestNewLayout(t *testing.T) {
	icons := []win.Point{{X: 2278, Y: 37}, {X: 2278, Y: 159}}
	tests := []struct {
		name string
		grid desktop.Grid
		mon  monitor
		want layout
	}{
		{"origin from the first icon", desktop.Grid{Icon: 48, Cell: win.Point{X: 93, Y: 122}, Icons: icons}, monV,
			layout{icon: 48, label: 74.4, cell: win.Point{X: 93, Y: 122}, dpi: 120, origin: win.Point{X: 2278, Y: 37}, icons: icons}},
		{"arrange flags kept", desktop.Grid{Icon: 48, Cell: win.Point{X: 93, Y: 122}, Icons: icons, Arrange: 0x5}, monV,
			layout{icon: 48, label: 74.4, cell: win.Point{X: 93, Y: 122}, dpi: 120, origin: win.Point{X: 2278, Y: 37}, icons: icons, arrange: 0x5}},
		{"no icons, 125 %", desktop.Grid{Icon: 48, Cell: win.Point{X: 93, Y: 122}}, monV,
			layout{icon: 48, label: 74.4, cell: win.Point{X: 93, Y: 122}, dpi: 120, origin: win.Point{X: 46, Y: 37}}},
		{"no icons, taskbar at the top", desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}}, monitor{work: win.Rect{Top: 48, Right: 1920, Bottom: 1080}, dpi: 96},
			layout{icon: 48, label: 75, cell: win.Point{X: 75, Y: 98}, dpi: 96, origin: win.Point{X: 37, Y: 78}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newLayout(tt.grid, tt.mon); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFloorDiv(t *testing.T) {
	tests := []struct {
		a, b        int32
		floor, ceil int32
	}{
		{7, 2, 3, 4},
		{6, 2, 3, 3},
		{-7, 2, -4, -3},
		{-6, 2, -3, -3},
		{0, 5, 0, 0},
	}
	for _, tt := range tests {
		if f, c := floorDiv(tt.a, tt.b), ceilDiv(tt.a, tt.b); f != tt.floor || c != tt.ceil {
			t.Errorf("%d / %d: got floor %d, ceil %d, want %d, %d", tt.a, tt.b, f, c, tt.floor, tt.ceil)
		}
	}
}
