package icon

import (
	"bytes"
	"testing"
)

// square returns a transparent n x n image.
func square(n int) *Image {
	return &Image{W: n, H: n, Pix: make([]byte, n*n*4)}
}

// fill sets every pixel in [x0, x1) x [y0, y1) to gray v with alpha a.
func fill(img *Image, x0, y0, x1, y1 int, v, a byte) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := (y*img.W + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = v, v, v, a
		}
	}
}

// framed returns a 64 px image with a frame in the outer band and nothing inside it, like windows draws for small icons.
func framed() *Image {
	img := square(64)
	fill(img, 0, 0, 64, 64, 200, 60)
	fill(img, frameBand, frameBand, 64-frameBand, 64-frameBand, 0, 0)
	return img
}

// framedWith returns framed with an opaque square from lo to hi on both axes.
func framedWith(lo, hi int) func() *Image {
	return func() *Image {
		img := framed()
		fill(img, lo, lo, hi, hi, 9, 255)
		return img
	}
}

func TestUnframe(t *testing.T) {
	tests := []struct {
		name string
		img  func() *Image
		want int // side of the cut icon, 0 when unframe returns nil
	}{
		{"not square", func() *Image { return &Image{W: 64, H: 32, Pix: make([]byte, 64*32*4)} }, 0},
		{"too small", func() *Image { return square(2 * frameBand) }, 0},
		{"no frame", func() *Image { img := square(64); fill(img, 24, 24, 40, 40, 9, 255); return img }, 0},
		{"frame only", framed, 0},
		{"16 in 64", framedWith(24, 40), 16},
		{"32 in 64", framedWith(16, 48), 32},
		{"touches the band", framedWith(frameBand, 64-frameBand), 0},
		{"fits no size", framedWith(7, 57), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unframe(tt.img())
			if tt.want == 0 {
				if got != nil {
					t.Fatalf("got %dx%d, want nil", got.W, got.H)
				}
				return
			}
			if got == nil {
				t.Fatalf("got nil, want %dx%d", tt.want, tt.want)
			}
			if got.W != tt.want || got.H != tt.want || !got.Small {
				t.Fatalf("got %dx%d small=%v, want %dx%d small=true", got.W, got.H, got.Small, tt.want, tt.want)
			}
			if !bytes.Equal(got.Pix, bytes.Repeat([]byte{9, 9, 9, 255}, tt.want*tt.want)) {
				t.Fatal("cut icon has pixels from outside the icon")
			}
		})
	}
}

// TestUnframeEdges puts single dots into a framed picture: the cut has to hold all of them, and none may touch the band of the frame.
func TestUnframeEdges(t *testing.T) {
	tests := []struct {
		name string
		side int
		dots [][2]int
		want int // side of the cut, 0 for none
	}{
		{"corners of the 32 square", 96, [][2]int{{32, 32}, {63, 63}}, 32},
		{"one left of it", 96, [][2]int{{31, 48}, {48, 48}}, 40},
		{"one above it", 96, [][2]int{{48, 31}, {48, 48}}, 40},
		{"one right of it", 96, [][2]int{{48, 48}, {64, 48}}, 40},
		{"one below it", 96, [][2]int{{48, 48}, {48, 64}}, 40},
		{"largest that fits", 60, [][2]int{{7, 30}, {52, 30}}, 48},
		{"touches the band on the left", 60, [][2]int{{6, 30}}, 0},
		{"touches the band at the top", 60, [][2]int{{30, 6}}, 0},
		{"touches the band on the right", 60, [][2]int{{53, 30}}, 0},
		{"touches the band at the bottom", 60, [][2]int{{30, 53}}, 0},
		{"empty", 60, nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := &Image{W: tt.side, H: tt.side, Pix: make([]byte, tt.side*tt.side*4)}
			for i := range tt.side {
				for _, at := range [][2]int{{i, 0}, {i, tt.side - 1}, {0, i}, {tt.side - 1, i}} {
					img.Pix[(at[1]*tt.side+at[0])*4+3] = 40
				}
			}
			for _, d := range tt.dots {
				img.Pix[(d[1]*tt.side+d[0])*4+3] = 255
			}
			got := 0
			if out := unframe(img); out != nil {
				got = out.W
			}
			if got != tt.want {
				t.Errorf("cut %d, want %d", got, tt.want)
			}
		})
	}
}
