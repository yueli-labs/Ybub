package models

import (
	"errors"
	"path"
	"path/filepath"
	"strings"
)

type SyncPreview struct {
	RetainedFiles []SyncChange `json:"retainedFiles,omitempty"`
	Scan          SyncScan     `json:"scan"`
	Direction     string       `json:"direction"`
	Local         string       `json:"local"`
	Remote        string       `json:"remote"`
	Digest        string       `json:"digest"`
	Changes       []SyncChange `json:"changes"`
	Unchanged     int          `json:"unchanged"`
	Retained      int          `json:"retained"`
	Bytes         int64        `json:"bytes"`
}
type SyncScan struct {
	Mode         string `json:"mode"`
	LocalHashed  int    `json:"localHashed"`
	RemoteHashed int    `json:"remoteHashed"`
	LocalReused  int    `json:"localReused"`
	RemoteReused int    `json:"remoteReused"`
}
type SyncChange struct {
	ChangedOn string `json:"changedOn"`
	Path      string `json:"path"`
	Action    string `json:"action"`
	Bytes     int64  `json:"bytes"`
}
type RestoreTarget struct {
	Target   string `json:"target"`
	Database string `json:"database"`
	Archive  string `json:"archive"`
	Bytes    int64  `json:"bytes"`
	Digest   string `json:"digest"`
	SHA256   string `json:"-"`
}

func (p Project) ValidateSync() error {
	if p.SyncLocal == "" && p.SyncRemote == "" {
		return nil
	}
	local := filepath.Clean(p.SyncLocal)
	if !filepath.IsAbs(local) || filepath.Dir(local) == local || !path.IsAbs(p.SyncRemote) || path.Clean(p.SyncRemote) != p.SyncRemote || p.SyncRemote == "/" || strings.ContainsAny(p.SyncRemote, "\x00\r\n") {
		return errors.New("请指定本机与服务器上已有的绝对目录，不能选择磁盘根目录")
	}
	return nil
}
