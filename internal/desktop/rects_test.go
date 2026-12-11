package desktop

import (
	"testing"

	"nook/internal/win"
)

func TestCenter(t *testing.T) {
	tests := []struct {
		name string
		r    win.Rect
		want win.Point
	}{
		{"even edge", win.Rect{Right: 92, Bottom: 92}, win.Point{X: 46, Y: 46}},
		{"odd edge", win.Rect{Left: 10, Top: 5, Right: 31, Bottom: 26}, win.Point{X: 20, Y: 15}},
		{"left of and above the primary monitor", win.Rect{Left: -100, Top: -50, Right: -41, Bottom: 9}, win.Point{X: -71, Y: -21}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := center(tt.r); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
