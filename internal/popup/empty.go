package popup

// look of a stack without shortcuts.
const (
	emptyText  = "Drag shortcuts here"
	emptyAlpha = 0.7
)

// drawEmpty draws the hint of an empty stack where the entries would be.
func (p *Popup) drawEmpty(pal palette, alpha float32) error {
	return p.gfx.panel.DrawText(emptyText, p.hintFormat, p.g.content(), fade(pal.text, emptyAlpha*alpha))
}
