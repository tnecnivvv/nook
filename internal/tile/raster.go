package tile

import "nook/internal/win"

// raster is the icon grid on one monitor in screen pixels.
type raster struct {
	corner win.Point // top left of one cell; cell (c, r) starts c cells right and r cells below it
	cell   win.Point // width and height of a cell
	pad    win.Point // top left of a tile inside its cell
	size   int32     // edge of a tile
	first  win.Point // column and row of the top left cell that lies fully in the work area
	last   win.Point // column and row of the bottom right cell that lies fully in the work area
}

// rasterOf returns the grid on m: explorer's cell scaled to the dpi of m, lined up with an icon on m, with the layout origin on the primary monitor, and else with the top left of the work area like explorer's first icon.
func rasterOf(m monitor, lay layout) raster {
	r := raster{cell: lay.cell, size: px(lay.icon, m.dpi)}
	if m.dpi != lay.dpi {
		r.cell = win.Point{X: px(float64(lay.cell.X)*96/float64(lay.dpi), m.dpi), Y: px(float64(lay.cell.Y)*96/float64(lay.dpi), m.dpi)}
	}
	r.pad = win.Point{X: (r.cell.X - r.size) / 2, Y: px(imageTop, m.dpi)}
	origin, ok := r.iconOn(m, lay.icons)
	switch {
	case ok:
	case m.primary:
		origin = lay.origin
	default:
		origin = win.Point{X: m.work.Left + r.pad.X, Y: m.work.Top + gridTop}
	}
	r.corner = win.Point{X: origin.X - r.pad.X, Y: origin.Y}
	r.first = win.Point{X: ceilDiv(m.work.Left-r.corner.X, r.cell.X), Y: ceilDiv(m.work.Top-r.corner.Y, r.cell.Y)}
	r.last = win.Point{X: floorDiv(m.work.Right-r.corner.X, r.cell.X) - 1, Y: floorDiv(m.work.Bottom-r.corner.Y, r.cell.Y) - 1}
	return r
}

// iconOn returns the grid point of the first icon whose image center lies in the work area of m.
func (r raster) iconOn(m monitor, icons []win.Point) (win.Point, bool) {
	for _, g := range icons {
		c := r.iconCenter(g)
		if c.X >= m.work.Left && c.X < m.work.Right && c.Y >= m.work.Top && c.Y < m.work.Bottom {
			return g, true
		}
	}
	return win.Point{}, false
}

// iconCenter returns the center of the icon image at grid point g.
func (r raster) iconCenter(g win.Point) win.Point {
	return win.Point{X: g.X + r.size/2, Y: g.Y + r.pad.Y + r.size/2}
}

// at returns the top left of a tile in cell k.
func (r raster) at(k win.Point) win.Point {
	return win.Point{X: r.corner.X + k.X*r.cell.X + r.pad.X, Y: r.corner.Y + k.Y*r.cell.Y + r.pad.Y}
}

// used returns the cells that hold the center of an icon or a point of taken.
func (r raster) used(icons, taken []win.Point) map[win.Point]bool {
	u := map[win.Point]bool{}
	mark := func(p win.Point) {
		u[win.Point{X: floorDiv(p.X-r.corner.X, r.cell.X), Y: floorDiv(p.Y-r.corner.Y, r.cell.Y)}] = true
	}
	for _, g := range icons {
		mark(r.iconCenter(g))
	}
	for _, p := range taken {
		mark(p)
	}
	return u
}

// nearest returns the top left of the tile in the cell outside used whose center is nearest to c, with the squared distance; ok is false when no cell in the work area is left.
func (r raster) nearest(c win.Point, used map[win.Point]bool) (to win.Point, dist int64, ok bool) {
	for col := r.first.X; col <= r.last.X; col++ {
		for row := r.first.Y; row <= r.last.Y; row++ {
			k := win.Point{X: col, Y: row}
			if used[k] {
				continue
			}
			p := r.at(k)
			dx, dy := int64(p.X+r.size/2-c.X), int64(p.Y+r.size/2-c.Y)
			if d := dx*dx + dy*dy; !ok || d < dist {
				to, dist, ok = p, d, true
			}
		}
	}
	return to, dist, ok
}
