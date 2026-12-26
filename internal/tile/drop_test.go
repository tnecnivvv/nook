package tile

import (
	"testing"

	"nook/internal/stack"
)

func TestAddReport(t *testing.T) {
	const desk = `C:\Users\x\Desktop\`
	raft, steam := stack.Added{Path: desk + "Raft.url", File: "Raft.url"}, stack.Added{Path: desk + "Steam.lnk", File: "Steam (2).lnk"}
	tests := []struct {
		name   string
		added  []stack.Added
		failed []string
		want   string
	}{
		{"all moved", []stack.Added{raft}, nil, ""},
		{"name taken", []stack.Added{raft, steam}, nil, "Steam.lnk is now Steam (2).lnk."},
		{"one stayed", []stack.Added{raft}, []string{desk + "Gone.lnk"}, "Gone.lnk could not be moved and stays on the desktop."},
		{"two stayed, one renamed", []stack.Added{steam}, []string{desk + "a.lnk", desk + "b.lnk"}, "2 shortcuts could not be moved and stay on the desktop.\nSteam.lnk is now Steam (2).lnk."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := addReport(tt.added, tt.failed); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSwellEnd(t *testing.T) {
	tests := []struct {
		size int32
		over bool
		want int32
	}{{48, true, 5}, {60, true, 6}, {120, true, 12}, {60, false, 0}}
	for _, tt := range tests {
		if got := swellEnd(tt.size, tt.over); got != tt.want {
			t.Errorf("size %d, over %v: got %d, want %d", tt.size, tt.over, got, tt.want)
		}
	}
}

func TestTakes(t *testing.T) {
	desk := []string{`C:\not on the desktop\Raft.url`}
	m := &Manager{}
	from, other := &Tile{m: m}, &Tile{m: m}
	tests := []struct {
		name   string
		t      *Tile
		out    *out
		lifted *Tile
		fetch  *fetch
		want   bool
	}{
		{"other stack", other, &out{from: from}, nil, nil, true},
		{"other stack, popup still open", other, &out{from: from}, from, nil, true},
		{"own stack", from, &out{from: from}, nil, nil, false},
		{"own stack, popup still open", from, &out{from: from}, from, nil, false},
		{"admin question open", other, &out{from: from}, nil, &fetch{}, false},
		{"file of explorer from elsewhere", other, nil, nil, nil, false},
	}
	for _, tt := range tests {
		m.out, m.lifted, m.fetch = tt.out, tt.lifted, tt.fetch
		if got := tt.t.takes(desk); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
