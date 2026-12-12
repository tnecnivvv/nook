package popup

import (
	"errors"
	"log"
	"runtime"

	"golang.org/x/sys/windows"

	"nook/internal/com"
	"nook/internal/win"
)

// wmLaunched tells the hidden window that a started shortcut has its result.
const wmLaunched = win.WmApp + 3

// launchResult is the outcome of starting entry i.
type launchResult struct {
	seq  int
	name string
	err  error
}

// launch starts entry i with its default action on a background thread, so a slow start never blocks the popup; the result comes back through wmLaunched.
func (p *Popup) launch(i int) {
	if p.launching {
		return
	}
	p.launching, p.lost = true, false
	path, name, seq := p.a.Stack().ItemPath(i), p.names[i], p.seq
	// nook has the input right now and may pass the right to come to the front on, also to a program that is already running, like steam for a steam link.
	if err := win.AllowSetForegroundWindow(); err != nil {
		log.Printf("popup allow foreground: %v", err)
	}
	go func() {
		runtime.LockOSThread()
		err := com.Init()
		if err == nil {
			err = win.ShellExecute(path)
			com.Uninit()
		}
		p.launched <- launchResult{seq: seq, name: name, err: err}
		if e := win.PostMessage(p.host, wmLaunched, 0, 0); e != nil {
			log.Printf("popup launch: %v", e)
		}
	}()
}

// launchDone closes the popup after a start that worked and shows a hint after one that failed; a cancelled admin prompt changes nothing, and a popup without the focus closes either way, also one opened after the start began.
func (p *Popup) launchDone() {
	var r launchResult
	select {
	case r = <-p.launched:
	default:
		return
	}
	p.launching = false
	failed := r.err != nil && !errors.Is(r.err, windows.ERROR_CANCELLED)
	if failed {
		log.Printf("popup start %s: %v", r.name, r.err)
	}
	mine := r.seq == p.seq && (p.st == open || p.st == opening)
	switch {
	case p.lost || mine && r.err == nil:
		p.Close()
	case mine && failed:
		p.showHint(`Couldn't open "` + r.name + `".`)
	}
}
