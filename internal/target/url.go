package target

import (
	"strconv"
	"strings"
)

// urlOf returns the address in the text of a .url file, or an empty string when it has none.
func urlOf(text string) string {
	in := false
	for line := range strings.Lines(strings.TrimPrefix(text, "\ufeff")) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			in = strings.EqualFold(line, "[InternetShortcut]")
			continue
		}
		if key, value, ok := strings.Cut(line, "="); in && ok && strings.EqualFold(strings.TrimSpace(key), "URL") {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// steamID returns the id of the steam game an address starts; games from elsewhere that were added to steam have longer ids, no manifest and give false.
func steamID(url string) (uint32, bool) {
	const prefix = "steam://rungameid/"
	if len(url) < len(prefix) || !strings.EqualFold(url[:len(prefix)], prefix) {
		return 0, false
	}
	digits, _, _ := strings.Cut(url[len(prefix):], "/")
	id, err := strconv.ParseUint(digits, 10, 32)
	return uint32(id), err == nil && id != 0
}
