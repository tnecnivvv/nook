package stack

import (
	"fmt"
	"path/filepath"
	"strings"
)

// freeName returns name, or "base (n).ext" with the smallest n from 2 that taken reports as free.
func freeName(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 2; ; n++ {
		if c := fmt.Sprintf("%s (%d)%s", base, n, ext); !taken(c) {
			return c
		}
	}
}
