package workspace

import (
	"errors"
	"sync"
	"sync/atomic"
	"ybub/internal/tasks"
	"ybub/models"
	"ybub/services/conf"
	"ybub/services/scheduler"
	"ybub/services/server"

	"github.com/robfig/cron/v3"
)

type Workspace struct {
	terminals     map[string]*server.Terminal
	uploadPending atomic.Bool
	observed      map[string]models.Observation
	jobs          *tasks.Registry
	mu            sync.Mutex
	conf          *conf.ConfigManager
	ssh           *server.SSHService
	scheduler     *scheduler.SchedulerService
}

func New(conf *conf.ConfigManager,
	ssh *server.SSHService,
	scheduler *scheduler.SchedulerService, jobs *tasks.Registry) *Workspace {

	return &Workspace{
		terminals: make(map[string]*server.Terminal),
		observed:  make(map[string]models.Observation), jobs: jobs, conf: conf,
		ssh:       ssh,
		scheduler: scheduler,
	}
}

func (sc *Workspace) CreateProject(p models.Project) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if p.EnableBackup {
		if _, err := cron.ParseStandard(p.Schedule); err != nil {
			return err
		}
	}
	if err := sc.conf.CreateProject(p); err != nil {
		return err
	}
	return sc.scheduler.AddTask(p, sc.scheduleBackup)
}

func (sc *Workspace) RemoveServer(id string) error {

	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.jobs.Busy(id, "") {
		return errors.New("请先等待该服务器的任务结束")
	}
	projects := sc.conf.ListProjectsByServerID(id)
	if err := sc.conf.RemoveServer(id); err != nil {
		return err
	}
	for _, p := range projects {
		delete(sc.observed, p.ID)
		sc.jobs.Invalidate()
		sc.scheduler.RemoveTask(p.ID)
	}
	return nil
}

func (sc *Workspace) RemoveProject(id string) (err error) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.jobs.Busy("", id) {
		return errors.New("请先等待项目任务结束")
	}
	if err = sc.conf.RemoveProject(id); err != nil {
		return err
	}
	delete(sc.observed, id)
	sc.jobs.Invalidate()
	sc.scheduler.RemoveTask(id)
	return
}

func (sc *Workspace) UpdateProject(p models.Project) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if p.EnableBackup {
		if _, err := cron.ParseStandard(p.Schedule); err != nil {
			return err
		}
	}
	old, err := sc.conf.GetProject(p.ID)
	if err != nil {
		return err
	}
	targetChanged := old.Path != p.Path || old.InspectOnly != p.InspectOnly || (p.InspectOnly && old.Name != p.Name)
	moved := targetChanged || old.DataPath != p.DataPath || !old.DatabaseBackup.Equal(p.DatabaseBackup) || old.SyncLocal != p.SyncLocal || old.SyncRemote != p.SyncRemote || old.RecoveryKey != p.RecoveryKey
	if moved && sc.jobs.Busy("", p.ID) {
		return errors.New("请先等待项目任务结束再修改目录")
	}
	if err := sc.conf.UpdateProject(p); err != nil {
		return err
	}
	if targetChanged {
		delete(sc.observed, p.ID)
		sc.jobs.Invalidate()
	}
	return sc.scheduler.AddTask(p, sc.scheduleBackup)
}
