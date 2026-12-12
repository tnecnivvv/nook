package popup

import "nook/internal/win"

// key handles a key press in the panel.
func (p *Popup) key(vk uintptr) {
	if vk == win.VkEscape {
		p.Close()
	}
}
