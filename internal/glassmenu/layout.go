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
	radius    = 4
	slide     = 8
	anchorGap = 8
	menuWidth = 200
	lineTop   = pad + rowHeight + lineGap // below the header
)

// none stands for no row.
const none = -1

// rows is the layout of a menu with n rows, in dip.
type rows struct {
	header bool
	n      int
}

// top is where the first row starts.
func (r rows) top() float32 {
	if r.header {
		return lineTop + 1 + lineGap
	}
	return pad
}

func (r rows) height() float32 {
	return r.top() + float32(r.n)*rowHeight + pad
}

func (r rows) rect(i int) d2d.RectF {
	y := r.top() + float32(i)*rowHeight
	return d2d.RectF{Left: pad, Top: y, Right: menuWidth - pad, Bottom: y + rowHeight}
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

// step returns the row d rows after i, going around at the ends; from none it starts at the first or the last row.
func (r rows) step(i, d int) int {
	if i == none && d < 0 {
		i = 0
	}
	return (i + d + r.n) % r.n
}

// placeAbove centers a w x h menu above a point and keeps it gap pixels away from the point and the edges of the work area.
func placeAbove(work win.Rect, p win.Point, w, h, gap int32) (x, y int32) {
	x = max(work.Left+gap, min(p.X-w/2, work.Right-gap-w))
	y = max(work.Top+gap, min(p.Y, work.Bottom)-gap-h)
	return x, y
}

// placeAt puts a w x h menu to the right of and below a point, or on its other side where the work area is too small.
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
