// Package autostart lets windows start nook at sign in.
package autostart

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// valueName is the name of nook's entry in both keys.
const valueName = "Nook"

// keys are the two places below HKCU that decide about the start.
type keys struct {
	run      string // the command per program
	approved string // whether the task manager turned it off
}

var system = keys{
	run:      `Software\Microsoft\Windows\CurrentVersion\Run`,
	approved: `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`,
}

// On reports whether windows starts nook, false when the task manager turned it off.
func On() bool { return system.on() }

// Exists reports whether nook has an entry, also one that is turned off.
func Exists() bool {
	_, ok := system.target()
	return ok
}

// Enable adds an entry for this nook.exe, or replaces the old one.
func Enable() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return system.enable(exe)
}

// Disable removes the entry, also when there is none.
func Disable() error { return system.disable() }

// Repair points the entry to this nook.exe when its file is gone.
// Note: an entry for another nook.exe that still exists stays.
func Repair() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return system.repair(exe)
}

func (k keys) on() bool {
	_, ok := k.target()
	return ok && !k.turnedOff()
}

// target returns the program of the entry and whether there is an entry.
func (k keys) target() (string, bool) {
	key, err := registry.OpenKey(registry.CURRENT_USER, k.run, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer func() { _ = key.Close() }()
	cmd, _, err := key.GetStringValue(valueName)
	if err != nil {
		return "", false
	}
	return program(cmd), true
}

// program returns the path in a command, which has quotes around it or no arguments.
func program(cmd string) string {
	if rest, ok := strings.CutPrefix(cmd, `"`); ok {
		path, _, _ := strings.Cut(rest, `"`)
		return path
	}
	return cmd
}

// turnedOff reports whether the task manager turned the entry off.
// Note: the format is not documented, anything unreadable counts as on.
func (k keys) turnedOff() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, k.approved, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer func() { _ = key.Close() }()
	data, _, err := key.GetBinaryValue(valueName)
	// an odd first byte means off, 2 and 6 mean on.
	return err == nil && len(data) > 0 && data[0]&1 == 1
}

func (k keys) enable(exe string) error {
	if err := k.write(exe); err != nil {
		return err
	}
	return remove(k.approved)
}

func (k keys) write(exe string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, k.run, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer func() { _ = key.Close() }()
	return key.SetStringValue(valueName, `"`+exe+`"`)
}

func (k keys) disable() error {
	return errors.Join(remove(k.run), remove(k.approved))
}

func (k keys) repair(exe string) error {
	old, ok := k.target()
	if !ok {
		return nil
	}
	if _, err := os.Stat(old); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return k.write(exe)
}

// remove deletes nook's value in a key, a missing one is fine.
func remove(path string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err == nil {
		defer func() { _ = key.Close() }()
		err = key.DeleteValue(valueName)
	}
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}
