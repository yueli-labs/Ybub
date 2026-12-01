package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
	"ybub/internal/diagnostics"

	"ybub/internal/safefile"
	"ybub/models"
)

const historyLimit = 64

// Keep an explicit allow-list for disk. Command text, its output and raw errors can contain credentials.
type receipt struct {
	RecoveryCode string     `json:"recoveryCode,omitempty"`
	SnapshotID   string     `json:"snapshotId,omitempty"`
	ID           string     `json:"id"`
	ServerID     string     `json:"serverId"`
	ProjectID    string     `json:"projectId,omitempty"`
	Target       string     `json:"target"`
	Kind         string     `json:"kind"`
	Title        string     `json:"title"`
	State        string     `json:"state"`
	Started      time.Time  `json:"started"`
	Finished     *time.Time `json:"finished,omitempty"`
}

// OpenJournal runs in native service startup, after single-instance ownership has been established.
func (r *Registry) OpenJournal(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.journal = path
	if err := safefile.Restrict(path); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved []receipt
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("无法读取任务记录: %w", err)
	}
	if len(saved) > historyLimit {
		return errors.New("任务记录超出历史容量")
	}
	interrupted := false
	for _, s := range saved {
		state := s.State
		if state == "running" || state == "cancelling" {
			state = "interrupted"
			s.RecoveryCode = "TASK_INTERRUPTED"
			interrupted = true
		}
		r.revision++
		r.history = append(r.history, &entry{task: models.Task{ID: s.ID, SnapshotID: s.SnapshotID, ServerID: s.ServerID, ProjectID: s.ProjectID, Target: s.Target, Kind: s.Kind, Title: s.Title, State: state, Started: s.Started, Finished: s.Finished, Archived: true, Recovery: diagnostics.Lookup(s.RecoveryCode), Revision: r.revision}})
	}
	if interrupted {
		return r.checkpoint()
	}
	return nil
}

// Called with the registry lock held, only at the start and end of work.
func (r *Registry) checkpoint() error {
	if r.journal == "" {
		return nil
	}
	records := make([]receipt, 0, len(r.history))
	for _, entry := range r.history {
		t := entry.task
		title := t.Title
		if t.Kind == "ssh" {
			title = "SSH 命令"
		}
		code := ""
		if t.Recovery != nil {
			code = t.Recovery.Code
		}
		records = append(records, receipt{RecoveryCode: code, ID: t.ID, SnapshotID: t.SnapshotID, ServerID: t.ServerID, ProjectID: t.ProjectID, Target: t.Target, Kind: t.Kind, Title: title, State: t.State, Started: t.Started, Finished: t.Finished})
	}
	data, err := json.Marshal(records)
	if err == nil {
		err = safefile.Write(r.journal, data)
	}
	if err != nil {
		err = diagnostics.With("JOURNAL", fmt.Errorf("任务记录写入失败: %w", err))
	}
	r.writeErr = err
	return err
}
