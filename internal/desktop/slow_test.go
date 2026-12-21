package desktop

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

// slowListEnv makes the test program play an icon list that answers too late.
const slowListEnv = "NOOK_TEST_SLOW_LIST"

func TestMain(m *testing.M) {
	if os.Getenv(slowListEnv) != "" {
		slowList()
	}
	os.Exit(m.Run())
}

// slowList opens a message-only window, prints its handle and answers the first question after the timeout, the way explorer does when it was busy.
func slowList() {
	done := false
	class, err := windows.UTF16PtrFromString("Nook.Test.SlowList")
	if err != nil {
		os.Exit(3)
	}
	proc := windows.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
		if msg != lvmGetItemRect {
			return win.DefWindowProc(hwnd, msg, wParam, lParam)
		}
		time.Sleep((sendTimeoutMs + 500) * time.Millisecond)
		r := win.Rect{Right: 48, Bottom: 48}
		// the list writes through the pointer it got, which is an address in its own process.
		if err := windows.WriteProcessMemory(windows.CurrentProcess(), lParam, (*byte)(unsafe.Pointer(&r)), unsafe.Sizeof(r), nil); err != nil {
			fmt.Println("write failed:", err)
		} else {
			fmt.Println("answered")
		}
		done = true
		return 1
	})
	if _, err := win.RegisterClassEx(&win.WndClassEx{WndProc: proc, ClassName: class}); err != nil {
		os.Exit(3)
	}
	const messageOnly = ^uintptr(2)
	hwnd, err := win.CreateWindowEx(0, "Nook.Test.SlowList", "", 0, 0, 0, 0, 0, messageOnly, 0)
	if err != nil {
		os.Exit(3)
	}
	fmt.Println(hwnd)
	for !done {
		var m win.Msg
		win.PeekMessage(&m)
		time.Sleep(time.Millisecond)
	}
	os.Exit(0)
}

// TestLateAnswer checks that an icon list that answers after the timeout can still write its answer.
func TestLateAnswer(t *testing.T) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), slowListEnv+"=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(out)
	var hwnd uintptr
	if _, err := fmt.Fscanln(lines, &hwnd); err != nil {
		t.Fatal(err)
	}
	l, err := openList(hwnd)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.imageCenter(0); err == nil {
		t.Error("no error for an answer that came too late")
	}
	asked := time.Now()
	if _, err := l.imageCenter(1); err == nil || time.Since(asked) > 100*time.Millisecond {
		t.Errorf("the next icon was asked for again: %v after %v", err, time.Since(asked))
	}
	l.close()
	answer, _ := lines.ReadString('\n')
	if err := cmd.Wait(); err != nil || strings.TrimSpace(answer) != "answered" {
		t.Errorf("the list got %q, %v", strings.TrimSpace(answer), err)
	}
}
