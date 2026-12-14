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
	if t.pressed || t.m.cancelQuestion() {
		return
	}
	p, err := win.GetCursorPos()
	if err != nil {
		log.Printf("tile %s menu: %v", t.stack.ID, err)
		return
	}
	t.m.closePopup()
	t.m.closeMenu()
	t.m.menu = glassmenu.New(t.m.instance, "", glassmenu.Item{Glyph: "\uE8A9", Text: "Dissolve stack", Run: t.askDissolve})
	t.m.menu.Open(p, false)
}

// closeMenu closes the menu of a tile if one is open, because a press on a tile takes no focus from it.
func (m *Manager) closeMenu() {
	if m.menu != nil {
		m.menu.Close()
	}
}

// cancelQuestion cancels an open question and reports whether there was one, so a click on a tile counts as a click beside the dialog.
func (m *Manager) cancelQuestion() bool {
	if !m.dialog.IsOpen() {
		return false
	}
	m.dialog.Cancel()
	return true
}

// askDissolve asks before the stack is dissolved, also when it is empty.
func (t *Tile) askDissolve() {
	// files that were put into or taken out of the stack's folder by hand count too.
	if err := t.stack.Reconcile(); err != nil {
		log.Printf("tile %s reconcile: %v", t.stack.ID, err)
	}
	title, text := dissolveQuestion(t.stack.Name, len(t.stack.Items))
	center := win.Point{X: t.x + t.size/2, Y: t.y + t.size/2}
	t.m.dialog.Ask(center, dialog.Question{Title: title, Text: text, Action: "Dissolve", Run: t.dissolve})
}

// dissolve moves the shortcuts back and removes the tile; with a shortcut that can't be moved the tile stays.
func (t *Tile) dissolve() {
	backs, err := t.stack.Dissolve()
	if err != nil {
		log.Printf("tile %s dissolve: %v", t.stack.ID, err)
	}
	t.settle(backs, dissolveReport(backs, t.stack.Items, t.stack.Gone()), func() {})
}

// Remove puts shortcut i back where it came from and dissolves the stack once less than two are left; taken runs when the shortcut left the stack, before nook asks explorer for anything.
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
	t.left(file, []stack.Back{b}, taken)
}

// Delete moves shortcut i to the recycle bin and dissolves the stack once less than two are left; taken runs when the shortcut left the stack, before nook asks explorer for anything.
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
	t.left(file, nil, taken)
}

// left finishes after shortcut file left the stack, with backs when it went back where it came from: less than two that are left dissolve the stack.
func (t *Tile) left(file string, backs []stack.Back, taken func()) {
	delete(t.states, file)
	if len(t.stack.Items) > 1 {
		t.settle(backs, strings.Join(renamed(backs), "\n"), taken)
		return
	}
	last, err := t.stack.Dissolve()
	if err != nil {
		log.Printf("tile %s dissolve: %v", t.stack.ID, err)
	}
	// the last shortcut goes first, so it gets the cell of the tile.
	backs = append(last, backs...)
	t.settle(backs, dissolveReport(backs, t.stack.Items, t.stack.Gone()), taken)
}

// settle brings the tile up to date after shortcuts went back: it is removed with its stack or gets new mini icons, then taken runs, the icons move next to it and report is shown unless it is empty.
func (t *Tile) settle(backs []stack.Back, report string, taken func()) {
	m := t.m
	if t.stack.Gone() {
		// removed before PutBack, so the first shortcut gets the cell of the tile.
		m.tiles = slices.DeleteFunc(m.tiles, func(o *Tile) bool { return o == t })
		t.destroy()
		m.dissolved(t.stack)
	} else {
		t.Refresh()
	}
	// com handles messages while it waits for explorer, so the popup has to match the stack before.
	taken()
	m.PutBack(t, backs)
	if report != "" {
		m.notify(report)
	}
}

// staysText follows the name of a shortcut that could not be moved.
const staysText = " could not be moved and stays in the stack."

// dissolveQuestion returns the title and the text of the question for a stack with n shortcuts.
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

// dissolveReport names the shortcuts that stayed in the stack or went back under a new name; it is empty when all went as asked.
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
			lines = append(lines, b.File+" is now "+name+".")
		}
	}
	return lines
}
