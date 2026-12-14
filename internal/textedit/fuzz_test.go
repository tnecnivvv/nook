package textedit

import (
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// FuzzField presses keys, types and clicks in the order given by ops.
func FuzzField(f *testing.F) {
	f.Add("Games", "x", []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add("🎮 Spiele", "ß🎮", []byte{16, 7, 20, 4, 23, 8})
	f.Fuzz(func(t *testing.T, start, typed string, ops []byte) {
		const limit = 64
		e := New(start, limit)
		for _, op := range ops {
			shift := op&16 != 0
			switch k := int(op & 15); {
			case k <= int(SelectAll):
				e.Press(Key(k), shift)
			case k < 12:
				e.Insert(typed)
			default:
				e.Place(int(op)-128, shift)
			}
			n := utf8.RuneCountInString(e.String())
			if a, b := e.Selection(); n > limit || a < 0 || b > n || e.Caret() < 0 || e.Caret() > n {
				t.Fatalf("%d letters, caret %d, selection %d to %d", n, e.Caret(), a, b)
			}
			if got := e.FromUTF16(e.ToUTF16(e.Caret())); got != e.Caret() {
				t.Fatalf("caret %d came back as %d in %q", e.Caret(), got, e.String())
			}
		}
		if got, want := e.ToUTF16(limit), len(utf16.Encode([]rune(e.String()))); got != want {
			t.Errorf("length %d, want %d", got, want)
		}
	})
}
