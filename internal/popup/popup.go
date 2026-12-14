package popup

import (
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"nook/internal/d2d"
	"nook/internal/dialog"
	"nook/internal/glass"
	"nook/internal/glassmenu"
	"nook/internal/stack"
	"nook/internal/target"
	"nook/internal/theme"
	"nook/internal/win"
)

// Anchor is the tile a popup opens from.
type Anchor interface {
	Stack() *stack.Stack
	Rect() win.Rect // in screen pixels
	DPI() uint32
	Lift(on bool) // keeps the tile above the veil while the popup is open
	Renamed()     // draws the tile's label again
	Refresh()     // loads the tile's mini icons again
	// Remove puts entry i back where it came from and dissolves the stack once less than two are left; taken runs when the shortcut left the stack, before nook asks explorer for anything.
	Remove(i int, taken func())
	Delete(i int, taken func()) // like Remove, but entry i goes to the recycle bin
	State(i int) target.State   // what the last check said about entry i
	Check()                     // checks all entries in the background; the popup gets new states through Checked
}

type state int

const (
	closed state = iota
	opening
	open
	closing
)

// Popup is the panel of one open stack with its veil; there is one per process, and while closed it holds no window and no graphics.
type Popup struct {
	host, instance uintptr
	factory        *d2d.Factory
	write          *d2d.WriteFactory
	dialog         *dialog.Dialog // shared with the tiles
	titleFormat    *d2d.TextFormat
	labelFormat    *d2d.TextFormat
	hintFormat     *d2d.TextFormat
	tipFormat      *d2d.TextFormat
	editFormat     *d2d.TextFormat
	badgeFormat    *d2d.TextFormat
	taskbarCreated uint32
	icons          *iconCache
	launched       chan launchResult

	a         Anchor
	st        state
	animate   bool      // windows animations are on
	animating bool      // the message loop steps the zoom
	at        time.Time // when the zoom began
	from      float64   // open level when closing began
	dark      bool
	dpi       uint32
	work      win.Rect // work area of the tile's monitor in pixels
	g         grid
	x, y      int32   // panel top left in pixels
	w, h      float32 // panel size in dip
	ax, ay    float32 // point the content zooms out of, in dip
	e         float64 // how far open, 0 to 1
	scroll    float32 // content offset in dip
	names     []string
	lines     []int          // label lines every entry shows of its name
	cut       []bool         // names that do not fit in their labels, so they get a tooltip
	states    []target.State // what is known about the target of every entry
	iconSize  int            // icon size in pixels
	seq       int            // counts the openings, so a late start result finds out whether its popup is still open

	hover, pressed int  // entry under the mouse and entry the left button went down on, or -1
	focus          int  // entry with the keyboard focus
	keys           bool // a key was pressed, so the focus shows
	tracking       bool // WM_MOUSELEAVE is requested
	marked         int  // entry whose menu is open, or -1
	asking         bool // a question about an entry has the focus
	hint           int  // entry that says it could not be opened, or -1
	launching      bool // a start runs
	lost           bool // the panel lost the focus while a start ran and has not got it back

	mouse    uintptr // last mouse position in the panel, packed like lParam
	barOn    bool    // the scroll bar shows
	barWide  bool    // the mouse is over the scroll bar
	dragging bool    // the scroll bar's thumb is held
	dragY    float32 // where the thumb was grabbed, in dip
	dragFrom float32 // content offset when the thumb was grabbed

	panel uintptr
	veil  *glass.Veil
	menu  *glassmenu.Menu // the last menu opened on an entry, or nil
	tip   *tooltip        // nil while none shows
	ed    *editor         // the title while it is renamed, else nil
	glide *glide          // nil while every entry is in its place
	gfx   *graphics
}

// graphics are the direct2d objects of one open popup.
type graphics struct {
	panel *d2d.Target
	plate *d2d.Gradient
	icons []*d2d.Bitmap
	sheet *sheet // nil when it could not be made, then every frame draws the entries themselves
}

// fonts of the panel and the tooltip.
var (
	titleFormat = d2d.Format{Family: "Segoe UI Variable Display", Size: 20, Weight: d2d.Semibold, Center: true, Middle: true, Ellipsis: true}
	labelFormat = d2d.Format{Family: "Segoe UI Variable Text", Size: 12, Weight: d2d.Regular, Center: true, Wrap: true, Ellipsis: true}
	hintFormat  = d2d.Format{Family: "Segoe UI Variable Text", Size: 12, Weight: d2d.Regular, Center: true, Middle: true, Ellipsis: true}
	tipFormat   = d2d.Format{Family: "Segoe UI Variable Text", Size: 12, Weight: d2d.Regular, Wrap: true}
	badgeFormat = d2d.Format{Family: "Segoe Fluent Icons", Size: 12, Weight: d2d.Regular, Center: true, Middle: true}
	editFormat  = d2d.Format{Family: "Segoe UI Variable Display", Size: 20, Weight: d2d.Semibold, Middle: true}
)

// New prepares the popup with the factories and the dialog it shares with the tiles; host is the hidden window that gets the popup's messages.
func New(host, instance uintptr, factory *d2d.Factory, write *d2d.WriteFactory, dlg *dialog.Dialog) (*Popup, error) {
	if factory == nil || write == nil {
		return nil, errors.New("no graphics to draw the popup with")
	}
	msg, err := win.RegisterWindowMessage("TaskbarCreated")
	if err != nil {
		return nil, err
	}
	if err := registerClasses(instance); err != nil {
		return nil, err
	}
	p := &Popup{host: host, instance: instance, factory: factory, write: write, dialog: dlg, taskbarCreated: msg, icons: newIconCache(host), launched: make(chan launchResult, 1)}
	for _, f := range []struct {
		to  **d2d.TextFormat
		def d2d.Format
	}{{&p.titleFormat, titleFormat}, {&p.labelFormat, labelFormat}, {&p.hintFormat, hintFormat}, {&p.tipFormat, tipFormat}, {&p.editFormat, editFormat}, {&p.badgeFormat, badgeFormat}} {
		if *f.to, err = write.NewFormat(f.def); err != nil {
			p.releaseFormats()
			return nil, err
		}
	}
	current = p
	return p, nil
}

func (p *Popup) releaseFormats() {
	for _, f := range []**d2d.TextFormat{&p.titleFormat, &p.labelFormat, &p.hintFormat, &p.tipFormat, &p.editFormat, &p.badgeFormat} {
		(*f).Release()
		*f = nil
	}
}

// Preload loads the popup icons of a tile's stack in the background, at the size for the tile's monitor; it does nothing on a nil popup.
func (p *Popup) Preload(a Anchor) {
	if p == nil {
		return
	}
	p.icons.want(a.Stack(), int(px(iconSize, a.DPI())))
}

// Forget drops the kept icons of a stack that was dissolved; it does nothing on a nil popup.
func (p *Popup) Forget(s *stack.Stack) {
	if p == nil {
		return
	}
	p.icons.forget(s.ID)
}

// Checked takes over new states of the open stack's entries from its tile; it does nothing on a nil popup or for another tile.
func (p *Popup) Checked(a Anchor) {
	// with an entry less the popup zooms out and no longer matches the stack.
	if p == nil || p.gfx == nil || p.a != a || len(p.states) != len(a.Stack().Items) {
		return
	}
	for i := range p.states {
		st := a.State(i)
		if st == p.states[i] {
			continue
		}
		p.states[i] = st
		if p.gfx.sheet != nil {
			p.gfx.sheet.drawn[i] = false
		}
		if p.hover == i {
			p.hoverChanged()
		}
	}
	win.InvalidateRect(p.panel)
}

// Open opens the popup of a tile, or closes it when it is open; a stack without shortcuts opens nothing, and it does nothing on a nil popup.
func (p *Popup) Open(a Anchor) {
	if p == nil {
		return
	}
	switch p.st {
	case closing:
		return
	case opening, open:
		p.Close()
		return
	}
	if err := p.open(a); err != nil {
		log.Printf("popup: %v", err)
		p.destroy()
	}
}

// Close closes the popup, zooming out when windows animations are on, and keeps a title that is being renamed; it does nothing on a nil or closed popup.
func (p *Popup) Close() {
	if p == nil || p.st == closed || p.st == closing {
		return
	}
	p.finishEdit(true)
	p.hideTip()
	p.closeMenu()
	if !p.animate {
		p.destroy()
		return
	}
	p.start(closing)
}

// Destroy closes the popup at once and frees its fonts; it does nothing on a nil popup.
func (p *Popup) Destroy() {
	if p == nil {
		return
	}
	p.destroy()
	p.releaseFormats()
	if current == p {
		current = nil
	}
}

// Handle reacts to the hidden window's messages: loaded icons, start results, and explorer restarts and display, work area or theme changes, which close the popup at once; it reports whether the message was the popup's own and does nothing on a nil popup.
func (p *Popup) Handle(msg uint32, wParam, lParam uintptr) bool {
	if p == nil {
		return false
	}
	switch msg {
	case wmIcons:
		p.iconsLoaded()
		return true
	case wmLaunched:
		p.launchDone()
		return true
	case p.taskbarCreated, win.WmDisplayChange:
		p.destroy()
	case win.WmSettingChange:
		if wParam == win.SpiSetWorkArea || theme.IsDark() != p.dark {
			p.destroy()
		}
	}
	return false
}

func (p *Popup) open(a Anchor) error {
	s := a.Stack()
	before := slices.Clone(s.Items)
	if err := s.Reconcile(); err != nil {
		log.Printf("popup %s reconcile: %v", s.ID, err)
	}
	if !slices.Equal(before, s.Items) {
		a.Refresh()
	}
	if len(s.Items) == 0 {
		return nil
	}
	tile := a.Rect()
	mon := win.MonitorFromPoint(win.Point{X: (tile.Left + tile.Right) / 2, Y: (tile.Top + tile.Bottom) / 2}, win.MonitorDefaultToNearest)
	var mi win.MonitorInfo
	if err := win.GetMonitorInfo(mon, &mi); err != nil {
		return err
	}
	dpi, err := win.DpiForMonitor(mon)
	if err != nil {
		return err
	}
	p.a, p.dpi, p.work, p.dark, p.animate = a, dpi, mi.Work, theme.IsDark(), win.AnimationsEnabled()
	p.names = make([]string, len(s.Items))
	p.states = make([]target.State, len(s.Items))
	for i, it := range s.Items {
		p.names[i] = strings.TrimSuffix(it.File, filepath.Ext(it.File))
		p.states[i] = a.State(i)
	}
	p.g = newGrid(len(s.Items))
	p.g.lines = p.lastLines()
	p.measureCut()
	p.w, p.h = p.g.size()
	pw, ph := px(p.w, dpi), px(p.h, dpi)
	var right bool
	p.x, p.y, right = place(tile, p.work, pw, ph, px(tileGap, dpi))
	p.ax, p.ay = anchor(tile, p.x, p.y, right, p.w, p.h, dpi)
	p.scroll, p.seq = 0, p.seq+1
	p.hover, p.pressed, p.focus, p.keys, p.tracking, p.hint, p.lost = -1, -1, -1, false, false, -1, false
	p.marked, p.asking = -1, false
	p.barOn, p.barWide, p.dragging = false, false, false
	p.iconSize = int(px(iconSize, dpi))
	p.icons.prune(s, p.iconSize)
	p.icons.want(s, p.iconSize)
	if err := p.createWindows(pw, ph); err != nil {
		return err
	}
	if err := p.newGraphics(pw, ph); err != nil {
		return err
	}
	a.Check()
	p.veil.Show()
	a.Lift(true)
	win.ShowWindow(p.panel, win.SwShow)
	win.SetForegroundWindow(p.panel)
	if !p.animate {
		p.st, p.e = open, 1
		p.veil.SetLevel(1)
		return nil
	}
	p.e = 0
	p.start(opening)
	return nil
}

// lastLines returns how many lines the longest name takes that can be in the last shown row, 1 or 2, so the panel ends right below it.
func (p *Popup) lastLines() int {
	for _, name := range p.names[p.g.bottom():] {
		lines, _, err := p.measureName(name)
		if err != nil {
			log.Printf("popup name %s: %v", name, err)
			return 2
		}
		if lines > 1 {
			return 2
		}
	}
	return 1
}

// measureName returns how many label lines a name takes with room for all of them, and whether its label is cut: by a third line or by a word too wide for a line.
func (p *Popup) measureName(name string) (lines int, cut bool, err error) {
	l, err := p.write.NewTextLayout(name, p.labelFormat, labelW, 1000)
	if err != nil {
		return 0, false, err
	}
	defer l.Release()
	m, err := l.Metrics()
	if err != nil {
		return 0, false, err
	}
	word, err := l.MinWidth()
	return m.Lines, m.Lines > 2 || word > labelW, err
}

func (p *Popup) newGraphics(pw, ph int32) error {
	g := &graphics{}
	p.gfx = g
	var err error
	if g.panel, err = p.factory.NewTarget(p.panel, uint32(pw), uint32(ph), p.dpi); err != nil {
		return err
	}
	pal := p.palette()
	if g.plate, err = g.panel.NewGradient(pal.plateTop, pal.plateBottom); err != nil {
		return err
	}
	g.icons = make([]*d2d.Bitmap, len(p.names))
	for i := range p.names {
		p.makeBitmap(i)
	}
	p.renewSheet()
	return nil
}

// destroy closes the popup at once: keeps a title that is being renamed, frees the graphics, destroys the windows and puts the tile back.
func (p *Popup) destroy() {
	p.finishEdit(true)
	p.hideTip()
	p.closeMenu()
	p.glide = nil
	if p.gfx != nil {
		for _, b := range p.gfx.icons {
			b.Release()
		}
		p.gfx.sheet.release()
		p.gfx.plate.Release()
		p.gfx.panel.Release()
		p.gfx = nil
	}
	panel := p.panel
	if panel != 0 {
		// cleared first, so the messages DestroyWindow sends no longer reach the popup.
		p.panel = 0
		if err := win.DestroyWindow(panel); err != nil {
			log.Printf("popup destroy: %v", err)
		}
	}
	p.veil.Destroy()
	p.veil = nil
	if p.a != nil {
		p.a.Lift(false)
	}
	// the message loop drops the zoom at its next frame, because step finds the popup closed.
	p.a, p.st, p.e = nil, closed, 0
}
