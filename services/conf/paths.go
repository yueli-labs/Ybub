package conf

import (
	"os"
	"path/filepath"
)

func (c *ConfigManager) Path() string { return c.path }

// DefaultPath does not depend on Finder's working directory or write into the .app.
// An explicit override keeps existing portable installations usable.
func DefaultPath() (string, error) {
	if configured := os.Getenv("YBUB_CONFIG"); configured != "" {
		return filepath.Abs(configured)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "YBub", "ybub.yaml"), nil
}

func resolveBackupDir(configPath, backupDir string) string {
	if backupDir == "" {
		backupDir = "backups"
	}
	if filepath.IsAbs(backupDir) {
		return backupDir
	}
	return filepath.Join(filepath.Dir(configPath), backupDir)
}
