package models

import (
	"errors"
	"filippo.io/age/agessh"
	"regexp"
	"slices"
	"time"
)

type ProjectStatus string

const (
	ProjectStatusRunning       ProjectStatus = "running"
	ProjectStatusStopped       ProjectStatus = "stopped"
	ProjectStatusError         ProjectStatus = "error"
	ProjectBackupStatusRunning ProjectStatus = "running"
	ProjectBackupStatusStopped ProjectStatus = "stopped"
	ProjectBackupStatusError   ProjectStatus = "error"
)

type Project struct {
	SyncLocal      string          `json:"syncLocal,omitempty" yaml:"syncLocal,omitempty"`
	SyncRemote     string          `json:"syncRemote,omitempty" yaml:"syncRemote,omitempty"`
	RecoveryKey    string          `json:"recoveryKey,omitempty" yaml:"recoveryKey,omitempty"`
	DatabaseBackup *DatabaseBackup `json:"databaseBackup,omitempty" yaml:"databaseBackup,omitempty"`
	InspectOnly    bool            `json:"inspectOnly" yaml:"inspectOnly,omitempty"`
	ID             string          `json:"id" yaml:"id"`
	ServerID       string          `json:"serverId" yaml:"serverId"`
	Name           string          `json:"name" yaml:"name"`
	Path           string          `json:"path" yaml:"path"`
	Status         ProjectStatus   `json:"status" yaml:"status"`
	DataPath       string          `json:"dataPath,omitempty" yaml:"dataPath,omitempty"`

	EnableBackup       bool          `json:"enableBackup" yaml:"enableBackup"`
	Schedule           string        `json:"schedule" yaml:"schedule"`
	BackupStatus       ProjectStatus `json:"backupStatus" yaml:"backupStatus"`
	LastBackup         *time.Time    `json:"lastBackup,omitempty" yaml:"lastBackup,omitempty"`
	NextBackup         *time.Time    `json:"nextBackup,omitempty" yaml:"nextBackup,omitempty"`
	LastBackupRecovery *Recovery     `json:"lastBackupRecovery,omitempty" yaml:"-"`
	LastBackupError    string        `json:"lastBackupError,omitempty" yaml:"lastBackupError,omitempty"`
}

type DatabaseBackup struct {
	Recipient string   `json:"recipient" yaml:"recipient"`
	Engine    string   `json:"engine" yaml:"engine"`
	Service   string   `json:"service" yaml:"service"`
	Databases []string `json:"databases,omitempty" yaml:"databases,omitempty"`
}

func (b *DatabaseBackup) Equal(other *DatabaseBackup) bool {
	if b == nil || other == nil {
		return b == other
	}
	return b.Engine == other.Engine && b.Service == other.Service && b.Recipient == other.Recipient && slices.Equal(b.Databases, other.Databases)
}

var backupDatabaseName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]{0,62}$`)

func (b *DatabaseBackup) validate() error {
	if _, err := agessh.ParseRecipient(b.Recipient); err != nil {
		return errors.New("请提供用于加密备份的 RSA 或 Ed25519 OpenSSH 公钥")
	}
	if !composeProjectName.MatchString(b.Service) {
		return errors.New("备份需要指定 Compose 服务名")
	}
	switch b.Engine {
	case "postgresql":
		if len(b.Databases) == 0 {
			return errors.New("请选择需要导出的 PostgreSQL 库")
		}
		seen := make(map[string]bool)
		for _, db := range b.Databases {
			if !backupDatabaseName.MatchString(db) || seen[db] {
				return errors.New("数据库名无效或重复")
			}
			seen[db] = true
		}
	case "vaultwarden-sqlite":
		if len(b.Databases) != 0 {
			return errors.New("Vaultwarden 使用固定 SQLite 数据库")
		}
	default:
		return errors.New("不支持的数据库备份类型")
	}
	return nil
}

var composeProjectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// An inspection-only record identifies a deployment by its Docker Compose project label.
func (p Project) ValidateInspection() error {
	if !p.InspectOnly {
		if p.DatabaseBackup != nil {
			return errors.New("数据库备份需绑定按名称巡检的部署")
		}
		return nil
	}
	if !composeProjectName.MatchString(p.Name) {
		return errors.New("请填写有效的 Compose 项目名（小写字母、数字、连字符或下划线）")
	}
	if p.EnableBackup || p.DataPath != "" || p.Path != "" {
		return errors.New("仅巡检项目按名称查询，无需配置部署目录或备份")
	}
	if p.DatabaseBackup != nil {
		return p.DatabaseBackup.validate()
	}
	return nil
}
