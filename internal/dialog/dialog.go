// Package dialog asks a question in a small acrylic window with two buttons, above a dark veil.
package dialog

import (
	"log"
	"time"

	"nook/internal/d2d"
	"nook/internal/glass"
	"nook/internal/theme"
	"nook/internal/win"
)

const (
	openTime  = 150 * time.Millisecond
	closeTime = 100 * time.Millisecond
)

type state int

const (
	closed state = iota
	opening
	open
	closing
)

// Question is what a dialog asks; the other button is always Cancel.
type Question struct {
	Title, Text string
	Action      string // text of the button that says yes
	Danger      bool   // the action destroys something, so its text is red
	Run         func() // runs after the dialog is gone when the answer was yes

	Owner uintptr // window that gets the focus back after the answer, or 0
	Away  func()  // runs when another window than the owner takes the focus, or nil
}

// Dialog is a question with two buttons; while closed it holds no window and no graphics.
type Dialog struct {
	instance uintptr
	factory  *d2d.Factory
	write    *d2d.WriteFactory

	q       Question
	st      state
	yes     bool // the answer, once the dialog closes
	dpi     uint32
	dark    bool
	animate bool
	l       layout
	e       float64 // how visible the dialog is, 0 to 1
	from    float64 // e when the animation began
	at      time.Time

	hover, pressed int // button under the mouse and button the mouse went down on, or none
	focus          int
	tracking       bool // WM_MOUSELEAVE is requested

	hwnd uintptr
	veil *glass.Veil
	gfx  *graphics
}

// graphics are the direct2d objects of one open dialog.
type graphics struct {
	title, text, button *d2d.TextFormat
	target              *d2d.Target
}

// New prepares the dialog with the factories it shares with the tiles; nothing is created until Ask.
func New(instance uintptr, factory *d2d.Factory, write *d2d.WriteFactory) *Dialog {
	return &Dialog{instance: instance, factory: factory, write: write}
}

// Ask shows a question in the middle of the monitor that holds p, with the focus on Cancel; it does nothing while another question is open.
func (d *Dialog) Ask(p win.Point, q Question) {
	if d.st != closed {
		return
	}
	d.q = q
	if err := d.open(p); err != nil {
		log.Printf("dialog: %v", err)
		d.Destroy()
	}
}

// IsOpen reports whether a question is on the screen, also while it fades out.
func (d *Dialog) IsOpen() bool { return d.st != closed }

// Cancel answers with no.
func (d *Dialog) Cancel() { d.answer(false) }

// answer closes the dialog, faded when windows animations are on; only the first answer counts.
func (d *Dialog) answer(yes bool) {
	if d.st == closed || d.st == closing {
		return
	}
	d.yes, d.st = yes, closing
	if !d.animate {
		d.finish()
		return
	}
	d.start(closing)
}

// deactivated answers with no when the window to takes the focus; an answer given before stays.
func (d *Dialog) deactivated(to uintptr) {
	away := d.q.Away
	if to == d.q.Owner {
		away = nil
	}
	// the focus is somewhere else now, so finish must not take it back.
	d.q.Owner = 0
	d.answer(false)
	if away != nil {
		away()
	}
}

// finish gives the focus back to the owner, because windows picks any window once the dialog is gone, removes the dialog and runs the action when the answer was yes.
func (d *Dialog) finish() {
	if d.q.Owner != 0 {
		win.SetForegroundWindow(d.q.Owner)
	}
	yes, run := d.yes, d.q.Run
	d.Destroy()
	if yes {
		run()
	}
}

// Destroy removes the dialog at once without an answer; it does nothing on a nil dialog.
func (d *Dialog) Destroy() {
	if d == nil {
		return
	}
	if d.gfx != nil {
		d.gfx.target.Release()
		d.gfx.title.Release()
		d.gfx.text.Release()
		d.gfx.button.Release()
		d.gfx = nil
	}
	if d.hwnd != 0 {
		hwnd := d.hwnd
		// cleared first, so the WM_ACTIVATE that DestroyWindow sends is no longer ours.
		d.hwnd = 0
		win.KillTimer(hwnd, timerID)
		if err := win.DestroyWindow(hwnd); err != nil {
			log.Printf("dialog destroy: %v", err)
		}
	}
	d.veil.Destroy()
	d.veil, d.st, d.yes, d.q = nil, closed, false, Question{}
}

func (d *Dialog) open(p win.Point) error {
	monitor := win.MonitorFromPoint(p, win.MonitorDefaultToNearest)
	var mi win.MonitorInfo
	if err := win.GetMonitorInfo(monitor, &mi); err != nil {
		return err
	}
	dpi, err := win.DpiForMonitor(monitor)
	if err != nil {
		return err
	}
	d.dpi, d.dark, d.animate = dpi, theme.IsDark(), win.AnimationsEnabled()
	d.hover, d.pressed, d.focus, d.tracking = none, none, cancelButton, false
	if err := d.newFormats(); err != nil {
		return err
	}
	if err := d.createWindows(mi.Work); err != nil {
		return err
	}
	w, h := d.l.size()
	if d.gfx.target, err = d.factory.NewTarget(d.hwnd, uint32(d.px(w)), uint32(d.px(h)), d.dpi); err != nil {
		return err
	}
	if d.animate {
		d.start(opening)
	} else {
		d.st = open
		d.veil.SetLevel(1)
	}
	d.veil.Show()
	win.ShowWindow(d.hwnd, win.SwShow)
	win.SetForegroundWindow(d.hwnd)
	return nil
}

// newFormats creates the fonts and measures the texts, which set the height of the dialog.
func (d *Dialog) newFormats() error {
	g := &graphics{}
	d.gfx, d.l.dpi = g, d.dpi
	var err error
	if g.title, err = d.write.NewFormat(d2d.Format{Family: "Segoe UI Variable Display", Size: titleSize, Weight: d2d.Semibold, Wrap: true}); err != nil {
		return err
	}
	if g.text, err = d.write.NewFormat(d2d.Format{Family: "Segoe UI Variable Text", Size: textSize, Weight: d2d.Regular, Wrap: true}); err != nil {
		return err
	}
	if g.button, err = d.write.NewFormat(d2d.Format{Family: "Segoe UI Variable Text", Size: textSize, Weight: d2d.Regular, Center: true, Middle: true}); err != nil {
		return err
	}
	if d.l.title, err = d.height(d.q.Title, g.title); err != nil {
		return err
	}
	d.l.text, err = d.height(d.q.Text, g.text)
	return err
}

// height returns how high a text is when it wraps at the width of the dialog, in dip.
func (d *Dialog) height(s string, f *d2d.TextFormat) (float32, error) {
	t, err := d.write.NewTextLayout(s, f, textWidth, 1000)
	if err != nil {
		return 0, err
	}
	defer t.Release()
	m, err := t.Metrics()
	return m.Height, err
}

// start fades in or out from how visible the dialog is now; the timer only runs while it does.
func (d *Dialog) start(s state) {
	d.st, d.from, d.at = s, d.e, time.Now()
	if s == opening {
		d.from, d.e = 0, 0
	}
	if err := win.SetTimer(d.hwnd, timerID, frameMs); err != nil {
		log.Printf("dialog timer: %v", err)
		if s == closing {
			d.finish()
			return
		}
		d.st = open
		d.setVisible(1)
	}
}

// tick advances the fade by the real time passed, so missed ticks do not stretch it.
func (d *Dialog) tick() {
	switch d.st {
	case opening:
		p := min(float64(time.Since(d.at))/float64(openTime), 1)
		d.setVisible(1 - (1-p)*(1-p)*(1-p))
		if p >= 1 {
			win.KillTimer(d.hwnd, timerID)
			d.st = open
		}
	case closing:
		p := min(float64(time.Since(d.at))/float64(closeTime), 1)
		d.setVisible(d.from * (1 - p))
		if p >= 1 {
			d.finish()
		}
	}
}

// setVisible fades the window and the veil together.
func (d *Dialog) setVisible(e float64) {
	d.e = e
	d.veil.SetLevel(e)
	if err := win.SetLayeredWindowAttributes(d.hwnd, byte(e*255+0.5)); err != nil {
		log.Printf("dialog opacity: %v", err)
	}
}
