// Package tile shows every stack as a glass tile on the desktop, behind all other windows.
package tile

import (
	"math"

	"nook/internal/d2d"
	"nook/internal/win"
)

// shares of the tile width for the padding around the mini icons and the gap between them.
const (
	padShare = 0.14
	gapShare = 0.055
)

// px turns dip into pixels at dpi, rounded to the nearest pixel.
func px(dip float64, dpi uint32) int32 {
	return int32(math.Round(dip * float64(dpi) / 96))
}

// grid returns the nine cells of a tile size pixels wide, row by row from the top left, in whole pixels so icons stay sharp.
func grid(size int32) [9]win.Rect {
	pad := int32(math.Round(float64(size) * padShare))
	gap := int32(math.Round(float64(size) * gapShare))
	cell := (size - 2*pad - 2*gap) / 3
	// the pixels lost to rounding go to the outer edges, so the grid stays centered.
	off := (size - 3*cell - 2*gap) / 2
	var cells [9]win.Rect
	for i := range cells {
		x := off + int32(i%3)*(cell+gap)
		y := off + int32(i/3)*(cell+gap)
		cells[i] = win.Rect{Left: x, Top: y, Right: x + cell, Bottom: y + cell}
	}
	return cells
}

// iconRect centers a w x h pixel icon in cell at its own size, or shrinks it to fit when it is larger.
func iconRect(cell win.Rect, w, h int) d2d.RectF {
	cw, ch := float64(cell.Right-cell.Left), float64(cell.Bottom-cell.Top)
	iw, ih := float64(w), float64(h)
	if s := min(cw/iw, ch/ih); s < 1 {
		iw, ih = iw*s, ih*s
	}
	x := float64(cell.Left) + math.Floor((cw-iw)/2)
	y := float64(cell.Top) + math.Floor((ch-ih)/2)
	return d2d.RectF{Left: float32(x), Top: float32(y), Right: float32(x + iw), Bottom: float32(y + ih)}
}
