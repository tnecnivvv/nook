package uninstall

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nook/internal/app"
	"nook/internal/stack"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		files []string // below the data folder of nook
		keeps string   // a file that has to survive with its folder
	}{
		{name: "nothing there"},
		{name: "only the log", files: []string{"debug.log"}},
		{name: "everything nook writes", files: []string{"debug.log", "settings.json", "settings.json.tmp", `broken\0000000a-20261214-120000.json`, `stacks\0000000a\stack.json`, `stacks\0000000a\items\Raft.url`}},
		{name: "unknown file", files: []string{"debug.log", "notes.txt", `stacks\0000000a\stack.json`, `stacks\0000000a\items\Raft.url`}, keeps: "notes.txt"},
		{name: "unknown file in a stack", files: []string{`stacks\0000000a\stack.json`, `stacks\0000000a\items\Raft.url`, `stacks\0000000a\items\notes.txt`}, keeps: `stacks\0000000a\items\notes.txt`},
		{name: "unknown file in broken", files: []string{`broken\notes.txt`}, keeps: `broken\notes.txt`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LOCALAPPDATA", t.TempDir())
			origin := t.TempDir()
			dir, err := app.DataDir()
			if err != nil {
				t.Fatal(err)
			}
			shortcut := false
			for _, f := range tt.files {
				path := filepath.Join(dir, f)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				text := "x"
				if filepath.Base(f) == "stack.json" {
					text = `{"version":2,"items":[{"file":"Raft.url","origin":"` + strings.ReplaceAll(origin, `\`, `\\`) + `"}]}`
				}
				shortcut = shortcut || filepath.Base(f) == "Raft.url"
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, err = Run()
			if (err != nil) != (tt.keeps != "") || err != nil && !errors.Is(err, ErrFilesLeft) {
				t.Errorf("error = %v", err)
			}
			if _, err := os.Stat(filepath.Join(origin, "Raft.url")); shortcut && err != nil {
				t.Errorf("the shortcut did not come back: %v", err)
			}
			if tt.keeps != "" {
				if _, err := os.Stat(filepath.Join(dir, tt.keeps)); err != nil {
					t.Errorf("%s is gone: %v", tt.keeps, err)
				}
				return
			}
			if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the data folder is still there: %v", err)
			}
		})
	}
}

func TestRunWithShortcutLeft(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir, err := app.DataDir()
	if err != nil {
		t.Fatal(err)
	}
	items := filepath.Join(dir, "stacks", "0000000a", "items")
	if err := os.MkdirAll(items, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{filepath.Join(items, "Raft.url"): "x", filepath.Join(items, "..", "stack.json"): `{"version":99}`} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err = Run()
	if _, ok := errors.AsType[*LeftError](err); !ok || errors.Is(err, ErrFilesLeft) {
		t.Errorf("error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(items, "Raft.url")); err != nil {
		t.Errorf("the shortcut is gone: %v", err)
	}
}

func TestReport(t *testing.T) {
	renames := []stack.Rename{{Old: "Raft.url", New: "Raft (2).url"}}
	tests := []struct {
		name    string
		renames []stack.Rename
		err     error
		want    string
	}{
		{"all done", nil, nil, "Nook was removed. All shortcuts are back on the desktop."},
		{"new name", renames, nil, "Nook was removed. All shortcuts are back on the desktop.\n\nThese names were taken, so the shortcuts got new ones:\nRaft.url is now Raft (2).url"},
		{"files left", nil, fmt.Errorf("%w: denied", ErrFilesLeft), "All shortcuts are back on the desktop, but some files in %LOCALAPPDATA%\\Nook could not be deleted. You can delete that folder yourself."},
		{"shortcut left", nil, &LeftError{Names: []string{"Raft.url", "Steam.lnk"}, Err: errors.New("denied")}, "Nook could not be removed completely. Shortcuts that did not move back are still in %LOCALAPPDATA%\\Nook\\stacks.\n\nThese shortcuts are still there. A program may be using them:\nRaft.url\nSteam.lnk"},
		{"stack not readable", nil, &LeftError{Err: errors.New("denied")}, "Nook could not be removed completely. Shortcuts that did not move back are still in %LOCALAPPDATA%\\Nook\\stacks."},
		{"autostart left", nil, ErrAutostart, "Nook was removed. All shortcuts are back on the desktop.\n\nWindows may still try to start Nook when you sign in. You can turn that off in Task Manager."},
		{"shortcut and autostart left", nil, errors.Join(&LeftError{Err: errors.New("denied")}, ErrAutostart), "Nook could not be removed completely. Shortcuts that did not move back are still in %LOCALAPPDATA%\\Nook\\stacks.\n\nWindows may still try to start Nook when you sign in. You can turn that off in Task Manager."},
	}
	for _, tt := range tests {
		if got := Report(tt.renames, tt.err); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
