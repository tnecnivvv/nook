package tile

import (
	"math"
	"slices"
	"strings"

	"nook/internal/stack"
	"nook/internal/win"
)

// distances in dip for the label and the default column.
const (
	margin      = 16
	labelGap    = 4
	labelWidth  = 118
	labelHeight = 40
	rowStep     = 136
	columnStep  = 130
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

// spots returns a spot for every stack in the same order: saved positions where they were, all others in the default column of the primary monitor.
func spots(stacks []*stack.Stack, mons []monitor) []spot {
	out := make([]spot, len(stacks))
	var free []int
	for i, s := range stacks {
		if s.Pos == nil {
			free = append(free, i)
			continue
		}
		x, y, m := saved(*s.Pos, mons)
		out[i] = spot{x: x, y: y, dpi: m.dpi}
	}
	slices.SortStableFunc(free, func(a, b int) int { return compareStacks(stacks[a], stacks[b]) })
	p := primary(mons)
	for j, pt := range defaults(len(free), p) {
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

// saved turns a saved position into a top left in pixels on its monitor, or on the primary monitor when that one is gone, pulled fully into the work area.
func saved(p stack.Pos, mons []monitor) (int32, int32, monitor) {
	m := primary(mons)
	for _, c := range mons {
		if c.name == p.Monitor {
			m = c
			break
		}
	}
	x, y := clamp(m.work.Left+px(float64(p.X), m.dpi), m.work.Top+px(float64(p.Y), m.dpi), px(tileDip, m.dpi), m.work)
	return x, y, m
}

// defaults returns n top left corners on m: a column from the top right corner downwards, and the next column to the left once one is full.
func defaults(n int, m monitor) []win.Point {
	size := px(tileDip, m.dpi)
	edge := px(margin, m.dpi)
	row := px(rowStep, m.dpi)
	col := px(columnStep, m.dpi)
	need := px(tileDip+labelGap+labelHeight, m.dpi)
	rows := max(1, (m.work.Bottom-m.work.Top-2*edge-need)/row+1)
	pts := make([]win.Point, n)
	for i := range pts {
		c, r := int32(i)/rows, int32(i)%rows
		pts[i].X, pts[i].Y = clamp(m.work.Right-edge-size-c*col, m.work.Top+edge+r*row, size, m.work)
	}
	return pts
}

// compareStacks orders stacks for the default column: by name ignoring case, stacks without a name last, then by id.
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

// labelRect is the label window in screen pixels: centered under a tile at x, y that is size pixels wide.
func labelRect(x, y, size int32, dpi uint32) win.Rect {
	w, h := px(labelWidth, dpi), px(labelHeight, dpi)
	left, top := x+(size-w)/2, y+size+px(labelGap, dpi)
	return win.Rect{Left: left, Top: top, Right: left + w, Bottom: top + h}
}
