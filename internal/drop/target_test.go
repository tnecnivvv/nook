package drop

import (
	"slices"
	"testing"

	"nook/internal/win"
)

// recorder is a Handler that keeps what happened.
type recorder struct {
	takes bool
	log   []string
}

func (r *recorder) DragEnter([]string) bool {
	r.log = append(r.log, "enter")
	return r.takes
}

func (r *recorder) DragLeave() { r.log = append(r.log, "leave") }

func (r *recorder) Dropped(files []string) { r.log = append(append(r.log, "drop"), files...) }

func TestTarget(t *testing.T) {
	t.Run("drop", func(t *testing.T) {
		r := &recorder{}
		d := newTarget(0, r)
		defer release(d)
		d.files = []string{"a.lnk", "b.url"}
		effect := uint32(effectMove)
		if dragOver(d, 0, 0, &effect); effect != effectMove {
			t.Errorf("over: effect %d", effect)
		}
		if dropped(d, nil, 0, 0, &effect); effect != effectNone {
			t.Errorf("drop: effect %d, explorer would delete the files", effect)
		}
		dragLeave(d)
		if want := []string{"drop", "a.lnk", "b.url"}; !slices.Equal(r.log, want) {
			t.Errorf("got %q, want %q", r.log, want)
		}
	})
	t.Run("leave", func(t *testing.T) {
		r := &recorder{}
		d := newTarget(0, r)
		defer release(d)
		d.files = []string{"a.lnk"}
		dragLeave(d)
		dragLeave(d)
		if want := []string{"leave"}; !slices.Equal(r.log, want) {
			t.Errorf("got %q, want %q", r.log, want)
		}
	})
	t.Run("refused", func(t *testing.T) {
		r := &recorder{}
		d := newTarget(0, r)
		defer release(d)
		effect := uint32(effectMove)
		if dragOver(d, 0, 0, &effect); effect != effectNone {
			t.Errorf("over: effect %d", effect)
		}
		dropped(d, nil, 0, 0, &effect)
		dragLeave(d)
		if len(r.log) != 0 {
			t.Errorf("got %q for refused files", r.log)
		}
	})
}

func TestReferences(t *testing.T) {
	d := newTarget(0, &recorder{})
	var out *target
	if hr := queryInterface(d, &iidDropTarget, &out); hr != 0 || out != d {
		t.Fatalf("query: %x, %p", hr, out)
	}
	other := iidDropTarget
	other.Data1++
	if hr := queryInterface(d, &other, &out); hr != eNoInterface || out != nil {
		t.Errorf("unknown interface: %x, %p", hr, out)
	}
	release(d)
	if live[d] == nil {
		t.Fatal("freed while windows still holds it")
	}
	release(d)
	if len(live) != 0 {
		t.Error("still in memory after the last reference")
	}
}

func TestUnpack(t *testing.T) {
	left := int32(-10) // a monitor left of the primary one
	if got := unpack(uintptr(uint32(left)) | 20<<32); got != (win.Point{X: -10, Y: 20}) {
		t.Errorf("got %v", got)
	}
}
