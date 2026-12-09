// Package uninstall takes nook off the pc: every stack goes back to the desktop, then nook's data folder is deleted.
package uninstall

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"nook/internal/app"
	"nook/internal/stack"
)

// Run dissolves all stacks and deletes nook's data only if that worked, so a shortcut that could not move back stays in its stack.
func Run() ([]stack.Rename, error) {
	renames, err := stack.DissolveAll()
	if err != nil {
		return renames, err
	}
	return renames, removeData()
}

// removeData deletes the files nook writes and then the empty folders; an unknown file keeps its folder.
func removeData() error {
	dir, err := app.DataDir()
	if err != nil {
		return err
	}
	broken, err := stack.BrokenDir()
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(broken, "*.json"))
	if err != nil {
		return err
	}
	files = append(files, filepath.Join(dir, "debug.log"))
	for _, f := range files {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, d := range []string{broken, dir} {
		if err := os.Remove(d); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
