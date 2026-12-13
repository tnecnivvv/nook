// Package glass creates the windows nook draws on: acrylic ones with round corners, and the dark veil behind a popup.
package glass

import (
	"log"

	"nook/internal/win"
)

// NewWindow creates a hidden acrylic window with round corners and the dark or light frame; the caller draws it as active in WM_NCACTIVATE when it has to keep its acrylic without the focus.
func NewWindow(instance uintptr, class string, ex uint32, dark bool, x, y, w, h int32) (uintptr, error) {
	hwnd, err := win.CreateWindowEx(ex, class, "", win.WsPopup, x, y, w, h, 0, instance)
	if err != nil {
		return 0, err
	}
	if err := frame(hwnd, dark); err != nil {
		if e := win.DestroyWindow(hwnd); e != nil {
			log.Printf("glass destroy: %v", e)
		}
		return 0, err
	}
	// dwm shows one flat color instead of acrylic unless the window is drawn as active once before it is shown.
	win.SendMessage(hwnd, win.WmNcActivate, 1, 0)
	return hwnd, nil
}

// frame gives a window the acrylic backdrop over its whole area, round corners and the frame of the theme, and turns off the fade of windows.
func frame(hwnd uintptr, dark bool) error {
	if err := SetDark(hwnd, dark); err != nil {
		return err
	}
	for _, a := range [][2]uint32{
		{win.DwmwaTransitionsForceDisabled, 1},
		{win.DwmwaWindowCornerPreference, win.DwmwcpRound},
		{win.DwmwaSystemBackdropType, win.DwmsbtTransientWindow},
	} {
		if err := win.DwmSetWindowAttribute(hwnd, a[0], a[1]); err != nil {
			return err
		}
	}
	return win.DwmExtendFrameIntoClientArea(hwnd, &win.Margins{Left: -1, Right: -1, Top: -1, Bottom: -1})
}

// SetDark switches the frame and the acrylic of a window between dark and light.
func SetDark(hwnd uintptr, dark bool) error {
	v := uint32(0)
	if dark {
		v = 1
	}
	return win.DwmSetWindowAttribute(hwnd, win.DwmwaUseImmersiveDarkMode, v)
}
