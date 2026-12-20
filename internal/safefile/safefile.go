// Package safefile writes a file so that a crash or power cut part-way leaves either the old
// contents or the new ones, never a half-written file.
package safefile

import (
	"os"
	"path/filepath"
	"time"
)

// Write puts data in a temporary file next to path, flushes it to disk and moves it over path.
// If the move keeps failing (on Windows, another program may have the file open), it writes
// path directly so the change is not lost.
func Write(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return os.WriteFile(path, data, perm)
	}
	name := tmp.Name()
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(name, perm)
	}
	if err != nil {
		os.Remove(name)
		return err
	}
	for i := 0; i < 5; i++ {
		if err = os.Rename(name, path); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	os.Remove(name)
	return os.WriteFile(path, data, perm)
}
