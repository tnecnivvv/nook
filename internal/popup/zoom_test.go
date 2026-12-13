package popup

import (
	"math"
	"testing"
	"time"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestLevels(t *testing.T) {
	tests := []struct {
		name string
		got  float64
		want float64
	}{
		{"open start", openLevel(0), 0},
		{"open first picture", openLevel(float64(openLead) / float64(openTime)), 0.115264},
		{"open half", openLevel(0.5), 0.875},
		{"open end", openLevel(1), 1},
		{"close start", closeLevel(0, 1), 1},
		{"close half", closeLevel(0.5, 1), 0.875},
		{"close end", closeLevel(1, 1), 0},
		{"close from half open keeps the level", closeLevel(0, 0.6), 0.6},
		{"close from half open ends at 0", closeLevel(1, 0.6), 0},
	}
	for _, tt := range tests {
		if !near(tt.got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestProgress(t *testing.T) {
	start := time.Now()
	if p := progress(start, start.Add(125*time.Millisecond), openTime); !near(p, 0.5) {
		t.Errorf("half way = %v, want 0.5", p)
	}
	if p := progress(start, start.Add(time.Second), openTime); p != 1 {
		t.Errorf("past the end = %v, want 1", p)
	}
}

func TestView(t *testing.T) {
	apply := func(v view, x, y float32) (float32, float32) { return x*v.s + v.x, y*v.s + v.y }
	tests := []struct {
		name         string
		v            view
		x, y, wx, wy float32
	}{
		{"closed keeps the anchor in place", zoomView(0, 440, 16), 440, 16, 440, 16},
		{"closed shrinks to 30 percent", zoomView(0, 440, 16), 0, 16, 308, 16},
		{"open is the identity", zoomView(1, 440, 16), 100, 200, 100, 200},
		{"shift scrolls before zooming", zoomView(1, 0, 0).shift(0, -122), 60, 200, 60, 78},
		{"around keeps its center", zoomView(1, 0, 0).around(50, 50, 1.05), 50, 50, 50, 50},
		{"around scales away from its center", zoomView(1, 0, 0).around(50, 50, 1.05), 70, 50, 71, 50},
		{"around inside a zoom", zoomView(0, 0, 0).around(50, 50, 2), 60, 50, 21, 15},
	}
	for _, tt := range tests {
		gx, gy := apply(tt.v, tt.x, tt.y)
		if math.Abs(float64(gx-tt.wx)) > 1e-4 || math.Abs(float64(gy-tt.wy)) > 1e-4 {
			t.Errorf("%s: %v, %v -> %v, %v; want %v, %v", tt.name, tt.x, tt.y, gx, gy, tt.wx, tt.wy)
		}
	}
}
