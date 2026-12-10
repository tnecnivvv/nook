package tile

import (
	"testing"

	"nook/internal/win"
)

func TestPastThreshold(t *testing.T) {
	down := win.Point{X: 100, Y: 100}
	tests := []struct {
		name string
		now  win.Point
		want bool
	}{
		{"on the threshold", win.Point{X: 104, Y: 100}, false},
		{"one pixel past it", win.Point{X: 105, Y: 100}, true},
		{"upwards", win.Point{X: 100, Y: 95}, true},
		{"small move both ways", win.Point{X: 97, Y: 103}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pastThreshold(down, tt.now, 4, 4); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGrab(t *testing.T) {
	g := newGrab(win.Point{X: 110, Y: 40}, win.Point{X: 100, Y: 20}, 88)
	tests := []struct {
		name string
		size int32
		want win.Point
	}{
		{"same size", 88, win.Point{X: 490, Y: 480}},
		{"grown to 150 %", 132, win.Point{X: 485, Y: 470}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := g.topLeft(win.Point{X: 500, Y: 500}, tt.size); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
