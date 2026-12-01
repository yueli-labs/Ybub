package server

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sync/errgroup"
	"ybub/models"
)

// Terminal belongs to one desktop command. Its task ID is also the input address.
type Terminal struct {
	mu          sync.Mutex
	cols, rows  int
	session     *ssh.Session
	input       io.WriteCloser
	ready, done chan struct{}
}

func NewTerminal(cols, rows int) (*Terminal, error) {
	if err := validateDimensions(cols, rows); err != nil {
		return nil, err
	}
	return &Terminal{cols: cols, rows: rows, ready: make(chan struct{}), done: make(chan struct{})}, nil
}
func validateDimensions(cols, rows int) error {
	if cols < 2 || cols > 1000 || rows < 1 || rows > 500 {
		return errors.New("终端尺寸无效")
	}
	return nil
}
func (t *Terminal) Resize(cols, rows int) error {
	if err := validateDimensions(cols, rows); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.cols == cols && t.rows == rows {
		return nil
	}
	t.cols, t.rows = cols, rows
	if t.session == nil {
		return nil
	}
	return t.session.WindowChange(rows, cols)
}
func (t *Terminal) Write(ctx context.Context, data string) error {
	if len(data) > 64*1024 {
		return errors.New("单次终端输入过长")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.done:
		return errors.New("命令已结束")
	case <-t.ready:
	}
	_, err := io.WriteString(t.input, data)
	return err
}
func (t *Terminal) start(session *ssh.Session, command string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := session.RequestPty("xterm-256color", t.rows, t.cols, ssh.TerminalModes{ssh.ECHO: 1}); err != nil {
		return err
	}
	in, err := session.StdinPipe()
	if err != nil {
		return err
	}
	if err = session.Start(command); err != nil {
		return err
	}
	t.input, t.session = in, session
	close(t.ready)
	return nil
}
func (s *SSHService) ExecuteTerminal(ctx context.Context, host models.Server, command string, term *Terminal, output func(string)) error {
	defer close(term.done)
	client, err := s.getSSHClient(ctx, host)
	if err != nil {
		return err
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()
	stdout, err := session.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		return err
	}
	if err = term.start(session, command); err != nil {
		return err
	}
	var group errgroup.Group
	group.Go(func() error { return terminalOutput(stdout, output) })
	group.Go(func() error { return terminalOutput(stderr, output) })
	waitErr := session.Wait()
	return errors.Join(waitErr, group.Wait())
}

// A PTY redraw or password prompt can have no newline. Pass available UTF-8
// immediately, including CR and cursor controls, within the task chunk limit.
func terminalOutput(stream io.Reader, write func(string)) error {
	r := bufio.NewReaderSize(stream, 4096)
	var chunk strings.Builder
	for {
		c, _, err := r.ReadRune()
		if err != nil {
			if chunk.Len() > 0 {
				write(chunk.String())
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		chunk.WriteRune(c)
		if r.Buffered() == 0 || chunk.Len() >= 4096 {
			write(chunk.String())
			chunk.Reset()
		}
	}
}
