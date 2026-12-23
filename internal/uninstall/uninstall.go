// Package uninstall takes nook off the pc: every stack goes back to the desktop, then nook's data folder is deleted.
package uninstall

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"nook/internal/app"
	"nook/internal/settings"
	"nook/internal/stack"
)

// ErrFilesLeft means that all shortcuts are back and only files in nook's data folder could not be deleted.
var ErrFilesLeft = errors.New("files left in the data folder")

// ErrAutostart means that windows still starts nook at sign in.
var ErrAutostart = errors.New("autostart entry left")

// LeftError means that shortcuts could not go back and are still in a stack.
type LeftError struct {
	Names []string // empty when a stack can't be read
	Err   error
}

func (e *LeftError) Error() string { return fmt.Sprintf("%d shortcuts left: %v", len(e.Names), e.Err) }

func (e *LeftError) Unwrap() error { return e.Err }

// Run dissolves all stacks and deletes nook's data only if that worked, so a shortcut that could not move back stays in its stack.
func Run() ([]stack.Rename, error) {
	renames, err := stack.DissolveAll()
	if err == nil {
		err = removeData()
	}
	if err == nil {
		return renames, nil
	}
	left, unread := shortcutsLeft()
	if len(left) > 0 || unread != nil {
		return renames, &LeftError{Names: left, Err: err}
	}
	return renames, fmt.Errorf("%w: %w", ErrFilesLeft, err)
}

// shortcutsLeft returns the shortcuts still in a stack, with an error when a stack can't be read.
func shortcutsLeft() ([]string, error) {
	stacks, err := stack.All()
	var names []string
	for _, s := range stacks {
		for _, it := range s.Items {
			names = append(names, it.File)
		}
	}
	return names, err
}

// Report returns the text that tells the user how Run ended.
func Report(renames []stack.Rename, err error) string {
	var text string
	left, isLeft := errors.AsType[*LeftError](err)
	switch {
	case isLeft:
		text = "Nook could not be removed completely. Shortcuts that did not move back are still in %LOCALAPPDATA%\\Nook\\stacks."
	case errors.Is(err, ErrFilesLeft):
		text = "All shortcuts are back on the desktop, but some files in %LOCALAPPDATA%\\Nook could not be deleted. You can delete that folder yourself."
	default:
		text = "Nook was removed. All shortcuts are back on the desktop."
	}
	if isLeft && len(left.Names) > 0 {
		text += "\n\nThese shortcuts are still there. A program may be using them:\n" + strings.Join(left.Names, "\n")
	}
	if errors.Is(err, ErrAutostart) {
		text += "\n\nWindows may still try to start Nook when you sign in. You can turn that off in Task Manager."
	}
	if len(renames) > 0 {
		text += "\n\nThese names were taken, so the shortcuts got new ones:"
		for _, r := range renames {
			text += "\n" + r.Old + " is now " + r.New
		}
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
	set, err := settings.Path()
	if err != nil {
		return err
	}
	files = append(files, set, set+app.TmpExt, filepath.Join(dir, "debug.log"))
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
