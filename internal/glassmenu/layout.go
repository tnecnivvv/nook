package glassmenu

import (
	"nook/internal/d2d"
	"nook/internal/win"
)

// sizes in dip.
const (
	pad       = 4
	rowHeight = 32
	inset     = 12
	iconSize  = 16
	iconGap   = 12
	textSize  = 14
	textLift  = 0.9 // the capitals of segoe ui sit this far below the middle of their line
	lineGap   = 4
	lineSpace = 2*lineGap + 1 // a line with the gaps around it
	radius    = 4
	slide     = 8
	anchorGap = 8
	menuWidth = 200
	wideWidth = 240 // with a switch
)

// none stands for no row.
const none = -1

// rows is the layout of a menu with n rows, in dip.
type rows struct {
	header bool
	n      int
	lines  []int // rows with a line above them
	wide   bool  // a row has a switch
}

func (r rows) width() float32 {
	if r.wide {
		return wideWidth
	}
	return menuWidth
}

// top is where the first row starts.
func (r rows) top() float32 {
	if r.header {
		return pad + rowHeight + lineSpace
	}
	return pad
}

func (r rows) height() float32 {
	return r.top() + float32(r.n)*rowHeight + float32(len(r.lines))*lineSpace + pad
}

func (r rows) rect(i int) d2d.RectF {
	y := r.top() + float32(i)*rowHeight
	for _, l := range r.lines {
		if l <= i {
			y += lineSpace
		}
	}
	return d2d.RectF{Left: pad, Top: y, Right: r.width() - pad, Bottom: y + rowHeight}
}

// line is the line above row i.
func (r rows) line(i int) d2d.RectF {
	y := r.rect(i).Top - lineGap
	return d2d.RectF{Left: pad, Top: y - 1, Right: r.width() - pad, Bottom: y}
}

// at returns the row under a point, or none.
func (r rows) at(x, y float32) int {
	for i := range r.n {
		q := r.rect(i)
		if x >= q.Left && x < q.Right && y >= q.Top && y < q.Bottom {
			return i
		}
	}
	return none
}

// step returns the row d rows after i, around the ends; none starts at an end.
func (r rows) step(i, d int) int {
	if i == none && d < 0 {
		i = 0
	}
	return (i + d + r.n) % r.n
}

// placeAbove centers a menu above a point, gap pixels from it and the edges.
func placeAbove(work win.Rect, p win.Point, w, h, gap int32) (x, y int32) {
	x = max(work.Left+gap, min(p.X-w/2, work.Right-gap-w))
	y = max(work.Top+gap, min(p.Y, work.Bottom)-gap-h)
	return x, y
}

// placeAt puts a menu right below a point, or on its other side without room.
func placeAt(work win.Rect, p win.Point, w, h int32) (x, y int32) {
	x, y = p.X, p.Y
	if x+w > work.Right {
		x -= w
	}
	if y+h > work.Bottom {
		y -= h
	}
	return max(work.Left, min(x, work.Right-w)), max(work.Top, min(y, work.Bottom-h))
}
