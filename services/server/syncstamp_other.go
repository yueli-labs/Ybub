//go:build !darwin && !linux

package server

import (
	"fmt"
	"os"
)

func localStamp(i os.FileInfo) string { return fmt.Sprintf("%d:%d", i.ModTime().UnixNano(), i.Mode()) }
