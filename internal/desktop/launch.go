package desktop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
)

// vtable indexes on the way from the view of the desktop to ShellExecute.
const (
	shellViewGetItemObject     = 15
	folderViewDualApplication  = 7
	shellDispatch2ShellExecute = 31
)

// svgioBackground asks a shell view for the object of the folder itself.
const svgioBackground = 0

var (
	iidDispatch            = windows.GUID{Data1: 0x00020400, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidShellFolderViewDual = windows.GUID{Data1: 0xe7a1af80, Data2: 0x4d96, Data3: 0x11cf, Data4: [8]byte{0x96, 0x0c, 0x00, 0x80, 0xc7, 0xf4, 0xee, 0x85}}
	iidShellDispatch2      = windows.GUID{Data1: 0xa4c6892c, Data2: 0x3ba9, Data3: 0x11d2, Data4: [8]byte{0x9d, 0xea, 0x00, 0xc0, 0x4f, 0xb1, 0x61, 0x62}}
)

// Launch lets explorer open a file, so it runs with explorer's rights.
// Note: explorer reports no error when the file does not start.
func Launch(path string) error {
	shell, err := shellApp()
	if err != nil {
		return err
	}
	defer shell.Release()
	file, err := com.NewBSTR(path)
	if err != nil {
		return err
	}
	defer file.Free()
	// variants passed by value are pointers on 64 bit.
	var args, dir, verb, show com.Variant
	hr, _, _ := syscall.SyscallN(shell.Vtbl[shellDispatch2ShellExecute], uintptr(unsafe.Pointer(shell)), uintptr(file),
		uintptr(unsafe.Pointer(&args)), uintptr(unsafe.Pointer(&dir)), uintptr(unsafe.Pointer(&verb)), uintptr(unsafe.Pointer(&show)))
	return com.Check("ShellExecute", hr)
}

// shellApp returns the IShellDispatch2 that lives inside explorer.
func shellApp() (*com.Object, error) {
	view, err := shellView()
	if err != nil {
		return nil, err
	}
	defer view.Release()
	var disp *com.Object
	hr, _, _ := syscall.SyscallN(view.Vtbl[shellViewGetItemObject], uintptr(unsafe.Pointer(view)), svgioBackground,
		uintptr(unsafe.Pointer(&iidDispatch)), uintptr(unsafe.Pointer(&disp)))
	if err := com.Check("GetItemObject", hr); err != nil {
		return nil, err
	}
	defer disp.Release()
	folder, err := disp.Query(&iidShellFolderViewDual)
	if err != nil {
		return nil, err
	}
	defer folder.Release()
	var app *com.Object
	hr, _, _ = syscall.SyscallN(folder.Vtbl[folderViewDualApplication], uintptr(unsafe.Pointer(folder)), uintptr(unsafe.Pointer(&app)))
	if err := com.Check("get_Application", hr); err != nil {
		return nil, err
	}
	defer app.Release()
	return app.Query(&iidShellDispatch2)
}
