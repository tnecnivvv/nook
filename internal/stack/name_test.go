package stack

import (
	"strings"
	"testing"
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
