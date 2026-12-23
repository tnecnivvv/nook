package drop

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procILCreateFromPath   = shell32.NewProc("ILCreateFromPathW")
	procILFindLastID       = shell32.NewProc("ILFindLastID")
	procILFree             = shell32.NewProc("ILFree")
	procSHCreateDataObject = shell32.NewProc("SHCreateDataObject")

	iidDataObject = windows.GUID{Data1: 0x0000010e, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// useOle joins the test to ole, on a thread that ends with it.
func useOle(t *testing.T) {
	t.Helper()
	runtime.LockOSThread()
	if err := com.InitOle(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(com.UninitOle)
}

// dataObject returns what explorer drags for files in dir.
func dataObject(t *testing.T, dir string, files []string) *com.Object {
	t.Helper()
	id := func(path string) uintptr {
		p, err := windows.UTF16PtrFromString(path)
		if err != nil {
			t.Fatal(err)
		}
		r, _, _ := procILCreateFromPath.Call(uintptr(unsafe.Pointer(p)))
		if r == 0 {
			t.Fatalf("no shell id for %s", path)
		}
		t.Cleanup(func() { _, _, _ = procILFree.Call(r) })
		return r
	}
	var children []uintptr
	for _, f := range files {
		last, _, _ := procILFindLastID.Call(id(f))
		children = append(children, last)
	}
	var data *com.Object
	hr, _, _ := procSHCreateDataObject.Call(id(dir), uintptr(len(children)), uintptr(unsafe.Pointer(&children[0])), 0, uintptr(unsafe.Pointer(&iidDataObject)), uintptr(unsafe.Pointer(&data)))
	if err := com.Check("SHCreateDataObject", hr); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(data.Release)
	return data
}

// the files of a real shell object arrive, called the way windows does it.
func TestShellFiles(t *testing.T) {
	useOle(t)
	// the shell returns long names, temp paths can have short ones (RUNNER~1).
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files := []string{filepath.Join(dir, "Raft.url"), filepath.Join(dir, "Spiele für 🎮.lnk")}
	for _, f := range files {
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data := dataObject(t, dir, files)
	if got := filesOf(data); !slices.Equal(got, files) {
		t.Fatalf("got %q, want %q", got, files)
	}
	r := &recorder{}
	d := newTarget(0, r)
	defer release(d)
	d.files = files
	effect := uint32(effectMove)
	_, _, _ = syscall.SyscallN(d.vtbl[6], uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(data)), 1, 0, uintptr(unsafe.Pointer(&effect)))
	if want := append([]string{"drop"}, files...); !slices.Equal(r.log, want) || effect != effectNone {
		t.Errorf("got %q with effect %d, want %q", r.log, effect, want)
	}
}

func TestRegister(t *testing.T) {
	useOle(t)
	hwnd, err := win.CreateWindowEx(0, "STATIC", "", win.WsPopup, 0, 0, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = win.DestroyWindow(hwnd) }()
	for range 2 {
		if err := Register(hwnd, &recorder{}); err != nil {
			t.Fatal(err)
		}
		if err := Register(hwnd, &recorder{}); err == nil {
			t.Error("registered twice")
		}
		Revoke(hwnd)
		if len(targets) != 0 || len(live) != 0 {
			t.Errorf("%d targets and %d objects left", len(targets), len(live))
		}
	}
}
