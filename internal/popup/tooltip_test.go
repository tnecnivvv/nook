package popup

import (
	"testing"

	"nook/internal/target"
)

func TestTipText(t *testing.T) {
	tests := []struct {
		name string
		cut  bool
		st   target.State
		want string
	}{
		{"name fits", false, target.Alive, ""},
		{"name is cut", true, target.Alive, "Game"},
		{"steam game is gone", false, target.NotInstalled, "Not installed"},
		{"target is gone", false, target.Missing, "Target is missing"},
		{"name is cut and target is gone", true, target.Missing, "Game\nTarget is missing"},
	}
	for _, tt := range tests {
		if got := tipText("Game", tt.cut, tt.st); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}
