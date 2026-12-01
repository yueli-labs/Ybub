//go:build !windows

package agentbridge

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// A short path also works with long home directories and different client TMPDIR settings.
func socketPath(id string, create bool) (string, error) {
	uid := os.Geteuid()
	dir := fmt.Sprintf("/tmp/ybub-mcp-%d", uid)
	if create {
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || int(stat.Uid) != uid || info.Mode().Perm() != 0700 {
		return "", errors.New("MCP 通道目录仅可由当前用户访问")
	}
	return filepath.Join(dir, id+".sock"), nil
}

func listenLocal(id string) (net.Listener, error) {
	path, err := socketPath(id, true)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("MCP 通道路径已被占用: %s", path)
		}
		conn, dialErr := net.DialTimeout("unix", path, time.Second)
		if dialErr == nil {
			conn.Close()
			return nil, errors.New("此配置的 MCP 通道已运行")
		}
		if !errors.Is(dialErr, syscall.ECONNREFUSED) {
			return nil, dialErr
		}
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return net.Listen("unix", path)
}

func dialLocal(ctx context.Context, id string) (net.Conn, error) {
	path, err := socketPath(id, false)
	if err != nil {
		return nil, err
	}
	return (&net.Dialer{}).DialContext(ctx, "unix", path)
}
