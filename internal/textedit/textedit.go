// Package textedit keeps the text, caret and selection of a one line text field and applies typing and editing keys to them.
package textedit

import "unicode/utf16"

// Key is an editing key.
type Key int

// editing keys; with shift the moving keys extend the selection.
const (
	Left Key = iota
	Right
	Home
	End
	Backspace
	Delete
	SelectAll
)

// Field is a one line text with a caret and a selection that runs from anchor to caret, both counted in runes.
type Field struct {
	text          []rune
	caret, anchor int
	limit         int
}

// New returns a field with the text s cut to limit runes, all of it selected.
func New(s string, limit int) *Field {
	r := []rune(s)
	if len(r) > limit {
		r = r[:limit]
	}
	return &Field{text: r, anchor: 0, caret: len(r), limit: limit}
}

// String returns the text.
func (f *Field) String() string { return string(f.text) }

// Caret returns the caret position in runes.
func (f *Field) Caret() int { return f.caret }

// Selection returns the selected runes from a up to b; a equals b when nothing is selected.
func (f *Field) Selection() (a, b int) {
	return min(f.anchor, f.caret), max(f.anchor, f.caret)
}

// Insert replaces the selection with s, cut so the text stays within the limit, and puts the caret after it.
func (f *Field) Insert(s string) {
	a, b := f.Selection()
	add := []rune(s)
	if room := f.limit - (len(f.text) - (b - a)); len(add) > room {
		add = add[:max(room, 0)]
	}
	text := make([]rune, 0, len(f.text)-(b-a)+len(add))
	text = append(text, f.text[:a]...)
	text = append(text, add...)
	text = append(text, f.text[b:]...)
	f.text = text
	f.caret = a + len(add)
	f.anchor = f.caret
}

// Press applies an editing key.
func (f *Field) Press(k Key, shift bool) {
	a, b := f.Selection()
	switch k {
	case Left:
		if a != b && !shift {
			f.place(a, false)
			return
		}
		f.place(f.caret-1, shift)
	case Right:
		if a != b && !shift {
			f.place(b, false)
			return
		}
		f.place(f.caret+1, shift)
	case Home:
		f.place(0, shift)
	case End:
		f.place(len(f.text), shift)
	case Backspace:
		if a == b && a > 0 {
			f.anchor = a - 1
		}
		f.Insert("")
	case Delete:
		if a == b && b < len(f.text) {
			f.anchor = b + 1
		}
		f.Insert("")
	case SelectAll:
		f.anchor, f.caret = 0, len(f.text)
	}
}

// Place puts the caret at rune i, as a mouse click does, and with shift extends the selection to it.
func (f *Field) Place(i int, shift bool) {
	f.place(i, shift)
}

func (f *Field) place(i int, shift bool) {
	f.caret = max(0, min(i, len(f.text)))
	if !shift {
		f.anchor = f.caret
	}
}

// ToUTF16 turns rune position i into the matching index in the utf16 form of the text, which directwrite counts in.
func (f *Field) ToUTF16(i int) int {
	n := 0
	for _, r := range f.text[:max(0, min(i, len(f.text)))] {
		n += utf16.RuneLen(r)
	}
	return n
}

// FromUTF16 turns utf16 index u into a rune position; an index inside a surrogate pair counts as after it.
func (f *Field) FromUTF16(u int) int {
	n := 0
	for i, r := range f.text {
		if n >= u {
			return i
		}
		n += utf16.RuneLen(r)
	}
	return len(f.text)
}
