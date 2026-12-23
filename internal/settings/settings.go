// Package settings keeps what nook remembers besides the stacks.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"nook/internal/app"
)

// Settings is the content of settings.json.
type Settings struct {
	// AutostartDecided is set once nook or the user chose about the start with windows.
	AutostartDecided bool `json:"autostartDecided"`
}

// Path returns where settings.json is, also when it does not exist.
func Path() (string, error) {
	dir, err := app.DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// Load reads the settings, without a file they are all at their default.
func Load() (Settings, error) {
	path, err := Path()
	if err != nil {
		return Settings{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("settings.json is broken: %w", err)
	}
	return s, nil
}

// Save writes the settings and creates the data folder when it is missing.
func (s Settings) Save() error {
	path, err := Path()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return app.WriteFile(path, data)
}
