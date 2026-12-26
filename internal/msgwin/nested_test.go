package msgwin

import (
	"runtime"
	"strconv"
	"testing"
	"time"

	"nook/internal/win"
)

// animations go on while another message loop runs, and end with it.
func TestNested(t *testing.T) {
	runtime.LockOSThread()
	// windows keeps the class when the test runs again.
	w, err := New("Nook.NestedTest"+strconv.FormatInt(time.Now().UnixNano(), 36), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	pump := func(d time.Duration) {
		var m win.Msg
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(time.Millisecond) {
			for win.PeekMessage(&m) {
				win.DispatchMessage(&m)
			}
		}
	}
	var a Animation
	n, on := 0, true
	a.Start(func() bool { n++; return on })
	Nested(func() { pump(300 * time.Millisecond) })
	if n < 5 {
		t.Errorf("%d frames in 300 ms", n)
	}
	// the last frame can still be on its way.
	pump(100 * time.Millisecond)
	n = 0
	pump(100 * time.Millisecond)
	if n != 0 {
		t.Errorf("%d frames after the end", n)
	}
	on = false
	running.step()
}
