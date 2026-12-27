package tile

import (
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"

	"nook/internal/dialog"
	"nook/internal/glassmenu"
	"nook/internal/stack"
	"nook/internal/win"
)

// contextMenu closes the popup and opens the menu of the tile at the mouse.
func (t *Tile) contextMenu() {
	if t.pressed || t.m.cancelQuestion() || t.fetching() {
		return
	}
	p, err := win.GetCursorPos()
	if err != nil {
		log.Printf("tile %s menu: %v", t.stack.ID, err)
		return
	}
	t.m.events.Close()
	t.m.closeMenu()
	t.m.menu = glassmenu.New(t.m.instance, "", glassmenu.Item{Glyph: "\uE8A9", Text: "Dissolve stack", Run: t.askDissolve})
	t.m.menu.Open(p, false)
}

// closeMenu closes an open tile menu, a press on a tile takes no focus from it.
func (m *Manager) closeMenu() {
	if m.menu != nil {
		m.menu.Close()
	}
}

// cancelQuestion cancels an open question and reports whether there was one.
func (m *Manager) cancelQuestion() bool {
	if !m.dialog.IsOpen() {
		return false
	}
	m.dialog.Cancel()
	return true
}

// askDissolve asks before the stack is dissolved, also when it is empty.
func (t *Tile) askDissolve() {
	// files put into or taken out of the folder by hand count too.
	if err := t.stack.Reconcile(); err != nil {
		log.Printf("tile %s reconcile: %v", t.stack.ID, err)
	}
	title, text := dissolveQuestion(t.stack.Name, len(t.stack.Items))
	center := win.Point{X: t.x + t.size/2, Y: t.y + t.size/2}
	t.m.dialog.Ask(center, dialog.Question{Title: title, Text: text, Action: "Dissolve", Run: t.dissolve})
}

// dissolve moves the shortcuts back; the tile stays when one can't be moved.
func (t *Tile) dissolve() {
	backs, err := t.stack.Dissolve()
	if err != nil {
		log.Printf("tile %s dissolve: %v", t.stack.ID, err)
	}
	t.settle(backs, dissolveReport(backs, t.stack.Items, t.stack.Gone()), nil, func() {})
}

// Remove puts shortcut i back; taken runs before explorer is asked.
func (t *Tile) Remove(i int, taken func()) {
	file := t.stack.Items[i].File
	b, err := t.stack.Remove(i)
	if err != nil {
		log.Printf("tile %s remove: %v", t.stack.ID, err)
	}
	if b.Path == "" {
		t.m.notify(file + staysText)
		return
	}
	t.left(file, []stack.Back{b}, nil, taken)
}

// Delete moves shortcut i to the recycle bin; taken runs like in [Tile.Remove].
func (t *Tile) Delete(i int, taken func()) {
	file, n := t.stack.Items[i].File, len(t.stack.Items)
	if err := t.stack.Delete(i); err != nil {
		log.Printf("tile %s delete: %v", t.stack.ID, err)
	}
	// an error can also mean that only saving failed.
	if len(t.stack.Items) == n {
		t.m.notify(file + " could not be deleted and stays in the stack.")
		return
	}
	t.left(file, nil, nil, taken)
}

// left dissolves the stack once less than two shortcuts are left.
// to is where the shortcut was dropped, or nil when it goes next to the tile.
func (t *Tile) left(file string, backs []stack.Back, to *win.Point, taken func()) {
	delete(t.states, file)
	if len(t.stack.Items) > 1 {
		t.settle(backs, strings.Join(renamed(backs), "\n"), to, taken)
		return
	}
	last, err := t.stack.Dissolve()
	if err != nil {
		log.Printf("tile %s dissolve: %v", t.stack.ID, err)
	}
	// the last shortcut goes first, so it gets the cell of the tile.
	backs = append(last, backs...)
	t.settle(backs, dissolveReport(backs, t.stack.Items, t.stack.Gone()), to, taken)
}

// settle updates or removes the tile, places the icons and shows the report.
func (t *Tile) settle(backs []stack.Back, report string, to *win.Point, taken func()) {
	m := t.m
	if t.stack.Gone() {
		// removed before PutBack, so the first shortcut gets the cell of the tile.
		m.tiles = slices.DeleteFunc(m.tiles, func(o *Tile) bool { return o == t })
		t.destroy()
		m.events.Dissolved(t.stack)
	} else {
		t.Refresh()
	}
	// com handles messages while it waits, so the popup has to match before.
	taken()
	m.PutBack(t, backs, to)
	if report != "" {
		m.notify(report)
	}
}

// staysText follows the name of a shortcut that could not be moved.
const staysText = " could not be moved and stays in the stack."

// dissolveQuestion returns title and text for a stack with n shortcuts.
func dissolveQuestion(name string, n int) (title, text string) {
	title, text = "Dissolve this stack?", "The shortcuts go back to the desktop."
	if name != "" {
		title = fmt.Sprintf("Dissolve \"%s\"?", name)
	}
	if n == 0 {
		text = "The stack is empty."
	}
	return title, text
}

// dissolveReport names shortcuts that stayed or were renamed, empty for none.
func dissolveReport(backs []stack.Back, left []stack.Item, gone bool) string {
	var lines []string
	switch {
	case len(left) == 1:
		lines = append(lines, left[0].File+staysText)
	case len(left) > 1:
		lines = append(lines, fmt.Sprintf("%d shortcuts could not be moved and stay in the stack.", len(left)))
	case !gone:
		lines = append(lines, "The empty stack could not be removed.")
	}
	return strings.Join(append(lines, renamed(backs)...), "\n")
}

// renamed returns a line for every shortcut that went back under a new name.
func renamed(backs []stack.Back) []string {
	var lines []string
	for _, b := range backs {
		if name := filepath.Base(b.Path); name != b.File {
			lines = append(lines, renameLine(b.File, name))
		}
	}
	return lines
}

func renameLine(from, to string) string { return from + " is now " + to + "." }
