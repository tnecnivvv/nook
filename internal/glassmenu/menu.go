// Package glassmenu draws a small acrylic menu for the tray and right clicks.
package glassmenu

import (
	"log"
	"time"

	"nook/internal/d2d"
	"nook/internal/msgwin"
	"nook/internal/theme"
	"nook/internal/win"
)

const (
	// toggleGuard keeps one click or key press from toggling the menu twice.
	toggleGuard = 300 * time.Millisecond
)

type state int

const (
	closed state = iota
	opening
	open
	closing
)

// Item is one row of a menu.
type Item struct {
	Glyph string // symbol in segoe fluent icons
	Text  string
	Line  bool        // draws a line above the row
	Run   func()      // runs after the menu is gone, or at once for a switch
	On    func() bool // state of the switch in the row, nil without one
}

// Menu is a glass menu; while closed it holds no window and no graphics.
type Menu struct {
	instance uintptr
	header   string // gray line at the top, empty for none
	items    []Item
	rows     rows
	owner    uintptr // window the focus goes back to, or 0
	away     func()  // runs when another window than the owner takes the focus

	hwnd     uintptr
	state    state
	dpi      uint32
	dark     bool
	animate  bool
	x, y     int32 // final window position in pixels
	w, h     int32 // window size in pixels
	opacity  float64
	anim     msgwin.Animation
	animFrom float64
	animAt   time.Time
	openedAt time.Time
	closedAt time.Time

	hover    int    // row under the mouse, or none
	pressed  int    // row the mouse went down on, or none
	focus    int    // row selected with the keyboard, or none
	tracking bool   // WM_MOUSELEAVE is requested
	on       []bool // state of the switches, false for other rows

	gfx *graphics
}

// graphics are the direct2d objects of one open menu.
type graphics struct {
	factory *d2d.Factory
	write   *d2d.WriteFactory
	text    *d2d.TextFormat
	icon    *d2d.TextFormat
	target  *d2d.Target
}

// New prepares a menu; nothing is created until Toggle or Open.
func New(instance uintptr, header string, items ...Item) *Menu {
	r := rows{header: header != "", n: len(items)}
	for i, it := range items {
		if it.Line {
			r.lines = append(r.lines, i)
		}
		r.wide = r.wide || it.On != nil
	}
	return &Menu{instance: instance, header: header, items: items, rows: r}
}

// Attach gives the focus back to owner; away runs when another window takes it.
func (m *Menu) Attach(owner uintptr, away func()) {
	m.owner, m.away = owner, away
}

// IsOpen reports whether the menu shows and is not closing, false on nil.
func (m *Menu) IsOpen() bool {
	return m != nil && m.hwnd != 0 && m.state != closing
}

// Toggle shows the menu above a screen point, or closes it when it is open.
func (m *Menu) Toggle(p win.Point, keyboard bool) {
	if m.hwnd != 0 {
		if m.state != closing {
			if time.Since(m.openedAt) >= toggleGuard {
				m.Close()
			}
			return
		}
		if time.Since(m.closedAt) < toggleGuard {
			return
		}
		m.destroy()
	}
	if time.Since(m.closedAt) < toggleGuard {
		return
	}
	m.show(p, true, keyboard)
}

// Open shows the menu at a screen point; a menu that is still open moves there.
func (m *Menu) Open(p win.Point, keyboard bool) {
	m.destroy()
	m.show(p, false, keyboard)
}

// Close hides the menu, faded when windows animations are on.
func (m *Menu) Close() {
	if m.hwnd == 0 || m.state == closing {
		return
	}
	m.closedAt = time.Now()
	if !m.animate {
		m.destroy()
		return
	}
	m.startAnimation(closing)
}

// Cancel closes the menu and gives the focus back to its owner.
func (m *Menu) Cancel() {
	m.giveBack()
	m.Close()
}

// giveBack focuses the owner before the menu closes and windows picks a window.
func (m *Menu) giveBack() {
	if m.owner != 0 {
		win.SetForegroundWindow(m.owner)
	}
}

// deactivated closes the menu when the window to takes the focus.
func (m *Menu) deactivated(to uintptr) {
	left := m.IsOpen() && m.away != nil && to != m.owner
	m.Close()
	if left {
		m.away()
	}
}

func (m *Menu) show(p win.Point, above, keyboard bool) {
	if err := m.open(p, above, keyboard); err != nil {
		log.Printf("menu: %v", err)
		m.destroy()
	}
}

func (m *Menu) open(p win.Point, above, keyboard bool) error {
	m.dark = theme.IsDark()
	m.animate = win.AnimationsEnabled()
	m.hover, m.pressed, m.focus, m.tracking = none, none, none, false
	if keyboard {
		m.focus = 0
	}
	m.readSwitches()
	if err := m.place(p, above); err != nil {
		return err
	}
	if err := m.newGraphics(); err != nil {
		return err
	}
	if err := m.createWindow(); err != nil {
		return err
	}
	target, err := m.gfx.factory.NewTarget(m.hwnd, uint32(m.w), uint32(m.h), m.dpi)
	if err != nil {
		return err
	}
	m.gfx.target = target
	m.openedAt = time.Now()
	if m.animate {
		m.startAnimation(opening)
	} else {
		m.state = open
	}
	win.ShowWindow(m.hwnd, win.SwShow)
	win.SetForegroundWindow(m.hwnd)
	return nil
}

// run closes the menu at once and runs row i; a switch keeps it open.
func (m *Menu) run(i int) {
	if m.items[i].On != nil {
		m.pressed = none
		m.items[i].Run()
		m.readSwitches()
		win.InvalidateRect(m.hwnd)
		return
	}
	m.giveBack()
	m.closedAt = time.Now()
	m.destroy()
	m.items[i].Run()
}

// destroy frees the graphics and the window right away.
func (m *Menu) destroy() {
	if m.gfx != nil {
		m.gfx.target.Release()
		m.gfx.icon.Release()
		m.gfx.text.Release()
		m.gfx.write.Release()
		m.gfx.factory.Release()
		m.gfx = nil
	}
	if m.hwnd != 0 {
		hwnd := m.hwnd
		// cleared first, so the WM_ACTIVATE that DestroyWindow sends is no longer ours.
		m.hwnd = 0
		delete(menus, hwnd)
		if err := win.DestroyWindow(hwnd); err != nil {
			log.Printf("menu destroy: %v", err)
		}
	}
	m.state = closed
}

func (m *Menu) newGraphics() error {
	g := &graphics{}
	m.gfx = g
	var err error
	if g.factory, err = d2d.NewFactory(); err != nil {
		return err
	}
	if g.write, err = d2d.NewWriteFactory(); err != nil {
		return err
	}
	if g.text, err = g.write.NewFormat(d2d.Format{Family: "Segoe UI Variable Text", Size: textSize, Weight: d2d.Regular, Middle: true}); err != nil {
		return err
	}
	g.icon, err = g.write.NewFormat(d2d.Format{Family: "Segoe Fluent Icons", Size: iconSize, Weight: d2d.Regular, Middle: true})
	return err
}
