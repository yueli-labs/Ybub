package conf

import (
	"fmt"
	"go.yaml.in/yaml/v4"
	"os"
	"path/filepath"
	"sync"
	"time"
	"ybub/internal/safefile"
	"ybub/models"
)

type configData struct {
	BackupDir string           `yaml:"backup_dir"`
	Servers   []models.Server  `yaml:"servers"`
	Projects  []models.Project `yaml:"projects"`
}

// ConfigManager owns the data. Readers receive copies; failed writes never publish changes.
type ConfigManager struct {
	mu        sync.RWMutex
	path      string
	data      configData
	writeFile func(string, []byte) error
}

func New(path string) (*ConfigManager, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	for _, privateFile := range []string{path, path + ".bak"} {
		if err := safefile.Restrict(privateFile); err != nil {
			return nil, err
		}
	}
	c := &ConfigManager{path: path, writeFile: safefile.Write}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		// YAML also accepts the old JSON configuration format.
		if err := yaml.Unmarshal(data, &c.data); err != nil {
			return nil, fmt.Errorf("读取配置失败（可从 %s.bak 恢复）: %w", path, err)
		}
	}
	c.data.BackupDir = resolveBackupDir(path, c.data.BackupDir)
	if c.data.Servers == nil {
		c.data.Servers = []models.Server{}
	}
	if c.data.Projects == nil {
		c.data.Projects = []models.Project{}
	}
	if os.IsNotExist(err) {
		if err := c.Save(); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *ConfigManager) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.persist(c.data)
}

func (c *ConfigManager) BackupDirectory() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.BackupDir
}

func (c *ConfigManager) KnownHostsPath() string {
	return filepath.Join(filepath.Dir(c.path), "known_hosts")
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
func cloneProject(p models.Project) models.Project {
	p.LastBackup, p.NextBackup = cloneTime(p.LastBackup), cloneTime(p.NextBackup)
	return p
}
func cloneServer(s models.Server) models.Server {
	s.LastConnected = cloneTime(s.LastConnected)
	return s
}

func (d configData) clone() configData {
	result := configData{BackupDir: d.BackupDir, Servers: make([]models.Server, len(d.Servers)), Projects: make([]models.Project, len(d.Projects))}
	for i, s := range d.Servers {
		result.Servers[i] = cloneServer(s)
	}
	for i, p := range d.Projects {
		result.Projects[i] = cloneProject(p)
	}
	return result
}

func (c *ConfigManager) change(edit func(*configData) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := c.data.clone()
	if err := edit(&next); err != nil {
		return err
	}
	if err := c.persist(next); err != nil {
		return err
	}
	c.data = next
	return nil
}

// Called only under the write lock. Preserve a valid previous snapshot before replacement.
func (c *ConfigManager) persist(next configData) error {
	data, err := yaml.Marshal(next)
	if err != nil {
		return err
	}
	if _, err := os.Stat(c.path); err == nil {
		previous, err := yaml.Marshal(c.data)
		if err != nil {
			return err
		}
		if err := c.writeFile(c.path+".bak", previous); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return c.writeFile(c.path, data)
}
