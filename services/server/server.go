package server

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"ybub/services/conf"
)

type SSHService struct {
	Config *conf.ConfigManager

	root   context.Context
	cancel context.CancelFunc

	backups         sync.Map
	syncLocks       sync.Map
	hostMu          sync.Mutex
	knownHostsFiles []string
}

func New(cfg *conf.ConfigManager) *SSHService {
	ctx, cancel := context.WithCancel(context.Background())
	service := &SSHService{Config: cfg, root: ctx, cancel: cancel}
	if home, err := os.UserHomeDir(); err == nil {
		service.knownHostsFiles = []string{filepath.Join(home, ".ssh", "known_hosts")}
	}
	return service
}
func (s *SSHService) context() context.Context {
	if s.root == nil {
		return context.Background()
	}
	return s.root
}
func (s *SSHService) ServiceShutdown() error {
	if s.cancel != nil {
		s.cancel()
	}
	return nil
}
