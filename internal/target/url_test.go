package target

import "testing"

func TestURLOf(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{"steam shortcut", "[{000214A0-0000-0000-C000-000000000046}]\r\nProp3=19,0\r\n[InternetShortcut]\r\nIDList=\r\nURL=steam://rungameid/361420\r\nIconIndex=0\r\n", "steam://rungameid/361420"},
		{"other case and spaces", "[internetshortcut]\n url = https://example.com/?a=b \n", "https://example.com/?a=b"},
		{"bom in front", "\ufeff[InternetShortcut]\nURL=https://example.com", "https://example.com"},
		{"base url is another key", "[DEFAULT]\nBASEURL=https://example.com\n[InternetShortcut]\nURL=https://example.com/page", "https://example.com/page"},
		{"url in another section", "[Other]\nURL=https://example.com\n", ""},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		if got := urlOf(tt.text); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestSteamID(t *testing.T) {
	tests := []struct {
		url string
		id  uint32
		ok  bool
	}{
		{"steam://rungameid/361420", 361420, true},
		{"Steam://RunGameID/361420/", 361420, true},
		{"steam://rungameid/4294967295", 4294967295, true},
		{"steam://rungameid/4294967296", 0, false},
		{"steam://rungameid/13835058055282163712", 0, false},
		{"steam://rungameid/0", 0, false},
		{"steam://rungameid/", 0, false},
		{"steam://rungameid/12x", 0, false},
		{"steam://open/games", 0, false},
		{"https://example.com", 0, false},
		{"", 0, false},
	}
	for _, tt := range tests {
		id, ok := steamID(tt.url)
		if ok != tt.ok || ok && id != tt.id {
			t.Errorf("steamID(%q) = %d, %v, want %d, %v", tt.url, id, ok, tt.id, tt.ok)
		}
	}
}
