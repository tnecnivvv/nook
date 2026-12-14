package stack

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// FuzzLoad feeds any bytes as stack.json: every shortcut in the folder has to be listed once and nothing else.
func FuzzLoad(f *testing.F) {
	for _, s := range []string{"", "null", "[]", `{"version":99}`, `{"version":2,"name":"Games","items":[{"file":"Raft.url","origin":"C:\\b"}]}`, `{"items":[{"file":"..\\stack.json"},{"file":""}]}`} {
		f.Add([]byte(s))
	}
	files := []string{"Raft.url", "Steam.lnk"}
	path := filepath.Join(f.TempDir(), jsonName)
	f.Fuzz(func(t *testing.T, data []byte) {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		got, _ := readFile(path)
		items, _ := reconcile(got.Items, files, `C:\desk`)
		var names []string
		for _, it := range items {
			names = append(names, it.File)
		}
		slices.Sort(names)
		if len(names) != len(files) {
			t.Fatalf("entries %q for the files %q", names, files)
		}
		for _, n := range names {
			if filepath.Base(n) != n {
				t.Fatalf("entry %q leaves the folder", n)
			}
		}
	})
}

func FuzzFreeName(f *testing.F) {
	f.Add("Raft.url", uint8(3))
	f.Add(".lnk", uint8(1))
	f.Add("no ending", uint8(0))
	f.Add(strings.Repeat("🎮", 125)+".lnk", uint8(120))
	f.Fuzz(func(t *testing.T, name string, taken uint8) {
		asked := 0
		got := freeName(name, func(string) bool { asked++; return asked <= int(taken) })
		if filepath.Ext(name) != filepath.Ext(got) && filepath.Ext(name) != "" {
			t.Errorf("%q became %q", name, got)
		}
		if utf16Len(name) <= maxName && utf16Len(filepath.Ext(name)) < 10 && utf16Len(got) > maxName {
			t.Errorf("%q has %d characters", got, utf16Len(got))
		}
		if (got == name) != (taken == 0) {
			t.Errorf("%q became %q with %d taken", name, got, taken)
		}
	})
}
