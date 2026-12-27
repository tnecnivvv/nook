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
	"nook/internal/autostart"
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
	// windows belong to the thread that made them, so main stays on one.
	runtime.LockOSThread()
}

// hostClass is the hidden window, --uninstall finds a running nook by it.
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
	if err := app.OpenLog(); err != nil {
		log.SetOutput(io.Discard)
	}

	release, only, err := app.Acquire()
	if err != nil {
		log.Printf("single instance check: %v", err)
		return 1
	}
	if !only {
		log.Print("already running")
		return 0
	}
	log.Printf("started %s (pid %d)", app.Version, os.Getpid())
	// shell objects and drops on tiles need com on this thread.
	if err := com.InitOle(); err != nil {
		log.Printf("com: %v", err)
		return 1
	}
	defer com.UninitOle()
	stacks, err := stack.All()
	if err != nil {
		log.Printf("stacks: %v", err)
	}

	// nil while CreateWindowEx runs, which already sends messages.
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
		// the tiles only watch, so the tray still gets every message.
		tiles.Handle(msg, wParam, lParam)
		// wm_close comes from nook.exe --uninstall.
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
		// a drag still runs below this call, so it has to end first.
		if pop.StopDrag(quit) {
			return
		}
		pop.Destroy()
		pop = nil
		tiles.Close()
		tiles = nil
		t.Remove()
		if err := w.Close(); err != nil {
			log.Printf("close window: %v", err)
		}
	}
	if err := autostart.Repair(); err != nil {
		log.Printf("autostart: %v", err)
	}
	do := tray.Actions{NewStack: func() { tiles.NewStack() }, Autostart: autostart.On, ToggleAutostart: toggleAutostart, Quit: quit}
	if t, err = tray.New(w.HWnd, w.Instance, "Nook "+app.Version, do); err != nil {
		log.Printf("tray: %v", err)
		return 1
	}
	if err := t.Add(); err != nil {
		log.Printf("tray add: %v", err)
		return 1
	}
	restart := false
	// without tiles nook keeps running, so it can still be quit from the tray.
	if tiles, err = tile.New(w.HWnd, w.Instance, stacks, t.Notify, tileEvents{&pop, t.Notify}); err != nil {
		log.Printf("tiles: %v", err)
	} else {
		factory, write := tiles.Graphics()
		if pop, err = popup.New(w.HWnd, w.Instance, factory, write, tiles.Dialog()); err != nil {
			log.Printf("popup: %v", err)
		}
		warnAdmin(tiles.Dialog(), func() { restart = true; quit() })
	}

	code, err := msgwin.Run()
	if err != nil {
		log.Printf("message loop: %v", err)
	}
	log.Print("stopped")
	if restart {
		relaunch(release)
	}
	return code
}

// tileEvents hands the events of the tiles to the popup, created after them.
type tileEvents struct {
	pop    **popup.Popup
	notify func(text string)
}

func (e tileEvents) Open(t *tile.Tile) { (*e.pop).Open(t) }

// Hovered loads the icons, so stacks that are never opened cost no memory.
func (e tileEvents) Hovered(t *tile.Tile) { (*e.pop).Preload(t) }

func (e tileEvents) Close() { (*e.pop).Close() }

func (e tileEvents) Checked(t *tile.Tile) { (*e.pop).Checked(t) }

func (e tileEvents) Filled() { startAutostart(e.notify) }

func (e tileEvents) Dissolved(s *stack.Stack) { (*e.pop).Forget(s) }

// runUninstall writes no log, it deletes debug.log.
func runUninstall() int {
	log.SetOutput(io.Discard)
	if err := app.CloseRunning(hostClass, 5*time.Second); err != nil {
		return notRemoved()
	}
	// holding the mutex keeps a new nook from starting while shortcuts move.
	_, only, err := app.Acquire()
	if err != nil || !only {
		return notRemoved()
	}
	startErr := autostart.Disable()
	renames, err := uninstall.Run()
	if startErr != nil {
		err = errors.Join(err, uninstall.ErrAutostart)
	}
	if err != nil {
		message(uninstall.Report(renames, err), windows.MB_ICONERROR)
		return 1
	}
	message(uninstall.Report(renames, nil), windows.MB_ICONINFORMATION)
	return 0
}

// notRemoved is for a running nook that does not quit, nothing was changed.
func notRemoved() int {
	message("Nook is still running, so nothing was removed. Quit it in the tray menu and try again.", windows.MB_ICONERROR)
	return 1
}

func message(text string, icon uint32) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("Nook")
	_, _ = windows.MessageBox(0, t, c, windows.MB_OK|icon)
}
