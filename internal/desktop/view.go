// Package desktop reads how explorer lays out the desktop icons and moves single icons.
package desktop

import (
	"errors"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// vtable indexes on the way from the shell windows to the view of the desktop.
const (
	shellWindowsFindWindowSW         = 15
	serviceProviderQueryService      = 3
	shellBrowserQueryActiveShellView = 15
)

// arguments of IShellWindows::FindWindowSW that ask for the desktop.
const (
	csidlDesktop     = 0
	swcDesktop       = 8
	swfoNeedDispatch = 1
)

var (
	clsidShellWindows  = windows.GUID{Data1: 0x9ba05972, Data2: 0xf6a8, Data3: 0x11cf, Data4: [8]byte{0xa4, 0x42, 0x00, 0xa0, 0xc9, 0x0a, 0x8f, 0x39}}
	iidShellWindows    = windows.GUID{Data1: 0x85cb6900, Data2: 0x4d95, Data3: 0x11cf, Data4: [8]byte{0x96, 0x0c, 0x00, 0x80, 0xc7, 0xf4, 0xee, 0x85}}
	iidServiceProvider = windows.GUID{Data1: 0x6d5140c1, Data2: 0x7436, Data3: 0x11ce, Data4: [8]byte{0x80, 0x34, 0x00, 0xaa, 0x00, 0x60, 0x09, 0xfa}}
	sidTopLevelBrowser = windows.GUID{Data1: 0x4c96be40, Data2: 0x915c, Data3: 0x11cf, Data4: [8]byte{0x99, 0xd3, 0x00, 0xaa, 0x00, 0x4a, 0xe8, 0x37}}
	iidShellBrowser    = windows.GUID{Data1: 0x000214e2, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidFolderView2     = windows.GUID{Data1: 0x1af3a467, Data2: 0x214f, Data3: 0x4298, Data4: [8]byte{0x90, 0x8e, 0x06, 0xb0, 0x3e, 0x0b, 0x39, 0xf9}}
)

// open returns the IFolderView2 of the desktop icons.
func open() (*com.Object, error) {
	view, err := shellView()
	if err != nil {
		return nil, err
	}
	defer view.Release()
	return view.Query(&iidFolderView2)
}

// shellView returns the IShellView of the desktop inside explorer.
func shellView() (*com.Object, error) {
	sw, err := com.Create(&clsidShellWindows, &iidShellWindows)
	if err != nil {
		return nil, err
	}
	defer sw.Release()
	loc, root := com.Int(csidlDesktop), com.Variant{}
	var hwnd int32
	var disp *com.Object
	hr, _, _ := syscall.SyscallN(sw.Vtbl[shellWindowsFindWindowSW], uintptr(unsafe.Pointer(sw)), uintptr(unsafe.Pointer(&loc)), uintptr(unsafe.Pointer(&root)),
		swcDesktop, uintptr(unsafe.Pointer(&hwnd)), swfoNeedDispatch, uintptr(unsafe.Pointer(&disp)))
	if err := com.Check("FindWindowSW", hr); err != nil {
		return nil, err
	}
	// FindWindowSW returns s_false without an object when explorer runs without a desktop.
	if disp == nil {
		return nil, errors.New("explorer has no desktop window")
	}
	defer disp.Release()
	sp, err := disp.Query(&iidServiceProvider)
	if err != nil {
		return nil, err
	}
	defer sp.Release()
	var browser *com.Object
	hr, _, _ = syscall.SyscallN(sp.Vtbl[serviceProviderQueryService], uintptr(unsafe.Pointer(sp)), uintptr(unsafe.Pointer(&sidTopLevelBrowser)),
		uintptr(unsafe.Pointer(&iidShellBrowser)), uintptr(unsafe.Pointer(&browser)))
	if err := com.Check("QueryService", hr); err != nil {
		return nil, err
	}
	defer browser.Release()
	var view *com.Object
	hr, _, _ = syscall.SyscallN(browser.Vtbl[shellBrowserQueryActiveShellView], uintptr(unsafe.Pointer(browser)), uintptr(unsafe.Pointer(&view)))
	if err := com.Check("QueryActiveShellView", hr); err != nil {
		return nil, err
	}
	return view, nil
}

// ListView returns explorer's list window with the desktop icons, or 0 when there is none: it lies in SHELLDLL_DefView under the shell window, or under a WorkerW window once windows moved it there.
func ListView() uintptr {
	view := win.FindWindowEx(uintptr(windows.GetShellWindow()), 0, "SHELLDLL_DefView")
	for worker := uintptr(0); view == 0; {
		if worker = win.FindWindowEx(0, worker, "WorkerW"); worker == 0 {
			return 0
		}
		view = win.FindWindowEx(worker, 0, "SHELLDLL_DefView")
	}
	return win.FindWindowEx(view, 0, "SysListView32")
}
