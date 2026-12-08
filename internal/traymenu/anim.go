package traymenu

import (
	"log"
	"time"

	"nook/internal/win"
)

const (
	timerID       = 1
	frameMs       = 10
	openDuration  = 150 * time.Millisecond
	closeDuration = 100 * time.Millisecond
)

// startAnimation runs the fade from the current opacity; the timer only runs while it does.
func (m *Menu) startAnimation(s state) {
	m.state = s
	m.animFrom = m.opacity
	m.animAt = time.Now()
	if s == opening {
		m.animFrom = 0
	}
	if err := win.SetTimer(m.hwnd, timerID, frameMs); err != nil {
		log.Printf("tray menu timer: %v", err)
		if s == closing {
			m.destroy()
		} else {
			m.finishOpening()
		}
	}
}

// tick advances the animation by the real time passed, so missed ticks do not stretch it.
func (m *Menu) tick() {
	switch m.state {
	case opening:
		p := progress(m.animAt, openDuration)
		e := 1 - (1-p)*(1-p)*(1-p)
		m.setOpacity(e)
		if err := win.SetWindowPos(m.hwnd, 0, m.x, m.y+int32(float64(m.px(slide))*(1-e)+0.5), 0, 0, win.SwpNoSize|win.SwpNoZOrder|win.SwpNoActivate); err != nil {
			log.Printf("tray menu move: %v", err)
		}
		if p >= 1 {
			m.finishOpening()
		}
	case closing:
		p := progress(m.animAt, closeDuration)
		m.setOpacity(m.animFrom * (1 - p))
		if p >= 1 {
			m.destroy()
		}
	}
}

func (m *Menu) finishOpening() {
	win.KillTimer(m.hwnd, timerID)
	m.setOpacity(1)
	m.state = open
}

func (m *Menu) setOpacity(o float64) {
	m.opacity = o
	if err := win.SetLayeredWindowAttributes(m.hwnd, byte(o*255+0.5)); err != nil {
		log.Printf("tray menu opacity: %v", err)
	}
}

// progress is the share of d that passed since start, at most 1.
func progress(start time.Time, d time.Duration) float64 {
	return min(float64(time.Since(start))/float64(d), 1)
}
