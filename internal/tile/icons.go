package tile

import (
	"log"

	"nook/internal/icon"
	"nook/internal/win"
)

// wmIcons tells the hidden window that the loader has mini icons ready; the popup uses WmApp + 2 and + 3.
const wmIcons = win.WmApp + 4

// iconKey names a mini icon: the one of a shortcut for cell i of a tile, asked for by its loadIcons call number seq.
type iconKey struct {
	t      *Tile
	seq, i int
	file   string
}

// loadIcons asks for the icons of the first nine shortcuts at the cell size; the old ones stay until the new ones arrive, and cells without a shortcut are emptied right away.
func (t *Tile) loadIcons() {
	cell := grid(t.size)[0]
	size := int(cell.Right - cell.Left)
	t.iconSeq++
	t.iconsLeft = min(len(t.stack.Items), len(t.icons))
	for i := range t.icons {
		if i < t.iconsLeft {
			t.m.icons.Add(iconKey{t: t, seq: t.iconSeq, i: i, file: t.stack.Items[i].File}, t.stack.ItemPath(i), size)
			continue
		}
		t.icons[i].Release()
		t.icons[i] = nil
	}
	t.m.icons.Run()
}

// iconsLoaded makes bitmaps for the mini icons that arrived; a tile is drawn again once it has all of them, and icons of an older loadIcons call or a destroyed tile are dropped.
func (m *Manager) iconsLoaded() {
	for _, r := range m.icons.Take() {
		t := r.Key.t
		if t.target == nil || r.Key.seq != t.iconSeq {
			continue
		}
		t.files[r.Key.i] = r.Key.file
		t.setIcon(r.Key.i, r.Img, r.Err)
		if t.iconsLeft--; t.iconsLeft == 0 {
			win.InvalidateRect(t.hwnd)
		}
	}
}

// setIcon replaces the icon of cell i; an icon that failed leaves its cell empty.
func (t *Tile) setIcon(i int, img *icon.Image, err error) {
	t.icons[i].Release()
	t.icons[i] = nil
	if err == nil {
		t.icons[i], err = t.target.NewBitmap(img.W, img.H, img.Pix)
	}
	if err != nil {
		log.Printf("tile %s icon %d: %v", t.stack.ID, i+1, err)
	}
}
