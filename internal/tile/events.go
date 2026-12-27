package tile

import "nook/internal/stack"

// Events is what the tiles tell the popup.
type Events interface {
	// Open runs when a tile is clicked.
	Open(t *Tile)
	// Hovered runs when the mouse comes onto a tile.
	Hovered(t *Tile)
	// Close runs before a menu opens on a tile or windows asks for admin rights.
	Close()
	// Checked runs when shortcuts of a tile got new states.
	Checked(t *Tile)
	// Filled runs when shortcuts went into a stack.
	Filled()
	// Dissolved runs when a stack and its tile are gone.
	Dissolved(s *stack.Stack)
}
