package servicecenter

import (
	"sync"
	"ybub/models"
	"ybub/services/conf"
	"ybub/services/scheduler"
	"ybub/services/server"

	"github.com/robfig/cron/v3"
)

type ServerCenter struct {
	mu        sync.Mutex
	conf      *conf.ConfigManager
	ssh       *server.SSHService
	scheduler *scheduler.SchedulerService
}

func New(conf *conf.ConfigManager,
	ssh *server.SSHService,
	scheduler *scheduler.SchedulerService) *ServerCenter {

	return &ServerCenter{
		conf:      conf,
		ssh:       ssh,
		scheduler: scheduler,
	}
}

func (sc *ServerCenter) CreateProjectWithScheduler(p models.Project) error {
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
	return sc.scheduler.AddTask(p, sc.ssh.BackupProjectData)
}

func (sc *ServerCenter) RemoveServer(id string) error {

	sc.mu.Lock()
	defer sc.mu.Unlock()
	projects := sc.conf.ListProjectsByServerID(id)
	if err := sc.conf.RemoveServer(id); err != nil {
		return err
	}
	for _, p := range projects {
		sc.scheduler.RemoveTask(p.ID)
	}
	return nil
}

func (sc *ServerCenter) RemoveProject(id string) (err error) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if err = sc.conf.RemoveProject(id); err != nil {
		return err
	}
	sc.scheduler.RemoveTask(id)
	return
}

func (sc *ServerCenter) UpdateProject(p models.Project) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if p.EnableBackup {
		if _, err := cron.ParseStandard(p.Schedule); err != nil {
			return err
		}
	}
	if err := sc.conf.UpdateProject(p); err != nil {
		return err
	}
	return sc.scheduler.AddTask(p, sc.ssh.BackupProjectData)
}

func (sc *ServerCenter) BackupProjectManually(p models.Project) error {
	return sc.ssh.BackupProjectData(p)
}
