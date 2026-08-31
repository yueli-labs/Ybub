package conf

import (
	"errors"
	"slices"
	"ybub/models"
)

func (c *ConfigManager) ListServers() []models.Server {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]models.Server, len(c.data.Servers))
	for i, s := range c.data.Servers {
		result[i] = cloneServer(s)
	}
	return result
}
func (c *ConfigManager) GetServer(id string) (*models.Server, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	i, ok := findIndexByID(c.data.Servers, id, func(s models.Server) string { return s.ID })
	if !ok {
		return nil, errors.New("服务器不存在")
	}
	s := cloneServer(c.data.Servers[i])
	return &s, nil
}
func (c *ConfigManager) CreateServer(s models.Server) error {
	return c.change(func(d *configData) error {
		if s.ID == "" {
			return errors.New("服务器 ID 不能为空")
		}
		if _, ok := findIndexByID(d.Servers, s.ID, func(s models.Server) string { return s.ID }); ok {
			return errors.New("服务器 ID 已存在")
		}
		d.Servers = append(d.Servers, cloneServer(s))
		return nil
	})
}
func (c *ConfigManager) UpdateServer(id string, s models.Server) error {
	return c.change(func(d *configData) error {
		i, ok := findIndexByID(d.Servers, id, func(s models.Server) string { return s.ID })
		if !ok {
			return errors.New("服务器不存在")
		}
		s.ID = id
		d.Servers[i] = cloneServer(s)
		return nil
	})
}

// RemoveServer removes the server and all its projects in one durable change.
func (c *ConfigManager) RemoveServer(id string) error {
	return c.change(func(d *configData) error {
		i, ok := findIndexByID(d.Servers, id, func(s models.Server) string { return s.ID })
		if !ok {
			return errors.New("服务器不存在")
		}
		d.Servers = slices.Delete(d.Servers, i, i+1)
		d.Projects = slices.DeleteFunc(d.Projects, func(p models.Project) bool { return p.ServerID == id })
		return nil
	})
}
