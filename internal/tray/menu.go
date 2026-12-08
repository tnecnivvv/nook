package tray

import (
	"log"

	"nook/internal/win"
)

// cmdQuit is the menu command id of "Quit"; 0 means the menu was closed without a choice.
const cmdQuit = 1

// showMenu opens the tray menu at a screen point and runs the chosen command.
func (t *Tray) showMenu(x, y int32) {
	menu, err := win.CreatePopupMenu()
	if err != nil {
		log.Printf("tray menu: %v", err)
		return
	}
	defer win.DestroyMenu(menu)
	if err := win.AppendMenu(menu, win.MfString, cmdQuit, "Quit"); err != nil {
		log.Printf("tray menu: %v", err)
		return
	}
	// without the foreground switch the menu would not close on a click elsewhere.
	win.SetForegroundWindow(t.hwnd)
	cmd := win.TrackPopupMenuEx(menu, win.TpmRightButton|win.TpmBottomAlign|win.TpmNoNotify|win.TpmReturnCmd, x, y, t.hwnd)
	win.PostMessage(t.hwnd, win.WmNull, 0, 0)
	if cmd == cmdQuit {
		t.onQuit()
	}
}
