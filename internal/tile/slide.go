package tile

import (
	"math"
	"time"

	"nook/internal/win"
)

// slideDuration is how long a tile slides, grows or shrinks.
const slideDuration = 150 * time.Millisecond

// slide moves the tile to its top left at to, at once without animations.
func (t *Tile) slide(to win.Point) {
	t.endSlide()
	from := win.Point{X: t.x, Y: t.y}
	if from == to || !win.AnimationsEnabled() {
		t.move(to.X, to.Y)
		return
	}
	t.slideFrom, t.slideTo, t.slideAt, t.sliding = from, to, time.Now(), true
	t.anim.Start(t.frame)
}

// frame draws one frame and reports whether more follow.
func (t *Tile) frame() bool {
	if t.hwnd == 0 {
		return false
	}
	t.stepSlide()
	t.stepSwell()
	return t.sliding || t.swelling
}

// stepSlide moves the tile along its slide by the real time passed.
func (t *Tile) stepSlide() {
	if !t.sliding {
		return
	}
	p := min(float64(time.Since(t.slideAt))/float64(slideDuration), 1)
	if p >= 1 {
		t.endSlide()
		return
	}
	at := slidePoint(t.slideFrom, t.slideTo, p)
	t.move(at.X, at.Y)
}

// endSlide stops a running slide and puts the tile at its end.
func (t *Tile) endSlide() {
	if !t.sliding {
		return
	}
	t.sliding = false
	t.move(t.slideTo.X, t.slideTo.Y)
}

// home returns the top left the tile rests at, the end of a running slide.
func (t *Tile) home() win.Point {
	if t.sliding {
		return t.slideTo
	}
	return win.Point{X: t.x, Y: t.y}
}

// slidePoint returns the top left at progress p from 0 to 1.
func slidePoint(from, to win.Point, p float64) win.Point {
	return win.Point{X: ease(from.X, to.X, p), Y: ease(from.Y, to.Y, p)}
}

// ease returns the value between from and to at progress p, slower at the end.
func ease(from, to int32, p float64) int32 {
	return from + int32(math.Round(float64(to-from)*easeShare(p)))
}

func easeShare(p float64) float64 { return 1 - (1-p)*(1-p)*(1-p) }
