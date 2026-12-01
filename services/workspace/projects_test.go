package workspace

import (
	"os"
	"path/filepath"
	"testing"
	"ybub/internal/tasks"
	"ybub/models"
	"ybub/services/conf"
	"ybub/services/scheduler"
	"ybub/services/server"
)

func TestBackupPlanLifecycle(t *testing.T) {
	cfg, err := conf.New(filepath.Join(t.TempDir(), "ybub.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.CreateServer(models.Server{ID: "server"}); err != nil {
		t.Fatal(err)
	}
	sched := scheduler.New()
	center := New(cfg, &server.SSHService{}, sched, tasks.New(nil))
	p := models.Project{ID: "project", ServerID: "server", Name: "Project", EnableBackup: true, Schedule: "0 2 * * *", BackupStatus: models.ProjectBackupStatusRunning}
	if err := center.CreateProject(p); err != nil {
		t.Fatal(err)
	}
	if len(sched.Cron.Entries()) != 1 {
		t.Fatal("enabled backup missing")
	}
	oldID := sched.Cron.Entries()[0].ID
	p.Schedule = "invalid"
	if err := center.UpdateProject(p); err == nil {
		t.Fatal("invalid schedule accepted")
	}
	if sched.Cron.Entries()[0].ID != oldID || cfg.ListProjects()[0].Schedule != "0 2 * * *" {
		t.Fatal("invalid update changed active plan")
	}
	p.Schedule = "0 3 * * *"
	if err := center.UpdateProject(p); err != nil {
		t.Fatal(err)
	}
	if len(sched.Cron.Entries()) != 1 || sched.Cron.Entries()[0].ID == oldID {
		t.Fatal("schedule not replaced")
	}
	p.BackupStatus = models.ProjectBackupStatusStopped
	if err := center.UpdateProject(p); err != nil {
		t.Fatal(err)
	}
	if len(sched.Cron.Entries()) != 0 {
		t.Fatal("paused backup remains scheduled")
	}
	p.BackupStatus = models.ProjectBackupStatusRunning
	if err := center.UpdateProject(p); err != nil {
		t.Fatal(err)
	}
	if len(sched.Cron.Entries()) != 1 {
		t.Fatal("resume failed")
	}
	if err := center.RemoveServer("server"); err != nil {
		t.Fatal(err)
	}
	if len(sched.Cron.Entries()) != 0 || len(cfg.ListProjects()) != 0 {
		t.Fatal("server removal left backup plans")
	}
}

func TestStartupSkipsDisabledAndPausedBackups(t *testing.T) {
	sched := scheduler.New()
	for _, p := range []models.Project{
		{ID: "disabled", EnableBackup: false},
		{ID: "paused", EnableBackup: true, BackupStatus: models.ProjectBackupStatusStopped},
	} {
		if err := sched.AddTask(p, func(models.Project) error { t.Fatal("inactive backup ran"); return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if len(sched.Cron.Entries()) != 0 {
		t.Fatal("inactive backups scheduled")
	}
}

func TestFailedServerRemovalPreservesSchedule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ybub.yaml")
	cfg, err := conf.New(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.CreateServer(models.Server{ID: "s"}); err != nil {
		t.Fatal(err)
	}
	sched := scheduler.New()
	center := New(cfg, &server.SSHService{}, sched, tasks.New(nil))
	p := models.Project{ID: "p", ServerID: "s", EnableBackup: true, Schedule: "0 2 * * *", BackupStatus: models.ProjectBackupStatusRunning}
	if err := center.CreateProject(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := center.RemoveServer("s"); err == nil {
		t.Fatal("expected injected write failure")
	}
	if len(cfg.ListServers()) != 1 || len(cfg.ListProjects()) != 1 || len(sched.Cron.Entries()) != 1 {
		t.Fatal("failed removal changed config or schedule")
	}
}
