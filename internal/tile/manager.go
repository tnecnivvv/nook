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
	lifted         *Tile           // kept above the veil of an open popup
	back           []desktop.Place // shortcuts that went back to the desktop and the cells they get once explorer shows them
	backUntil      time.Time       // when the wait for them ends
	notify         func(text string)
	open           func(t *Tile)
	hovered        func(t *Tile)
	closePopup     func()
	dissolved      func(s *stack.Stack)
	checked        func(t *Tile)
}

// scalingHint asks to sign out while explorer keeps the grid of the old display scaling.
const scalingHint = "Display scaling changed. Sign out and back in so Nook can place your stacks exactly."

// New creates a tile for every stack; a tile that fails is logged and left out, notify shows a windows notification, open gets the tile that was clicked, hovered the one the mouse came onto, closePopup runs before a menu opens on a tile, dissolved gets every stack that is gone, and checked the tile whose shortcuts got new states.
func New(host, instance uintptr, stacks []*stack.Stack, notify func(text string), open, hovered func(t *Tile), closePopup func(), dissolved func(s *stack.Stack), checked func(t *Tile)) (*Manager, error) {
	m := &Manager{host: host, instance: instance, dark: theme.IsDark(), notify: notify, open: open, hovered: hovered, closePopup: closePopup, dissolved: dissolved, checked: checked, icons: icon.NewLoader[iconKey](host, wmIcons), checker: target.NewChecker[checkKey](host, wmChecked)}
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

// Handle reacts to the hidden window's messages about explorer restarts, monitors, the theme, changed programs and its timers; it does nothing on a nil manager.
func (m *Manager) Handle(msg uint32, wParam, lParam uintptr) {
	if m == nil {
		return
	}
	switch msg {
	case m.taskbarCreated:
		m.dialog.Destroy()
		// explorer restarted: new desktop windows, a new process for the hook, maybe a new z-order and grid.
		m.attach()
		m.setRaised(false)
		m.placeAll()
	case wmIcons:
		m.iconsLoaded()
	case wmChecked:
		m.takeStates()
	case wmPrograms:
		m.startCheckTimer()
	case win.WmDisplayChange:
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
			// a read still waiting for explorer keeps the timer running, so the tiles dodge right after it.
			if !m.busy {
				win.KillTimer(m.host, iconTimer)
				if m.placeBack() {
					m.dodge()
				}
			}
		case checkTimer:
			win.KillTimer(m.host, checkTimer)
			m.checkAll()
		}
	}
}

// placeAll reads the desktop grid again and puts every tile where its saved position or the first free grid cell says, at the current icon size.
func (m *Manager) placeAll() {
	// the cells kept for shortcuts that went back belong to the old grid.
	m.back = nil
	m.relayout(false)
}

// dodge reads the desktop icons again and lets every tile whose cell an icon took glide into the nearest free cell, which is saved.
func (m *Manager) dodge() {
	m.relayout(true)
}

// relayout reads the desktop grid and moves every tile to its spot, gliding when glide is set and the tile keeps its size; a tile being dragged stays with the mouse and a sliding tile ends its slide first.
// Note: when explorer gives no grid, every tile stays where it is, also on a monitor that was just removed, until windows moves it from there.
func (m *Manager) relayout(glide bool) {
	// placing moves tiles across monitors, and the dpi change that brings must not start another placeAll inside this one.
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
	m.lay = lay
	stacks := make([]*stack.Stack, len(m.tiles))
	for i, t := range m.tiles {
		stacks[i] = t.stack
	}
	for i, at := range spots(stacks, mons, m.lay) {
		savePos(stacks[i], at)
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

// savePos stores the position of a tile that snapped away from its saved one.
func savePos(s *stack.Stack, at spot) {
	if at.pos == nil {
		return
	}
	if err := s.SetPos(*at.pos); err != nil {
		log.Printf("tile %s save position: %v", s.ID, err)
	}
}

// readIcons reads the desktop icons again, so a drop sees icons moved since the last read; on an error it keeps the last grid and returns the error, and while another read runs it keeps the last grid.
// Note: a new icon size or spacing also keeps the last grid, because the tiles are still sized for it; the layout timer places them again within a second.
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
	m.lay = newLayout(g, p)
	return nil
}

// readDone shows the sign out hint when a read fails with desktop.ErrScaling, once until a read works again.
func (m *Manager) readDone(err error) {
	switch {
	case err == nil:
		m.hinted = false
	case errors.Is(err, desktop.ErrScaling) && !m.hinted:
		m.hinted = true
		m.notify(scalingHint)
	}
}

// centers returns the center of every tile but skip, at the end of its slide for a sliding tile, and of every cell kept for a shortcut that went back.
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

// Graphics returns the direct2d and directwrite factories the tiles draw with, for other windows of nook to share.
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

// Close stops the watcher and the timers, removes the hooks, destroys all tiles and frees the graphics; it does nothing on a nil manager.
func (m *Manager) Close() {
	if m == nil {
		return
	}
	if active == m {
		active = nil
	}
	m.watcher.Close()
	m.watcher = nil
	m.watchLayout(false)
	win.KillTimer(m.host, iconTimer)
	win.KillTimer(m.host, checkTimer)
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

// newGraphics creates the direct2d and directwrite objects all tiles share, with the font windows uses for desktop icon names at dpi.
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
