package stack

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"nook/internal/app"
)

const (
	jsonName      = "stack.json"
	jsonTmp       = jsonName + app.TmpExt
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

// save writes stack.json.
func (s *Stack) save() error {
	items := s.Items
	if items == nil {
		items = []Item{}
	}
	data, err := json.MarshalIndent(file{Version: formatVersion, Name: s.Name, Pos: s.Pos, Items: items}, "", "  ")
	if err != nil {
		return err
	}
	return app.WriteFile(filepath.Join(s.dir, jsonName), data)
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
