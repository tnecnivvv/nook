package main

import (
	"log"
	"os"

	"golang.org/x/sys/windows"

	"nook/internal/app"
	"nook/internal/desktop"
	"nook/internal/dialog"
	"nook/internal/win"
)

// warnAdmin offers a restart when nook has more rights than explorer.
func warnAdmin(d *dialog.Dialog, restart func()) {
	above, err := app.AboveExplorer()
	if err != nil {
		log.Printf("rights of explorer: %v", err)
	}
	if !above {
		return
	}
	log.Print("running as administrator, windows blocks drops from explorer")
	// 0, 0 always lies on the main screen.
	d.Ask(win.Point{}, dialog.Question{
		Title:  "Nook is running as administrator.",
		Text:   "It's recommended to run it normally.",
		Action: "Restart",
		Cancel: "Keep running",
		Run:    restart,
	})
}

// relaunch starts nook again with the rights of explorer.
func relaunch(release func()) {
	// else the new nook finds this one and quits.
	release()
	exe, err := os.Executable()
	if err == nil {
		err = desktop.Launch(exe)
	}
	if err != nil {
		log.Printf("restart: %v", err)
		message("Nook could not restart. Please start it again.", windows.MB_ICONERROR)
	}
}
