package textedit

import "testing"

// step is one action on a field: typing text, or pressing a key with or without shift, or a click at a rune.
type step struct {
	typed string
	key   Key
	shift bool
	click int
}

func typed(s string) step          { return step{typed: s, key: -1, click: -1} }
func press(k Key, shift bool) step { return step{key: k, shift: shift, click: -1} }
func click(i int, shift bool) step { return step{key: -1, shift: shift, click: i} }

func TestField(t *testing.T) {
	tests := []struct {
		name        string
		start       string
		limit       int
		steps       []step
		text        string
		caret, a, b int
	}{
		{"new selects all", "Games", 64, nil, "Games", 5, 0, 5},
		{"typing replaces the selection", "Games", 64, []step{typed("Tools")}, "Tools", 5, 5, 5},
		{"left drops the selection at its start", "Games", 64, []step{press(Left, false)}, "Games", 0, 0, 0},
		{"right drops the selection at its end", "Games", 64, []step{press(Home, false), press(Right, true), press(Right, true), press(Right, false)}, "Games", 2, 2, 2},
		{"insert in the middle", "Gmes", 64, []step{click(1, false), typed("a")}, "Games", 2, 2, 2},
		{"backspace at the start does nothing", "Games", 64, []step{press(Home, false), press(Backspace, false)}, "Games", 0, 0, 0},
		{"backspace deletes before the caret", "Games", 64, []step{press(End, false), press(Backspace, false)}, "Game", 4, 4, 4},
		{"delete at the end does nothing", "Games", 64, []step{press(End, false), press(Delete, false)}, "Games", 5, 5, 5},
		{"delete deletes after the caret", "Games", 64, []step{press(Home, false), press(Delete, false)}, "ames", 0, 0, 0},
		{"backspace deletes the selection", "Games", 64, []step{press(Backspace, false)}, "", 0, 0, 0},
		{"shift home selects to the start", "Games", 64, []step{press(End, false), press(Left, false), press(Home, true)}, "Games", 0, 0, 4},
		{"shift click extends", "Games", 64, []step{click(1, false), click(4, true)}, "Games", 4, 1, 4},
		{"select all", "Games", 64, []step{click(2, false), press(SelectAll, false)}, "Games", 5, 0, 5},
		{"umlauts count as one", "Spiele für Ö", 64, []step{press(End, false), press(Backspace, false), typed("Ä")}, "Spiele für Ä", 12, 12, 12},
		{"limit cuts typing", "abc", 5, []step{press(End, false), typed("defgh")}, "abcde", 5, 5, 5},
		{"limit counts the replaced selection", "abcde", 5, []step{typed("xyz1234")}, "xyz12", 5, 5, 5},
		{"limit cuts the start text", "abcdefg", 5, nil, "abcde", 5, 0, 5},
		{"click past the end lands at the end", "Games", 64, []step{click(99, false)}, "Games", 5, 5, 5},
	}
	for _, tt := range tests {
		f := New(tt.start, tt.limit)
		for _, s := range tt.steps {
			switch {
			case s.click >= 0:
				f.Place(s.click, s.shift)
			case s.key >= 0:
				f.Press(s.key, s.shift)
			default:
				f.Insert(s.typed)
			}
		}
		a, b := f.Selection()
		if f.String() != tt.text || f.Caret() != tt.caret || a != tt.a || b != tt.b {
			t.Errorf("%s: %q caret %d selection %d-%d; want %q caret %d selection %d-%d",
				tt.name, f.String(), f.Caret(), a, b, tt.text, tt.caret, tt.a, tt.b)
		}
	}
}

func TestUTF16(t *testing.T) {
	// the guitar is outside the basic plane and takes two utf16 units.
	f := New("a🎸b", 64)
	tests := []struct{ runes, units int }{{0, 0}, {1, 1}, {2, 3}, {3, 4}}
	for _, tt := range tests {
		if got := f.ToUTF16(tt.runes); got != tt.units {
			t.Errorf("ToUTF16(%d) = %d, want %d", tt.runes, got, tt.units)
		}
		if got := f.FromUTF16(tt.units); got != tt.runes {
			t.Errorf("FromUTF16(%d) = %d, want %d", tt.units, got, tt.runes)
		}
	}
	if got := f.FromUTF16(2); got != 2 {
		t.Errorf("FromUTF16 inside the pair = %d, want 2", got)
	}
}
