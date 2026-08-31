package conf

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDefaultPathAndOverride(t *testing.T) {
	t.Setenv("YBUB_CONFIG", "")
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	got, err := DefaultPath()
	if err != nil || got != filepath.Join(base, "YBub", "ybub.yaml") {
		t.Fatalf("path=%q err=%v", got, err)
	}
	t.Setenv("YBUB_CONFIG", "portable/ybub.yaml")
	got, err = DefaultPath()
	want, _ := filepath.Abs("portable/ybub.yaml")
	if err != nil || got != want {
		t.Fatalf("override=%q err=%v", got, err)
	}
}

func TestConfigCreatesPrivateUserDirectoryAndStableBackupPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Application Support", "YBub", "ybub.yaml")
	cfg, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(path), "backups")
	if cfg.BackupDirectory() != want {
		t.Fatalf("backup path=%q, want %q", cfg.BackupDirectory(), want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("config permissions=%v", info.Mode())
	}
	if err := os.WriteFile(path, []byte("backup_dir: custom\nservers: []\nprojects: []\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = New(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BackupDirectory() != filepath.Join(filepath.Dir(path), "custom") {
		t.Fatalf("relative backup path=%q", cfg.BackupDirectory())
	}
	absolute := filepath.Join(t.TempDir(), "other-backups")
	if got := resolveBackupDir(path, absolute); got != absolute {
		t.Fatalf("absolute path changed: %q", got)
	}
}
