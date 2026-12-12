// Package traymenu draws nook's tray menu as a small acrylic popup.
package traymenu

import (
	"log"
	"time"

	"nook/internal/d2d"
	"nook/internal/theme"
	"nook/internal/win"
)

const (
	// toggleGuard stops a tray click from reopening the menu it just closed, and a double key event from closing it.
	toggleGuard = 300 * time.Millisecond
)

type state int

const (
	closed state = iota
	opening
	open
	closing
)

// Menu is the tray menu; while closed it holds no window and no graphics.
type Menu struct {
	instance uintptr
	title    string
	onQuit   func()

	hwnd     uintptr
	state    state
	dpi      uint32
	dark     bool
	animate  bool
	x, y     int32 // final window position in pixels
	w, h     int32 // window size in pixels
	opacity  float64
	animFrom float64
	animAt   time.Time
	openedAt time.Time
	closedAt time.Time

	hover    bool // mouse is over quit
	pressed  bool // mouse went down on quit
	focus    bool // keyboard selected quit
	tracking bool // WM_MOUSELEAVE is requested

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

// New prepares the menu; nothing is created until Open.
func New(instance uintptr, title string, onQuit func()) *Menu {
	return &Menu{instance: instance, title: title, onQuit: onQuit}
}

// Open shows the menu above a screen point, or closes it when it is already open.
func (m *Menu) Open(anchorX, anchorY int32, keyboard bool) {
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
	if err := m.open(anchorX, anchorY, keyboard); err != nil {
		log.Printf("tray menu: %v", err)
		m.destroy()
	}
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

func (m *Menu) open(anchorX, anchorY int32, keyboard bool) error {
	m.dark = theme.IsDark()
	m.animate = win.AnimationsEnabled()
	m.hover, m.pressed, m.focus, m.tracking = false, false, keyboard, false
	if err := m.place(anchorX, anchorY); err != nil {
		return err
	}
	if err := m.newGraphics(); err != nil {
		return err
	}
	current = m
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

// quit closes the menu at once and quits nook.
func (m *Menu) quit() {
	m.closedAt = time.Now()
	m.destroy()
	m.onQuit()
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
		win.KillTimer(hwnd, timerID)
		if err := win.DestroyWindow(hwnd); err != nil {
			log.Printf("tray menu destroy: %v", err)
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
