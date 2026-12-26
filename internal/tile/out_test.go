package tile

import (
	"slices"
	"testing"

	"nook/internal/desktop"
	"nook/internal/win"
)

func TestOnIcon(t *testing.T) {
	icons := []win.Point{{X: 100, Y: 100}, {X: -200, Y: 50}}
	tests := []struct {
		name string
		p    win.Point
		want bool
	}{
		{"middle", win.Point{X: 100, Y: 100}, true},
		{"first pixel", win.Point{X: 76, Y: 76}, true},
		{"last pixel", win.Point{X: 123, Y: 123}, true},
		{"right of it", win.Point{X: 124, Y: 100}, false},
		{"above it", win.Point{X: 100, Y: 75}, false},
		{"on the left monitor", win.Point{X: -210, Y: 40}, true},
		{"between the icons", win.Point{X: 0, Y: 60}, false},
	}
	for _, tt := range tests {
		if got := onIcon(tt.p, icons, 48); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

// the last shortcut and the dragged one never get the same cell.
func TestLastAndDragged(t *testing.T) {
	lay := layA
	r := rasterOf(monA, lay)
	at := func(c, row int32) win.Point {
		p := r.at(win.Point{X: c, Y: row})
		return win.Point{X: p.X + r.size/2, Y: p.Y + r.size/2}
	}
	rb := rasterOf(monB, lay)
	b := rb.at(rb.last)
	corner := win.Point{X: b.X + rb.size/2, Y: b.Y + rb.size/2}
	tests := []struct {
		name  string
		to    win.Point
		mon   monitor
		icons []win.Point
		taken []win.Point
		want  win.Point
	}{
		{name: "free cell", to: at(8, 5), mon: monA, want: at(8, 5)},
		{name: "a bit off the cell", to: win.Point{X: at(8, 5).X + 20, Y: at(8, 5).Y - 30}, mon: monA, want: at(8, 5)},
		{name: "cell of the tile", to: at(3, 3), mon: monA, want: at(2, 3)},
		{name: "icon there", to: at(8, 5), mon: monA, icons: []win.Point{at(8, 5)}, want: at(7, 5)},
		{name: "other tile there", to: at(8, 5), mon: monA, taken: []win.Point{at(8, 5), at(7, 5)}, want: at(9, 5)},
		{name: "outside the work area", to: win.Point{X: at(0, 0).X - 40, Y: at(0, 0).Y - 30}, mon: monA, want: at(0, 0)},
		{name: "other scaling, last cell", to: win.Point{X: corner.X + 30, Y: corner.Y + 30}, mon: monB, want: corner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lay := lay
			lay.icons = tt.icons
			// an icon must not move the grid the cells are counted in.
			if len(tt.icons) > 0 && rasterOf(monA, lay).pad != r.pad {
				t.Fatal("other grid")
			}
			got := placesNear([]string{"last"}, at(3, 3), monA, lay, tt.taken)
			got = append(got, placesNear([]string{"dragged"}, tt.to, tt.mon, lay, keep(tt.taken, got))...)
			want := []desktop.Place{{Path: "last", Center: at(3, 3)}, {Path: "dragged", Center: tt.want}}
			if !slices.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
