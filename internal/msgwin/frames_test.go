package msgwin

import (
	"slices"
	"testing"
)

func TestFrames(t *testing.T) {
	tests := []struct {
		name  string
		lens  []int  // frames each animation takes
		start [2]int // the first one starts the second one in its last frame
		want  []string
	}{
		{"none", nil, [2]int{-1, -1}, []string{"", ""}},
		{"one", []int{2}, [2]int{-1, -1}, []string{"a", "a", ""}},
		{"two at once", []int{2, 2}, [2]int{-1, -1}, []string{"ab", "ab", ""}},
		{"first ends early", []int{1, 3}, [2]int{-1, -1}, []string{"ab", "b", "b", ""}},
		{"second ends early", []int{3, 1}, [2]int{-1, -1}, []string{"ab", "a", "a", ""}},
		{"one starts another", []int{2, 1}, [2]int{0, 1}, []string{"a", "a", "b", ""}},
		{"one starts itself", []int{2}, [2]int{0, 0}, []string{"a", "a", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l frames
			var drawn string
			anims := make([]Animation, len(tt.lens))
			steps := make([]func() bool, len(tt.lens))
			for i, left := range tt.lens {
				steps[i] = func() bool {
					drawn += string(rune('a' + i))
					left--
					if left == 0 && tt.start[0] == i {
						l.start(&anims[tt.start[1]], steps[tt.start[1]])
					}
					return left > 0
				}
				if tt.start[1] != i || tt.start[0] == i {
					l.start(&anims[i], steps[i])
				}
			}
			var got []string
			for range tt.want {
				drawn = ""
				l.step()
				got = append(got, drawn)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("drawn per frame %q, want %q", got, tt.want)
			}
			if len(l) != 0 {
				t.Errorf("%d animations left at the end", len(l))
			}
		})
	}
}

func TestFramesStart(t *testing.T) {
	var l frames
	var a Animation
	n := 0
	count := func() bool { n++; return n < 2 }
	l.start(&a, count)
	l.start(&a, count)
	l.step()
	if n != 1 {
		t.Errorf("started twice it ran %d times in one frame, want 1", n)
	}
	l.step()
	n = 0
	l.start(&a, count)
	l.step()
	if n != 1 {
		t.Errorf("started again after its end it ran %d times, want 1", n)
	}
}
