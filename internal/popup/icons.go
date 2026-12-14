package popup

import (
	"log"
	"maps"

	"nook/internal/icon"
	"nook/internal/stack"
	"nook/internal/win"
)

// wmIcons tells the hidden window that the loader has icons ready; the tray uses WmApp + 1.
const wmIcons = win.WmApp + 2

// iconKey names a popup icon: a shortcut of a stack at a size in pixels.
type iconKey struct {
	stack, file string
	size        int
}

// iconCache keeps the popup icons of all stacks and loads missing ones in the background.
type iconCache struct {
	images map[iconKey]*icon.Image
	asked  map[iconKey]bool // loading or waiting to load
	loader *icon.Loader[iconKey]
}

func newIconCache(host uintptr) *iconCache {
	return &iconCache{images: map[iconKey]*icon.Image{}, asked: map[iconKey]bool{}, loader: icon.NewLoader[iconKey](host, wmIcons)}
}

// want asks for every icon of a stack at size that is neither kept nor asked for yet.
func (c *iconCache) want(s *stack.Stack, size int) {
	for i, it := range s.Items {
		k := iconKey{stack: s.ID, file: it.File, size: size}
		if c.images[k] != nil || c.asked[k] {
			continue
		}
		c.asked[k] = true
		c.loader.Add(k, s.ItemPath(i), size)
	}
	c.loader.Run()
}

// get returns a kept icon or nil.
func (c *iconCache) get(k iconKey) *icon.Image {
	return c.images[k]
}

// prune drops the icons of a stack whose shortcuts are no longer in it or that have another size, also ones that still load.
func (c *iconCache) prune(s *stack.Stack, size int) {
	files := map[string]bool{}
	for _, it := range s.Items {
		files[it.File] = true
	}
	c.drop(func(k iconKey) bool { return k.stack == s.ID && (!files[k.file] || k.size != size) })
}

// forget drops all icons of a stack, also ones that still load.
func (c *iconCache) forget(id string) {
	c.drop(func(k iconKey) bool { return k.stack == id })
}

func (c *iconCache) drop(old func(k iconKey) bool) {
	maps.DeleteFunc(c.images, func(k iconKey, _ *icon.Image) bool { return old(k) })
	maps.DeleteFunc(c.asked, func(k iconKey, _ bool) bool { return old(k) })
}

// take keeps every icon that arrived and returns them; ones dropped while they loaded are left out.
func (c *iconCache) take() []icon.Result[iconKey] {
	var got []icon.Result[iconKey]
	for _, r := range c.loader.Take() {
		if !c.asked[r.Key] {
			continue
		}
		delete(c.asked, r.Key)
		if r.Err != nil {
			log.Printf("popup icon %s: %v", r.Key.file, r.Err)
			continue
		}
		c.images[r.Key] = r.Img
		got = append(got, r)
	}
	return got
}

// iconsLoaded makes bitmaps for the icons of the open stack that just arrived.
func (p *Popup) iconsLoaded() {
	for _, r := range p.icons.take() {
		if p.gfx == nil || r.Key.stack != p.a.Stack().ID || r.Key.size != p.iconSize {
			continue
		}
		for i, it := range p.a.Stack().Items {
			if it.File == r.Key.file {
				p.makeBitmap(i)
			}
		}
		win.InvalidateRect(p.panel)
	}
}

// makeBitmap makes the bitmap of entry i from its kept icon, if there is one.
func (p *Popup) makeBitmap(i int) {
	s := p.a.Stack()
	img := p.icons.get(iconKey{stack: s.ID, file: s.Items[i].File, size: p.iconSize})
	if img == nil || p.gfx.icons[i] != nil {
		return
	}
	b, err := p.gfx.panel.NewBitmap(img.W, img.H, img.Pix)
	if err != nil {
		log.Printf("popup icon %s: %v", s.Items[i].File, err)
		return
	}
	p.gfx.icons[i] = b
	if p.gfx.sheet != nil {
		p.gfx.sheet.drawn[i] = false
	}
}
