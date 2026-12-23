package stack

import (
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strings"

	"nook/internal/win"
)

var (
	// errDeclined marks shortcuts that stay because the admin question was declined.
	errDeclined = errors.New("the admin question was declined")
	// errNotFetched is returned for a public shortcut that windows did not move.
	errNotFetched = errors.New("not moved from the public desktop")
)

// Fetched holds what [Stack.Fetch] did with each path.
type Fetched map[string]fetched

type fetched struct {
	name string // in the stack, empty when it was not moved
	err  error
}

// mover moves files into dir under new names, in tests without windows.
type mover func(dir string, paths, names []string) error

// NeedsFetch reports whether a shortcut lies on the public desktop.
func NeedsFetch(paths []string) bool {
	d, err := findDesktops()
	return err == nil && slices.ContainsFunc(paths, d.isPublic)
}

// Fetch moves the shortcuts of the public desktop into the stack's folder.
// It waits for the admin question of windows, which shows in front of owner.
// It changes only files, so it can run on another thread; AddAll adds them.
func (s *Stack) Fetch(owner uintptr, paths []string) Fetched {
	d, err := findDesktops()
	if err != nil {
		log.Printf("stack %s fetch: %v", s.ID, err)
		return nil
	}
	return s.fetch(paths, d, func(dir string, paths, names []string) error {
		return win.MoveInto(owner, dir, paths, names)
	})
}

// fetch is Fetch with d as the desktops and move for the files.
func (s *Stack) fetch(paths []string, d desktops, move mover) Fetched {
	items := filepath.Join(s.dir, itemsDir)
	got, taken := Fetched{}, map[string]bool{}
	var from, names []string
	for _, p := range paths {
		if !d.isPublic(p) {
			continue
		}
		if err := d.check(p); err != nil {
			got[p] = fetched{err: err}
			continue
		}
		name := freeName(filepath.Base(p), func(n string) bool {
			return taken[strings.ToLower(n)] || exists(filepath.Join(items, n))
		})
		taken[strings.ToLower(name)] = true
		from, names = append(from, p), append(names, name)
	}
	if len(from) == 0 {
		return got
	}
	err := move(items, from, names)
	if err != nil {
		log.Printf("stack %s fetch: %v", s.ID, err)
	}
	for i, p := range from {
		// the folders tell what happened, an error can come after some moves.
		switch {
		case !exists(p) && exists(filepath.Join(items, names[i])):
			got[p] = fetched{name: names[i]}
		case errors.Is(err, win.ErrStopped):
			got[p] = fetched{err: errDeclined}
		case err != nil:
			got[p] = fetched{err: err}
		default:
			got[p] = fetched{err: errNotFetched}
		}
	}
	return got
}

// isPublic reports whether path lies on the public desktop.
func (d desktops) isPublic(path string) bool {
	return d.public != "" && sameDir(filepath.Dir(path), d.public)
}

// addFetched adds a shortcut that Fetch moved and returns its name.
func (s *Stack) addFetched(path string, d desktops, got Fetched) (string, error) {
	f, ok := got[path]
	if !ok {
		return "", errNotFetched
	}
	if f.name == "" {
		return "", f.err
	}
	// reconcile can have found the file before.
	if slices.ContainsFunc(s.Items, func(it Item) bool { return strings.EqualFold(it.File, f.name) }) {
		return f.name, nil
	}
	// back on the user's desktop it needs no admin rights.
	s.Items = append(s.Items, Item{File: f.name, Origin: d.user})
	return f.name, s.save()
}
