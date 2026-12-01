package tasks

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
	"ybub/internal/diagnostics"

	"github.com/google/uuid"
	"ybub/models"
)

// Registry owns all asynchronous remote work for the lifetime of the desktop process.
type Registry struct {
	mu       sync.Mutex
	journal  string
	writeErr error
	history  []*entry
	revision int64
	workers  sync.WaitGroup
	closed   bool
	notify   func()
	timer    *time.Timer
}

type entry struct {
	task   models.Task
	key    string
	bytes  int
	cancel context.CancelFunc
}

type Result struct {
	Observation *models.Observation
	SnapshotID  string
}

type Work func(context.Context, func(string)) (Result, error)

func New(notify func()) *Registry { return &Registry{notify: notify} }

func (r *Registry) touch(e *entry) {
	r.revision++
	e.task.Revision = r.revision
	r.notifyLater()
}

func (r *Registry) Invalidate() { r.mu.Lock(); defer r.mu.Unlock(); r.notifyLater() }

func (r *Registry) notifyLater() {
	if r.notify != nil && r.timer == nil && !r.closed {
		r.timer = time.AfterFunc(100*time.Millisecond, func() {
			r.mu.Lock()
			r.timer = nil
			closed := r.closed
			r.mu.Unlock()
			if !closed {
				r.notify()
			}
		})
	}
}

func (r *Registry) Start(task models.Task, key string, timeout time.Duration, work Work) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return "", errors.New("应用正在退出")
	}
	active := 0
	for _, item := range r.history {
		if item.cancel == nil {
			continue
		}
		active++
		if key != "" && item.key == key {
			return "", diagnostics.With("TASK_BUSY", errors.New("此操作正在进行"))
		}
	}
	if active >= 12 {
		return "", diagnostics.With("TASK_BUSY", errors.New("并行任务已满，请等候正在运行的任务完成"))
	}
	previous := r.history
	r.history = slices.Clone(previous)
	if len(r.history) >= historyLimit {
		i := slices.IndexFunc(r.history, func(item *entry) bool { return item.cancel == nil })
		r.history = slices.Delete(r.history, i, i+1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	task.ID, task.Started, task.State = uuid.NewString(), time.Now(), "running"
	e := &entry{task: task, key: key, cancel: cancel}
	r.history = append(r.history, e)
	if err := r.checkpoint(); err != nil {
		r.history = previous
		cancel()
		return "", err
	}
	r.touch(e)
	r.workers.Add(1)
	go func() {
		defer r.workers.Done()
		defer cancel()
		result, err := work(ctx, func(line string) { r.append(e, line) })
		r.mu.Lock()
		defer r.mu.Unlock()
		switch {
		case err == nil:
			e.task.State = "success"
		case ctx.Err() == context.DeadlineExceeded:
			e.task.State = "timeout"
		case ctx.Err() == context.Canceled:
			e.task.State = "cancelled"
		default:
			e.task.State = "failed"
		}
		if err != nil {
			e.task.Error = err.Error()
			e.task.Recovery = diagnostics.Describe(err, task.Kind)
			if ctx.Err() != nil {
				e.task.Recovery = diagnostics.Describe(ctx.Err(), task.Kind)
			}
		}
		now := time.Now()
		e.task.Finished, e.task.Observation, e.cancel = &now, result.Observation, nil
		if result.SnapshotID != "" {
			e.task.SnapshotID = result.SnapshotID
		}
		r.checkpoint()
		r.touch(e)
	}()
	return task.ID, nil
}

func (r *Registry) append(e *entry, line string) {
	if len(line) > 8192 {
		line = strings.ToValidUTF8(line[:8192], string(utf8.RuneError)) + " …"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	e.task.Output = append(e.task.Output, line)
	e.bytes += len(line)
	for len(e.task.Output) > 1000 || e.bytes > 128*1024 {
		e.bytes -= len(e.task.Output[0])
		e.task.Output[0] = ""
		e.task.Output = e.task.Output[1:]
		e.task.OutputOffset++
	}
	r.touch(e)
}

func (r *Registry) Changes(after int64) models.TaskChanges {
	r.mu.Lock()
	defer r.mu.Unlock()
	delta := models.TaskChanges{Revision: r.revision, IDs: []string{}, Changed: []models.Task{}}
	if r.writeErr != nil {
		delta.JournalError = r.writeErr.Error()
	}
	for _, e := range r.history {
		delta.IDs = append(delta.IDs, e.task.ID)
		if e.task.Revision <= after {
			continue
		}
		task := e.task
		task.Output = slices.Clone(task.Output)
		delta.Changed = append(delta.Changed, task)
	}
	return delta
}

// Only project operations are visible through the agent interface. Shell commands
// belong to a server's interactive terminal and never enter these results.
func (r *Registry) ProjectHistory(id string) []models.Task {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := []models.Task{}
	for i := len(r.history) - 1; i >= 0; i-- {
		task := r.history[i].task
		if task.ProjectID != "" && task.ProjectID == id {
			task.Output = nil
			result = append(result, task)
		}
	}
	return result
}

func (r *Registry) ProjectTask(id string) (models.Task, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.history {
		if e.task.ProjectID != "" && e.task.ID == id {
			task := e.task
			task.Output = nil
			return task, true
		}
	}
	return models.Task{}, false
}

// Busy covers starts and cancellation until the worker has actually exited.
func (r *Registry) Busy(serverID, projectID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.ContainsFunc(r.history, func(e *entry) bool {
		return e.cancel != nil && ((serverID != "" && e.task.ServerID == serverID) || (projectID != "" && e.task.ProjectID == projectID))
	})
}

func (r *Registry) Cancel(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.history {
		if e.task.ID == id && e.cancel != nil {
			e.task.State = "cancelling"
			e.cancel()
			r.touch(e)
			return
		}
	}
}

func (r *Registry) Shutdown() {
	r.mu.Lock()
	r.closed = true
	if r.timer != nil {
		r.timer.Stop()
	}
	for _, e := range r.history {
		if e.cancel != nil {
			e.cancel()
		}
	}
	r.mu.Unlock()
	r.workers.Wait()
}
