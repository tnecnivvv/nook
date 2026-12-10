package tile

import (
	"math"

	"nook/internal/win"
)

// pastThreshold reports whether the mouse moved further than cx or cy pixels from where the button went down, which turns a press into a drag.
func pastThreshold(down, now win.Point, cx, cy int32) bool {
	return abs(now.X-down.X) > cx || abs(now.Y-down.Y) > cy
}

func abs(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// grab is the point where the mouse holds the tile, as a share of the tile size, so it stays the same point when a dpi change resizes the tile.
type grab struct{ fx, fy float64 }

// newGrab records where cursor holds a tile with its top left at topLeft and size pixels wide.
func newGrab(cursor, topLeft win.Point, size int32) grab {
	return grab{fx: float64(cursor.X-topLeft.X) / float64(size), fy: float64(cursor.Y-topLeft.Y) / float64(size)}
}

// topLeft returns where a tile size pixels wide goes so that the grab point is under cursor.
func (g grab) topLeft(cursor win.Point, size int32) win.Point {
	return win.Point{X: cursor.X - int32(math.Round(g.fx*float64(size))), Y: cursor.Y - int32(math.Round(g.fy*float64(size)))}
}
