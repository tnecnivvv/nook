package target

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLibraryPaths(t *testing.T) {
	tests := []struct {
		name, text string
		want       []string
	}{
		{"two libraries", "\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t\"C:\\\\Program Files (x86)\\\\Steam\"\n\t\t\"label\"\t\t\"\"\n\t\t\"apps\"\n\t\t{\n\t\t\t\"228980\"\t\t\"157925367\"\n\t\t}\n\t}\n\t\"1\"\n\t{\n\t\t\"path\"\t\t\"D:\\\\Spiele\\\\new\"\n\t}\n}\n",
			[]string{`C:\Program Files (x86)\Steam`, `D:\Spiele\new`}},
		{"windows line ends", "\t\t\"path\"\t\t\"D:\\\\Steam\"\r\n", []string{`D:\Steam`}},
		{"a label named path", "\t\t\"label\"\t\t\"path\"\n", nil},
		{"cut off in the middle", "\t\t\"path\"\t\t\"D:\\\\Ste", nil},
		{"empty", "", nil},
	}
	for _, tt := range tests {
		if got := libraryPaths(tt.text); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestQuoted(t *testing.T) {
	if got, want := quoted(`"a \"b\"" x "c\\d"`), []string{`a "b"`, `c\d`}; !slices.Equal(got, want) {
		t.Errorf("quoted = %q, want %q", got, want)
	}
}

func TestUninstalled(t *testing.T) {
	a, b, gone := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "gone")
	for _, lib := range []string{a, b} {
		if err := os.Mkdir(filepath.Join(lib, "steamapps"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(b, "steamapps", "appmanifest_10.acf"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		libs  []string
		id    uint32
		judge bool
		want  bool
	}{
		{"in the second library", []string{a, b}, 10, true, false},
		{"in none", []string{a, b}, 20, true, true},
		{"part of another id", []string{a, b}, 1, true, true},
		{"steam not installed", nil, 20, true, false},
		{"a library folder was deleted", []string{a, gone}, 20, true, true},
		{"a library is on a network drive that is not there", []string{a, gone}, 20, false, false},
		{"installed, another library is not there", []string{gone, b}, 10, false, false},
	}
	for _, tt := range tests {
		if got := uninstalled(tt.libs, tt.id, func(string) bool { return tt.judge }); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
