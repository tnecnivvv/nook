// Package popup opens a stack as a glass panel with large icons next to its tile, over a dimmed desktop.
package popup

import (
	"math"

	"nook/internal/d2d"
	"nook/internal/win"
)

// sizes in dip.
const (
	padX        = 20  // left and right of the columns
	titleH      = 56  // the title zone above the first row
	padBottom   = 18  // below the last line of the last shown row, which looks as high as the space above the title
	colW        = 100 // one column
	rowH        = 122 // one row: plate, gap, two label lines and the space to the next row
	plateSize   = 72
	plateRadius = 16
	iconSize    = 54
	labelGap    = 6 // between plate and label
	labelW      = 96
	lineH       = 16 // one line of the label font
	labelH      = 2 * lineH
	maxRows     = 4 // rows shown before the content scrolls
	tileGap     = 8 // between tile and panel
	ringGap     = 3 // between an entry and its focus ring
	ringWidth   = 2
	hintW       = 92 // the pill that takes the place of a name after a failed start, wide enough for its text
	hintH       = 20
	badgeSize   = 22                  // the round warning sign of a dead entry
	badgeOut    = 3                   // how far it reaches out of the bottom right corner of the plate
	edgeRoom    = ringGap + ringWidth // how far the focus ring reaches out of an entry, kept clear of the clip
)

// grid is the arrangement of n entries in a panel.
type grid struct {
	n, cols, rows int
	shown         int // rows that fit without scrolling
	lines         int // label lines, 1 or 2, the panel leaves room for in its last row
}

// newGrid arranges n entries: up to 4 in 2 columns, up to 9 in 3 and more in 4, with at most 4 rows shown.
func newGrid(n int) grid {
	cols := 4
	switch {
	case n <= 4:
		cols = 2
	case n <= 9:
		cols = 3
	}
	rows := (n + cols - 1) / cols
	return grid{n: n, cols: cols, rows: rows, shown: min(max(rows, 1), maxRows), lines: 2}
}

// without returns the grid after one entry was removed; the columns and the shown rows stay, so the panel keeps its size.
func (g grid) without() grid {
	g.n--
	g.rows = (g.n + g.cols - 1) / g.cols
	return g
}

// size is the panel size in dip.
func (g grid) size() (w, h float32) {
	last := plateSize + labelGap + float32(g.lines)*lineH
	return 2*padX + float32(g.cols)*colW, titleH + float32(g.shown-1)*rowH + last + padBottom
}

// bottom is the first entry that can be in the last shown row; with more rows than shown, scrolling brings all later ones there too.
func (g grid) bottom() int {
	return (g.shown - 1) * g.cols
}

// cell is the top left of entry i in dip, without scrolling.
func (g grid) cell(i int) (x, y float32) {
	return padX + float32(i%g.cols)*colW, titleH + float32(i/g.cols)*rowH
}

// plate is the glass plate of entry i in dip, without scrolling.
func (g grid) plate(i int) d2d.RectF {
	x, y := g.cell(i)
	x += (colW - plateSize) / 2
	return d2d.RectF{Left: x, Top: y, Right: x + plateSize, Bottom: y + plateSize}
}

// icon is the icon on the plate of entry i in dip, without scrolling.
func (g grid) icon(i int) d2d.RectF {
	p := g.plate(i)
	in := float32(plateSize-iconSize) / 2
	return d2d.RectF{Left: p.Left + in, Top: p.Top + in, Right: p.Right - in, Bottom: p.Bottom - in}
}

// badge is the warning sign on the plate of a dead entry i in dip, without scrolling.
func (g grid) badge(i int) d2d.RectF {
	p := g.plate(i)
	x, y := p.Right+badgeOut, p.Bottom+badgeOut
	return d2d.RectF{Left: x - badgeSize, Top: y - badgeSize, Right: x, Bottom: y}
}

// label is the name of entry i in dip, without scrolling.
func (g grid) label(i int) d2d.RectF {
	x, y := g.cell(i)
	x += (colW - labelW) / 2
	y += plateSize + labelGap
	return d2d.RectF{Left: x, Top: y, Right: x + labelW, Bottom: y + labelH}
}

// slot is the area entry i has for itself in dip, without scrolling: its column and its row, cut in the middle of the space between the rows.
func (g grid) slot(i int) d2d.RectF {
	const above = (rowH - plateSize - labelGap - labelH) / 2
	x, y := g.cell(i)
	return d2d.RectF{Left: x, Top: y - above, Right: x + colW, Bottom: y - above + rowH}
}

// nameSlot is the part of the slot of entry i below the middle of the gap between plate and name.
func (g grid) nameSlot(i int) d2d.RectF {
	s := g.slot(i)
	s.Top = g.plate(i).Bottom + labelGap/2
	return s
}

// inView returns the entries from to to-1 whose rows can be seen at a scroll offset.
func (g grid) inView(scroll float32) (from, to int) {
	c, top := g.clip(), g.slot(0).Top
	first := max(int((c.Top+scroll-top)/rowH), 0)
	last := int((c.Bottom + scroll - top) / rowH)
	return min(first*g.cols, g.n), min((last+1)*g.cols, g.n)
}

// rest returns the areas of the entries from to to-1 without the ones that skip names, in as few pieces as rows allow; from is the first entry of a row.
func (g grid) rest(from, to int, skip func(i int) bool) []d2d.RectF {
	w, _ := g.size()
	var out []d2d.RectF
	for i := from; i < to; i += g.cols {
		r := g.slot(i)
		r.Right = w - padX
		whole := r
		for j := i; j < min(i+g.cols, to); j++ {
			if !skip(j) {
				continue
			}
			s := g.slot(j)
			if s.Left > r.Left {
				out = append(out, d2d.RectF{Left: r.Left, Top: r.Top, Right: s.Left, Bottom: r.Bottom})
			}
			r.Left = s.Right
		}
		if n := len(out); r == whole && n > 0 && out[n-1].Left == r.Left && out[n-1].Right == r.Right && out[n-1].Bottom == r.Top {
			out[n-1].Bottom = r.Bottom
		} else if r.Left < r.Right {
			out = append(out, r)
		}
	}
	return out
}

// content is the area the entries scroll in, in dip.
func (g grid) content() d2d.RectF {
	w, h := g.size()
	return d2d.RectF{Top: titleH, Right: w, Bottom: h - padBottom}
}

// clip is the area the entries are drawn in: the content, reaching a little over both ends so the focus ring and a hovered plate in the first row and the focus ring in the last row stay whole.
func (g grid) clip() d2d.RectF {
	c := g.content()
	c.Top -= edgeRoom
	c.Bottom += edgeRoom
	return c
}

// ring is the line of the focus ring around the plate and the name of entry i in dip, without scrolling; in rows that can be shown last it ends below the lines the panel leaves room for.
func (g grid) ring(i int) d2d.RectF {
	p, l := g.plate(i), g.label(i)
	if i >= g.bottom() {
		l.Bottom = l.Top + float32(g.lines)*lineH
	}
	const out = ringGap + ringWidth/2
	return d2d.RectF{Left: l.Left - out, Top: p.Top - out, Right: l.Right + out, Bottom: l.Bottom + out}
}

// hint is the pill on the first name line of entry i in dip, without scrolling.
func (g grid) hint(i int) d2d.RectF {
	l := g.label(i)
	x, y := (l.Left+l.Right)/2, l.Top+lineH/2
	return d2d.RectF{Left: x - hintW/2, Top: y - hintH/2, Right: x + hintW/2, Bottom: y + hintH/2}
}

// title is the title zone in dip.
func (g grid) title() d2d.RectF {
	w, _ := g.size()
	return d2d.RectF{Left: padX, Right: w - padX, Bottom: titleH}
}

// at returns the entry whose plate or label is under a panel point in dip at a scroll offset, or -1.
func (g grid) at(x, y, scroll float32) int {
	if c := g.content(); y < c.Top || y >= c.Bottom {
		return -1
	}
	for i := range g.n {
		p, l := g.plate(i), g.label(i)
		if inside(p, x, y+scroll) || inside(l, x, y+scroll) {
			return i
		}
	}
	return -1
}

// maxScroll is how far the content scrolls, 0 when all rows are shown.
func (g grid) maxScroll() float32 {
	return float32(max(g.rows-g.shown, 0)) * rowH
}

func inside(r d2d.RectF, x, y float32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

// place returns the top left of a w x h pixel panel next to a tile, gap pixels away on the side of the tile with more room in the work area, top edge level with the tile and moved up or sideways until it lies in the work area; right reports that it opens to the right of the tile.
func place(tile, work win.Rect, w, h, gap int32) (x, y int32, right bool) {
	right = work.Right-tile.Right >= tile.Left-work.Left
	if right {
		x = tile.Right + gap
	} else {
		x = tile.Left - gap - w
	}
	x = max(work.Left, min(x, work.Right-w))
	y = max(work.Top, min(tile.Top, work.Bottom-h))
	return x, y, right
}

// anchor is the point in dip inside a panel at x, y that the content zooms out of: on the edge facing the tile, at the height of the tile's center, kept inside the panel.
func anchor(tile win.Rect, x, y int32, right bool, w, h float32, dpi uint32) (ax, ay float32) {
	scale := float32(dpi) / 96
	if !right {
		ax = w
	}
	cy := float32((tile.Top+tile.Bottom)/2-y) / scale
	return ax, max(0, min(cy, h))
}

// move returns the entry the keyboard focus goes to from entry i for an arrow: dx steps along the row and on into the next or previous one, dy whole rows; the focus stays when there is no entry that way, and starts on the first entry when nothing has it yet.
func move(i, n, cols, dx, dy int) int {
	if i < 0 {
		return 0
	}
	switch {
	case dx != 0:
		return max(0, min(i+dx, n-1))
	case dy > 0:
		if i+cols < n {
			return i + cols
		}
		// the last row is shorter: going down from a column it does not have lands on its last entry.
		if (n-1)/cols > i/cols {
			return n - 1
		}
	case dy < 0:
		if i-cols >= 0 {
			return i - cols
		}
	}
	return i
}

// snap returns r with its edges on whole pixels at dpi when it is drawn scrolled by scroll.
func snap(r d2d.RectF, scroll float32, dpi uint32) d2d.RectF {
	return d2d.RectF{Left: whole(r.Left, dpi), Top: whole(r.Top-scroll, dpi) + scroll, Right: whole(r.Right, dpi), Bottom: whole(r.Bottom-scroll, dpi) + scroll}
}

// whole returns the dip value closest to v that is a whole number of pixels at dpi.
func whole(v float32, dpi uint32) float32 {
	return float32(px(v, dpi)) * 96 / float32(dpi)
}

// px turns dip into pixels at dpi.
func px(dip float32, dpi uint32) int32 {
	return int32(math.Round(float64(dip) * float64(dpi) / 96))
}
