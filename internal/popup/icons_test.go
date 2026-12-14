package popup

import (
	"testing"

	"nook/internal/icon"
	"nook/internal/stack"
)

func TestIconCacheDrops(t *testing.T) {
	kept := iconKey{stack: "a", file: "Raft.url", size: 68}
	keys := []iconKey{
		kept,
		{stack: "a", file: "Raft.url", size: 54},
		{stack: "a", file: "Gone.url", size: 68},
		{stack: "b", file: "Gone.url", size: 68},
	}
	fill := func() *iconCache {
		c := &iconCache{images: map[iconKey]*icon.Image{}, asked: map[iconKey]bool{}}
		for _, k := range keys {
			c.images[k], c.asked[k] = &icon.Image{}, true
		}
		return c
	}
	pruned := fill()
	pruned.prune(&stack.Stack{ID: "a", Items: []stack.Item{{File: "Raft.url"}}}, 68)
	forgotten := fill()
	forgotten.forget("a")
	tests := []struct {
		name string
		c    *iconCache
		want []iconKey
	}{
		{"prune keeps the shortcuts of the stack at the size and other stacks", pruned, []iconKey{kept, keys[3]}},
		{"forget keeps only other stacks", forgotten, []iconKey{keys[3]}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if len(tt.c.images) != len(tt.want) || len(tt.c.asked) != len(tt.want) {
				t.Errorf("%d kept and %d loading, want %d", len(tt.c.images), len(tt.c.asked), len(tt.want))
			}
			for _, k := range tt.want {
				if tt.c.images[k] == nil || !tt.c.asked[k] {
					t.Errorf("%v is missing", k)
				}
			}
		})
	}
}
