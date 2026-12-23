package popup

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/glass"
	"nook/internal/target"
	"nook/internal/win"
)

// tooltip sizes in dip.
const (
	tipPadX = 8
	tipPadY = 5
	tipMaxW = 320 // longer names wrap
)

// tooltip is the window over a label with the full name and why it is dead.
type tooltip struct {
	hwnd      uintptr
	target    *d2d.Target
	name, why *d2d.TextLayout // why is nil for an entry that works
	w, h      float32         // in dip
	nameH     float32
	textH     float32 // of both together
}

// measureCut finds how many label lines the names take and which ones do not fit.
func (p *Popup) measureCut() {
	p.lines, p.cut = make([]int, len(p.names)), make([]bool, len(p.names))
	for i, name := range p.names {
		lines, cut, err := p.measureName(name)
		if err != nil {
			log.Printf("popup name %s: %v", name, err)
		}
		p.lines[i], p.cut[i] = min(max(lines, 1), 2), cut
	}
}

// tipText returns the lines of a tooltip, name is empty when there is none.
func tipText(label string, cut bool, st target.State) (name, why string) {
	switch st {
	case target.NotInstalled:
		return label, "Not installed"
	case target.Missing:
		return label, "Target is missing"
	}
	if cut {
		return label, ""
	}
	return "", ""
}

// tipOf returns the texts of the tooltip of entry i.
func (p *Popup) tipOf(i int) (name, why string) {
	return tipText(p.names[i], p.cut[i], p.states[i])
}

// tipSize fits a tooltip around its text and over the label lines below it.
func tipSize(name, why d2d.TextMetrics, lines int) (w, h float32) {
	w = max(name.Width, why.Width) + 2*tipPadX
	h = max(name.Height+why.Height, float32(lines)*lineH) + 2*tipPadY
	return w, h
}

// hoverChanged hides the tooltip and, over an entry that has one, starts the wait before it shows.
func (p *Popup) hoverChanged() {
	p.hideTip()
	if p.hover < 0 || p.menu.IsOpen() {
		return
	}
	if name, _ := p.tipOf(p.hover); name == "" {
		return
	}
	if err := win.SetTimer(p.panel, tipTimer, win.GetDoubleClickTime()); err != nil {
		log.Printf("popup tooltip timer: %v", err)
	}
}

// showTip shows the tooltip of the hovered entry over its label.
func (p *Popup) showTip() {
	if p.hover < 0 || p.tip != nil || p.st != open {
		return
	}
	tip, err := p.newTip(p.hover)
	if err != nil {
		log.Printf("popup tooltip: %v", err)
		tip.destroy()
		return
	}
	p.tip = tip
	win.ShowWindow(tip.hwnd, win.SwShowNoActivate)
	win.UpdateWindow(tip.hwnd)
}

// newTip creates the hidden tooltip of entry i, kept inside the work area.
func (p *Popup) newTip(i int) (*tooltip, error) {
	tip, err := p.layoutTip(i)
	if err != nil {
		return tip, err
	}
	w, h := px(tip.w, p.dpi), px(tip.h, p.dpi)
	lb := p.g.label(i)
	cx := p.x + px((lb.Left+lb.Right)/2, p.dpi)
	x := max(p.work.Left, min(cx-w/2, p.work.Right-w))
	y := min(p.y+px(lb.Top-tipPadY-p.scroll, p.dpi), p.work.Bottom-h)
	if tip.hwnd, err = glass.NewWindow(p.instance, tipClass, win.WsExToolWindow|win.WsExTopmost|win.WsExNoActivate, p.dark, x, y, w, h); err != nil {
		return tip, err
	}
	tip.target, err = p.factory.NewTarget(tip.hwnd, uint32(w), uint32(h), p.dpi)
	return tip, err
}

// layoutTip lays out the texts of the tooltip of entry i, without a window.
func (p *Popup) layoutTip(i int) (*tooltip, error) {
	tip := &tooltip{}
	name, why := p.tipOf(i)
	var err error
	if tip.name, err = p.write.NewTextLayout(name, p.tipFormat, tipMaxW, 1000); err != nil {
		return tip, err
	}
	nm, err := tip.name.Metrics()
	if err != nil {
		return tip, err
	}
	var wm d2d.TextMetrics
	if why != "" {
		if tip.why, err = p.write.NewTextLayout(why, p.tipFormat, tipMaxW, 1000); err != nil {
			return tip, err
		}
		if wm, err = tip.why.Metrics(); err != nil {
			return tip, err
		}
	}
	tip.w, tip.h = tipSize(nm, wm, p.lines[i])
	tip.nameH, tip.textH = nm.Height, nm.Height+wm.Height
	return tip, nil
}

// hideTip stops the wait and removes the tooltip.
func (p *Popup) hideTip() {
	if p.panel != 0 {
		win.KillTimer(p.panel, tipTimer)
	}
	if p.tip != nil {
		p.tip.destroy()
		p.tip = nil
	}
}

func (t *tooltip) destroy() {
	t.target.Release()
	t.name.Release()
	t.why.Release()
	if t.hwnd == 0 {
		return
	}
	if err := win.DestroyWindow(t.hwnd); err != nil {
		log.Printf("popup tooltip destroy: %v", err)
	}
}

// paintTip answers the paint message of the tooltip.
func (p *Popup) paintTip() {
	var ps win.PaintStruct
	win.BeginPaint(p.tip.hwnd, &ps)
	defer win.EndPaint(p.tip.hwnd, &ps)
	t := p.tip.target
	t.BeginDraw()
	p.tip.draw(t, p.palette())
	if err := t.EndDraw(); err != nil {
		log.Printf("popup tooltip paint: %v", err)
	}
}

// draw fills the tooltip and centers its texts.
func (t *tooltip) draw(to *d2d.Target, pal palette) {
	to.Clear(pal.tip)
	// the text boxes are tipMaxW wide and reach out on both sides.
	x, y := (t.w-tipMaxW)/2, (t.h-t.textH)/2
	to.DrawTextLayout(t.name, x, y, pal.text)
	if t.why != nil {
		to.DrawTextLayout(t.why, x, y+t.nameH, pal.warn)
	}
}
