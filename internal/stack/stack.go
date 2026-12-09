// Package stack keeps nook's stacks on disk: one folder per stack with the moved shortcuts and a stack.json.
package stack

// Item is one shortcut in a stack.
type Item struct {
	File   string `json:"file"`
	Origin string `json:"origin"`
}
