package icon

import "testing"

func TestPremultiply(t *testing.T) {
	tests := []struct {
		name     string
		in, want [4]byte
	}{
		{"opaque", [4]byte{10, 100, 255, 255}, [4]byte{10, 100, 255, 255}},
		{"transparent", [4]byte{10, 100, 255, 0}, [4]byte{0, 0, 0, 0}},
		{"half", [4]byte{255, 100, 1, 128}, [4]byte{128, 50, 1, 128}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			px := tt.in
			premultiply(px[:])
			if px != tt.want {
				t.Fatalf("got %v, want %v", px, tt.want)
			}
		})
	}
}
