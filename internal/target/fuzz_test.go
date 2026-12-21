package target

import (
	"strings"
	"testing"
)

func FuzzURLOf(f *testing.F) {
	f.Add("[InternetShortcut]\r\nURL=steam://rungameid/648800\r\n")
	f.Add("\ufeff[internetshortcut]\nurl = https://example.com")
	f.Add("[")
	f.Fuzz(func(t *testing.T, text string) {
		url := urlOf(text)
		if !strings.Contains(text, url) || strings.TrimSpace(url) != url {
			t.Errorf("got %q out of %q", url, text)
		}
		if id, ok := steamID(url); ok && id == 0 {
			t.Errorf("game 0 in %q", url)
		}
	})
}

func FuzzLibraryPaths(f *testing.F) {
	f.Add("\"libraryfolders\"\n{\n\"0\"\n{\n\"path\"\t\t\"C:\\\\Steam\"\n}\n}")
	f.Add("\"path\" \"")
	f.Fuzz(func(t *testing.T, text string) {
		for _, lib := range libraryPaths(text) {
			if lib == "" {
				t.Errorf("empty folder out of %q", text)
			}
		}
	})
}
