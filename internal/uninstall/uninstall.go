// Package uninstall takes nook off the pc: every stack goes back to the desktop, then nook's data folder is deleted.
package uninstall

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"nook/internal/app"
	"nook/internal/stack"
)

// ErrFilesLeft means that all shortcuts are back and only files in nook's data folder could not be deleted.
var ErrFilesLeft = errors.New("files left in the data folder")

// Run dissolves all stacks and deletes nook's data only if that worked, so a shortcut that could not move back stays in its stack.
func Run() ([]stack.Rename, error) {
	renames, err := stack.DissolveAll()
	if err == nil {
		err = removeData()
	}
	if err != nil && !shortcutsLeft() {
		err = fmt.Errorf("%w: %w", ErrFilesLeft, err)
	}
	return renames, err
}

// shortcutsLeft reports whether a stack still holds shortcuts or cannot be read.
func shortcutsLeft() bool {
	stacks, err := stack.All()
	return err != nil || slices.ContainsFunc(stacks, func(s *stack.Stack) bool { return len(s.Items) > 0 })
}

// Report returns the text that tells the user how Run ended.
func Report(renames []stack.Rename, err error) string {
	var text string
	switch {
	case err == nil:
		text = "Nook was removed. All shortcuts are back on the desktop."
	case errors.Is(err, ErrFilesLeft):
		text = "All shortcuts are back on the desktop, but some files in %LOCALAPPDATA%\\Nook could not be deleted. You can delete that folder yourself."
	default:
		text = "Nook could not be removed completely. Shortcuts that did not move back are still in %LOCALAPPDATA%\\Nook\\stacks."
	}
	if len(renames) > 0 {
		text += "\n\nThese names were taken, so the shortcuts got new ones:"
		for _, r := range renames {
			text += "\n" + r.Old + " is now " + r.New
		}
	}
	if err != nil {
		text += "\n\n" + err.Error()
	}
	return text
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
