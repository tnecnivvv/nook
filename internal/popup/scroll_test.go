package popup

import (
	"math"
	"testing"
)

func TestWheel(t *testing.T) {
	m := newGrid(28).maxScroll() // 7 rows, 4 shown: 366
	tests := []struct {
		name   string
		scroll float32
		delta  int16
		want   float32
	}{
		{"one notch down", 0, -120, 61},
		{"one notch up", 122, 120, 61},
		{"touchpad step", 0, -30, 15.25},
		{"stops at the top", 30, 240, 0},
		{"stops at the bottom", 350, -240, 366},
	}
	for _, tt := range tests {
		if got := wheel(tt.scroll, tt.delta, m); got != tt.want {
			t.Errorf("%s: wheel = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestReveal(t *testing.T) {
	g := newGrid(28)
	tests := []struct {
		name   string
		scroll float32
		i      int
		want   float32
	}{
		{"visible row stays", 0, 5, 0},
		{"row below scrolls down to its bottom", 0, 17, 122},
		{"row above scrolls up to its top", 244, 4, 122},
		{"last row", 0, 27, 366},
	}
	for _, tt := range tests {
		if got := reveal(g, tt.scroll, tt.i); got != tt.want {
			t.Errorf("%s: reveal = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestBar(t *testing.T) {
	if _, _, ok := bar(newGrid(16), 0, false); ok {
		t.Error("bar of 16 entries: want none")
	}
	g := newGrid(20) // content 56..532, 122 to scroll
	track, thumb, ok := bar(g, 0, false)
	if !ok || track.Left != 434 || track.Right != 436 || track.Top != 56 || track.Bottom != 532 {
		t.Fatalf("track = %+v, %v", track, ok)
	}
	// 476 of 598 is shown, so the thumb is 378.89 long and starts at the top.
	if math.Abs(float64(thumb.Bottom-thumb.Top)-378.8896) > 1e-3 || thumb.Top != 56 {
		t.Errorf("thumb at 0 = %+v", thumb)
	}
	if _, thumb, _ = bar(g, 122, true); math.Abs(float64(thumb.Bottom)-532) > 1e-3 || thumb.Left != 430 {
		t.Errorf("wide thumb at the end = %+v", thumb)
	}
	if got := drag(g, 0, 97.1104/2); math.Abs(float64(got)-61) > 1e-3 {
		t.Errorf("drag half the room = %v, want 61", got)
	}
	if got := drag(g, 0, 1000); got != 122 {
		t.Errorf("drag past the end = %v, want 122", got)
	}
	if !onBar(g, 430, 100) || onBar(g, 420, 100) || onBar(newGrid(16), 430, 100) {
		t.Error("onBar: wrong hit area")
	}
}
