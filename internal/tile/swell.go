package tile

import (
	"log"
	"math"
	"time"

	"nook/internal/win"
)

// swellTimer runs on the tile window while the tile grows or shrinks.
const swellTimer = 2

// swellShare is how much a tile grows on every side, a fifth in all.
const swellShare = 0.1

// setOver makes the tile larger and brighter while shortcuts are over it.
func (t *Tile) setOver(on bool) {
	if t.over == on {
		return
	}
	t.over = on
	win.InvalidateRect(t.hwnd)
	t.swellFrom, t.swellAt = t.swell, time.Now()
	if win.AnimationsEnabled() {
		err := win.SetTimer(t.hwnd, swellTimer, slideFrameMs)
		if err == nil {
			return
		}
		log.Printf("tile %s swell timer: %v", t.stack.ID, err)
	}
	t.setSwell(swellEnd(t.size, on))
}

// stepSwell sizes the tile by the real time passed.
func (t *Tile) stepSwell() {
	p := min(float64(time.Since(t.swellAt))/float64(slideDuration), 1)
	if p >= 1 {
		win.KillTimer(t.hwnd, swellTimer)
	}
	t.setSwell(ease(t.swellFrom, swellEnd(t.size, t.over), p))
}

// setSwell sizes the window and paints it at once, else it flickers.
func (t *Tile) setSwell(n int32) {
	if n == t.swell {
		return
	}
	t.swell = n
	t.fit()
	win.InvalidateRect(t.hwnd)
	win.UpdateWindow(t.hwnd)
}

// swellEnd is the swell of a tile at the end of the animation.
func swellEnd(size int32, over bool) int32 {
	if !over {
		return 0
	}
	return int32(math.Round(float64(size) * swellShare))
}
