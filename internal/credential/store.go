package credential

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"ybub/internal/diagnostics"

	"github.com/google/uuid"
	"github.com/zalando/go-keyring"
	"ybub/models"
)

const service = "YBub.SSH"

// Bind the opaque reference to its original SSH endpoint. Editing a YAML host cannot redirect its password.
func account(s models.Server) string {
	fields := []string{s.ID, s.Username, s.Host, strconv.Itoa(s.Port), s.CredentialRef}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(fields, "\x00"))))
}

func Read(s models.Server) (string, error) {
	if s.CredentialRef == "" {
		return "", diagnostics.With("CREDENTIAL_STORE", errors.New("请为此服务器设置 SSH 密码"))
	}
	password, err := keyring.Get(service, account(s))
	if err != nil {
		return "", diagnostics.With("CREDENTIAL_STORE", fmt.Errorf("无法读取系统凭据，请解锁凭据库或重新输入 SSH 密码: %w", err))
	}
	return password, nil
}

// Every update uses a new item so failed configuration writes preserve the old login and its backup.
func Stage(s models.Server) (models.Server, error) {
	s.CredentialRef = uuid.NewString()
	key := account(s)
	if err := keyring.Set(service, key, s.Password); err != nil {
		return s, diagnostics.With("CREDENTIAL_STORE", fmt.Errorf("无法写入系统凭据库: %w", err))
	}
	value, err := Read(s)
	if err != nil || value != s.Password {
		return s, errors.Join(diagnostics.With("CREDENTIAL_STORE", errors.New("系统凭据回读核对失败")), err, Delete(s))
	}
	s.Password = ""
	return s, nil
}

func Delete(s models.Server) error {
	err := keyring.Delete(service, account(s))
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
