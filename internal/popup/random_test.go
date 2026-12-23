package popup

import (
	"math/rand/v2"
	"testing"

	"nook/internal/win"
)

// TestEveryGrid checks up to 400 entries on a big and a small screen.
func TestEveryGrid(t *testing.T) {
	for _, h := range []float32{1032, 464} {
		everyGrid(t, h)
	}
}

func everyGrid(t *testing.T, h float32) {
	for n := 1; n <= 400; n++ {
		g := newGrid(n).fit(h)
		content := g.content()
		seen := map[int]bool{}
		scroll := float32(0)
		for i := range n {
			scroll = reveal(g, scroll, i)
			p := g.plate(i)
			if p.Top-scroll < content.Top || p.Bottom-scroll > content.Bottom {
				t.Fatalf("%d entries: entry %d is cut at scroll %v", n, i, scroll)
			}
			if got := g.at((p.Left+p.Right)/2, (p.Top+p.Bottom)/2-scroll, scroll); got != i {
				t.Fatalf("%d entries: a click on entry %d hits %d", n, i, got)
			}
			seen[i] = true
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				if to := move(i, n, g.cols, d[0], d[1]); to < 0 || to >= n {
					t.Fatalf("%d entries: arrow %v goes from %d to %d", n, d, i, to)
				}
			}
			if i > 0 && move(i, n, g.cols, -1, 0) != i-1 {
				t.Fatalf("%d entries: left does not go back from %d", n, i)
			}
			if i >= g.cols && move(i, n, g.cols, 0, -1) != i-g.cols {
				t.Fatalf("%d entries: up from %d goes to %d", n, i, move(i, n, g.cols, 0, -1))
			}
		}
		if len(seen) != n || scroll > g.maxScroll() {
			t.Fatalf("%d entries: %d seen, scroll %v of %v", n, len(seen), scroll, g.maxScroll())
		}
		if from, to := g.inView(scroll); to != n || from >= to {
			t.Fatalf("%d entries: %d to %d in view at the end", n, from, to)
		}
	}
}

func TestPlaceAnywhere(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		dpi := uint32(96 + 24*r.IntN(9))
		work := win.Rect{Left: int32(r.IntN(8000) - 4000), Top: int32(r.IntN(4000) - 2000)}
		work.Right, work.Bottom = work.Left+int32(1280+r.IntN(4000)), work.Top+int32(680+r.IntN(2000))
		size := px(48, dpi)
		tile := win.Rect{Left: work.Left + r.Int32N(work.Right-work.Left-size), Top: work.Top + r.Int32N(work.Bottom-work.Top-size)}
		tile.Right, tile.Bottom = tile.Left+size, tile.Top+size
		pw, ph := newGrid(1 + r.IntN(40)).fit(float32(work.Bottom-work.Top) * 96 / float32(dpi)).size()
		w, h := px(pw, dpi), px(ph, dpi)
		if w > work.Right-work.Left {
			continue
		}
		x, y, _ := place(tile, work, w, h, px(tileGap, dpi))
		if x < work.Left || y < work.Top || x+w > work.Right || y+h > work.Bottom {
			t.Fatalf("panel %d x %d at %d %d leaves %+v", w, h, x, y, work)
		}
	}
}
