package tile

import (
	"errors"
	"log"
	"time"

	"nook/internal/d2d"
	"nook/internal/desktop"
	"nook/internal/dialog"
	"nook/internal/glass"
	"nook/internal/glassmenu"
	"nook/internal/icon"
	"nook/internal/stack"
	"nook/internal/target"
	"nook/internal/theme"
	"nook/internal/win"
)

// Manager owns all tiles and the graphics and events they share.
type Manager struct {
	host        uintptr // hidden window that gets the layout timer
	instance    uintptr
	factory     *d2d.Factory
	write       *d2d.WriteFactory
	labelFormat *d2d.TextFormat
	labelH      float64 // height of a label in dip
	lay         layout
	dark        bool
	tiles       []*Tile
	icons       *icon.Loader[iconKey]
	checker     *target.Checker[checkKey]
	watcher     *target.Watcher
	dialog      *dialog.Dialog
	menu        *glassmenu.Menu // the last menu opened on a tile, or nil

	taskbarCreated uint32
	fgHook         uintptr         // foreground changes of all processes
	showHook       uintptr         // explorer's windows shown or hidden and its icon list rebuilt or sorted
	dropHook       uintptr         // explorer letting go of the mouse, which ends every drag and drop
	listView       uintptr         // explorer's list view with the desktop icons
	iconsShown     bool            // desktop icons are on, so tiles are shown
	raised         bool            // "show desktop" covered the tiles, so they are topmost
	watching       bool            // the desktop is in front, so the layout timer runs
	busy           bool            // explorer is being asked for the grid or the tiles are being placed
	hinted         bool            // the sign out hint was shown and no read worked since
	stale          bool            // the icons changed since the last read
	lifted         *Tile           // kept above the veil of an open popup
	back           []desktop.Place // shortcuts that went back and the cells they get
	backUntil      time.Time       // when the wait for them ends
	gone           gone            // shortcuts under a new tile that explorer may still show
	drag           *drag           // the running drag and drop of explorer, or nil
	out            *out            // the shortcut that is dragged out of a popup, or nil
	given          []given         // shortcuts other programs got, their files are still there
	fetch          *fetch          // shortcuts on their way from the public desktop, or nil
	notify         func(text string)
	events         Events
}

// scalingHint shows while explorer keeps the grid of the old display scaling.
const scalingHint = "Display scaling changed. Sign out and back in so Nook can place your stacks exactly."

// New creates a tile for every stack; notify shows a windows notification.
// Note: a tile that fails is logged and left out.
func New(host, instance uintptr, stacks []*stack.Stack, notify func(text string), events Events) (*Manager, error) {
	m := &Manager{host: host, instance: instance, dark: theme.IsDark(), gone: gone{}, notify: notify, events: events, icons: icon.NewLoader[iconKey](host, wmIcons), checker: target.NewChecker[checkKey](host, wmChecked)}
	msg, err := win.RegisterWindowMessage("TaskbarCreated")
	if err != nil {
		return nil, err
	}
	m.taskbarCreated = msg
	if err := registerClass(instance, tileClass, tileProc); err != nil {
		return nil, err
	}
	if err := registerClass(instance, labelClass, labelProc); err != nil {
		return nil, err
	}
	if err := registerClass(instance, overlayClass, overlayProc); err != nil {
		return nil, err
	}
	if err := registerClass(instance, frameClass, frameProc); err != nil {
		return nil, err
	}
	mons, err := monitors()
	if err != nil {
		return nil, err
	}
	p := primary(mons)
	if err := m.newGraphics(p.dpi); err != nil {
		m.Close()
		return nil, err
	}
	m.dialog = dialog.New(instance, m.factory, m.write)
	lay, err := readLayout(p)
	if err != nil {
		log.Printf("tiles desktop grid: %v", err)
	}
	m.readDone(err)
	m.lay = lay
	active = m
	m.attach()
	for i, at := range spots(stacks, mons, m.lay) {
		savePos(stacks[i], at)
		t, err := m.newTile(stacks[i], at)
		if err != nil {
			log.Printf("tile %s: %v", stacks[i].ID, err)
			continue
		}
		m.tiles = append(m.tiles, t)
	}
	m.checkAll()
	if m.watcher, err = target.Watch(host, wmPrograms); err != nil {
		log.Printf("tiles uninstall watcher: %v", err)
	}
	return m, nil
}

// Handle reacts to messages of the hidden window; it does nothing on nil.
func (m *Manager) Handle(msg uint32, wParam, lParam uintptr) {
	if m == nil {
		return
	}
	switch msg {
	case m.taskbarCreated:
		m.dialog.Destroy()
		m.endDrag()
		// a drag that ended with explorer never leaves its tile.
		for _, t := range m.tiles {
			t.setOver(false)
		}
		// explorer restarted with new windows and maybe a new z-order and grid.
		m.attach()
		m.setRaised(false)
		m.placeAll()
	case wmIcons:
		m.iconsLoaded()
	case wmChecked:
		m.takeStates()
	case wmPrograms:
		m.startCheckTimer()
	case wmOverlayIcons:
		m.drag.iconsLoaded()
	case wmFetched:
		m.fetched()
	case win.WmDisplayChange:
		m.endDrag()
		m.dialog.Destroy()
		m.placeAll()
	case win.WmSettingChange:
		if wParam == win.SpiSetWorkArea {
			m.placeAll()
		}
		if dark := theme.IsDark(); dark != m.dark {
			m.dialog.Destroy()
			m.setDark(dark)
		}
	case win.WmTimer:
		switch wParam {
		case layoutTimer:
			m.checkLayout()
		case iconTimer:
			// a running read or drag keeps the timer, the tiles dodge after it.
			if !m.busy && !m.drag.running() {
				win.KillTimer(m.host, iconTimer)
				if m.placeBack() {
					m.dodge()
				}
			}
		case checkTimer:
			win.KillTimer(m.host, checkTimer)
			m.checkAll()
		case givenTimer:
			m.checkGiven()
		}
	}
}

// placeAll reads the grid again and puts every tile in its cell at once.
func (m *Manager) placeAll() {
	// the cells kept for shortcuts that went back belong to the old grid.
	m.back = nil
	m.relayout(false)
}

// dodge lets every tile whose cell an icon took glide into a free one.
func (m *Manager) dodge() {
	m.relayout(true)
}

// relayout reads the grid and moves every tile but a dragged one to its spot.
// Note: when explorer gives no grid, every tile stays where it is.
func (m *Manager) relayout(glide bool) {
	// a tile that changes its dpi here must not start another placeAll.
	if m.busy {
		return
	}
	mons, err := monitors()
	if err != nil {
		log.Printf("tiles monitors: %v", err)
		return
	}
	m.busy = true
	defer func() { m.busy = false }()
	lay, err := readLayout(primary(mons))
	m.readDone(err)
	if err != nil {
		log.Printf("tiles desktop grid: %v", err)
		return
	}
	m.takeLayout(lay)
	stacks := make([]*stack.Stack, len(m.tiles))
	for i, t := range m.tiles {
		stacks[i] = t.stack
	}
	places := spots(stacks, mons, m.lay)
	// all saved first, writing to the disk would hold up the slides.
	for i, at := range places {
		savePos(stacks[i], at)
	}
	for i, at := range places {
		t := m.tiles[i]
		if t.dragging {
			continue
		}
		if glide && at.dpi == t.dpi && px(m.lay.icon, at.dpi) == t.size {
			t.slide(win.Point{X: at.x, Y: at.y})
			continue
		}
		t.endSlide()
		t.place(at)
	}
}

// savePos stores the position a spot brings, if it has one.
func savePos(s *stack.Stack, at spot) {
	if at.pos == nil {
		return
	}
	if err := s.SetPos(*at.pos); err != nil {
		log.Printf("tile %s save position: %v", s.ID, err)
	}
}

// readIcons reads the desktop icons again; an error keeps the last grid.
// Note: a new icon size keeps it too, until the layout timer places all tiles.
func (m *Manager) readIcons(p monitor) error {
	if m.busy {
		return nil
	}
	m.busy = true
	g, err := desktop.Read()
	m.busy = false
	m.readDone(err)
	if err != nil {
		log.Printf("tiles desktop grid: %v", err)
		return err
	}
	if float64(g.Icon) != m.lay.icon || g.Cell != m.lay.cell {
		return nil
	}
	m.takeLayout(newLayout(g, p))
	return nil
}

// takeLayout keeps a layout explorer just gave.
func (m *Manager) takeLayout(lay layout) {
	m.lay, m.stale = m.gone.hide(lay, time.Now()), false
}

// readDone shows the sign out hint on ErrScaling, once until a read works.
func (m *Manager) readDone(err error) {
	switch {
	case err == nil:
		m.hinted = false
	case errors.Is(err, desktop.ErrScaling) && !m.hinted:
		m.hinted = true
		m.notify(scalingHint)
	}
}

// centers returns the centers of all tiles but skip and of all kept cells.
func (m *Manager) centers(skip *Tile) []win.Point {
	var out []win.Point
	for _, b := range m.back {
		out = append(out, b.Center)
	}
	for _, t := range m.tiles {
		if t != skip {
			h := t.home()
			out = append(out, win.Point{X: h.X + t.size/2, Y: h.Y + t.size/2})
		}
	}
	return out
}

// Dialog returns the dialog the tiles ask with, for the popup to share.
func (m *Manager) Dialog() *dialog.Dialog { return m.dialog }

// Graphics returns the factories the tiles draw with, for the popup to share.
func (m *Manager) Graphics() (*d2d.Factory, *d2d.WriteFactory) {
	return m.factory, m.write
}

// setDark switches the frame of all tiles and draws them again.
func (m *Manager) setDark(dark bool) {
	m.dark = dark
	for _, t := range m.tiles {
		if err := glass.SetDark(t.hwnd, dark); err != nil {
			log.Printf("tile %s theme: %v", t.stack.ID, err)
		}
		win.InvalidateRect(t.hwnd)
	}
}

// Close destroys all tiles and what they share; it does nothing on nil.
func (m *Manager) Close() {
	if m == nil {
		return
	}
	if active == m {
		active = nil
	}
	m.endDrag()
	m.endOut()
	m.watcher.Close()
	m.watcher = nil
	m.watchLayout(false)
	win.KillTimer(m.host, iconTimer)
	win.KillTimer(m.host, checkTimer)
	win.KillTimer(m.host, givenTimer)
	m.given = nil
	unhook(&m.fgHook)
	unhook(&m.showHook)
	unhook(&m.dropHook)
	for _, t := range m.tiles {
		t.destroy()
	}
	m.tiles = nil
	m.dialog.Destroy()
	m.labelFormat.Release()
	m.write.Release()
	m.factory.Release()
	m.labelFormat, m.write, m.factory = nil, nil, nil
}

// newGraphics creates what all tiles draw with, in the font of desktop icons.
func (m *Manager) newGraphics(dpi uint32) error {
	var err error
	if m.factory, err = d2d.NewFactory(); err != nil {
		return err
	}
	if m.write, err = d2d.NewWriteFactory(); err != nil {
		return err
	}
	family, size, err := win.IconTitleFont(dpi)
	if err != nil {
		log.Printf("tiles label font: %v", err)
		family, size = fallbackFont, fallbackFontSize
	}
	m.labelH = float64(size) * labelEm
	m.labelFormat, err = m.write.NewFormat(d2d.Format{Family: family, Size: size, Weight: d2d.Regular, Center: true, Wrap: true, Ellipsis: true, GDI: true})
	return err
}
