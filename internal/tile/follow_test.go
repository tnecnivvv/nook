package tile

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"nook/internal/desktop"
	"nook/internal/win"
)

// layNamed has three shortcuts and the recycle bin on monA, one icon on monB.
func layNamed() layout {
	return newLayout(desktop.Grid{Icon: 48, Cell: win.Point{X: 75, Y: 98},
		Icons: []win.Point{{X: 37, Y: 30}, {X: 37, Y: 128}, {X: 112, Y: 30}, {X: 112, Y: 128}, {X: 2000, Y: 100}},
		Names: []string{`C:\d\a.lnk`, "", `C:\d\b.url`, `C:\d\notes.txt`, `C:\d\far.lnk`}}, monA)
}

func shortcut(path string) bool { return path != "" && !strings.HasSuffix(path, ".txt") }

func TestDragIcons(t *testing.T) {
	icons := dragIcons(layNamed(), mons, shortcut)
	want := []dragIcon{
		{`C:\d\a.lnk`, win.Rect{Left: 13, Top: 6, Right: 61, Bottom: 54}, monA},
		{`C:\d\b.url`, win.Rect{Left: 88, Top: 6, Right: 136, Bottom: 54}, monA},
		// 150 %, so the image is 72 pixels wide.
		{`C:\d\far.lnk`, win.Rect{Left: 1964, Top: 64, Right: 2036, Bottom: 136}, monB},
	}
	if !slices.Equal(icons, want) {
		t.Errorf("got %v, want %v", icons, want)
	}
	if got := dragIcons(layA, mons, shortcut); got != nil {
		t.Errorf("got %v without names", got)
	}
}

func TestIconAt(t *testing.T) {
	icons := dragIcons(layNamed(), mons, shortcut)
	tests := []struct {
		name string
		p    win.Point
		more int32
		want string
	}{
		{"center", win.Point{X: 37, Y: 30}, 0, `C:\d\a.lnk`},
		{"first pixel", win.Point{X: 13, Y: 6}, 0, `C:\d\a.lnk`},
		{"right edge is outside", win.Point{X: 61, Y: 30}, 0, ""},
		{"right edge with a margin", win.Point{X: 61, Y: 30}, 8, `C:\d\a.lnk`},
		{"between two icons", win.Point{X: 75, Y: 30}, 0, ""},
		{"no shortcut", win.Point{X: 112, Y: 128}, 0, ""},
		{"other monitor", win.Point{X: 2030, Y: 130}, 0, `C:\d\far.lnk`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if ic := iconAt(icons, tt.p, tt.more); ic != nil {
				got = ic.path
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHasPath(t *testing.T) {
	files := []string{`C:\d\A.lnk`, `C:\d\b.url`}
	if !hasPath(files, `c:\D\a.LNK`) || hasPath(files, `C:\d\c.url`) || hasPath(nil, "") {
		t.Error("paths compared wrongly")
	}
}

// the tile takes the cell of the icon although explorer still shows it.
func TestIconSpot(t *testing.T) {
	now := time.Now()
	lay := layNamed()
	icons := dragIcons(lay, mons, shortcut)
	g := gone{`c:\d\a.lnk`: now.Add(goneWait), `c:\d\b.url`: now.Add(goneWait)}
	at := iconSpot(icons[0], g.hide(lay, now), nil)
	if at.x != 13 || at.y != 6 || at.dpi != 96 || at.pos == nil || at.pos.Monitor != monA.name {
		t.Errorf("got %+v", at)
	}
	if at := iconSpot(icons[0], lay, nil); at.x == 13 && at.y == 6 {
		t.Error("the tile covers an icon that stays")
	}
	far := iconSpot(icons[2], gone{`c:\d\far.lnk`: now.Add(goneWait)}.hide(lay, now), nil)
	if far.dpi != 144 || far.pos.Monitor != monB.name {
		t.Errorf("other monitor: got %+v", far)
	}
}

func TestGoneHide(t *testing.T) {
	now := time.Now()
	g := gone{`c:\d\a.lnk`: now.Add(time.Second), `c:\d\b.url`: now.Add(-time.Second), `c:\d\x.lnk`: now.Add(time.Second)}
	lay := layNamed()
	got := g.hide(lay, now)
	if len(got.icons) != 4 || len(got.names) != 4 || got.names[1] != `C:\d\b.url` || got.icons[1] != (win.Point{X: 112, Y: 30}) {
		t.Errorf("got %v at %v", got.names, got.icons)
	}
	if len(lay.icons) != 5 || lay.names[0] != `C:\d\a.lnk` {
		t.Error("the layout before was changed")
	}
	// b is over its time and explorer shows no x any more.
	if len(g) != 1 || g[`c:\d\a.lnk`].IsZero() {
		t.Errorf("still waiting for %v", g)
	}
	g.hide(got, now)
	if len(g) != 0 {
		t.Errorf("still waiting for %v", g)
	}
}

func TestShrinkRect(t *testing.T) {
	for _, size := range []int32{16, 48, 60, 72, 256} {
		n := float32(swellEnd(size, true))
		if r := shrinkRect(size, 0); r.Left != n || r.Top != n || r.Right != n+float32(size) || r.Bottom != n+float32(size) {
			t.Errorf("size %d begins at %v, not on the icon", size, r)
		}
		cell, k := grid(size)[0], float64(size+2*int32(n))/float64(size)
		if r := shrinkRect(size, 1); math.Abs(float64(r.Left)-float64(cell.Left)*k) > 0.01 || math.Abs(float64(r.Right)-float64(cell.Right)*k) > 0.01 {
			t.Errorf("size %d ends at %v, not in the first cell", size, r)
		}
		last := float32(size) + 1
		for p := 0.0; p <= 1; p += 0.1 {
			r := shrinkRect(size, p)
			if w := r.Right - r.Left; w >= last || math.Abs(float64(w-(r.Bottom-r.Top))) > 0.01 {
				t.Errorf("size %d at %.1f: %v", size, p, r)
			} else {
				last = w
			}
		}
	}
}

func TestShare(t *testing.T) {
	if got := share(time.Time{}, time.Second); got != 0 {
		t.Errorf("not started: %v", got)
	}
	if got := share(time.Now().Add(-time.Minute), time.Second); got != 1 {
		t.Errorf("over: %v", got)
	}
	if got := share(time.Now().Add(-500*time.Millisecond), time.Second); got < 0.5 || got > 0.9 {
		t.Errorf("half: %v", got)
	}
}

func TestUnder(t *testing.T) {
	const desk, glass, other = 1, 2, 3
	icons := dragIcons(layNamed(), mons, shortcut)
	a, b := &icons[0], &icons[1]
	tests := []struct {
		name  string
		over  *dragIcon // under the glass
		files []string
		hwnd  uintptr
		p     win.Point
		want  *dragIcon
	}{
		{"before the glass is there", nil, nil, desk, win.Point{X: 37, Y: 30}, a},
		{"glass, on the icon", a, nil, glass, win.Point{X: 37, Y: 30}, a},
		{"glass, beside the icon", a, nil, glass, win.Point{X: 63, Y: 30}, a},
		{"glass still on the last icon", a, nil, desk, win.Point{X: 112, Y: 30}, b},
		{"free spot", a, nil, desk, win.Point{X: 75, Y: 30}, nil},
		{"no shortcut", nil, nil, desk, win.Point{X: 112, Y: 128}, nil},
		{"window over the icon", a, nil, other, win.Point{X: 37, Y: 30}, nil},
		{"the dragged icon itself", nil, []string{`C:\D\A.lnk`}, desk, win.Point{X: 37, Y: 30}, nil},
	}
	for _, tt := range tests {
		d := &drag{m: &Manager{listView: desk}, icons: icons, files: tt.files, over: tt.over, glass: &overlay{hwnd: glass}}
		if tt.over != nil {
			d.glass.rect = win.Rect{Left: 8, Top: 1, Right: 66, Bottom: 59}
		}
		if got := d.under(tt.hwnd, tt.p); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

// the drop on an icon still needs it after windows took the drag off the glass.
func TestLeaveKeepsIcon(t *testing.T) {
	m := &Manager{out: &out{}}
	d := &drag{m: m, over: &dragIcon{path: `C:\d\a.lnk`}}
	if !d.DragEnter([]string{`C:\stack\items\Raft.url`}) {
		t.Error("the glass does not take a shortcut out of a popup")
	}
	d.DragLeave()
	if d.over == nil {
		t.Error("the icon is forgotten")
	}
}
