// Command nook brings ios-style folder stacks to the windows desktop.
package main

import (
	"io"
	"log"
	"os"
	"runtime"

	"nook/internal/app"
	"nook/internal/msgwin"
	"nook/internal/tray"
)

func init() {
	// windows belong to the thread that created them, so main stays on one os thread.
	runtime.LockOSThread()
}

func main() {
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

	// t stays nil while the window is created, because windows already sends messages during CreateWindowEx.
	var t *tray.Tray
	w, err := msgwin.New("Nook.Host", func(msg uint32, wParam, lParam uintptr) bool {
		return t != nil && t.Handle(msg, wParam, lParam)
	})
	if err != nil {
		log.Printf("hidden window: %v", err)
		return 1
	}
	quit := func() {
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

	code, err := msgwin.Run()
	if err != nil {
		log.Printf("message loop: %v", err)
	}
	log.Print("stopped")
	return code
}
