package tile

import (
	"testing"

	"nook/internal/stack"
)

func TestDissolveQuestion(t *testing.T) {
	tests := []struct {
		name        string
		n           int
		title, text string
	}{
		{"Games", 3, `Dissolve "Games"?`, "The shortcuts go back to the desktop."},
		{"", 2, "Dissolve this stack?", "The shortcuts go back to the desktop."},
		{"Games", 0, `Dissolve "Games"?`, "The stack is empty."},
		{"", 0, "Dissolve this stack?", "The stack is empty."},
	}
	for _, tt := range tests {
		if title, text := dissolveQuestion(tt.name, tt.n); title != tt.title || text != tt.text {
			t.Errorf("dissolveQuestion(%q, %d) = %q, %q; want %q, %q", tt.name, tt.n, title, text, tt.title, tt.text)
		}
	}
}

func TestDissolveReport(t *testing.T) {
	same := stack.Back{File: "Raft.url", Path: `C:\Desk\Raft.url`}
	renamed := stack.Back{File: "Rust.url", Path: `C:\Desk\Rust (2).url`}
	tests := []struct {
		name  string
		backs []stack.Back
		left  []stack.Item
		gone  bool
		want  string
	}{
		{"all back", []stack.Back{same}, nil, true, ""},
		{"empty stack", nil, nil, true, ""},
		{"new name", []stack.Back{same, renamed}, nil, true, "Rust.url is now Rust (2).url."},
		{"one stays", []stack.Back{same}, []stack.Item{{File: "Ark.url"}}, false, "Ark.url could not be moved and stays in the stack."},
		{"two stay, one new name", []stack.Back{renamed}, []stack.Item{{File: "Ark.url"}, {File: "Raft.url"}}, false,
			"2 shortcuts could not be moved and stay in the stack.\nRust.url is now Rust (2).url."},
		{"folder stays", []stack.Back{same}, nil, false, "The empty stack could not be removed."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dissolveReport(tt.backs, tt.left, tt.gone); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
