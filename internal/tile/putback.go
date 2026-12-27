package tile

import (
	"log"
	"strings"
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

// PutBack puts shortcuts that went back into the free cells nearest to t.
// With to the last one gets the free cell nearest to that point instead.
// No tile dodges until explorer shows them, they lie elsewhere for a moment.
// Note: with auto arrange or no free cell explorer places the icons.
func (m *Manager) PutBack(t *Tile, backs []stack.Back, to *win.Point) {
	var paths []string
	for _, b := range backs {
		if b.OnDesktop() {
			paths = append(paths, b.Path)
			delete(m.gone, strings.ToLower(b.Path))
		}
	}
	if len(paths) == 0 {
		return
	}
	m.reserve(t, paths, to)
	for _, p := range paths {
		win.NotifyCreated(p)
	}
}

// reserve picks the cells for new files and starts the wait for their icons.
func (m *Manager) reserve(t *Tile, paths []string, to *win.Point) {
	mons, err := monitors()
	if err != nil {
		log.Printf("put back: %v", err)
		return
	}
	if err := m.readIcons(primary(mons)); err != nil || m.lay.guessed || m.lay.arrange&desktop.AutoArrange != 0 {
		return
	}
	h := t.home()
	home := win.Point{X: h.X + t.size/2, Y: h.Y + t.size/2}
	mon, err := monitorAt(home)
	if err != nil {
		log.Printf("put back: %v", err)
		return
	}
	near, taken := paths, m.centers(nil)
	if to != nil {
		near = paths[:len(paths)-1]
	}
	places := placesNear(near, home, mon, m.lay, taken)
	if to != nil {
		if mon, err = monitorAt(*to); err != nil {
			log.Printf("put back: %v", err)
			return
		}
		places = append(places, placesNear(paths[len(near):], *to, mon, m.lay, keep(taken, places))...)
	}
	if len(places) == 0 {
		return
	}
	m.back = append(m.back, places...)
	m.backUntil = time.Now().Add(backWait)
	m.startIconTimer(backMs)
}

// placeBack moves the icons explorer shows by now.
// It reports whether none is missing, so the tiles may dodge.
func (m *Manager) placeBack() bool {
	n := len(m.back)
	if n == 0 {
		return true
	}
	// started before the look, so an event meanwhile can still shorten it.
	m.startIconTimer(uint32(max(time.Until(m.backUntil).Milliseconds(), 0)) + backMs)
	m.busy = true
	missing, err := desktop.PlaceIcons(m.back)
	m.busy = false
	if err != nil {
		log.Printf("put back: %v", err)
	}
	// com handles messages while it waits, so m.back can have changed.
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

// keep returns taken with the cells of places.
func keep(taken []win.Point, places []desktop.Place) []win.Point {
	for _, p := range places {
		taken = append(taken, p.Center)
	}
	return taken
}

// placesNear gives paths the free cells on mon nearest to c, in their order.
// Paths without a free cell are left out.
func placesNear(paths []string, c win.Point, mon monitor, lay layout, taken []win.Point) []desktop.Place {
	var out []desktop.Place
	for i, at := range freeCells(len(paths), c, rasterOf(mon, lay), lay.icons, taken) {
		out = append(out, desktop.Place{Path: paths[i], Center: at})
	}
	return out
}

// freeCells returns the centers of up to n free cells of r, nearest to c first.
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
