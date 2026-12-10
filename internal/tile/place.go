package tile

import (
	"math"
	"slices"
	"strings"

	"nook/internal/stack"
	"nook/internal/win"
)

// distances in dip: from the top of a grid cell to the tile, as explorer puts the icon image, and from the tile to its label.
const (
	imageTop = 4
	labelGap = 2
)

// monitor is one display as placement needs it, in screen pixels.
type monitor struct {
	name    string
	work    win.Rect
	dpi     uint32
	primary bool
}

// spot is where a tile goes: its top left in screen pixels and the dpi of that monitor.
type spot struct {
	x, y int32
	dpi  uint32
}

// spots returns a spot for every stack in the same order: saved positions where they were, all others in the first free grid cells of the primary monitor.
func spots(stacks []*stack.Stack, mons []monitor, lay layout) []spot {
	out := make([]spot, len(stacks))
	var free []int
	// centers of the tiles that have their place already.
	var taken []win.Point
	for i, s := range stacks {
		if s.Pos == nil {
			free = append(free, i)
			continue
		}
		x, y, m := saved(*s.Pos, mons, lay.icon)
		out[i] = spot{x: x, y: y, dpi: m.dpi}
		half := px(lay.icon, m.dpi) / 2
		taken = append(taken, win.Point{X: x + half, Y: y + half})
	}
	slices.SortStableFunc(free, func(a, b int) int { return compareStacks(stacks[a], stacks[b]) })
	p := primary(mons)
	for j, pt := range freeSpots(len(free), p, lay, taken) {
		out[free[j]] = spot{x: pt.X, y: pt.Y, dpi: p.dpi}
	}
	return out
}

// primary returns the primary monitor, or the first one when none is marked.
func primary(mons []monitor) monitor {
	for _, m := range mons {
		if m.primary {
			return m
		}
	}
	return mons[0]
}

// saved turns a saved position into a top left in pixels on its monitor, or on the primary monitor when that one is gone, pulled fully into the work area; icon is the tile edge in dip.
func saved(p stack.Pos, mons []monitor, icon float64) (int32, int32, monitor) {
	m := primary(mons)
	for _, c := range mons {
		if c.name == p.Monitor {
			m = c
			break
		}
	}
	x, y := clamp(m.work.Left+px(float64(p.X), m.dpi), m.work.Top+px(float64(p.Y), m.dpi), px(icon, m.dpi), m.work)
	return x, y, m
}

// freeSpots returns the top left of n tiles in the first free grid cells of the primary monitor p, from the top right corner down the column, then one column to the left; a cell is free when neither the center of an icon nor a point of taken lies in it, and it counts only when it lies fully in the work area.
func freeSpots(n int, p monitor, lay layout, taken []win.Point) []win.Point {
	size := px(lay.icon, p.dpi)
	cw, ch := lay.cell.X, lay.cell.Y
	// left and top edge of the cell that holds the origin; cell (c, r) starts c cells right and r cells below it.
	left0, top0 := lay.origin.X-(cw-size)/2, lay.origin.Y
	used := map[win.Point]bool{}
	mark := func(pt win.Point) { used[win.Point{X: floorDiv(pt.X-left0, cw), Y: floorDiv(pt.Y-top0, ch)}] = true }
	for _, g := range lay.icons {
		mark(win.Point{X: g.X + size/2, Y: g.Y + px(imageTop, p.dpi) + size/2})
	}
	for _, t := range taken {
		mark(t)
	}
	right := floorDiv(p.work.Right-left0, cw) - 1
	left := ceilDiv(p.work.Left-left0, cw)
	first := ceilDiv(p.work.Top-top0, ch)
	last := floorDiv(p.work.Bottom-top0, ch) - 1
	var cells []win.Point
	for c := right; c >= left && len(cells) < n; c-- {
		for r := first; r <= last && len(cells) < n; r++ {
			if k := (win.Point{X: c, Y: r}); !used[k] {
				cells = append(cells, k)
			}
		}
	}
	pts := make([]win.Point, n)
	for i := range pts {
		// with no free cell left, the tile goes to the first cell and covers what lies there.
		k := win.Point{X: right, Y: first}
		if i < len(cells) {
			k = cells[i]
		}
		pts[i].X, pts[i].Y = clamp(lay.origin.X+k.X*cw, top0+k.Y*ch+px(imageTop, p.dpi), size, p.work)
	}
	return pts
}

// compareStacks orders stacks for the free cells: by name ignoring case, stacks without a name last, then by id.
func compareStacks(a, b *stack.Stack) int {
	if (a.Name == "") != (b.Name == "") {
		if a.Name == "" {
			return 1
		}
		return -1
	}
	if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
		return c
	}
	return strings.Compare(a.ID, b.ID)
}

// clamp moves a size x size square at x, y into work so all of it is visible; a work area smaller than the square keeps its top left edge.
func clamp(x, y, size int32, work win.Rect) (int32, int32) {
	x = max(work.Left, min(x, work.Right-size))
	y = max(work.Top, min(y, work.Bottom-size))
	return x, y
}

// toPos turns a tile's top left in pixels on m into the position stack.json keeps, in dip.
func toPos(x, y int32, m monitor) stack.Pos {
	return stack.Pos{Monitor: m.name, X: dip(x-m.work.Left, m.dpi), Y: dip(y-m.work.Top, m.dpi)}
}

// dip turns pixels at dpi into whole dip.
func dip(p int32, dpi uint32) int {
	return int(math.Round(float64(p) * 96 / float64(dpi)))
}

// labelRect is the label window in screen pixels: w x h dip, centered under a tile at x, y that is size pixels wide.
func labelRect(x, y, size int32, dpi uint32, w, h float64) win.Rect {
	lw, lh := px(w, dpi), px(h, dpi)
	left, top := x+(size-lw)/2, y+size+px(labelGap, dpi)
	return win.Rect{Left: left, Top: top, Right: left + lw, Bottom: top + lh}
}
