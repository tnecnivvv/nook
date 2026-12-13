package popup

import (
	"log"

	"nook/internal/d2d"
	"nook/internal/glass"
	"nook/internal/win"
)

// tooltip sizes in dip.
const (
	tipPadX = 8
	tipPadY = 5
	tipMaxW = 320 // longer names wrap
	tipGap  = 4   // between the last shown line of the label and the tooltip
)

// tooltip is the glass window that shows the full name of an entry whose label is cut.
type tooltip struct {
	hwnd   uintptr
	target *d2d.Target
	layout *d2d.TextLayout
}

// measureCut finds the entries whose names do not fit in their labels and how many lines those labels show.
func (p *Popup) measureCut() {
	p.cut = make([]int, len(p.names))
	for i, name := range p.names {
		lines, cut, err := p.measureName(name)
		if err != nil {
			log.Printf("popup name %s: %v", name, err)
		}
		if cut {
			p.cut[i] = min(lines, 2)
		}
	}
}

// hoverChanged hides the tooltip and, over an entry with a cut name, starts the wait before it shows.
func (p *Popup) hoverChanged() {
	p.hideTip()
	if p.hover < 0 || p.cut[p.hover] == 0 || p.menu.IsOpen() {
		return
	}
	if err := win.SetTimer(p.panel, tipTimer, win.GetDoubleClickTime()); err != nil {
		log.Printf("popup tooltip timer: %v", err)
	}
}

// showTip shows the full name of the hovered entry below its label.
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

// newTip creates the hidden tooltip of entry i, centered below the last shown line of its label and moved up or sideways until it lies in the work area.
func (p *Popup) newTip(i int) (*tooltip, error) {
	tip := &tooltip{}
	var err error
	if tip.layout, err = p.write.NewTextLayout(p.names[i], p.tipFormat, tipMaxW, 1000); err != nil {
		return tip, err
	}
	m, err := tip.layout.Metrics()
	if err != nil {
		return tip, err
	}
	w, h := px(m.Width+2*tipPadX, p.dpi), px(m.Height+2*tipPadY, p.dpi)
	lb := p.g.label(i)
	cx := p.x + px((lb.Left+lb.Right)/2, p.dpi)
	x := max(p.work.Left, min(cx-w/2, p.work.Right-w))
	bottom := lb.Top + float32(p.cut[i])*lineH - p.scroll
	y := min(p.y+px(bottom+tipGap, p.dpi), p.work.Bottom-h)
	if tip.hwnd, err = glass.NewWindow(p.instance, tipClass, win.WsExToolWindow|win.WsExTopmost|win.WsExNoActivate, p.dark, x, y, w, h); err != nil {
		return tip, err
	}
	tip.target, err = p.factory.NewTarget(tip.hwnd, uint32(w), uint32(h), p.dpi)
	return tip, err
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
	t.layout.Release()
	if t.hwnd == 0 {
		return
	}
	if err := win.DestroyWindow(t.hwnd); err != nil {
		log.Printf("popup tooltip destroy: %v", err)
	}
}

// paintTip draws the name on the tooltip's glass.
func (p *Popup) paintTip() {
	var ps win.PaintStruct
	win.BeginPaint(p.tip.hwnd, &ps)
	defer win.EndPaint(p.tip.hwnd, &ps)
	t := p.tip.target
	t.BeginDraw()
	t.Clear(d2d.ColorF{})
	t.DrawTextLayout(p.tip.layout, tipPadX, tipPadY, p.palette().text)
	if err := t.EndDraw(); err != nil {
		log.Printf("popup tooltip paint: %v", err)
	}
}
