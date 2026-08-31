package conf

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
	"ybub/models"
)

func fixtureConfig(t *testing.T) *ConfigManager {
	t.Helper()
	c, err := New(filepath.Join(t.TempDir(), "ybub.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.CreateServer(models.Server{ID: "s"}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		if err := c.CreateProject(models.Project{ID: id, ServerID: "s", Name: id}); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func TestConcurrentChangesPreserveBackupMetadata(t *testing.T) {
	c := fixtureConfig(t)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, id := range []string{"a", "b"} {
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 12; i++ {
				p, _ := c.GetProject(id)
				p.Name = fmt.Sprint(id, i)
				if err := c.UpdateProject(*p); err != nil {
					t.Error(err)
				}
			}
		}()
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 12; i++ {
				if err := c.RecordBackup(id, time.Now(), ""); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	reloaded, err := New(c.path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		p, _ := reloaded.GetProject(id)
		if p.Name != id+"11" || p.LastBackup == nil {
			t.Fatalf("lost update: %+v", p)
		}
	}
}

func TestFailedWritesLeaveMemoryAndDiskUnchanged(t *testing.T) {
	c := fixtureConfig(t)
	before, _ := os.ReadFile(c.path)
	originalWrite := c.writeFile
	c.writeFile = func(path string, data []byte) error {
		if path == c.path {
			return errors.New("injected disk failure")
		}
		return originalWrite(path, data)
	}
	for _, operation := range []func() error{
		func() error { p, _ := c.GetProject("a"); p.Name = "changed"; return c.UpdateProject(*p) },
		func() error { return c.RemoveServer("s") },
		func() error { return c.CreateServer(models.Server{ID: "new"}) },
	} {
		if err := operation(); err == nil {
			t.Fatal("write should fail")
		}
	}
	after, _ := os.ReadFile(c.path)
	if !bytes.Equal(before, after) {
		t.Fatal("failed write changed disk")
	}
	if len(c.ListServers()) != 1 || len(c.ListProjects()) != 2 {
		t.Fatal("failed write published mutation")
	}
	p, _ := c.GetProject("a")
	if p.Name != "a" {
		t.Fatal("failed edit changed memory")
	}
}

func TestReadSnapshotsAndMetadataAreOwned(t *testing.T) {
	c := fixtureConfig(t)
	now := time.Now()
	if err := c.RecordBackup("a", now, ""); err != nil {
		t.Fatal(err)
	}
	p, _ := c.GetProject("a")
	p.Name = "external"
	*p.LastBackup = time.Time{}
	list := c.ListProjects()
	list[0].Name = "external list"
	saved, _ := c.GetProject("a")
	if saved.Name != "a" || saved.LastBackup.IsZero() {
		t.Fatal("reader mutated internal data")
	}
	stale := *saved
	stale.LastBackup = nil
	if err := c.UpdateProject(stale); err != nil {
		t.Fatal(err)
	}
	saved, _ = c.GetProject("a")
	if saved.LastBackup == nil {
		t.Fatal("stale payload erased runtime metadata")
	}
}

func TestPrivatePermissionsAndPreviousSnapshot(t *testing.T) {
	c := fixtureConfig(t)
	for _, file := range []string{c.path, c.path + ".bak"} {
		if err := os.Chmod(file, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := New(c.path); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		for _, file := range []string{c.path, c.path + ".bak"} {
			info, err := os.Stat(file)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatalf("startup permissions for %s: info=%v err=%v", file, info, err)
			}
		}
	}
	before, _ := os.ReadFile(c.path)
	if err := c.RemoveProject("a"); err != nil {
		t.Fatal(err)
	}
	backup, _ := os.ReadFile(c.path + ".bak")
	if !bytes.Equal(before, backup) {
		t.Fatal("previous complete config not preserved")
	}
	for _, file := range []string{c.path, c.path + ".bak"} {
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
			t.Fatalf("permissions=%o", info.Mode().Perm())
		}
	}
}
