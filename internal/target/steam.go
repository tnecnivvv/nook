package target

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// steamLibraries returns the folders steam installs games into, or none when steam is not installed or its list cannot be read.
func steamLibraries() []string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Valve\Steam`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer func() { _ = k.Close() }()
	steam, _, err := k.GetStringValue("SteamPath")
	if err != nil || steam == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf"))
	if err != nil {
		return nil
	}
	return libraryPaths(string(data))
}

// libraryPaths returns the folders listed in the text of libraryfolders.vdf, where every library has a line with "path" and its folder.
func libraryPaths(text string) []string {
	var libs []string
	for line := range strings.Lines(text) {
		if q := quoted(line); len(q) == 2 && strings.EqualFold(q[0], "path") && q[1] != "" {
			libs = append(libs, q[1])
		}
	}
	return libs
}

// quoted returns the strings in double quotes on a line, where a backslash keeps the character after it.
func quoted(line string) []string {
	var out []string
	var b strings.Builder
	in, escaped := false, false
	for _, r := range line {
		switch {
		case !in:
			in = r == '"'
		case escaped:
			b.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			out = append(out, b.String())
			b.Reset()
			in = false
		default:
			b.WriteRune(r)
		}
	}
	return out
}

// uninstalled reports whether none of the libraries has the manifest steam keeps for an installed game; it is false without libraries, and when a library cannot be read because its drive is not there.
func uninstalled(libs []string, id uint32, fixed func(path string) bool) bool {
	for _, lib := range libs {
		apps := filepath.Join(lib, "steamapps")
		if _, err := os.Stat(filepath.Join(apps, fmt.Sprintf("appmanifest_%d.acf", id))); !errors.Is(err, fs.ErrNotExist) {
			return false
		}
		if _, err := os.Stat(apps); err != nil && !fixed(lib) {
			return false
		}
	}
	return len(libs) > 0
}
