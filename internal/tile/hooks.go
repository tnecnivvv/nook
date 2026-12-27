package tile

import (
	"log"

	"golang.org/x/sys/windows"

	"nook/internal/desktop"
	"nook/internal/win"
)

// timers on the hidden window: icon size check, wait for a quiet icon list,
// wait for the end of an install, second look for files other programs got.
const (
	layoutTimer   = 1
	layoutCheckMs = 1000
	iconTimer     = 2
	iconSettleMs  = 250
	checkTimer    = 3
	checkSettleMs = 2000
	givenTimer    = 4
	givenMs       = 2000
)

// oleDragClass is the window that holds the mouse during a drag and drop.
const oleDragClass = "CLIPBRDWNDCLASS"

var (
	// active is the manager the hook callback reports to; there is one per process.
	active *Manager
	// hookProc is created once, because go allows only a limited number of callbacks.
	hookProc = windows.NewCallback(winEvent)
)

// winEvent gets the events of all hooks through the message loop.
func winEvent(hook, event, hwnd, object, child, thread, time uintptr) uintptr {
	m := active
	if m == nil {
		return 0
	}
	switch uint32(event) {
	case win.EventSystemForeground:
		m.foreground(hwnd)
	case win.EventObjectShow, win.EventObjectHide:
		if hwnd != 0 && hwnd == m.listView && int32(object) == win.ObjIdWindow {
			m.setIconsShown(uint32(event) == win.EventObjectShow)
		}
	case win.EventObjectCreate, win.EventObjectDestroy, win.EventObjectReorder:
		if hwnd != 0 && hwnd == m.listView && int32(object) == win.ObjIdClient {
			m.iconsChanged()
		}
	case win.EventSystemCaptureStart:
		if className(hwnd) == oleDragClass {
			m.startDrag()
		}
	case win.EventSystemCaptureEnd:
		// explorer sends nothing else when an icon is dropped.
		if className(hwnd) == oleDragClass {
			m.drag.release()
			m.iconsChanged()
		}
	}
	return 0
}

// attach finds explorer's desktop icons and hooks its events.
// It runs at start and after explorer restarts.
// Note: drags inside folder windows of explorer count too.
func (m *Manager) attach() {
	unhook(&m.showHook)
	unhook(&m.dropHook)
	m.listView = desktop.ListView()
	var err error
	if m.fgHook == 0 {
		if m.fgHook, err = win.SetWinEventHook(win.EventSystemForeground, win.EventSystemForeground, hookProc, 0, win.WinEventOutOfContext|win.WinEventSkipOwnProcess); err != nil {
			log.Printf("tiles foreground hook: %v", err)
		}
	}
	var pid uint32
	if shell := windows.GetShellWindow(); shell != 0 {
		if _, err := windows.GetWindowThreadProcessId(shell, &pid); err != nil {
			log.Printf("tiles explorer process: %v", err)
		}
	}
	if pid != 0 {
		if m.showHook, err = win.SetWinEventHook(win.EventObjectCreate, win.EventObjectReorder, hookProc, pid, win.WinEventOutOfContext); err != nil {
			log.Printf("tiles show hook: %v", err)
		}
		if m.dropHook, err = win.SetWinEventHook(win.EventSystemCaptureStart, win.EventSystemCaptureEnd, hookProc, pid, win.WinEventOutOfContext); err != nil {
			log.Printf("tiles drop hook: %v", err)
		}
	}
	m.setIconsShown(m.listView == 0 || windows.IsWindowVisible(windows.HWND(m.listView)))
	m.foreground(uintptr(windows.GetForegroundWindow()))
}

// unhook removes a hook and clears its handle.
func unhook(h *uintptr) {
	if *h != 0 {
		win.UnhookWinEvent(*h)
		*h = 0
	}
}

// setIconsShown shows or hides all tiles together with the desktop icons.
func (m *Manager) setIconsShown(on bool) {
	m.iconsShown = on
	for _, t := range m.tiles {
		t.setVisible(on)
	}
}

// iconsChanged starts the wait for a quiet icon list, then the tiles dodge.
// While shortcuts that went back are missing it looks almost at once.
// Note: an icon moved by a program sends no event, tiles see it with the next.
func (m *Manager) iconsChanged() {
	m.stale = true
	if len(m.back) > 0 {
		m.startIconTimer(backMs)
		return
	}
	m.startIconTimer(iconSettleMs)
}

func (m *Manager) startIconTimer(ms uint32) {
	if err := win.SetTimer(m.host, iconTimer, ms); err != nil {
		log.Printf("tiles icon timer: %v", err)
	}
}

// foreground watches the icon size while the desktop is in front.
// "show desktop" covers the tiles, so they are raised until it ends.
func (m *Manager) foreground(hwnd uintptr) {
	desk := isDesktop(hwnd)
	m.watchLayout(desk)
	switch {
	case desk && !m.raised && m.covered(hwnd):
		m.setRaised(true)
	case !desk && m.raised:
		m.setRaised(false)
	}
}

// watchLayout starts or stops the check of the icon size.
// The size can only change while the desktop is in front.
func (m *Manager) watchLayout(on bool) {
	if on == m.watching {
		return
	}
	m.watching = on
	if !on {
		win.KillTimer(m.host, layoutTimer)
		return
	}
	if err := win.SetTimer(m.host, layoutTimer, layoutCheckMs); err != nil {
		log.Printf("tiles layout timer: %v", err)
		m.watching = false
	}
}

// checkLayout places all tiles again when explorer has a new grid.
// It logs no errors, it runs every second.
func (m *Manager) checkLayout() {
	// com handles messages while it waits, which would start a second read.
	if m.busy || m.drag.running() {
		return
	}
	m.busy = true
	g, err := desktop.ReadSize()
	m.busy = false
	m.readDone(err)
	switch {
	case err != nil:
	case float64(g.Icon) != m.lay.icon || g.Cell != m.lay.cell || m.lay.guessed:
		m.placeAll()
	case g.Arrange != m.lay.arrange:
		// kept right away, so the next check does not start the wait again.
		m.lay.arrange = g.Arrange
		m.iconsChanged()
	}
}

// isDesktop reports whether hwnd is one of explorer's desktop windows.
func isDesktop(hwnd uintptr) bool {
	c := className(hwnd)
	return c == "Progman" || c == "WorkerW"
}

// covered reports whether desk lies above the tiles.
func (m *Manager) covered(desk uintptr) bool {
	if len(m.tiles) == 0 {
		return false
	}
	for w := win.GetWindow(m.tiles[0].hwnd, win.GwHwndPrev); w != 0; w = win.GetWindow(w, win.GwHwndPrev) {
		if w == desk {
			return true
		}
	}
	return false
}

// setRaised moves all tiles to the top of the z-order or to the bottom.
func (m *Manager) setRaised(on bool) {
	m.raised = on
	for _, t := range m.tiles {
		if err := win.SetWindowPos(t.hwnd, m.zAfter(t), 0, 0, 0, 0, win.SwpNoMove|win.SwpNoSize|win.SwpNoActivate); err != nil {
			log.Printf("tile %s z-order: %v", t.stack.ID, err)
		}
	}
}

// zAfter is the z-order place of a tile: the bottom right above the desktop,
// topmost during "show desktop" or while its popup is open.
func (m *Manager) zAfter(t *Tile) uintptr {
	if t == m.lifted {
		return win.HwndTopmost
	}
	return m.zDesktop()
}

// zDesktop is the z-order place right above the desktop.
func (m *Manager) zDesktop() uintptr {
	if m.raised {
		return win.HwndTopmost
	}
	return win.HwndBottom
}

func className(hwnd uintptr) string {
	var buf [64]uint16
	n, err := windows.GetClassName(windows.HWND(hwnd), &buf[0], int32(len(buf)))
	if err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
