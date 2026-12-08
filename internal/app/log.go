package app

import (
	"log"
	"os"
	"path/filepath"
)

// maxLogSize is the size above which the log starts empty again.
const maxLogSize = 1 << 20

// OpenLog sends the standard logger to %LOCALAPPDATA%\Nook\debug.log.
func OpenLog() (*os.File, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "Nook")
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
	log.SetOutput(f)
	log.SetFlags(log.Ldate | log.Ltime)
	return f, nil
}
