package drop

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"nook/internal/icon"
	"nook/internal/win"
)

func TestQueryContinue(t *testing.T) {
	tests := []struct {
		name         string
		cancelled    bool
		mine         bool
		escape, keys uintptr
		want         uintptr
		released     bool
	}{
		{"held", false, true, 0, keyLeft, 0, false},
		{"held with ctrl", false, true, 0, keyLeft | 8, 0, false},
		{"let go, nook acts", false, true, 0, 0, dragCancel, true},
		{"let go, windows acts", false, false, 0, 0, dragDrop, true},
		{"let go with ctrl, windows acts", false, false, 0, 8, dragDrop, true},
		{"escape", false, false, 1, keyLeft, dragCancel, false},
		{"right button", false, false, 0, keyLeft | keyRight, dragCancel, false},
		{"cancelled by nook", true, false, 0, keyLeft, dragCancel, false},
		{"cancelled and let go", true, false, 0, 0, dragCancel, false},
	}
	for _, tt := range tests {
		s := &source{cancelled: tt.cancelled, mine: func(Release) bool { return tt.mine }}
		if got := queryContinue(s, tt.escape, tt.keys); got != tt.want || s.released != tt.released {
			t.Errorf("%s: %x, released %v; want %x, %v", tt.name, got, s.released, tt.want, tt.released)
		}
	}
}

func TestSourceReferences(t *testing.T) {
	s := newSource()
	var out *source
	if hr := querySource(s, &iidDropSource, &out); hr != 0 || out != s {
		t.Fatalf("query: %x, %p", hr, out)
	}
	if hr := querySource(s, &iidDropTarget, &out); hr != eNoInterface || out != nil {
		t.Errorf("unknown interface: %x, %p", hr, out)
	}
	releaseSource(s)
	if sources[s] == nil {
		t.Fatal("freed while windows still holds it")
	}
	releaseSource(s)
	if len(sources) != 0 {
		t.Error("still in memory after the last reference")
	}
}

// the shell makes a data object with the file and takes the picture for it.
func TestDataObject(t *testing.T) {
	useOle(t)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "Spiele für 🎮.url")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := dataObject(path)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Release()
	if got := filesOf(data); !slices.Equal(got, []string{path}) {
		t.Errorf("got %q, want %q", got, path)
	}
	img := &icon.Image{W: 2, H: 2, Pix: make([]byte, 16)}
	if err := NewPicture(img, 62, win.Point{X: 31, Y: 31}).hang(data); err != nil {
		t.Error(err)
	}
}

func TestScale(t *testing.T) {
	dot := func(v byte) []byte { return []byte{v, v, v, v} }
	img := &icon.Image{W: 2, H: 1, Pix: slices.Concat(dot(0), dot(200))}
	tests := []struct {
		size int
		want []byte // one row, all rows are the same
	}{
		{2, slices.Concat(dot(0), dot(200))},
		{4, slices.Concat(dot(0), dot(50), dot(150), dot(200))},
		{1, dot(100)},
	}
	for _, tt := range tests {
		if got, want := scale(img, tt.size), bytes.Repeat(tt.want, tt.size); !bytes.Equal(got, want) {
			t.Errorf("size %d: %v, want %v", tt.size, got, want)
		}
	}
}
