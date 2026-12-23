package popup

import (
	"testing"

	"nook/internal/d2d"
	"nook/internal/target"
)

func TestTipText(t *testing.T) {
	tests := []struct {
		name      string
		cut       bool
		st        target.State
		text, why string
	}{
		{"name fits", false, target.Alive, "", ""},
		{"name is cut", true, target.Alive, "Game", ""},
		{"steam game is gone", false, target.NotInstalled, "Game", "Not installed"},
		{"target is gone", false, target.Missing, "Game", "Target is missing"},
		{"name is cut and target is gone", true, target.Missing, "Game", "Target is missing"},
	}
	for _, tt := range tests {
		if text, why := tipText("Game", tt.cut, tt.st); text != tt.text || why != tt.why {
			t.Errorf("%s: %q and %q, want %q and %q", tt.name, text, why, tt.text, tt.why)
		}
	}
}

func TestTipSize(t *testing.T) {
	tests := []struct {
		test      string
		name, why d2d.TextMetrics
		lines     int
		w, h      float32
	}{
		{"short dead name", d2d.TextMetrics{Width: 24, Height: 16}, d2d.TextMetrics{Width: 92, Height: 16}, 1, 108, 42},
		{"one line covers a label of two", d2d.TextMetrics{Width: 210, Height: 16}, d2d.TextMetrics{}, 2, 226, 42},
		{"wrapped dead name", d2d.TextMetrics{Width: 318, Height: 32}, d2d.TextMetrics{Width: 92, Height: 16}, 2, 334, 58},
	}
	for _, tt := range tests {
		if w, h := tipSize(tt.name, tt.why, tt.lines); w != tt.w || h != tt.h {
			t.Errorf("%s: %v x %v, want %v x %v", tt.test, w, h, tt.w, tt.h)
		}
	}
}
