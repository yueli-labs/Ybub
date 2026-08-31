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
	"time"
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

func (s *SSHService) ExecCommand(server models.Server, commandID string, commands []string, cwd string) (result error) {
	if commandID == "" {
		return errors.New("命令 ID 不能为空")
	}
	ctx, cancel := context.WithTimeout(s.context(), 30*time.Minute)
	task := &runningTask{cancel: cancel}
	if _, loaded := s.cancelMap.LoadOrStore(commandID, task); loaded {
		cancel()
		return errors.New("命令 ID 正在使用")
	}
	defer func() { cancel(); s.cancelMap.CompareAndDelete(commandID, task) }()
	defer func() {
		if ctx.Err() != nil {
			result = fmt.Errorf("命令已取消或超时: %w", ctx.Err())
		}
	}()
	client, err := s.getSSHClient(ctx, server)
	if err != nil {
		return err
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()
	command := strings.Join(commands, " && ")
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
	read := func(r io.Reader, status models.Status) error {
		err := s.streamOutput(r, func(line string) { s.emitSSH(commandID, status, line) })
		if err != nil {
			_ = client.Close()
		}
		return err
	}
	readers.Go(func() error { return read(stdout, "stdout") })
	readers.Go(func() error { return read(stderr, "stderr") })
	waitErr := session.Wait()
	readErr := readers.Wait()
	if err := errors.Join(waitErr, readErr); err != nil {
		return err
	}
	if s.Emitter != nil {
		s.Emitter.EmitSshCompleted(commandID)
	}
	return nil
}

func (s *SSHService) emitSSH(id string, status models.Status, line string) {
	if s.Emitter != nil {
		s.Emitter.EmitSshOutput(id, status, line)
	}
}

func (s *SSHService) ExecProjectCommand(project models.Project, id string, commands []string) error {
	current, err := s.Config.GetProject(project.ID)
	if err != nil {
		return err
	}
	server, err := s.Config.GetServer(current.ServerID)
	if err != nil {
		return err
	}
	return s.ExecCommand(*server, id, commands, current.Path)
}
func (s *SSHService) ExecCommandByServerID(serverID, id, command string) error {
	server, err := s.Config.GetServer(serverID)
	if err != nil {
		return err
	}
	return s.ExecCommand(*server, id, []string{command}, "")
}
func (s *SSHService) StopCommand(id string) {
	if task, ok := s.cancelMap.Load(id); ok {
		task.(*runningTask).cancel()
	}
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
			return nil, err
		}
		config.Auth = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	} else if server.Password != "" {
		config.Auth = []ssh.AuthMethod{ssh.Password(server.Password)}
	} else {
		return nil, errors.New("必须提供密码或私钥")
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
