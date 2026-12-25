package app

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// crashEnv tells the test program to crash in the given way instead of running the tests.
const crashEnv = "NOOK_TEST_CRASH"

// goStackBug replaces the reason of a crash on some cpus, golang/go#81238.
const goStackBug = "exception dispatched below goroutine stack bottom"

func TestMain(m *testing.M) {
	if how := os.Getenv(crashEnv); how != "" {
		crash(how)
	}
	os.Exit(m.Run())
}

func crash(how string) {
	if err := OpenLog(); err != nil {
		os.Exit(3)
	}
	log.Print("before the crash")
	switch how {
	case "panic":
		panic("out of tiles")
	case "goroutine":
		go func() { panic("out of icons") }()
		select {}
	case "nil":
		var s *stamped
		_, _ = s.f.Write(nil)
	case "dll":
		// the write to address 8 happens inside ntdll, like a wrong pointer handed to windows.
		_, _, _ = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlFillMemory").Call(8, 8, 0)
	}
	os.Exit(0)
}

func TestCrashGoesToLog(t *testing.T) {
	tests := []struct{ how, want string }{
		{"panic", "panic: out of tiles"},
		{"goroutine", "panic: out of icons"},
		{"nil", "nil pointer dereference"},
		{"dll", "Exception 0xc0000005"},
	}
	for _, tt := range tests {
		t.Run(tt.how, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(os.Args[0])
			cmd.Env = append(os.Environ(), crashEnv+"="+tt.how, "LOCALAPPDATA="+dir)
			if err := cmd.Run(); err == nil {
				t.Error("the program did not crash")
			}
			data, err := os.ReadFile(filepath.Join(dir, "Nook", "debug.log"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), goStackBug) {
				t.Skip("go bug 81238 hides the reason of the crash")
			}
			for _, want := range []string{"before the crash", tt.want, "crash_test.go:"} {
				if !strings.Contains(string(data), want) {
					t.Errorf("%q is not in the log:\n%s", want, data)
				}
			}
		})
	}
}
