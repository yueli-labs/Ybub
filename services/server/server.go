package server

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"ybub/services/conf"
	"ybub/services/emitter"
)

type runningTask struct{ cancel context.CancelFunc }

type SSHService struct {
	Config          *conf.ConfigManager
	Emitter         *emitter.Emitter
	root            context.Context
	cancel          context.CancelFunc
	cancelMap       sync.Map
	backups         sync.Map
	hostMu          sync.Mutex
	knownHostsFiles []string
}

func New(cfg *conf.ConfigManager, e *emitter.Emitter) *SSHService {
	ctx, cancel := context.WithCancel(context.Background())
	service := &SSHService{Config: cfg, Emitter: e, root: ctx, cancel: cancel}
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
