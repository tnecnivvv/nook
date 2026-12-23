// Package stack keeps nook's stacks on disk, one folder per stack.
package stack

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
)

// Item is one shortcut in a stack.
type Item struct {
	File   string `json:"file"`
	Origin string `json:"origin"`
}

// Pos is the top left of a tile in dip, counted from the work area of a monitor.
type Pos struct {
	Monitor string `json:"monitor"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
}

// Stack is one stack with its shortcuts in popup order.
type Stack struct {
	ID    string
	Name  string // can be empty
	Pos   *Pos   // nil until the tile has a position
	Items []Item
	dir   string
}

// Create makes an empty stack with a new random id.
func Create(name string) (*Stack, error) {
	root, err := Root()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	for range 5 {
		id := newID()
		dir := filepath.Join(root, id)
		// mkdir fails on a taken id.
		if err := os.Mkdir(dir, 0o755); errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		if err := os.Mkdir(filepath.Join(dir, itemsDir), 0o755); err != nil {
			return nil, err
		}
		s := &Stack{ID: id, Name: name, dir: dir}
		return s, s.save()
	}
	return nil, errors.New("no free stack id")
}

// newID returns 8 random hex characters.
func newID() string {
	// crypto/rand would reserve 32 mb of memory.
	return fmt.Sprintf("%08x", rand.Uint32())
}

// Load reads a stack and reconciles it with its items folder.
func Load(id string) (*Stack, error) {
	root, err := Root()
	if err != nil {
		return nil, err
	}
	s := &Stack{ID: id, dir: filepath.Join(root, id)}
	_ = os.Remove(filepath.Join(s.dir, jsonTmp))
	f, err := readFile(filepath.Join(s.dir, jsonName))
	switch {
	case err == nil:
		s.Name, s.Pos, s.Items = f.Name, f.Pos, f.Items
	case errors.Is(err, fs.ErrNotExist):
	case errors.Is(err, errBroken):
		if err := moveBroken(s.dir, id); err != nil {
			return nil, err
		}
		log.Printf("stack %s: %v, rebuilt from its folder", id, err)
	default:
		return nil, err
	}
	return s, s.Reconcile()
}

// All loads every stack; one that fails is left out and named in the error.
func All() ([]*Stack, error) {
	root, err := Root()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var stacks []*Stack
	var errs []error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// without an items folder it is left over from a cut off dissolve.
		if left := (&Stack{dir: filepath.Join(root, e.Name())}); !exists(filepath.Join(left.dir, itemsDir)) {
			if err := left.remove(); err != nil {
				errs = append(errs, fmt.Errorf("stack %s: %w", e.Name(), err))
			}
			continue
		}
		s, err := Load(e.Name())
		if err != nil {
			errs = append(errs, fmt.Errorf("stack %s: %w", e.Name(), err))
			continue
		}
		stacks = append(stacks, s)
	}
	return stacks, errors.Join(errs...)
}

// Reconcile matches the entries to the items folder and saves changes.
func (s *Stack) Reconcile() error {
	entries, err := os.ReadDir(filepath.Join(s.dir, itemsDir))
	if err != nil {
		return err
	}
	var files []string
	for _, e := range entries {
		if e.Type().IsRegular() && isShortcut(e.Name()) {
			files = append(files, e.Name())
		}
	}
	desk, err := userDesktop()
	if err != nil {
		return err
	}
	items, changed := reconcile(s.Items, files, desk)
	if !changed {
		return nil
	}
	s.Items = items
	return s.save()
}

// ItemPath returns the full path of the i-th shortcut in the stack's items folder.
func (s *Stack) ItemPath(i int) string {
	return filepath.Join(s.dir, itemsDir, s.Items[i].File)
}

// SetName stores a new name, empty is allowed; the old one stays on an error.
func (s *Stack) SetName(name string) error {
	old := s.Name
	s.Name = strings.TrimSpace(name)
	if err := s.save(); err != nil {
		s.Name = old
		return err
	}
	return nil
}

// SetPos stores the tile position in stack.json.
func (s *Stack) SetPos(p Pos) error {
	s.Pos = &p
	return s.save()
}
