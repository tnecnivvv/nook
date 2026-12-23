package theme

import "testing"

func TestShade(t *testing.T) {
	palette := make([]byte, 32)
	for i := range palette {
		palette[i] = byte(i)
	}
	tests := []struct {
		name    string
		palette []byte
		dark    bool
		want    RGB
	}{
		{"dark", palette, true, RGB{4, 5, 6}},
		{"light", palette, false, RGB{16, 17, 18}},
		{"missing, dark", nil, true, RGB{0x4C, 0xC2, 0xFF}},
		{"too short, light", palette[:20], false, RGB{0x00, 0x67, 0xC0}},
	}
	for _, tt := range tests {
		if got := shade(tt.palette, tt.dark); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
