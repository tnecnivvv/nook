package stack

import (
	"slices"
	"testing"
)

func TestReconcile(t *testing.T) {
	const desk = `C:\Users\Vincent\Desktop`
	a := Item{File: "A.lnk", Origin: desk}
	b := Item{File: "B.url", Origin: desk}
	c := Item{File: "C.lnk", Origin: `D:\Other`}
	tests := []struct {
		name        string
		items       []Item
		files       []string
		want        []Item
		wantChanged bool
	}{
		{"empty", nil, nil, nil, false},
		{"in sync", []Item{c, a}, []string{"A.lnk", "C.lnk"}, []Item{c, a}, false},
		{"file gone", []Item{a, b}, []string{"B.url"}, []Item{b}, true},
		{"new files sorted at the end", []Item{c}, []string{"b.url", "C.lnk", "A.lnk"},
			[]Item{c, a, {File: "b.url", Origin: desk}}, true},
		{"gone and new", []Item{a}, []string{"B.url"}, []Item{b}, true},
		{"duplicate entry", []Item{a, a}, []string{"A.lnk"}, []Item{a}, true},
		{"other case", []Item{{File: "a.LNK", Origin: desk}}, []string{"A.lnk"},
			[]Item{{File: "a.LNK", Origin: desk}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed := reconcile(tt.items, tt.files, desk)
			if !slices.Equal(got, tt.want) || changed != tt.wantChanged {
				t.Errorf("reconcile() = %v, %v, want %v, %v", got, changed, tt.want, tt.wantChanged)
			}
		})
	}
}
