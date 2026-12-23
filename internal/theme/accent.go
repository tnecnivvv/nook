package theme

import "golang.org/x/sys/windows/registry"

// RGB is an opaque color.
type RGB struct{ R, G, B uint8 }

// the shades windows uses for controls: a light one in the dark theme, a dark one in the light theme.
const (
	lightShade = 1
	darkShade  = 4
)

// Accent returns the accent color for controls in the dark or light theme.
// Note: the palette is not documented, without it the color is windows blue.
func Accent(dark bool) RGB {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Accent`, registry.QUERY_VALUE)
	if err != nil {
		return shade(nil, dark)
	}
	defer func() { _ = k.Close() }()
	palette, _, err := k.GetBinaryValue("AccentPalette")
	if err != nil {
		return shade(nil, dark)
	}
	return shade(palette, dark)
}

// shade picks a color from the palette, 8 shades of 4 bytes from light to dark.
func shade(palette []byte, dark bool) RGB {
	i, fallback := darkShade, RGB{R: 0x00, G: 0x67, B: 0xC0}
	if dark {
		i, fallback = lightShade, RGB{R: 0x4C, G: 0xC2, B: 0xFF}
	}
	if len(palette) != 32 {
		return fallback
	}
	c := palette[4*i:]
	return RGB{R: c[0], G: c[1], B: c[2]}
}
