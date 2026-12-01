package server

import (
	"fmt"
	"os"
	"syscall"
)

func localStamp(i os.FileInfo) string {
	s := i.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d:%d:%d:%d", s.Dev, s.Ino, s.Ctimespec.Sec, s.Ctimespec.Nsec, i.ModTime().UnixNano())
}
