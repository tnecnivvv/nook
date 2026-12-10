package tile

import (
	"cmp"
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
	pos  *stack.Pos // position to save because the tile snapped away from its saved one, or nil
}

// spots returns a spot for every stack in the same order: saved positions snap to the nearest free grid cell of their monitor, all others go to the first free grid cells of the primary monitor.
func spots(stacks []*stack.Stack, mons []monitor, lay layout) []spot {
	out := make([]spot, len(stacks))
	on := make([]monitor, len(stacks))
	off := make([]int64, len(stacks))
	var free, fixed []int
	for i, s := range stacks {
		if s.Pos == nil {
			free = append(free, i)
			continue
		}
		x, y, m := saved(*s.Pos, mons, lay.icon)
		out[i], on[i] = spot{x: x, y: y, dpi: m.dpi}, m
		_, off[i], _ = rasterOf(m, lay).nearest(out[i].center(lay), nil)
		fixed = append(fixed, i)
	}
	// the tile nearest to a cell snaps first, so a tile that already sits in its cell keeps it.
	slices.SortStableFunc(fixed, func(a, b int) int { return cmp.Compare(off[a], off[b]) })
	// centers of the tiles that have their place already.
	var taken []win.Point
	for _, i := range fixed {
		m := on[i]
		if to, ok := snap(out[i].center(lay), m, lay, taken); ok {
			out[i].x, out[i].y = to.X, to.Y
			// a tile on the primary monitor in place of its gone monitor keeps the saved monitor, so it goes back when that monitor returns.
			if p := toPos(to.X, to.Y, m); m.name == stacks[i].Pos.Monitor && p != *stacks[i].Pos {
				out[i].pos = &p
			}
		}
		taken = append(taken, out[i].center(lay))
	}
	slices.SortStableFunc(free, func(a, b int) int { return compareStacks(stacks[a], stacks[b]) })
	p := primary(mons)
	for j, pt := range freeSpots(len(free), p, lay, taken) {
		out[free[j]] = spot{x: pt.X, y: pt.Y, dpi: p.dpi}
	}
	return out
}

// center returns the center of a tile at s.
func (s spot) center(lay layout) win.Point {
	half := px(lay.icon, s.dpi) / 2
	return win.Point{X: s.x + half, Y: s.y + half}
}

// snap returns the top left of the free grid cell on m nearest to a tile centered at c; a cell is free when neither the center of an icon nor a point of taken lies in it, and ok is false when no cell is free.
func snap(c win.Point, m monitor, lay layout, taken []win.Point) (win.Point, bool) {
	r := rasterOf(m, lay)
	to, _, ok := r.nearest(c, r.used(lay.icons, taken))
	return to, ok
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
	r := rasterOf(p, lay)
	used := r.used(lay.icons, taken)
	var cells []win.Point
	for c := r.last.X; c >= r.first.X && len(cells) < n; c-- {
		for row := r.first.Y; row <= r.last.Y && len(cells) < n; row++ {
			if k := (win.Point{X: c, Y: row}); !used[k] {
				cells = append(cells, k)
			}
		}
	}
	pts := make([]win.Point, n)
	for i := range pts {
		// with no free cell left, the tile goes to the first cell and covers what lies there.
		k := win.Point{X: r.last.X, Y: r.first.Y}
		if i < len(cells) {
			k = cells[i]
		}
		at := r.at(k)
		pts[i].X, pts[i].Y = clamp(at.X, at.Y, r.size, p.work)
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
