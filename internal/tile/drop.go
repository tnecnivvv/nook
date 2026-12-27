package tile

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"nook/internal/stack"
	"nook/internal/win"
)

// wmDropped tells a tile window to move the dropped shortcuts.
const wmDropped = win.WmApp + 7

// DragEnter takes files when all of them can go into the stack.
func (t *Tile) DragEnter(files []string) bool {
	if !t.takes(files) {
		return false
	}
	t.setOver(true)
	return true
}

// takes reports whether the dragged files can go into the stack.
// A tile with an open popup takes none, the popup would show old entries.
// While windows asks for admin rights no tile takes any.
func (t *Tile) takes(files []string) bool {
	m := t.m
	if t == m.lifted || m.fetch != nil {
		return false
	}
	// a shortcut out of a popup can go into every stack but its own.
	if m.out != nil {
		return m.out.from != t
	}
	return stack.Accepts(files)
}

// DragLeave gives the tile its normal look again.
func (t *Tile) DragLeave() { t.setOver(false) }

// Dropped keeps the files for a message, explorer waits for the return.
func (t *Tile) Dropped(files []string) {
	t.setOver(false)
	t.dropped = append(t.dropped, files...)
	if err := win.PostMessage(t.hwnd, wmDropped, 0, 0); err != nil {
		log.Printf("tile %s drop: %v", t.stack.ID, err)
		t.dropped = nil
	}
}

// addDropped moves the dropped shortcuts to the end of the stack.
func (t *Tile) addDropped() {
	files := t.dropped
	t.dropped = nil
	if len(files) == 0 {
		return
	}
	t.m.fetchFor(t, t.stack, files, func(got stack.Fetched) { t.add(files, got) })
}

// add moves shortcuts to the end of the stack, got has those of the public desktop.
func (t *Tile) add(files []string, got stack.Fetched) {
	added, failed, err := t.stack.AddAll(files, got)
	if err != nil {
		log.Printf("tile %s add: %v", t.stack.ID, err)
	}
	for _, a := range added {
		win.NotifyDeleted(a.Path)
	}
	if len(added) > 0 {
		t.Refresh()
		t.Check()
	}
	if report := addReport(added, failed); report != "" {
		t.m.notify(report)
	}
	if len(added) > 0 {
		t.m.events.Filled()
	}
}

// addReport names shortcuts that stayed or were renamed, empty for none.
func addReport(added []stack.Added, failed []string) string {
	var lines []string
	switch len(failed) {
	case 0:
	case 1:
		lines = append(lines, filepath.Base(failed[0])+" could not be moved and stays on the desktop.")
	default:
		lines = append(lines, fmt.Sprintf("%d shortcuts could not be moved and stay on the desktop.", len(failed)))
	}
	for _, a := range added {
		if old := filepath.Base(a.Path); old != a.File {
			lines = append(lines, renameLine(old, a.File))
		}
	}
	return strings.Join(lines, "\n")
}
