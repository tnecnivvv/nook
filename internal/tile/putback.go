package tile

import (
	"log"
	"time"

	"nook/internal/desktop"
	"nook/internal/stack"
	"nook/internal/win"
)

const (
	// backWait is how long a shortcut that went back may take to show up on the desktop.
	backWait = 5 * time.Second
	// backMs is the wait before each look at the desktop, so a burst of events gives one look.
	backMs = 10
)

// PutBack moves the icons of shortcuts that just went back to the desktop into the free grid cells nearest to t, the first one to the nearest; once t is closed, that is the cell t was in. No tile dodges until explorer shows the icons, because they lie somewhere else for a moment.
// Note: with auto arrange on, without a grid from explorer or with no free cell left, an icon stays where explorer puts it.
func (m *Manager) PutBack(t *Tile, backs []stack.Back) {
	var paths []string
	for _, b := range backs {
		if b.OnDesktop() {
			paths = append(paths, b.Path)
		}
	}
	if len(paths) == 0 {
		return
	}
	m.reserve(t, paths)
	for _, p := range paths {
		win.NotifyCreated(p)
	}
}

// reserve picks the cells for the files at paths, before explorer shows them, and starts the wait for them.
func (m *Manager) reserve(t *Tile, paths []string) {
	mons, err := monitors()
	if err != nil {
		log.Printf("put back: %v", err)
		return
	}
	if err := m.readIcons(primary(mons)); err != nil || m.lay.guessed || m.lay.arrange&desktop.AutoArrange != 0 {
		return
	}
	h := t.home()
	c := win.Point{X: h.X + t.size/2, Y: h.Y + t.size/2}
	mon, err := monitorAt(c)
	if err != nil {
		log.Printf("put back: %v", err)
		return
	}
	cells := freeCells(len(paths), c, rasterOf(mon, m.lay), m.lay.icons, m.centers(nil))
	if len(cells) == 0 {
		return
	}
	for i, at := range cells {
		m.back = append(m.back, desktop.Place{Path: paths[i], Center: at})
	}
	m.backUntil = time.Now().Add(backWait)
	m.startIconTimer(backMs)
}

// placeBack moves the icons explorer shows by now and reports whether no one is waiting for an icon, so the tiles may dodge.
func (m *Manager) placeBack() bool {
	n := len(m.back)
	if n == 0 {
		return true
	}
	// started before the look at the desktop, so an event that comes meanwhile can still shorten it.
	m.startIconTimer(uint32(max(time.Until(m.backUntil).Milliseconds(), 0)) + backMs)
	m.busy = true
	missing, err := desktop.PlaceIcons(m.back)
	m.busy = false
	if err != nil {
		log.Printf("put back: %v", err)
	}
	// com handles messages while it waits for explorer, so more icons can have been added behind the ones just placed, or all dropped.
	m.back = append(missing, m.back[min(n, len(m.back)):]...)
	if len(m.back) > 0 && time.Now().Before(m.backUntil) {
		return false
	}
	if len(m.back) > 0 {
		log.Printf("put back: explorer did not show %d shortcuts", len(m.back))
		m.back = nil
	}
	m.startIconTimer(iconSettleMs)
	return false
}

// freeCells returns the centers of up to n free cells of r, nearest to c first; a cell is free when neither the center of an icon nor a point of taken lies in it.
func freeCells(n int, c win.Point, r raster, icons, taken []win.Point) []win.Point {
	used := r.used(icons, taken)
	var out []win.Point
	for len(out) < n {
		to, _, ok := r.nearest(c, used)
		if !ok {
			break
		}
		at := win.Point{X: to.X + r.size/2, Y: to.Y + r.size/2}
		used[r.cellOf(at)] = true
		out = append(out, at)
	}
	return out
}
