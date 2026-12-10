package tile

import (
	"testing"

	"nook/internal/d2d"
	"nook/internal/win"
)

func TestGrid(t *testing.T) {
	tests := []struct {
		name             string
		size             int32
		first, mid, last win.Rect
	}{
		{"100 %", 88, win.Rect{Left: 12, Top: 12, Right: 30, Bottom: 30}, win.Rect{Left: 35, Top: 35, Right: 53, Bottom: 53}, win.Rect{Left: 58, Top: 58, Right: 76, Bottom: 76}},
		{"125 %", 110, win.Rect{Left: 16, Top: 16, Right: 38, Bottom: 38}, win.Rect{Left: 44, Top: 44, Right: 66, Bottom: 66}, win.Rect{Left: 72, Top: 72, Right: 94, Bottom: 94}},
		{"150 %", 132, win.Rect{Left: 18, Top: 18, Right: 45, Bottom: 45}, win.Rect{Left: 52, Top: 52, Right: 79, Bottom: 79}, win.Rect{Left: 86, Top: 86, Right: 113, Bottom: 113}},
		{"200 %", 176, win.Rect{Left: 25, Top: 25, Right: 60, Bottom: 60}, win.Rect{Left: 70, Top: 70, Right: 105, Bottom: 105}, win.Rect{Left: 115, Top: 115, Right: 150, Bottom: 150}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cells := grid(tt.size)
			if cells[0] != tt.first || cells[4] != tt.mid || cells[8] != tt.last {
				t.Errorf("cells 0, 4, 8 = %v %v %v, want %v %v %v", cells[0], cells[4], cells[8], tt.first, tt.mid, tt.last)
			}
			if cells[2].Top != cells[0].Top || cells[6].Left != cells[0].Left {
				t.Errorf("cells not in rows: %v", cells)
			}
		})
	}
}

func TestIconRect(t *testing.T) {
	cell := win.Rect{Left: 12, Top: 12, Right: 30, Bottom: 30}
	tests := []struct {
		name string
		w, h int
		want d2d.RectF
	}{
		{"fits exactly", 18, 18, d2d.RectF{Left: 12, Top: 12, Right: 30, Bottom: 30}},
		{"smaller, centered", 16, 16, d2d.RectF{Left: 13, Top: 13, Right: 29, Bottom: 29}},
		{"odd gap rounds down", 15, 15, d2d.RectF{Left: 13, Top: 13, Right: 28, Bottom: 28}},
		{"larger, shrunk", 36, 36, d2d.RectF{Left: 12, Top: 12, Right: 30, Bottom: 30}},
		{"wide, shrunk to width", 36, 18, d2d.RectF{Left: 12, Top: 16, Right: 30, Bottom: 25}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := iconRect(cell, tt.w, tt.h); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
