package tile

import (
	"nook/internal/desktop"
	"nook/internal/win"
)

// sizes of medium desktop icons in dip with the default spacing, for when explorer gives none.
const (
	fallbackIcon  = 48
	fallbackCellW = 75
	fallbackCellH = 98
)

// gridTop is how many pixels explorer leaves between the work area and the first row of icons.
const gridTop = 2

// layout is the grid of the desktop icons that sizes and places the tiles.
type layout struct {
	icon    float64     // edge of a tile in dip, the size of the desktop icons
	label   float64     // width of a label in dip, the width of a grid cell
	cell    win.Point   // width and height of a grid cell in pixels of the primary monitor
	dpi     uint32      // dpi of the primary monitor
	origin  win.Point   // center of one icon image in screen pixels
	icons   []win.Point // image centers of the desktop icons in screen pixels
	arrange uint32      // explorer's auto arrange and align to grid flags when the grid was read
	guessed bool        // medium icons, because explorer gave no grid at start; the layout check replaces it as soon as explorer gives one
}

// readLayout asks explorer for the icon grid; when explorer gives none it returns the error with a guessed layout of medium icons.
func readLayout(p monitor) (layout, error) {
	g, err := desktop.Read()
	if err != nil {
		l := newLayout(desktop.Grid{Icon: fallbackIcon, Cell: win.Point{X: px(fallbackCellW, p.dpi), Y: px(fallbackCellH, p.dpi)}}, p)
		l.guessed = true
		return l, err
	}
	return newLayout(g, p), nil
}

// newLayout turns explorer's grid into a layout for the primary monitor p; without icons the grid starts at the top left of p's work area like explorer's first icon.
// Note: the origin comes from the first icon, so an icon off the grid, possible with "align icons to grid" off, moves the grid of all tiles.
func newLayout(g desktop.Grid, p monitor) layout {
	l := layout{icon: float64(g.Icon), label: float64(g.Cell.X) * 96 / float64(p.dpi), cell: g.Cell, dpi: p.dpi, icons: g.Icons, arrange: g.Arrange}
	if len(g.Icons) > 0 {
		l.origin = g.Icons[0]
	} else {
		size := px(l.icon, p.dpi)
		l.origin = win.Point{X: p.work.Left + (g.Cell.X-size)/2 + size/2, Y: p.work.Top + gridTop + px(imageTop, p.dpi) + size/2}
	}
	return l
}

// floorDiv divides a by b and rounds towards minus infinity, also for a negative a; b is positive.
func floorDiv(a, b int32) int32 {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}

// ceilDiv divides a by b and rounds towards plus infinity; b is positive.
func ceilDiv(a, b int32) int32 {
	return -floorDiv(-a, b)
}
