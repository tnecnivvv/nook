package tile

import (
	"slices"
	"testing"

	"nook/internal/win"
)

func TestFreeCells(t *testing.T) {
	// 3 columns and 3 rows of 100 px cells; the center of cell (c, r) is at 100c+50, 100r+50.
	r := raster{cell: win.Point{X: 100, Y: 100}, pad: win.Point{X: 26, Y: 26}, size: 48, last: win.Point{X: 2, Y: 2}}
	at := func(c, row int32) win.Point { return win.Point{X: 100*c + 50, Y: 100*row + 50} }
	var all []win.Point
	for c := range int32(3) {
		for row := range int32(3) {
			all = append(all, at(c, row))
		}
	}
	tests := []struct {
		name         string
		n            int
		c            win.Point
		icons, taken []win.Point
		want         []win.Point
	}{
		{name: "tile is gone: the first gets its cell", n: 2, c: at(1, 1), want: []win.Point{at(1, 1), at(0, 1)}},
		{name: "tile stays: a cell beside it", n: 1, c: at(1, 1), taken: []win.Point{at(1, 1)}, want: []win.Point{at(0, 1)}},
		{name: "icons around it", n: 1, c: at(1, 1), icons: []win.Point{at(0, 1), at(1, 0)}, taken: []win.Point{at(1, 1)}, want: []win.Point{at(1, 2)}},
		{name: "icon off the middle of its cell", n: 1, c: at(0, 0), icons: []win.Point{{X: 95, Y: 5}}, want: []win.Point{at(0, 1)}},
		{name: "corner", n: 3, c: at(2, 2), want: []win.Point{at(2, 2), at(1, 2), at(2, 1)}},
		{name: "fewer free cells than shortcuts", n: 3, c: at(0, 0), icons: all[1:], want: []win.Point{at(0, 0)}},
		{name: "no free cell", n: 1, c: at(0, 0), icons: all},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := freeCells(tt.n, tt.c, r, tt.icons, tt.taken); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
