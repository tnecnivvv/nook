package tile

import (
	"log"

	"golang.org/x/sys/windows"

	"nook/internal/desktop"
	"nook/internal/win"
)

// timers on the hidden window: the icon size check while the desktop is in front, the wait until explorer is done changing the icon list or shows a shortcut that went back, and the wait until an installer or uninstaller is done.
const (
	layoutTimer   = 1
	layoutCheckMs = 1000
	iconTimer     = 2
	iconSettleMs  = 250
	checkTimer    = 3
	checkSettleMs = 2000
)

// oleDragClass is the window class of the hidden window that holds the mouse while ole drag and drop runs, and lets go of it at the drop.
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
	case win.EventSystemCaptureEnd:
		// explorer sends nothing else when an icon is dropped, also when it lands in the cell of a tile through the label or the cell edge.
		if className(hwnd) == oleDragClass {
			m.iconsChanged()
		}
	}
	return 0
}

// attach finds explorer's desktop icons, hooks the events of the foreground window, of explorer's windows and icon list and of explorer's drops, and handles the window in front now; it runs at start and after explorer restarts.
// Note: a drag and drop inside a folder window of explorer ends the same way, so it reads the icons once more and moves no tile unless an icon sits in its cell.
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
		if m.dropHook, err = win.SetWinEventHook(win.EventSystemCaptureEnd, win.EventSystemCaptureEnd, hookProc, pid, win.WinEventOutOfContext); err != nil {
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

// iconsChanged starts the wait of 250 ms again, after which the tiles dodge the icons that landed in their cells; explorer rebuilds the list with one event per icon, so this gives one read. While shortcuts that went back are missing, it looks for them almost at once instead.
// Note: explorer sends no event for an icon a program moves without rebuilding the list, so a tile notices it only at the next event.
func (m *Manager) iconsChanged() {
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

// foreground watches the icon size while the desktop is in front, raises the tiles while "show desktop" covers them and puts them back at the bottom once another window comes to the front.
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

// watchLayout starts or stops the timer that checks the icon size; the view menu and ctrl with the mouse wheel change it only while the desktop is in front.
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

// checkLayout reads the icon size, the grid cell and the arrange flags: a new size or cell, or the first grid after a guessed one, places all tiles again, new flags let them dodge the icons explorer moved; it logs no errors, because it runs every second while the desktop is in front.
func (m *Manager) checkLayout() {
	// com handles window messages while it waits for explorer, so a slow explorer would start reads inside reads.
	if m.busy {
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

// covered reports whether desk lies above the tiles in the z-order, which is what "show desktop" does to them.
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

// setRaised moves all tiles to the top of the z-order or back to the bottom; windows moves each label along, because it is owned by its tile.
func (m *Manager) setRaised(on bool) {
	m.raised = on
	for _, t := range m.tiles {
		if err := win.SetWindowPos(t.hwnd, m.zAfter(t), 0, 0, 0, 0, win.SwpNoMove|win.SwpNoSize|win.SwpNoActivate); err != nil {
			log.Printf("tile %s z-order: %v", t.stack.ID, err)
		}
	}
}

// zAfter is the z-order place of a tile: topmost while "show desktop" is on or a popup is open from it, else the bottom, which loses topmost too.
func (m *Manager) zAfter(t *Tile) uintptr {
	if m.raised || t == m.lifted {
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
