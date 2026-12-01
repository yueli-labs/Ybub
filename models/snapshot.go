package models

import "time"

type Snapshot struct {
	ID          string     `json:"id,omitempty"`
	Integrity   *Integrity `json:"integrity,omitempty"`
	ProjectID   string     `json:"projectId"`
	ProjectName string     `json:"projectName"`
	ServerID    string     `json:"serverId"`
	Source      string     `json:"source"`
	Completed   time.Time  `json:"completedAt"`
	Directory   string     `json:"directory,omitempty"`
}

type Integrity struct {
	Files       int64  `json:"files"`
	Bytes       int64  `json:"bytes"`
	IndexSHA256 string `json:"indexSha256"`
}
