package popup

import "time"

// timing of the zoom: the content grows from startScale to full size while it fades in, and shrinks back while it fades out.
const (
	openTime   = 250 * time.Millisecond
	closeTime  = 200 * time.Millisecond
	openLead   = 10 * time.Millisecond // how far into the opening the first picture is, because at its very start nothing shows yet
	startScale = 0.3
)

// openLevel is how far the popup is open, 0 to 1, at progress p of the opening, easing out.
func openLevel(p float64) float64 {
	return 1 - (1-p)*(1-p)*(1-p)
}

// closeLevel is how far the popup is open at progress p of a closing that began at level from, easing in.
func closeLevel(p, from float64) float64 {
	return from * (1 - p*p*p)
}

// progress is the share of d that passed since start, at most 1.
func progress(start time.Time, now time.Time, d time.Duration) float64 {
	return min(float64(now.Sub(start))/float64(d), 1)
}

// view maps a content point p in dip to the window: p * s + (x, y).
type view struct{ s, x, y float32 }

// zoomView is the view of the content at open level e, growing out of the anchor ax, ay.
func zoomView(e float64, ax, ay float32) view {
	k := float32(startScale + (1-startScale)*e)
	return view{s: k, x: ax * (1 - k), y: ay * (1 - k)}
}

// shift returns the view that first moves content by dx, dy and then applies v.
func (v view) shift(dx, dy float32) view {
	return view{s: v.s, x: v.x + v.s*dx, y: v.y + v.s*dy}
}

// around returns the view that first scales content by s around the content point cx, cy and then applies v.
func (v view) around(cx, cy, s float32) view {
	return view{s: v.s * s, x: v.x + v.s*cx*(1-s), y: v.y + v.s*cy*(1-s)}
}
