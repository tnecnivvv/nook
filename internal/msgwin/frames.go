package msgwin

import "slices"

// Animation is a movement on the screen, the zero value is ready to start.
type Animation struct {
	f func() bool // nil while it does not run
}

// Start makes [Run] call f once per display frame until f returns false.
// It does nothing while the animation runs, also when f itself calls it.
func (a *Animation) Start(f func() bool) { running.start(a, f) }

// running are the animations Run steps.
var running frames

type frames []*Animation

func (l *frames) start(a *Animation, f func() bool) {
	if a.f != nil {
		return
	}
	a.f = f
	*l = append(*l, a)
}

// step draws a frame of each animation; new ones wait for the next frame.
func (l *frames) step() {
	n, left := len(*l), 0
	for i := range n {
		a := (*l)[i]
		if !a.f() {
			a.f = nil
			continue
		}
		(*l)[left] = a
		left++
	}
	*l = slices.Delete(*l, left, n)
}
