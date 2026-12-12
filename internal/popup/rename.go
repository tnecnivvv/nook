package popup

import (
	"log"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"nook/internal/d2d"
	"nook/internal/textedit"
	"nook/internal/win"
)

// title field sizes in dip and the longest name.
const (
	fieldTop    = 12
	fieldBottom = 44
	fieldRadius = 6
	fieldPad    = 8 // between the field's edge and a text that does not fit
	caretW      = 1
	caretInset  = 6 // above and below the caret and the selection
	// Note: a longer name written into stack.json by hand loses the rest once its renaming ends without Esc.
	nameLimit = 64
)

// editor is the title while it is renamed.
type editor struct {
	field   *textedit.Field
	layout  *d2d.TextLayout
	width   float32 // of the text in dip, with spaces at its end
	off     float32 // how far a text wider than the field is moved left
	caretOn bool    // the blinking caret shows
	high    uint16  // first half of a surrogate pair from WM_CHAR, or 0
}

// editOffset returns how far a text of textW is moved left in a field of innerW so the caret at caretX stays in sight, moving as little as possible from off.
func editOffset(off, caretX, textW, innerW float32) float32 {
	if textW <= innerW {
		return 0
	}
	switch {
	case caretX < off:
		off = caretX
	case caretX > off+innerW:
		off = caretX - innerW
	}
	return max(0, min(off, textW-innerW))
}

// typed returns the character a WM_CHAR unit completes and the half of a surrogate pair to keep for the next one; the character is 0 for a half alone and for control characters.
func typed(high, c uint16) (r rune, next uint16) {
	r = rune(c)
	switch {
	case r >= 0xD800 && r < 0xDC00:
		return 0, c
	case utf16.IsSurrogate(r):
		if r = utf16.DecodeRune(rune(high), r); r == unicode.ReplacementChar {
			return 0, 0
		}
	case unicode.IsControl(r):
		return 0, 0
	}
	return r, 0
}

// fieldRect is the title field in dip.
func (p *Popup) fieldRect() d2d.RectF {
	return d2d.RectF{Left: padX, Top: fieldTop, Right: p.w - padX, Bottom: fieldBottom}
}

// fieldInner is the width in dip a text can take in the field before it is moved.
func (p *Popup) fieldInner() float32 {
	return p.w - 2*padX - 2*fieldPad
}

// textX is where the field's text starts in dip: centered while it fits, else moved by the offset.
func (p *Popup) textX() float32 {
	if p.ed.width <= p.fieldInner() {
		return (p.w - p.ed.width) / 2
	}
	return padX + fieldPad - p.ed.off
}

// startEdit turns the title into a field with all of the name selected.
func (p *Popup) startEdit() {
	if p.st != open || p.ed != nil {
		return
	}
	p.hideTip()
	p.ed = &editor{field: textedit.New(p.a.Stack().Name, nameLimit)}
	p.edited()
}

// edited lays out the text again, keeps the caret in sight and restarts the blink.
func (p *Popup) edited() {
	e := p.ed
	e.caretOn = true
	if err := win.SetTimer(p.panel, caretTimer, win.GetCaretBlinkTime()); err != nil {
		log.Printf("popup caret timer: %v", err)
	}
	win.InvalidateRect(p.panel)
	e.layout.Release()
	e.layout = nil
	text := e.field.String()
	l, err := p.write.NewTextLayout(text, p.editFormat, 10000, fieldBottom-fieldTop)
	if err != nil {
		log.Printf("popup title: %v", err)
		return
	}
	m, err := l.Metrics()
	if err != nil {
		l.Release()
		log.Printf("popup title: %v", err)
		return
	}
	// the measured width leaves out spaces at the end, the caret after them does not.
	e.layout, e.width = l, max(m.Width, l.XOf(e.field.ToUTF16(utf8.RuneCountInString(text))))
	e.off = editOffset(e.off, l.XOf(e.field.ToUTF16(e.field.Caret())), e.width, p.fieldInner())
}

// finishEdit ends the renaming and, with keep, stores the new name and shows it under the tile; it does nothing while the title is not renamed.
func (p *Popup) finishEdit(keep bool) {
	e := p.ed
	if e == nil {
		return
	}
	p.ed = nil
	e.layout.Release()
	win.KillTimer(p.panel, caretTimer)
	win.InvalidateRect(p.panel)
	s := p.a.Stack()
	name := strings.TrimSpace(e.field.String())
	if !keep || name == s.Name {
		return
	}
	if err := s.SetName(name); err != nil {
		log.Printf("popup rename %s: %v", s.ID, err)
		return
	}
	p.a.Renamed()
}

// editKey applies a key to the field: Esc drops the change, Enter keeps it, the others edit.
func (p *Popup) editKey(vk uintptr) {
	shift := win.KeyDown(win.VkShift)
	var k textedit.Key
	switch vk {
	case win.VkEscape:
		p.finishEdit(false)
		return
	case win.VkReturn:
		p.finishEdit(true)
		return
	case win.VkLeft:
		k = textedit.Left
	case win.VkRight:
		k = textedit.Right
	case win.VkHome:
		k = textedit.Home
	case win.VkEnd:
		k = textedit.End
	case win.VkBack:
		k = textedit.Backspace
	case win.VkDelete:
		k = textedit.Delete
	case 'A':
		if !win.KeyDown(win.VkControl) {
			return
		}
		k = textedit.SelectAll
	default:
		return
	}
	p.ed.field.Press(k, shift)
	p.edited()
}

// editChar types a character from WM_CHAR into the field.
func (p *Popup) editChar(c uint16) {
	e := p.ed
	if e == nil {
		return
	}
	var r rune
	if r, e.high = typed(e.high, c); r == 0 {
		return
	}
	e.field.Insert(string(r))
	p.edited()
}

// editClick puts the caret where the field was clicked; with shift it extends the selection.
func (p *Popup) editClick(x, y float32) {
	e := p.ed
	if e.layout == nil {
		return
	}
	e.field.Place(e.field.FromUTF16(e.layout.PosAt(x-p.textX(), y-fieldTop)), win.KeyDown(win.VkShift))
	p.edited()
}

// blink switches the caret on or off.
func (p *Popup) blink() {
	if p.ed == nil {
		return
	}
	p.ed.caretOn = !p.ed.caretOn
	win.InvalidateRect(p.panel)
}

// drawField draws the title field with its text and the selection or the caret; it shows only in a fully open popup, so nothing fades.
func (p *Popup) drawField(pal palette) {
	t, e, f := p.gfx.panel, p.ed, p.fieldRect()
	t.FillRoundedRect(f, fieldRadius, pal.field)
	if e.layout == nil {
		return
	}
	t.PushClip(f)
	defer t.PopClip()
	x := p.textX()
	a, b := e.field.Selection()
	r := d2d.RectF{Left: x + e.layout.XOf(e.field.ToUTF16(a)), Top: f.Top + caretInset, Bottom: f.Bottom - caretInset}
	if a != b {
		r.Right = x + e.layout.XOf(e.field.ToUTF16(b))
		t.FillRect(r, pal.selection)
	}
	t.DrawTextLayout(e.layout, x, f.Top, pal.text)
	if a == b && e.caretOn {
		r.Right = r.Left + caretW
		t.FillRect(snap(r, 0, p.dpi), pal.text)
	}
}
