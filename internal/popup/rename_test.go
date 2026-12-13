package popup

import "testing"

func TestEditOffset(t *testing.T) {
	tests := []struct {
		name                       string
		off, caretX, textW, innerW float32
		want                       float32
	}{
		{"text fits", 30, 50, 100, 200, 0},
		{"caret in sight stays", 40, 100, 300, 200, 40},
		{"caret past the right edge", 0, 250, 300, 200, 50},
		{"caret before the left edge", 80, 30, 300, 200, 30},
		{"caret at the end", 0, 300, 300, 200, 100},
		{"text got shorter", 100, 210, 250, 200, 50},
		{"caret at the start", 60, 0, 300, 200, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := editOffset(tt.off, tt.caretX, tt.textW, tt.innerW); got != tt.want {
				t.Errorf("editOffset = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTyped(t *testing.T) {
	tests := []struct {
		name     string
		high, c  uint16
		want     rune
		wantNext uint16
	}{
		{"letter", 0, 'ü', 'ü', 0},
		{"space", 0, ' ', ' ', 0},
		{"first half", 0, 0xD83D, 0, 0xD83D},
		{"second half", 0xD83D, 0xDE00, 0x1F600, 0},
		{"second half alone", 0, 0xDE00, 0, 0},
		{"letter after a first half", 0xD83D, 'a', 'a', 0},
		{"new first half", 0xD83D, 0xD83C, 0, 0xD83C},
		{"enter", 0, '\r', 0, 0},
		{"ctrl+backspace", 0, 0x7F, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, next := typed(tt.high, tt.c); got != tt.want || next != tt.wantNext {
				t.Errorf("typed = %U, %#x, want %U, %#x", got, next, tt.want, tt.wantNext)
			}
		})
	}
}
