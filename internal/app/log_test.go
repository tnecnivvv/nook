package app

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestStampLine(t *testing.T) {
	tests := []struct {
		name string
		at   windows.Systemtime
		want string
	}{
		{"short numbers get zeros", windows.Systemtime{Year: 2026, Month: 1, Day: 2, Hour: 3, Minute: 4, Second: 5}, "2026/01/02 03:04:05 tray add: failed\n"},
		{"midnight", windows.Systemtime{Year: 2026, Month: 12, Day: 31}, "2026/12/31 00:00:00 tray add: failed\n"},
		{"two digits", windows.Systemtime{Year: 2026, Month: 12, Day: 13, Hour: 23, Minute: 59, Second: 58, Milliseconds: 999}, "2026/12/13 23:59:58 tray add: failed\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(stampLine(tt.at, []byte("tray add: failed\n"))); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
