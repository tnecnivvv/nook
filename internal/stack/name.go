package stack

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

const (
	// maxName is the longest file name windows allows, in utf16 units.
	maxName = 255
	// maxTries ends the search for a free number when a folder reports every name as taken.
	maxTries = 1000
)

// freeName returns name, or "base (n).ext" with the smallest n from 2 that taken reports as free; a base that gets too long is cut and ends with dots.
func freeName(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 2; n < maxTries; n++ {
		end := fmt.Sprintf(" (%d)%s", n, ext)
		if c := shorten(base, maxName-utf16Len(end)) + end; !taken(c) {
			return c
		}
	}
	// the move fails on the taken name, so the shortcut stays where it is and the error gets reported.
	return name
}

// shorten cuts s to at most limit utf16 units, with dots at the end when something is missing.
func shorten(s string, limit int) string {
	if utf16Len(s) <= limit {
		return s
	}
	n := 1 // the dots
	for i, r := range s {
		if n += utf16.RuneLen(r); n > limit {
			s = s[:i]
			break
		}
	}
	return strings.TrimRight(s, " ") + "…"
}

func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }
