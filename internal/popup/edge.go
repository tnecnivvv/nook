package popup

import "time"

// scrolling while an entry is held at the top or bottom of the content.
const (
	edgeIn    = 12  // it starts this far inside the content, in dip
	edgeZone  = 30  // from there to full speed, in dip
	edgeSpeed = 700 // full speed in dip per second
)

// edgeScroll returns the scroll offset after the mouse was at y for time d.
func edgeScroll(g grid, scroll, y float32, d time.Duration) float32 {
	c := g.content()
	up, down := c.Top+edgeIn-y, y-c.Bottom+edgeIn
	speed := float32(0)
	switch {
	case up > 0:
		speed = -min(up/edgeZone, 1)
	case down > 0:
		speed = min(down/edgeZone, 1)
	}
	return clampScroll(scroll+speed*edgeSpeed*float32(d.Seconds()), g.maxScroll())
}
