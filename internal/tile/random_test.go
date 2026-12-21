package tile

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"nook/internal/desktop"
	"nook/internal/stack"
	"nook/internal/win"
)

// randomDesktop returns one to three monitors next to each other, the first one primary, and a grid with some icons on it.
func randomDesktop(r *rand.Rand) ([]monitor, layout) {
	var mons []monitor
	left := int32(0)
	for i := range 1 + r.IntN(3) {
		w, h := int32(1280+r.IntN(2560)), int32(720+r.IntN(1440))
		m := monitor{name: fmt.Sprintf(`\\.\DISPLAY%d`, i+1), work: win.Rect{Left: left, Top: int32(r.IntN(400) - 200), Right: left + w}, dpi: uint32(96 + 24*r.IntN(5)), primary: i == 0}
		if i == 0 {
			m.work.Top = 0
		}
		m.work.Bottom = m.work.Top + h - px(48, m.dpi)
		mons = append(mons, m)
		left += w
	}
	p := mons[0]
	icon := []uint32{32, 48, 96}[r.IntN(3)]
	g := desktop.Grid{Icon: int32(icon), Cell: win.Point{X: px(float64(icon)+27, p.dpi), Y: px(float64(icon)+50, p.dpi)}}
	lay := newLayout(g, p)
	ra := rasterOf(p, lay)
	for range r.IntN(40) {
		at := ra.at(win.Point{X: ra.first.X + r.Int32N(ra.last.X-ra.first.X+1), Y: ra.first.Y + r.Int32N(ra.last.Y-ra.first.Y+1)})
		lay.icons = append(lay.icons, win.Point{X: at.X + ra.size/2, Y: at.Y + ra.size/2})
	}
	return mons, lay
}

// TestSpotsAnywhere places tiles on random desktops: none covers an icon or another tile, all are visible, and after a restart they are where they were.
func TestSpotsAnywhere(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for round := range 3000 {
		mons, lay := randomDesktop(r)
		var stacks []*stack.Stack
		room := freeOn(mons, lay)
		for i := range min(1+r.IntN(12), room) {
			s := &stack.Stack{ID: fmt.Sprintf("%08x", i)}
			if r.IntN(3) > 0 {
				s.Pos = &stack.Pos{Monitor: fmt.Sprintf(`\\.\DISPLAY%d`, 1+r.IntN(len(mons))), X: r.IntN(4000) - 500, Y: r.IntN(2500) - 300}
			}
			stacks = append(stacks, s)
		}
		at := spots(stacks, mons, lay)
		for i, s := range at {
			m := monitorOf(mons, s)
			size := px(lay.icon, s.dpi)
			if m == nil || s.x+size > m.work.Right || s.y+size > m.work.Bottom {
				t.Fatalf("round %d: tile %d at %d %d is not fully on a monitor", round, i, s.x, s.y)
			}
			c := s.center(lay)
			ra := rasterOf(*m, lay)
			if ra.used(lay.icons, nil)[ra.cellOf(c)] {
				t.Fatalf("round %d: tile %d lies on an icon", round, i)
			}
			for j := range i {
				if o := at[j]; o.center(lay) == c || o.dpi == s.dpi && monitorOf(mons, o) == m && ra.cellOf(o.center(lay)) == ra.cellOf(c) {
					t.Fatalf("round %d: tiles %d and %d share a cell", round, i, j)
				}
			}
			pos := toPos(s.x, s.y, *m)
			stacks[i].Pos = &pos
		}
		for i, s := range spots(stacks, mons, lay) {
			if s.x != at[i].x || s.y != at[i].y {
				t.Fatalf("round %d: tile %d moved from %d %d to %d %d after a restart", round, i, at[i].x, at[i].y, s.x, s.y)
			}
		}
	}
}

// freeOn returns the smallest number of free cells on one of the monitors; with more tiles than that, a tile may have to cover an icon.
func freeOn(mons []monitor, lay layout) int {
	least := 1 << 30
	for _, m := range mons {
		ra := rasterOf(m, lay)
		used, n := ra.used(lay.icons, nil), 0
		for x := ra.first.X; x <= ra.last.X; x++ {
			for y := ra.first.Y; y <= ra.last.Y; y++ {
				if !used[win.Point{X: x, Y: y}] {
					n++
				}
			}
		}
		least = min(least, n)
	}
	return least
}

func monitorOf(mons []monitor, s spot) *monitor {
	for i, m := range mons {
		if s.x >= m.work.Left && s.x < m.work.Right && s.y >= m.work.Top && s.y < m.work.Bottom {
			return &mons[i]
		}
	}
	return nil
}
