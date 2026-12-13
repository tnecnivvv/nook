package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

// maxLogSize is the size above which the log starts empty again.
const maxLogSize = 1 << 20

// OpenLog sends the standard logger to %LOCALAPPDATA%\Nook\debug.log.
func OpenLog() (*os.File, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "debug.log")
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if info, err := os.Stat(path); err == nil && info.Size() > maxLogSize {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return nil, err
	}
	// on a windows that isn't english, log's own timestamps search the registry for the time zone, about 40 ms at every start.
	log.SetFlags(0)
	log.SetOutput(stamped{f})
	return f, nil
}

// stamped writes every log line with the local date and time in front.
type stamped struct{ f *os.File }

func (s stamped) Write(line []byte) (int, error) {
	if _, err := s.f.Write(stampLine(win.LocalTime(), line)); err != nil {
		return 0, err
	}
	return len(line), nil
}

func stampLine(t windows.Systemtime, line []byte) []byte {
	return fmt.Appendf(nil, "%04d/%02d/%02d %02d:%02d:%02d %s", t.Year, t.Month, t.Day, t.Hour, t.Minute, t.Second, line)
}
