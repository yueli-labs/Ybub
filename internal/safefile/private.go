// Package safefile persists private application data using cross-platform atomic replacement.
package safefile

import (
	"bytes"
	"fmt"
	"github.com/natefinch/atomic"
	"os"
)

func Restrict(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("private file must be a regular file: %s", path)
	}
	return os.Chmod(path, 0600)
}

func Write(path string, data []byte) error {
	// atomic.WriteFile preserves existing permissions, so restrict them first.
	if err := Restrict(path); err != nil {
		return err
	}
	return atomic.WriteFile(path, bytes.NewReader(data))
}
