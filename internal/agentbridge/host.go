// Package agentbridge connects local MCP clients to the running desktop workspace.
package agentbridge

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/application"
	"ybub/internal/tasks"
	"ybub/services/conf"
	"ybub/services/workspace"
)

type Host struct {
	config   *conf.ConfigManager
	server   *mcp.Server
	mu       sync.Mutex
	parent   context.Context
	listener net.Listener
	cancel   context.CancelFunc
	issue    string
	workers  sync.WaitGroup
}

func NewHost(config *conf.ConfigManager, workspace *workspace.Workspace, jobs *tasks.Registry) *Host {
	return &Host{config: config, server: newServer(workspace, jobs)}
}

func profileID(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(canonical)))[:24], nil
}

// Wails starts this service after the workspace and stops it before the task registry.
func (h *Host) ServiceStartup(parent context.Context, _ application.ServiceOptions) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.parent = parent
	if h.config.MCPEnabled() {
		// Surface a listener error in settings, where the operator can retry.
		if err := h.enableLocked(); err != nil {
			h.issue = err.Error()
		}
	}
	return nil
}

type Settings struct {
	Enabled    bool   `json:"enabled"`
	Listening  bool   `json:"listening"`
	Issue      string `json:"issue"`
	Executable string `json:"executable"`
	ConfigPath string `json:"configPath"`
}

func (h *Host) Settings() (Settings, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	exe, err := os.Executable()
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		Enabled: h.config.MCPEnabled(), Listening: h.listener != nil, Issue: h.issue,
		Executable: exe, ConfigPath: h.config.Path(),
	}, nil
}

func (h *Host) SetEnabled(enabled bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.parent == nil || h.parent.Err() != nil {
		return errors.New("桌面服务尚未就绪")
	}
	if enabled {
		if err := h.enableLocked(); err != nil {
			h.issue = err.Error()
			return err
		}
	} else {
		if h.config.MCPEnabled() {
			if err := h.config.SetMCPEnabled(false); err != nil {
				return err
			}
		}
		h.stopLocked()
	}
	h.issue = ""
	return nil
}

func (h *Host) enableLocked() error {
	if h.listener != nil {
		return nil
	}
	id, err := profileID(h.config.Path())
	if err != nil {
		return err
	}
	listener, err := listenLocal(id)
	if err != nil {
		return fmt.Errorf("打开 MCP 本机通道: %w", err)
	}
	if !h.config.MCPEnabled() {
		if err := h.config.SetMCPEnabled(true); err != nil {
			listener.Close()
			return err
		}
	}
	ctx, cancel := context.WithCancel(h.parent)
	h.listener, h.cancel = listener, cancel
	h.workers.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				h.mu.Lock()
				if h.listener == listener {
					h.stopLocked()
					h.issue = err.Error()
				}
				h.mu.Unlock()
				return
			}
			h.workers.Go(func() {
				defer conn.Close()
				stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
				defer stop()
				_ = h.server.Run(ctx, &mcp.IOTransport{Reader: conn, Writer: conn, MaxLineLength: 128 << 10})
			})
		}
	})
	return nil
}

func (h *Host) stopLocked() {
	if h.listener != nil {
		h.cancel()
		h.listener.Close()
		h.listener, h.cancel = nil, nil
	}
}

func (h *Host) ServiceShutdown() error {
	h.mu.Lock()
	h.parent = nil
	h.stopLocked()
	h.mu.Unlock()
	h.workers.Wait()
	return nil
}

// Proxy is the stdio entry point. The desktop process remains the sole owner of SSH and jobs.
func Proxy(path string) error {
	id, err := profileID(path)
	if err != nil {
		return fmt.Errorf("请先打开使用此配置的 YBub: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := dialLocal(ctx, id)
	if err != nil {
		return fmt.Errorf("无法连接 YBub，请打开使用同一配置的新版桌面应用: %w", err)
	}
	defer conn.Close()
	go func() {
		_, err := io.Copy(conn, os.Stdin)
		if err == nil {
			if half, ok := conn.(interface{ CloseWrite() error }); ok && half.CloseWrite() == nil {
				return
			}
		}
		_ = conn.Close()
	}()
	_, err = io.Copy(os.Stdout, conn)
	if errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}
