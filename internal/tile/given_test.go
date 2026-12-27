package tile

import (
	"slices"
	"testing"
)

// a second look must not change a stack that a popup or a drag still uses.
func TestCheckGivenWaits(t *testing.T) {
	m := &Manager{}
	open, held, gone := &Tile{m: m, hwnd: 1}, &Tile{m: m, hwnd: 2, pressed: true}, &Tile{m: m}
	m.lifted = open
	list := []given{{open, "a.url"}, {gone, "b.url"}, {held, "c.url"}}
	tests := []struct {
		name string
		out  *out
		drag *drag
		busy bool
		want []given
	}{
		{"icon out of a popup", &out{}, nil, false, list},
		{"drag of explorer", nil, &drag{}, false, list},
		{"explorer is asked", nil, nil, true, list},
		{"popup open, tile pressed, tile gone", nil, nil, false, []given{list[0], list[2]}},
	}
	for _, tt := range tests {
		m.given, m.out, m.drag, m.busy = slices.Clone(list), tt.out, tt.drag, tt.busy
		m.checkGiven()
		if !slices.Equal(m.given, tt.want) {
			t.Errorf("%s: %d left, want %d", tt.name, len(m.given), len(tt.want))
		}
	}
}
