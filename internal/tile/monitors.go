package tile

import (
	"errors"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

var (
	// found collects the monitors during EnumDisplayMonitors; all of nook runs on one thread.
	found []uintptr
	// enumProc is created once, because go allows only a limited number of callbacks.
	enumProc = windows.NewCallback(func(monitor, dc, rect, data uintptr) uintptr {
		found = append(found, monitor)
		return 1
	})
)

// monitors returns every monitor with its name, work area and dpi.
func monitors() ([]monitor, error) {
	found = found[:0]
	if err := win.EnumDisplayMonitors(enumProc); err != nil {
		return nil, err
	}
	mons := make([]monitor, 0, len(found))
	for _, h := range found {
		m, err := monitorInfo(h)
		if err != nil {
			return nil, err
		}
		mons = append(mons, m)
	}
	if len(mons) == 0 {
		return nil, errors.New("no monitor found")
	}
	return mons, nil
}

func monitorInfo(h uintptr) (monitor, error) {
	var mi win.MonitorInfoEx
	if err := win.GetMonitorInfoEx(h, &mi); err != nil {
		return monitor{}, err
	}
	dpi, err := win.DpiForMonitor(h)
	if err != nil {
		return monitor{}, err
	}
	return monitor{name: windows.UTF16ToString(mi.Device[:]), work: mi.Work, dpi: dpi, primary: mi.Flags&win.MonitorInfoFPrimary != 0}, nil
}

// monitorAt returns the monitor nearest to a screen point.
func monitorAt(p win.Point) (monitor, error) {
	return monitorInfo(win.MonitorFromPoint(p, win.MonitorDefaultToNearest))
}
