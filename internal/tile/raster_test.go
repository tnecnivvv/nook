package tile

import (
	"testing"

	"nook/internal/desktop"
	"nook/internal/win"
)

func TestRasterOf(t *testing.T) {
	medium := desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}}
	iconB := desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98}, Icons: []win.Point{{X: 2136, Y: 92}, {X: 1837, Y: 30}}}
	tests := []struct {
		name string
		mon  monitor
		lay  layout
		want raster
	}{
		{"primary without icons", monA, layA,
			raster{corner: win.Point{X: 0, Y: 2}, cell: win.Point{X: 75, Y: 98}, pad: win.Point{X: 13, Y: 4}, size: 48, last: win.Point{X: 24, Y: 9}}},
		{"primary through its own icon, not the first one", monA, newLayout(iconB, monA),
			raster{corner: win.Point{X: 1800, Y: 2}, cell: win.Point{X: 75, Y: 98}, pad: win.Point{X: 13, Y: 4}, size: 48, first: win.Point{X: -24}, last: win.Point{Y: 9}}},
		{"150 % without icons: top left of the work area", monB, newLayout(medium, monA),
			raster{corner: win.Point{X: 1920, Y: 2}, cell: win.Point{X: 113, Y: 147}, pad: win.Point{X: 20, Y: 6}, size: 72, last: win.Point{X: 21, Y: 8}}},
		{"150 % through its icon", monB, newLayout(iconB, monA),
			raster{corner: win.Point{X: 2080, Y: 50}, cell: win.Point{X: 113, Y: 147}, pad: win.Point{X: 20, Y: 6}, size: 72, first: win.Point{X: -1}, last: win.Point{X: 20, Y: 8}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rasterOf(tt.mon, tt.lay); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
