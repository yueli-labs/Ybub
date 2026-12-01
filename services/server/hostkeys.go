package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"ybub/internal/diagnostics"
	"ybub/internal/safefile"
	"ybub/models"

	"github.com/skeema/knownhosts"
	"golang.org/x/crypto/ssh"
	xknownhosts "golang.org/x/crypto/ssh/knownhosts"
)

const connectTimeout = 15 * time.Second

var errInspected = errors.New("host key inspected")

func endpoint(server models.Server) (string, error) {
	host := strings.TrimSpace(server.Host)
	if host == "" || strings.ContainsAny(host, "\r\n\t ,") || server.Port < 1 || server.Port > 65535 {
		return "", errors.New("SSH 地址或端口无效")
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(server.Port)), nil
}

// Read the application trust store plus existing OpenSSH trust, without changing the latter.
func (s *SSHService) hostDB() (*knownhosts.HostKeyDB, error) {
	if s.Config == nil {
		return nil, errors.New("SSH 配置不可用")
	}
	s.hostMu.Lock()
	defer s.hostMu.Unlock()
	return s.hostDBLocked()
}
func (s *SSHService) hostDBLocked() (*knownhosts.HostKeyDB, error) {
	file := s.Config.KnownHostsPath()
	if _, err := os.Stat(file); os.IsNotExist(err) {
		if err := safefile.Write(file, nil); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if err := safefile.Restrict(file); err != nil {
		return nil, err
	}
	files := []string{file}
	for _, file := range s.knownHostsFiles {
		if _, err := os.Stat(file); err == nil {
			files = append(files, file)
		}
	}
	return knownhosts.NewDB(files...)
}

// The returned transport stays bound to ctx, including after the handshake deadline is cleared.
func dialSSH(ctx context.Context, address string, config *ssh.ClientConfig) (*ssh.Client, error) {
	raw, err := (&net.Dialer{Timeout: connectTimeout}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(connectTimeout)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	if err := raw.SetDeadline(deadline); err != nil {
		raw.Close()
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = raw.Close() })
	conn, chans, reqs, err := ssh.NewClientConn(raw, address, config)
	if err != nil {
		stop()
		raw.Close()
		return nil, diagnostics.With("SSH_LOGIN", err)
	}
	if err := raw.SetDeadline(time.Time{}); err != nil {
		stop()
		conn.Close()
		return nil, err
	}
	return ssh.NewClient(conn, chans, reqs), nil
}

func (s *SSHService) probeHostKey(server models.Server) (models.HostKeyInfo, ssh.PublicKey, net.Addr, error) {
	info := models.HostKeyInfo{Host: server.Host, Port: server.Port}
	address, err := endpoint(server)
	if err != nil {
		return info, nil, nil, err
	}
	db, err := s.hostDB()
	if err != nil {
		return info, nil, nil, err
	}
	ctx, cancel := context.WithTimeout(s.context(), connectTimeout)
	defer cancel()
	var key ssh.PublicKey
	var remote net.Addr
	var verification error
	config := &ssh.ClientConfig{User: server.Username, HostKeyAlgorithms: db.HostKeyAlgorithms(address), HostKeyCallback: func(host string, addr net.Addr, k ssh.PublicKey) error {
		key, remote = k, addr
		info.Algorithm, info.Fingerprint = k.Type(), ssh.FingerprintSHA256(k)
		verification = db.HostKeyCallback()(host, addr, k)
		switch {
		case verification == nil:
			info.Status = "trusted"
		case knownhosts.IsHostUnknown(verification):
			info.Status = "unknown"
		case knownhosts.IsHostKeyChanged(verification):
			info.Status = "changed"
		default:
			return verification
		}
		// Stop before sending passwords or public-key authentication attempts.
		return errInspected
	}}
	client, err := dialSSH(ctx, address, config)
	if client != nil {
		client.Close()
	}
	if !errors.Is(err, errInspected) {
		return info, nil, nil, err
	}
	return info, key, remote, nil
}

func (s *SSHService) InspectHostKey(server models.Server) (models.HostKeyInfo, error) {
	info, _, _, err := s.probeHostKey(server)
	return info, err
}

// ConfirmHostKey accepts only the exact fingerprint explicitly confirmed in the UI.
// A known host's changed or revoked key cannot be replaced through this API.
func (s *SSHService) ConfirmHostKey(server models.Server, fingerprint string) error {
	info, key, remote, err := s.probeHostKey(server)
	if err != nil {
		return err
	}
	if fingerprint == "" || info.Fingerprint != fingerprint {
		return errors.New("主机指纹已变化，请重新核对")
	}
	address, err := endpoint(server)
	if err != nil {
		return err
	}
	s.hostMu.Lock()
	defer s.hostMu.Unlock()
	db, err := s.hostDBLocked()
	if err != nil {
		return err
	}
	err = db.HostKeyCallback()(address, remote, key)
	if err == nil {
		return nil
	}
	if !knownhosts.IsHostUnknown(err) {
		return fmt.Errorf("已知主机密钥不匹配，拒绝覆盖: %w", err)
	}
	file := s.Config.KnownHostsPath()
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}
	data = append(data, []byte(xknownhosts.Line([]string{address}, key)+"\n")...)
	return safefile.Write(file, data)
}
