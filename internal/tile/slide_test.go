package tile

import (
	"testing"

	"nook/internal/win"
)

func TestSlidePoint(t *testing.T) {
	from, to := win.Point{X: 0, Y: 0}, win.Point{X: 100, Y: -50}
	tests := []struct {
		name string
		p    float64
		want win.Point
	}{
		{"start", 0, from},
		{"half the time, most of the way", 0.5, win.Point{X: 88, Y: -44}},
		{"end", 1, to},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := slidePoint(from, to, tt.p); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
