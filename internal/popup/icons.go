package popup

import (
	"log"
	"runtime"

	"nook/internal/com"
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

type iconJob struct {
	key  iconKey
	path string
}

type iconResult struct {
	key iconKey
	img *icon.Image
	err error
}

// iconCache keeps the popup icons of all stacks and loads missing ones on a background thread, one batch at a time.
type iconCache struct {
	host    uintptr
	images  map[iconKey]*icon.Image
	asked   map[iconKey]bool // loading or waiting to load
	waiting []iconJob
	results chan iconResult
	left    int // results the running batch still owes
}

func newIconCache(host uintptr) *iconCache {
	return &iconCache{host: host, images: map[iconKey]*icon.Image{}, asked: map[iconKey]bool{}}
}

// want asks for every icon of a stack at size that is neither kept nor asked for yet.
func (c *iconCache) want(s *stack.Stack, size int) {
	for i, it := range s.Items {
		k := iconKey{stack: s.ID, file: it.File, size: size}
		if c.images[k] != nil || c.asked[k] {
			continue
		}
		c.asked[k] = true
		c.waiting = append(c.waiting, iconJob{key: k, path: s.ItemPath(i)})
	}
	c.run()
}

// get returns a kept icon or nil.
func (c *iconCache) get(k iconKey) *icon.Image {
	return c.images[k]
}

// prune drops the icons of a stack that are no longer in it or have another size.
func (c *iconCache) prune(s *stack.Stack, size int) {
	files := map[string]bool{}
	for _, it := range s.Items {
		files[it.File] = true
	}
	for k := range c.images {
		if k.stack == s.ID && (!files[k.file] || k.size != size) {
			delete(c.images, k)
		}
	}
}

// run starts a batch with every waiting job, unless one runs.
func (c *iconCache) run() {
	if c.left > 0 || len(c.waiting) == 0 {
		return
	}
	jobs := c.waiting
	c.waiting = nil
	c.left = len(jobs)
	c.results = make(chan iconResult, len(jobs))
	go load(jobs, c.results, c.host)
}

// load runs on its own thread with its own com apartment and ends after the batch; every icon goes back through the channel with a message to wake the hidden window.
func load(jobs []iconJob, out chan<- iconResult, host uintptr) {
	runtime.LockOSThread()
	// the thread ends with the goroutine, because it stays locked.
	err := com.Init()
	if err == nil {
		defer com.Uninit()
	}
	for _, j := range jobs {
		r := iconResult{key: j.key, err: err}
		if err == nil {
			r.img, r.err = icon.Load(j.path, j.key.size)
		}
		out <- r
		if e := win.PostMessage(host, wmIcons, 0, 0); e != nil {
			log.Printf("popup icons: %v", e)
		}
	}
}

// take keeps every icon that arrived and returns them; when the batch is done the next one starts.
func (c *iconCache) take() []iconResult {
	var got []iconResult
	for c.left > 0 {
		select {
		case r := <-c.results:
			c.left--
			delete(c.asked, r.key)
			if r.err != nil {
				log.Printf("popup icon %s: %v", r.key.file, r.err)
				continue
			}
			c.images[r.key] = r.img
			got = append(got, r)
		default:
			return got
		}
	}
	c.run()
	return got
}

// iconsLoaded makes bitmaps for the icons of the open stack that just arrived.
func (p *Popup) iconsLoaded() {
	for _, r := range p.icons.take() {
		if p.gfx == nil || r.key.stack != p.a.Stack().ID || r.key.size != p.iconSize {
			continue
		}
		for i, it := range p.a.Stack().Items {
			if it.File == r.key.file {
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
}
