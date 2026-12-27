package msgwin

import (
	"log"
	"sync/atomic"
	"time"

	"nook/internal/win"
)

// wmFrame asks the hidden window to step the animations; see [Nested].
const wmFrame = win.WmApp + 10

var (
	host uintptr // the hidden window
	// asked keeps frames from piling up while the main thread is busy.
	asked atomic.Bool
)

// Nested runs f, which has a message loop of its own, on the main thread.
// Animations go on meanwhile, woken by a goroutine once per display frame.
func Nested(f func()) {
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if err := win.DwmFlush(); err != nil {
				time.Sleep(fallbackFrame)
			}
			askFrame()
		}
	}()
	f()
}

// askFrame posts one frame unless the last one still waits.
func askFrame() {
	if !asked.CompareAndSwap(false, true) {
		return
	}
	if err := win.PostMessage(host, wmFrame, 0, 0); err != nil {
		asked.Store(false)
		log.Printf("animation: %v", err)
	}
}

// frame steps the animations for one posted frame.
func frame() {
	asked.Store(false)
	running.step()
}
