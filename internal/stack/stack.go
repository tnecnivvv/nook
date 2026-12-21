// Package stack keeps nook's stacks on disk: one folder per stack with the moved shortcuts and a stack.json.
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

// Pos is where a stack's tile sits: a monitor name such as \\.\DISPLAY1 and the tile's top left corner in dip, counted from the top left of that monitor's work area.
type Pos struct {
	Monitor string `json:"monitor"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
}

// Stack is one stack: its id, an optional name, its tile position if it was ever moved and its shortcuts in popup order.
type Stack struct {
	ID    string
	Name  string
	Pos   *Pos
	Items []Item
	dir   string
}

var (
	// ErrNotShortcut is returned for anything other than a .lnk or .url file.
	ErrNotShortcut = errors.New("only .lnk and .url files can go into a stack")
	// ErrPublicDesktop is returned for shortcuts on the desktop all users share.
	ErrPublicDesktop = errors.New("shortcuts from the public desktop can't go into a stack yet")
	// ErrNotDesktop is returned for files that are not on the user's desktop.
	ErrNotDesktop = errors.New("only shortcuts from the desktop can go into a stack")
)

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
		// mkdir fails on an existing folder, so a taken id is caught without a separate check.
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
	// ids only have to differ, and crypto/rand would reserve 32 MB of memory for every nook process.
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

// All loads every stack; a stack that fails to load is left out and reported in the error.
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
		// a stack without its items folder holds no shortcuts, it is left over when nook was ended in the middle of dissolving.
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

// Reconcile matches the entries to the items folder and saves only if something changed.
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

// Add moves a shortcut from the user's desktop into the stack and returns the name it got there.
func (s *Stack) Add(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || !isShortcut(path) {
		return "", ErrNotShortcut
	}
	dir := filepath.Dir(path)
	if pub, err := publicDesktop(); err == nil && sameDir(dir, pub) {
		return "", ErrPublicDesktop
	}
	desk, err := userDesktop()
	if err != nil {
		return "", err
	}
	if !sameDir(dir, desk) {
		return "", ErrNotDesktop
	}
	items := filepath.Join(s.dir, itemsDir)
	name := freeName(filepath.Base(path), func(n string) bool { return exists(filepath.Join(items, n)) })
	// the file moves first; if nook stops before the save, reconcile picks the file up on the next start.
	if err := move(path, filepath.Join(items, name)); err != nil {
		return "", err
	}
	s.Items = append(s.Items, Item{File: name, Origin: dir})
	return name, s.save()
}

// ItemPath returns the full path of the i-th shortcut in the stack's items folder.
func (s *Stack) ItemPath(i int) string {
	return filepath.Join(s.dir, itemsDir, s.Items[i].File)
}

// SetName stores a new name without the spaces around it and keeps the old one when saving fails; an empty name is allowed.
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
