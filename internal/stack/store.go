package stack

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	jsonName      = "stack.json"
	jsonTmp       = "stack.json.tmp"
	itemsDir      = "items"
	formatVersion = 2
)

var (
	errBroken       = errors.New("stack.json is broken")
	errNewerVersion = errors.New("stack.json is from a newer nook")
)

// file is the layout of stack.json.
type file struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
	Pos     *Pos   `json:"pos,omitempty"`
	Items   []Item `json:"items"`
}

func readFile(path string) (file, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return file{}, err
	}
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return file{}, fmt.Errorf("%w: %v", errBroken, err)
	}
	if f.Version > formatVersion {
		return file{}, errNewerVersion
	}
	return f, nil
}

// save writes stack.json through a temp file and a rename, so a crash leaves either the old or the new file.
func (s *Stack) save() error {
	items := s.Items
	if items == nil {
		items = []Item{}
	}
	data, err := json.MarshalIndent(file{Version: formatVersion, Name: s.Name, Pos: s.Pos, Items: items}, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, jsonTmp)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.dir, jsonName))
}

// moveBroken moves an unreadable stack.json to the broken folder as <id>-<time>.json.
func moveBroken(dir, id string) error {
	broken, err := BrokenDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(broken, 0o755); err != nil {
		return err
	}
	name := fmt.Sprintf("%s-%s.json", id, time.Now().Format("20060102-150405"))
	return os.Rename(filepath.Join(dir, jsonName), filepath.Join(broken, name))
}
