package app

import (
	"os"
	"path/filepath"
)

// DataDir returns %LOCALAPPDATA%\Nook without creating it.
func DataDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Nook"), nil
}
