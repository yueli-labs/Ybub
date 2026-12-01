package conf

import (
	"errors"
	"github.com/robfig/cron/v3"
	"slices"
	"time"
	"ybub/models"
)

func (c *ConfigManager) ListProjects() []models.Project {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]models.Project, len(c.data.Projects))
	for i, p := range c.data.Projects {
		result[i] = cloneProject(p)
	}
	return result
}
func (c *ConfigManager) ListProjectsByServerID(id string) []models.Project {
	projects := c.ListProjects()
	return slices.DeleteFunc(projects, func(p models.Project) bool { return p.ServerID != id })
}
func (c *ConfigManager) GetProject(id string) (*models.Project, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	i, ok := findIndexByID(c.data.Projects, id, func(p models.Project) string { return p.ID })
	if !ok {
		return nil, errors.New("项目不存在")
	}
	p := cloneProject(c.data.Projects[i])
	return &p, nil
}
func nextBackup(p *models.Project) error {
	if err := p.ValidateSync(); err != nil {
		return err
	}
	if err := p.ValidateInspection(); err != nil {
		return err
	}
	p.NextBackup = nil
	if !p.EnableBackup {
		return nil
	}
	schedule, err := cron.ParseStandard(p.Schedule)
	if err != nil {
		return err
	}
	if p.BackupStatus == models.ProjectBackupStatusRunning {
		next := schedule.Next(time.Now())
		p.NextBackup = &next
	}
	return nil
}
func (c *ConfigManager) CreateProject(p models.Project) error {
	return c.change(func(d *configData) error {
		if p.ID == "" {
			return errors.New("项目 ID 不能为空")
		}
		if _, ok := findIndexByID(d.Projects, p.ID, func(p models.Project) string { return p.ID }); ok {
			return errors.New("项目 ID 已存在")
		}
		if _, ok := findIndexByID(d.Servers, p.ServerID, func(s models.Server) string { return s.ID }); !ok {
			return errors.New("服务器不存在")
		}
		p.LastBackup = nil
		p.LastBackupError = ""
		if err := nextBackup(&p); err != nil {
			return err
		}
		d.Projects = append(d.Projects, cloneProject(p))
		return nil
	})
}
func (c *ConfigManager) UpdateProject(p models.Project) error {
	return c.change(func(d *configData) error {
		i, ok := findIndexByID(d.Projects, p.ID, func(p models.Project) string { return p.ID })
		if !ok {
			return errors.New("项目不存在")
		}
		// Runtime metadata is never overwritten by a stale editor payload.
		p.ServerID = d.Projects[i].ServerID
		p.LastBackup = cloneTime(d.Projects[i].LastBackup)
		p.LastBackupError = d.Projects[i].LastBackupError
		if err := nextBackup(&p); err != nil {
			return err
		}
		d.Projects[i] = cloneProject(p)
		return nil
	})
}
func (c *ConfigManager) RecordBackup(id string, completed time.Time, failure string) error {
	return c.change(func(d *configData) error {
		i, ok := findIndexByID(d.Projects, id, func(p models.Project) string { return p.ID })
		if !ok {
			return errors.New("项目不存在")
		}
		p := &d.Projects[i]
		p.LastBackupError = failure
		if failure == "" {
			p.LastBackup = &completed
		}
		return nextBackup(p)
	})
}
func (c *ConfigManager) RemoveProject(id string) error {
	return c.change(func(d *configData) error {
		i, ok := findIndexByID(d.Projects, id, func(p models.Project) string { return p.ID })
		if !ok {
			return errors.New("项目不存在")
		}
		d.Projects = slices.Delete(d.Projects, i, i+1)
		return nil
	})
}
