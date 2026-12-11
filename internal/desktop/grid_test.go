package desktop

import (
	"testing"

	"nook/internal/win"
)

func TestImageCenter(t *testing.T) {
	// reported points and image centers measured on the desktop.
	tests := []struct {
		name    string
		p       win.Point
		arrange bool
		cellW   int32
		k       int32
		want    win.Point
	}{
		{"off, 125 % medium", win.Point{X: 2341, Y: 2}, false, 93, 60, win.Point{X: 2371, Y: 37}},
		{"on, 125 % medium", win.Point{X: 0, Y: 493}, true, 93, 60, win.Point{X: 46, Y: 525}},
		{"off, 175 % small", win.Point{X: 38, Y: 452}, false, 133, 56, win.Point{X: 66, Y: 485}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := imageCenter(tt.p, tt.arrange, tt.cellW, tt.k); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
