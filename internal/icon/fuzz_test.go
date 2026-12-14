package icon

import "testing"

// FuzzUnframe draws a square with side k at x and y into an empty picture with side n.
func FuzzUnframe(f *testing.F) {
	f.Add(uint8(96), uint8(0), uint8(0), uint8(96), true)
	f.Add(uint8(96), uint8(32), uint8(32), uint8(32), true)
	f.Add(uint8(13), uint8(6), uint8(6), uint8(1), false)
	f.Fuzz(func(t *testing.T, n, x, y, k uint8, frame bool) {
		side := int(n)
		img := &Image{W: side, H: side, Pix: make([]byte, side*side*4)}
		for py := range side {
			for px := range side {
				edge := frame && (px == 0 || py == 0 || px == side-1 || py == side-1)
				if edge || px >= int(x) && px < int(x)+int(k) && py >= int(y) && py < int(y)+int(k) {
					img.Pix[(py*side+px)*4+3] = 255
				}
			}
		}
		if out := unframe(img); out != nil && (out.W != out.H || len(out.Pix) != out.W*out.W*4 || out.W >= side) {
			t.Errorf("%d x %d with %d bytes out of %d", out.W, out.H, len(out.Pix), side)
		}
	})
}
