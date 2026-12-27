package popup

import (
	"testing"
	"time"
)

func TestEdgeScroll(t *testing.T) {
	big := newGrid(40) // 10 rows, 4 shown, scrolls 732
	c := big.content()
	tests := []struct {
		name   string
		g      grid
		scroll float32
		y      float32
		want   float32
	}{
		{"middle stays", big, 100, (c.Top + c.Bottom) / 2, 100},
		{"just inside the top zone stays", big, 100, c.Top + edgeIn, 100},
		{"half speed up", big, 100, c.Top + edgeIn - edgeZone/2, 65},
		{"full speed above the content", big, 100, 0, 30},
		{"half speed down", big, 100, c.Bottom - edgeIn + edgeZone/2, 135},
		{"full speed at the edge of the panel", big, 100, c.Bottom + padBottom, 170},
		{"stops at the top", big, 10, 0, 0},
		{"stops at the bottom", big, 700, c.Bottom + padBottom, 732},
		{"nothing to scroll", newGrid(6), 0, 0, 0},
	}
	for _, tt := range tests {
		if got := edgeScroll(tt.g, tt.scroll, tt.y, 100*time.Millisecond); !near(float64(got), float64(tt.want)) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
