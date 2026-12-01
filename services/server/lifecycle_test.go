package server

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"github.com/pkg/sftp"
	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"ybub/internal/snapshot"
	"ybub/models"
	"ybub/services/conf"
)

type sshFixture struct {
	server models.Server
	mu     sync.Mutex
	signer ssh.Signer
	auth   atomic.Int32
}

func (f *sshFixture) rotate(t *testing.T) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.signer = signer
	f.mu.Unlock()
}
func newSSHFixture(t *testing.T) *sshFixture {
	t.Helper()
	f := &sshFixture{}
	f.rotate(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	f.server = models.Server{ID: "s", Name: "local fixture", Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Username: "fixture", Password: "fixture-only"}
	go func() {
		for {
			raw, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer raw.Close()
				_ = raw.SetDeadline(time.Now().Add(10 * time.Second))
				cfg := &ssh.ServerConfig{PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { f.auth.Add(1); return nil, nil }}
				f.mu.Lock()
				cfg.AddHostKey(f.signer)
				f.mu.Unlock()
				conn, chans, reqs, err := ssh.NewServerConn(raw, cfg)
				if err != nil {
					return
				}
				defer conn.Close()
				go ssh.DiscardRequests(reqs)
				for incoming := range chans {
					if incoming.ChannelType() != "session" {
						incoming.Reject(ssh.UnknownChannelType, "fixture only")
						continue
					}
					channel, requests, err := incoming.Accept()
					if err != nil {
						continue
					}
					go func() {
						defer channel.Close()
						for request := range requests {
							switch request.Type {
							case "subsystem":
								request.Reply(true, nil)
								srv, err := sftp.NewServer(channel, sftp.ReadOnly())
								if err == nil {
									srv.Serve()
									srv.Close()
								}
								return
							case "exec":
								request.Reply(true, nil)
								io.WriteString(channel, strings.Repeat("x", 70*1024)+"\n")
								io.WriteString(channel.Stderr(), "last stderr\n")
								channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
								return
							default:
								request.Reply(false, nil)
							}
						}
					}()
				}
			}()
		}
	}()
	return f
}
func testService(t *testing.T, f *sshFixture) *SSHService {
	t.Helper()
	keyring.MockInit()
	cfg, err := conf.New(filepath.Join(t.TempDir(), "ybub.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.CreateServer(f.server); err != nil {
		t.Fatal(err)
	}
	saved, err := cfg.GetServer(f.server.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.server.CredentialRef = saved.CredentialRef
	s := New(cfg)
	s.knownHostsFiles = nil
	t.Cleanup(func() { s.ServiceShutdown() })
	return s
}
func trustFixture(t *testing.T, s *SSHService, f *sshFixture) {
	t.Helper()
	info, err := s.InspectHostKey(f.server)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmHostKey(f.server, info.Fingerprint); err != nil {
		t.Fatal(err)
	}
}

func TestHostTrustRequiresConfirmationAndRejectsChange(t *testing.T) {
	f := newSSHFixture(t)
	s := testService(t, f)
	if err := s.TestConnection(f.server); err == nil {
		t.Fatal("untrusted connection succeeded")
	}
	info, err := s.InspectHostKey(f.server)
	if err != nil || info.Status != "unknown" {
		t.Fatalf("probe=%+v err=%v", info, err)
	}
	if f.auth.Load() != 0 {
		t.Fatal("credentials sent before trust")
	}
	if err := s.ConfirmHostKey(f.server, "SHA256:wrong"); err == nil {
		t.Fatal("wrong fingerprint accepted")
	}
	if err := s.ConfirmHostKey(f.server, info.Fingerprint); err != nil {
		t.Fatal(err)
	}
	if err := s.TestConnection(f.server); err != nil {
		t.Fatal(err)
	}
	if f.auth.Load() == 0 {
		t.Fatal("trusted authentication did not run")
	}
	f.rotate(t)
	changed, err := s.InspectHostKey(f.server)
	if err != nil || changed.Status != "changed" {
		t.Fatalf("changed=%+v err=%v", changed, err)
	}
	if err := s.ConfirmHostKey(f.server, changed.Fingerprint); err == nil {
		t.Fatal("changed key was replaced")
	}
	if err := s.TestConnection(f.server); err == nil {
		t.Fatal("changed key connected")
	}
}

func TestCancelDuringHandshakeIsIdempotent(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		raw, err := listener.Accept()
		if err == nil {
			accepted <- raw
		}
	}()
	f := &sshFixture{server: models.Server{ID: "s", Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Username: "fixture", Password: "fixture-only"}}
	s := testService(t, f)
	done := make(chan error, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { done <- s.Execute(ctx, f.server, "never run", "", func(string, bool) {}) }()
	select {
	case raw := <-accepted:
		defer raw.Close()
	case <-time.After(3 * time.Second):
		t.Fatal("no connection")
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); cancel() }()
	}
	wg.Wait()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancel should fail command")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("handshake was not cancelled")
	}
}

func TestLongOutputAndCommandCompletion(t *testing.T) {
	s := &SSHService{}
	var lines []string
	if err := s.streamOutput(strings.NewReader(strings.Repeat("x", 70*1024)+"\nend\n"), func(line string) { lines = append(lines, line) }); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || len(lines[0]) != 70*1024 || lines[1] != "end" {
		t.Fatal("long output lost")
	}
	lines = nil
	if err := s.streamOutput(strings.NewReader(strings.Repeat("x", 1024*1024)+"\nend\n"), func(line string) { lines = append(lines, line) }); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || !strings.Contains(lines[0], "已截断") || lines[1] != "end" {
		t.Fatal("oversized output was not drained")
	}
	f := newSSHFixture(t)
	s = testService(t, f)
	trustFixture(t, s, f)
	if err := s.Execute(t.Context(), f.server, "fixture output", "", func(string, bool) {}); err != nil {
		t.Fatal(err)
	}
}

func TestBackupSnapshotsDoNotCollideAndFailuresAreNotPublished(t *testing.T) {
	f := newSSHFixture(t)
	s := testService(t, f)
	trustFixture(t, s, f)
	source := t.TempDir()
	for _, id := range []string{"a", "b"} {
		dir := filepath.Join(source, id)
		os.Mkdir(dir, 0700)
		os.WriteFile(filepath.Join(dir, "shared.txt"), []byte(id), 0600)
		p := models.Project{ID: id, ServerID: "s", Name: "../same-name", DataPath: dir}
		if err := s.Config.CreateProject(p); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Backup(t.Context(), p, func(string) {}); err != nil {
			t.Fatal(err)
		}
	}
	var contents []string
	var manifests int
	err := filepath.WalkDir(s.Config.BackupDirectory(), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(entry.Name(), ".incomplete-") {
			t.Error("incomplete snapshot retained")
		}
		if entry.Name() == "manifest.json" {
			manifests++
			dir := filepath.Dir(path)
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var m models.Snapshot
			if err := json.Unmarshal(b, &m); err != nil {
				return err
			}
			if m.Integrity == nil || m.Integrity.Files != 1 || m.Integrity.Bytes != 1 {
				t.Fatal("incorrect snapshot summary")
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				return err
			}
			defer root.Close()
			if err := snapshot.Verify(t.Context(), root, *m.Integrity); err != nil {
				return err
			}
			original, err := root.ReadFile("data/shared.txt")
			if err != nil {
				return err
			}
			if err := root.WriteFile("data/shared.txt", []byte("x"), 0600); err != nil {
				return err
			}
			if snapshot.Verify(t.Context(), root, *m.Integrity) == nil {
				t.Fatal("same-size corruption was accepted")
			}
			if err := root.WriteFile("data/shared.txt", original, 0600); err != nil {
				return err
			}
		}
		if entry.Name() == "shared.txt" {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			contents = append(contents, string(b))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if manifests != 2 || len(contents) != 2 || contents[0] == contents[1] {
		t.Fatalf("mixed backups: manifests=%d contents=%v", manifests, contents)
	}
	p, _ := s.Config.GetProject("a")
	previous := *p.LastBackup
	p.DataPath = filepath.Join(source, "missing")
	if err := s.Config.UpdateProject(*p); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Backup(t.Context(), *p, func(string) {}); err == nil {
		t.Fatal("missing source succeeded")
	}
	p, _ = s.Config.GetProject("a")
	if p.LastBackupError == "" || !p.LastBackup.Equal(previous) {
		t.Fatal("failed backup metadata incorrect")
	}
	filepath.WalkDir(s.Config.BackupDirectory(), func(_ string, entry os.DirEntry, err error) error {
		if err == nil && strings.HasPrefix(entry.Name(), ".incomplete-") {
			t.Error("failed snapshot published")
		}
		return err
	})
}
