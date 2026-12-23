package drop

import (
	"encoding/binary"
	"slices"
	"testing"
	"unicode/utf16"
)

// block builds a CF_HDROP block with text after the header.
func block(at, wide uint32, text string) []byte {
	b := make([]byte, headerSize)
	binary.LittleEndian.PutUint32(b, at)
	binary.LittleEndian.PutUint32(b[16:], wide)
	for _, c := range utf16.Encode([]rune(text)) {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return b
}

func TestParse(t *testing.T) {
	const a, umlaut = `C:\Users\x\Desktop\Raft.url`, `C:\Users\x\Desktop\Spiele für 🎮.lnk`
	tests := []struct {
		name string
		b    []byte
		want []string
	}{
		{"one file", block(headerSize, 1, a+"\x00\x00"), []string{a}},
		{"two files", block(headerSize, 1, a+"\x00"+umlaut+"\x00\x00"), []string{a, umlaut}},
		{"rest after the end", block(headerSize, 1, a+"\x00\x00junk\x00\x00"), []string{a}},
		{"gap after the header", block(headerSize+4, 1, "??"+a+"\x00\x00"), []string{a}},
		{"no file", block(headerSize, 1, "\x00"), nil},
		{"nothing", nil, nil},
		{"half a header", make([]byte, headerSize-1), nil},
		{"only a header", block(headerSize, 1, ""), nil},
		{"ansi", block(headerSize, 0, a+"\x00\x00"), nil},
		{"paths inside the header", block(4, 1, a+"\x00\x00"), nil},
		{"paths behind the block", block(5000, 1, a+"\x00\x00"), nil},
		{"offset of 4 gb", block(0xFFFFFFFF, 1, a+"\x00\x00"), nil},
		{"cut off in a path", block(headerSize, 1, a), nil},
		{"end of the list missing", block(headerSize, 1, a+"\x00"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parse(tt.b); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func FuzzParse(f *testing.F) {
	f.Add(block(headerSize, 1, "C:\\a.lnk\x00\x00"))
	f.Add(block(headerSize, 1, "C:\\a.lnk"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if slices.Contains(parse(b), "") {
			t.Error("empty path")
		}
	})
}
