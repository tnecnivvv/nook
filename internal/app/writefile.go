package app

import "os"

// TmpExt ends the name of the temp file that WriteFile uses.
const TmpExt = ".tmp"

// WriteFile writes a temp file next to path and renames it.
// A crash leaves either the old or the new file.
func WriteFile(path string, data []byte) error {
	tmp := path + TmpExt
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
	return os.Rename(tmp, path)
}
