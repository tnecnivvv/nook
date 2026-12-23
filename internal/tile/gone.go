package tile

import (
	"strings"
	"time"

	"nook/internal/win"
)

// goneWait is how long explorer may show the icon of a moved shortcut.
const goneWait = 5 * time.Second

// gone holds moved shortcuts by lowercase path and when the wait for each ends.
type gone map[string]time.Time

// hide returns lay without the icons of moved shortcuts.
// It forgets those explorer no longer shows and those whose wait is over.
func (g gone) hide(lay layout, now time.Time) layout {
	if len(g) == 0 || lay.names == nil {
		return lay
	}
	var icons []win.Point
	var names []string
	shown := map[string]bool{}
	for i, name := range lay.names {
		if key := strings.ToLower(name); now.Before(g[key]) {
			shown[key] = true
			continue
		}
		icons, names = append(icons, lay.icons[i]), append(names, name)
	}
	for key := range g {
		if !shown[key] {
			delete(g, key)
		}
	}
	lay.icons, lay.names = icons, names
	return lay
}
