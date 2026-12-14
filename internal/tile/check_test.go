package tile

import (
	"maps"
	"testing"

	"nook/internal/stack"
	"nook/internal/target"
)

func TestStatesSet(t *testing.T) {
	items := []stack.Item{{File: "a.lnk"}, {File: "b.url"}}
	tests := []struct {
		name  string
		known states
		file  string
		st    target.State
		want  states
		isNew bool
	}{
		{"still alive", states{}, "a.lnk", target.Alive, states{}, false},
		{"died", states{}, "a.lnk", target.Missing, states{"a.lnk": target.Missing}, true},
		{"still dead", states{"b.url": target.NotInstalled}, "b.url", target.NotInstalled, states{"b.url": target.NotInstalled}, false},
		{"installed again", states{"b.url": target.NotInstalled}, "b.url", target.Alive, states{}, true},
		{"left the stack while it was checked", states{}, "gone.lnk", target.Missing, states{}, false},
	}
	for _, tt := range tests {
		if got := tt.known.set(items, tt.file, tt.st); got != tt.isNew || !maps.Equal(tt.known, tt.want) {
			t.Errorf("%s: %v with %v, want %v with %v", tt.name, got, tt.known, tt.isNew, tt.want)
		}
	}
}
