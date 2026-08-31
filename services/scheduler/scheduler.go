package scheduler

import (
	"sync"
	"ybub/models"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog/log"
)

type SchedulerService struct {
	mu          sync.Mutex
	Cron        *cron.Cron
	taskToEntry map[string]cron.EntryID
}

func New() *SchedulerService {
	return &SchedulerService{
		Cron:        cron.New(),
		taskToEntry: make(map[string]cron.EntryID),
	}
}

func (s *SchedulerService) AddTask(
	project models.Project,
	f func(project models.Project) error,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !project.EnableBackup || project.BackupStatus != models.ProjectBackupStatusRunning {
		s.removeTask(project.ID)
		return nil
	}
	schedule, err := cron.ParseStandard(project.Schedule)
	if err != nil {
		return err
	}
	s.removeTask(project.ID)
	p := project
	entryID := s.Cron.Schedule(schedule, cron.FuncJob(func() {
		if err := f(p); err != nil {
			log.Error().Err(err).Str("project", p.ID).Msg("自动备份失败")
		}
	}))
	s.taskToEntry[p.ID] = entryID
	return nil
}

func (s *SchedulerService) RemoveTask(projectID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeTask(projectID)
}

func (s *SchedulerService) removeTask(projectID string) {
	if entryID, ok := s.taskToEntry[projectID]; ok {
		s.Cron.Remove(entryID)
		delete(s.taskToEntry, projectID)
	}
}

func (s *SchedulerService) Start() {
	log.Info().Msg("定时任务已启动")
	s.Cron.Start()
}

func (s *SchedulerService) ServiceShutdown() error { s.Cron.Stop(); return nil }
