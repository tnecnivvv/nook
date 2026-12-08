package icon

// frameBand is the outer band in which windows draws the frame around an icon that has no image of the asked size.
const frameBand = 6

// iconSizes are the sizes icon files usually hold below 256, smallest first.
var iconSizes = []int{16, 20, 24, 32, 40, 48, 64, 72, 96, 128}

// Note: unframe only checks pixels, so a real icon with a faint edge and a smaller centered picture on transparent ground gets cut to that picture.

// unframe returns the icon cut out of the frame windows draws when a file has no image of the asked size, or nil if there is no frame.
func unframe(img *Image) *Image {
	n := img.W
	if img.H != n || n <= 2*frameBand {
		return nil
	}
	alpha := func(x, y int) byte { return img.Pix[(y*n+x)*4+3] }
	framed := false
	for x := 0; x < frameBand && !framed; x++ {
		framed = alpha(x, n/2) != 0
	}
	if !framed {
		return nil
	}
	// inside the band only the small icon is visible, everything around it is transparent.
	minX, minY, maxX, maxY := n, n, -1, -1
	for y := frameBand; y < n-frameBand; y++ {
		for x := frameBand; x < n-frameBand; x++ {
			if alpha(x, y) != 0 {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
			}
		}
	}
	// a framed icon keeps a transparent gap to the band, an icon that fills the image touches it.
	if maxX < 0 || minX == frameBand || minY == frameBand || maxX == n-1-frameBand || maxY == n-1-frameBand {
		return nil
	}
	for _, k := range iconSizes {
		o := (n - k) / 2
		if k > n-2*frameBand {
			return nil
		}
		if minX >= o && minY >= o && maxX < o+k && maxY < o+k {
			return crop(img, o, k)
		}
	}
	return nil
}

// crop copies the square of side k at offset o on both axes.
func crop(img *Image, o, k int) *Image {
	out := &Image{W: k, H: k, Pix: make([]byte, k*k*4), Small: true}
	for y := 0; y < k; y++ {
		src := ((o+y)*img.W + o) * 4
		copy(out.Pix[y*k*4:(y+1)*k*4], img.Pix[src:src+k*4])
	}
	return out
}
