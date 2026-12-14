// Command nook brings ios-style folder stacks to the windows desktop.
package main

import (
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"runtime"
	"time"

	"golang.org/x/sys/windows"

	"nook/internal/app"
	"nook/internal/com"
	"nook/internal/msgwin"
	"nook/internal/popup"
	"nook/internal/stack"
	"nook/internal/tile"
	"nook/internal/tray"
	"nook/internal/uninstall"
	"nook/internal/win"
)

func init() {
	// windows belong to the thread that created them, so main stays on one os thread.
	runtime.LockOSThread()
}

// hostClass is the class of the hidden window; nook.exe --uninstall finds a running nook by it.
const hostClass = "Nook.Host"

func main() {
	uninstallFlag := flag.Bool("uninstall", false, "dissolve all stacks and remove nook's data")
	flag.Parse()
	if *uninstallFlag {
		os.Exit(runUninstall())
	}
	os.Exit(run())
}

func run() int {
	if f, err := app.OpenLog(); err != nil {
		log.SetOutput(io.Discard)
	} else {
		defer func() { _ = f.Close() }()
	}

	only, err := app.Acquire()
	if err != nil {
		log.Printf("single instance check: %v", err)
		return 1
	}
	if !only {
		log.Print("already running")
		return 0
	}
	log.Printf("started %s (pid %d)", app.Version, os.Getpid())
	// icons come from shell objects, which need com on this thread.
	if err := com.Init(); err != nil {
		log.Printf("com: %v", err)
		return 1
	}
	defer com.Uninit()
	stacks, err := stack.All()
	if err != nil {
		log.Printf("stacks: %v", err)
	}

	// t stays nil while the window is created, because windows already sends messages during CreateWindowEx.
	var t *tray.Tray
	var tiles *tile.Manager
	var pop *popup.Popup
	var quit func()
	w, err := msgwin.New(hostClass, func(msg uint32, wParam, lParam uintptr) bool {
		if t == nil {
			return false
		}
		if pop.Handle(msg, wParam, lParam) {
			return true
		}
		// the tiles only watch these messages, so the tray still gets every one of them.
		tiles.Handle(msg, wParam, lParam)
		// wm_close comes from nook.exe --uninstall and quits the same way as the tray menu.
		if msg == win.WmClose {
			quit()
			return true
		}
		return t.Handle(msg, wParam, lParam)
	})
	if err != nil {
		log.Printf("hidden window: %v", err)
		return 1
	}
	quit = func() {
		pop.Destroy()
		pop = nil
		tiles.Close()
		tiles = nil
		t.Remove()
		if err := w.Close(); err != nil {
			log.Printf("close window: %v", err)
		}
	}
	if t, err = tray.New(w.HWnd, w.Instance, "Nook "+app.Version, quit); err != nil {
		log.Printf("tray: %v", err)
		return 1
	}
	if err := t.Add(); err != nil {
		log.Printf("tray add: %v", err)
		return 1
	}
	// without tiles nook keeps running, so it can still be quit from the tray.
	// popup icons load when the mouse comes onto a tile, so stacks that are never opened cost no memory.
	if tiles, err = tile.New(w.HWnd, w.Instance, stacks, t.Notify, func(a *tile.Tile) { pop.Open(a) }, func(a *tile.Tile) { pop.Preload(a) }, func() { pop.Close() }, func(s *stack.Stack) { pop.Forget(s) }, func(a *tile.Tile) { pop.Checked(a) }); err != nil {
		log.Printf("tiles: %v", err)
	} else {
		factory, write := tiles.Graphics()
		if pop, err = popup.New(w.HWnd, w.Instance, factory, write, tiles.Dialog()); err != nil {
			log.Printf("popup: %v", err)
		}
	}

	code, err := msgwin.Run()
	if err != nil {
		log.Printf("message loop: %v", err)
	}
	log.Print("stopped")
	return code
}

// runUninstall writes no log, because debug.log is one of the files it deletes.
func runUninstall() int {
	log.SetOutput(io.Discard)
	if err := app.CloseRunning(hostClass, 5*time.Second); err != nil {
		return fail(err)
	}
	// holding the mutex keeps a new nook from starting while shortcuts move.
	only, err := app.Acquire()
	if err != nil {
		return fail(err)
	}
	if !only {
		return fail(errors.New("nook is still running"))
	}
	renames, err := uninstall.Run()
	if err != nil {
		return fail(err)
	}
	text := "Nook was removed. All shortcuts are back on the desktop."
	if len(renames) > 0 {
		text += "\n\nThese names were taken, so the shortcuts got new ones:"
		for _, r := range renames {
			text += "\n" + r.Old + " is now " + r.New
		}
	}
	message(text, windows.MB_ICONINFORMATION)
	return 0
}

func fail(err error) int {
	message("Nook could not be removed completely. Shortcuts that did not move back are still in %LOCALAPPDATA%\\Nook\\stacks.\n\n"+err.Error(), windows.MB_ICONERROR)
	return 1
}

func message(text string, icon uint32) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("Nook")
	_, _ = windows.MessageBox(0, t, c, windows.MB_OK|icon)
}
