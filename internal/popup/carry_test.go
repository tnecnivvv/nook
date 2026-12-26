package popup

import (
	"slices"
	"testing"
	"time"

	"nook/internal/win"
)

func TestSeatOf(t *testing.T) {
	tests := []struct {
		name       string
		held, seat int
		want       []int // places of the entries 0 to 4
	}{
		{"same place", 2, 2, []int{0, 1, 2, 3, 4}},
		{"to the start", 3, 0, []int{1, 2, 3, 0, 4}},
		{"to the end", 1, 4, []int{0, 4, 1, 2, 3}},
		{"one further", 1, 2, []int{0, 2, 1, 3, 4}},
		{"one back", 2, 1, []int{0, 2, 1, 3, 4}},
	}
	for _, tt := range tests {
		var got []int
		for i := range 5 {
			got = append(got, seatOf(i, tt.held, tt.seat))
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

// after the drop every entry lies where it was shown during the drag.
func TestMoveToMatchesSeats(t *testing.T) {
	for n := 1; n <= 12; n++ {
		for held := range n {
			for seat := range n {
				var list []int
				for i := range n {
					list = append(list, i)
				}
				for at, i := range moveTo(list, held, seat) {
					if seatOf(i, held, seat) != at {
						t.Fatalf("%d entries, %d to %d: entry %d is at %d, was shown at %d", n, held, seat, i, at, seatOf(i, held, seat))
					}
				}
			}
		}
	}
}

func TestSeat(t *testing.T) {
	small, big := newGrid(5), newGrid(17) // 3 columns and 2 rows, 4 columns and 5 rows
	tests := []struct {
		name         string
		g            grid
		x, y, scroll float32
		want         int
	}{
		{"on the first plate", small, 70, 80, 0, 0},
		{"left of the columns", small, 2, 80, 0, 0},
		{"right of the columns", small, 338, 80, 0, 2},
		{"between two plates counts for the closer one", small, 122, 80, 0, 1},
		{"over the title", small, 170, 10, 0, 1},
		{"second row", small, 70, 200, 0, 3},
		{"empty places of the last row", small, 270, 200, 0, 4},
		{"below the rows", small, 70, 282, 0, 3},
		{"scrolled by one row", big, 70, 80, 122, 4},
		{"scrolled by half a row", big, 70, 170, 61, 4},
		{"last row with one entry", big, 370, 500, 122, 16},
	}
	for _, tt := range tests {
		if got := tt.g.seat(tt.x, tt.y, tt.scroll); got != tt.want {
			t.Errorf("%s: %d, want %d", tt.name, got, tt.want)
		}
	}
}

// a new place in the middle of a glide does not make an entry jump.
func TestGlideAgain(t *testing.T) {
	p := &Popup{g: newGrid(7), carry: &carry{entry: 1, seat: 1}}
	from := p.spots()
	p.carry.seat = 5
	now := time.Now()
	p.glide = &glide{from: from}
	p.glide.step(now)
	if got := p.spots(); !slices.Equal(got, from) {
		t.Fatalf("starts at %v, want %v", got, from)
	}
	p.glide.step(now.Add(glideTime / 3))
	seen := p.spots()
	p.carry.seat = 0
	p.glide = &glide{from: seen}
	p.glide.step(now)
	for i, got := range p.spots() {
		if !near(float64(got.x), float64(seen[i].x)) || !near(float64(got.y), float64(seen[i].y)) {
			t.Errorf("entry %d jumps from %v to %v", i, seen[i], got)
		}
	}
	p.glide.step(now.Add(glideTime))
	for i, got := range p.spots() {
		x, y := p.g.cell(seatOf(i, 1, 0))
		if got != (spot{x, y}) {
			t.Errorf("entry %d ends at %v, want %v, %v", i, got, x, y)
		}
	}
}

func TestInSight(t *testing.T) {
	p := &Popup{g: newGrid(40), carry: &carry{entry: 2, seat: 2}}
	for _, tt := range []struct {
		i      int
		scroll float32
		want   bool
	}{{0, 0, true}, {2, 0, false}, {15, 0, true}, {16, 0, false}, {16, 122, true}, {0, 122, false}} {
		if got := p.inSight(tt.i, tt.scroll); got != tt.want {
			t.Errorf("entry %d at %v: %v, want %v", tt.i, tt.scroll, got, tt.want)
		}
	}
}

func TestLeaving(t *testing.T) {
	start := time.Now()
	ms := func(n int) time.Time { return start.Add(time.Duration(n) * time.Millisecond) }
	steps := []struct {
		at   int
		in   bool
		want bool
	}{
		{0, true, false},
		{5000, true, false},
		{5010, false, false},
		{5400, false, false},
		{5405, true, false}, // back in time, the wait starts again
		{5420, false, false},
		{5819, false, false},
		{5820, false, true},
		{5900, false, true},
	}
	c := &carry{}
	for _, s := range steps {
		if got := c.leaving(s.in, ms(s.at)); got != s.want {
			t.Errorf("after %d ms: %v, want %v", s.at, got, s.want)
		}
	}
}

// outside the panel the other entries close the gap.
func TestGapCloses(t *testing.T) {
	p := &Popup{g: newGrid(5), carry: &carry{entry: 1, seat: 4}}
	for i, want := range []int{0, 4, 1, 2, 3} {
		x, y := p.g.cell(want)
		if got := p.spot(i); got != (spot{x, y}) {
			t.Errorf("entry %d is at %v, want place %d", i, got, want)
		}
	}
}

// the picture hangs at the mouse where the icon was grabbed.
func TestHold(t *testing.T) {
	p := &Popup{g: newGrid(5), dpi: 120}
	r := p.g.icon(1)
	mid := (r.Right - r.Left) / 2
	at, size := p.hold(1, r.Left+mid, r.Top+mid)
	if d := at.X - size/2; d < -1 || d > 1 || at.X != at.Y {
		t.Errorf("held in the middle at %v of %d", at, size)
	}
	if at, _ := p.hold(1, r.Left-50, r.Bottom+50); at != (win.Point{Y: size - 1}) {
		t.Errorf("held beside the icon at %v, want its corner", at)
	}
}
