package icon

import (
	"errors"

	"nook/internal/win"
)

// fromBitmap copies a gdi bitmap into go memory, without the frame windows may draw around small icons.
func fromBitmap(bmp uintptr) (*Image, error) {
	w, h, err := win.BitmapSize(bmp)
	if err != nil {
		return nil, err
	}
	if w <= 0 || h <= 0 {
		return nil, errors.New("empty bitmap")
	}
	img := &Image{W: w, H: h, Pix: make([]byte, w*h*4)}
	if err := win.BitmapPixels(bmp, w, h, img.Pix); err != nil {
		return nil, err
	}
	if f := unframe(img); f != nil {
		img = f
	}
	premultiply(img.Pix)
	return img, nil
}

// premultiply scales every color by its alpha, as direct2d expects, since windows returns straight alpha here.
func premultiply(pix []byte) {
	for i := 0; i < len(pix); i += 4 {
		a := uint(pix[i+3])
		for j := i; j < i+3; j++ {
			pix[j] = byte((uint(pix[j])*a + 127) / 255)
		}
	}
}
