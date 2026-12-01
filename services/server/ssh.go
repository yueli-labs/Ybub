package server

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/ssh"
	"golang.org/x/sync/errgroup"
	"io"
	"os"
	"path/filepath"
	"strings"
	"ybub/internal/credential"
	"ybub/internal/diagnostics"
	"ybub/models"
)

func (s *SSHService) TestConnection(server models.Server) error {
	ctx, cancel := context.WithTimeout(s.context(), connectTimeout)
	defer cancel()
	client, err := s.getSSHClient(ctx, server)
	if err != nil {
		return err
	}
	return client.Close()
}

func (s *SSHService) Execute(ctx context.Context, server models.Server, command, cwd string, output func(line string, stderr bool)) error {
	client, err := s.getSSHClient(ctx, server)
	if err != nil {
		return err
	}
	defer client.Close()
	return s.executeSession(client, command, cwd, output)
}

func (s *SSHService) executeSession(client *ssh.Client, command, cwd string, output func(string, bool)) error {
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	if cwd != "" {
		command = fmt.Sprintf("cd '%s' && %s", strings.ReplaceAll(cwd, "'", "'\\''"), command)
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		return err
	}
	if err := session.Start(command); err != nil {
		return err
	}
	var readers errgroup.Group
	read := func(r io.Reader, stderr bool) error {
		err := s.streamOutput(r, func(line string) { output(line, stderr) })
		if err != nil {
			_ = client.Close()
		}
		return err
	}
	readers.Go(func() error { return read(stdout, false) })
	readers.Go(func() error { return read(stderr, true) })
	waitErr := session.Wait()
	readErr := readers.Wait()
	if err := errors.Join(waitErr, readErr); err != nil {
		return err
	}
	return nil
}

func (s *SSHService) getSSHClient(ctx context.Context, server models.Server) (*ssh.Client, error) {
	address, err := endpoint(server)
	if err != nil {
		return nil, err
	}
	db, err := s.hostDB()
	if err != nil {
		return nil, err
	}
	config := &ssh.ClientConfig{User: server.Username, HostKeyCallback: db.HostKeyCallback(), HostKeyAlgorithms: db.HostKeyAlgorithms(address)}
	if server.IdentityFile != "" {
		identityPath := server.IdentityFile
		if strings.HasPrefix(identityPath, "~/") {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			identityPath = filepath.Join(home, identityPath[2:])
		}
		key, err := os.ReadFile(identityPath)
		if err != nil {
			return nil, err
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, diagnostics.With("SSH_LOGIN", err)
		}
		config.Auth = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	} else if server.CredentialRef != "" {
		password, err := credential.Read(server)
		if err != nil {
			return nil, err
		}
		config.Auth = []ssh.AuthMethod{ssh.Password(password)}
	} else {
		return nil, diagnostics.With("SSH_LOGIN", errors.New("必须提供密码或私钥"))
	}
	return dialSSH(ctx, address, config)
}

// Drain arbitrarily long lines with bounded memory; oversized lines are explicitly truncated.
func (s *SSHService) streamOutput(r io.Reader, callback func(string)) error {
	const maxLine = 256 * 1024
	reader := bufio.NewReaderSize(r, 32*1024)
	line := make([]byte, 0, 32*1024)
	truncated := false
	for {
		chunk, err := reader.ReadSlice('\n')
		n := min(len(chunk), maxLine-len(line))
		line = append(line, chunk[:n]...)
		truncated = truncated || n < len(chunk)
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if len(line) > 0 || truncated {
			text := strings.TrimSuffix(strings.TrimSuffix(string(line), "\n"), "\r")
			if truncated {
				text += " [单行超过 256 KiB，已截断]"
			}
			callback(text)
		}
		line = line[:0]
		truncated = false
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
