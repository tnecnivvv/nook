package stack

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func TestFreeName(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		taken []string
		want  string
	}{
		{"free", "Raft.url", nil, "Raft.url"},
		{"taken once", "Raft.url", []string{"Raft.url"}, "Raft (2).url"},
		{"taken twice", "Raft.url", []string{"Raft.url", "Raft (2).url"}, "Raft (3).url"},
		{"other case", "Raft.url", []string{"raft.URL"}, "Raft (2).url"},
		{"dots in name", "Half.Life.lnk", []string{"Half.Life.lnk"}, "Half.Life (2).lnk"},
		{"no extension", "Raft", []string{"Raft"}, "Raft (2)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := map[string]bool{}
			for _, n := range tt.taken {
				set[strings.ToLower(n)] = true
			}
			got := freeName(tt.in, func(n string) bool { return set[strings.ToLower(n)] })
			if got != tt.want {
				t.Errorf("freeName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFreeNameKeepsLengthLimit(t *testing.T) {
	long := strings.Repeat("a", 251) + ".lnk"
	tests := []struct {
		name, file string
		taken      int
		want       string
	}{
		{"free", long, 0, long},
		{"fits exactly", strings.Repeat("a", 247) + ".lnk", 1, strings.Repeat("a", 247) + " (2).lnk"},
		{"one letter too long", strings.Repeat("a", 248) + ".lnk", 1, strings.Repeat("a", 246) + "… (2).lnk"},
		{"longest name", long, 1, strings.Repeat("a", 246) + "… (2).lnk"},
		{"two digits", long, 9, strings.Repeat("a", 245) + "… (10).lnk"},
		{"no space before the dots", strings.Repeat("a", 245) + " bbbbb.url", 1, strings.Repeat("a", 245) + "… (2).url"},
		{"emoji stays whole", strings.Repeat("a", 245) + "🎮🎮🎮.lnk", 1, strings.Repeat("a", 245) + "… (2).lnk"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			asked := 0
			got := freeName(tt.file, func(string) bool { asked++; return asked <= tt.taken })
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if n := len(utf16.Encode([]rune(got))); n > 255 {
				t.Errorf("%d characters", n)
			}
		})
	}
}
