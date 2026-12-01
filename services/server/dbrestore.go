package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"filippo.io/age"
	"filippo.io/age/agessh"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"ybub/internal/diagnostics"
	"ybub/models"
)

//go:embed dbrestore.py
var databaseRestorer string

func (s *SSHService) Restore(ctx context.Context, host models.Server, p models.Project, db string, archive *os.File, checksum string, log func(string)) (string, error) {
	keyPath := p.RecoveryKey
	if keyPath == "" {
		keyPath = host.IdentityFile
	}
	if keyPath == "" {
		return "", diagnostics.With("RESTORE_KEY", errors.New("请在项目设置中指定与备份公钥配对的恢复私钥"))
	}
	if strings.HasPrefix(keyPath, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		keyPath = filepath.Join(home, keyPath[2:])
	}
	pem, err := os.ReadFile(keyPath)
	if err != nil {
		return "", err
	}
	identity, err := agessh.ParseIdentity(pem)
	clear(pem)
	if err != nil {
		return "", diagnostics.With("RESTORE_KEY", fmt.Errorf("无法打开恢复私钥，需要配对的未加密 OpenSSH 私钥: %w", err))
	}
	digest := sha256.New()
	plain, err := age.Decrypt(io.TeeReader(archive, digest), identity)
	if err != nil {
		return "", diagnostics.With("RESTORE_KEY", fmt.Errorf("所选私钥无法解密此归档: %w", err))
	}
	log("正在为当前数据创建回滚前的加密快照")
	safety, err := s.Backup(ctx, p, log)
	if err != nil {
		return safety, fmt.Errorf("准备恢复点失败: %w", err)
	}
	log("回滚前快照：" + safety)
	client, err := s.getSSHClient(ctx, host)
	if err != nil {
		return safety, err
	}
	defer client.Close()
	session, err := client.NewSession()
	if err != nil {
		return safety, err
	}
	defer session.Close()
	input, err := session.StdinPipe()
	if err != nil {
		return safety, err
	}
	var result bytes.Buffer
	session.Stdout = &result
	command := strings.Join([]string{pythonCommand(databaseRestorer), p.Name, p.DatabaseBackup.Service, p.DatabaseBackup.Engine, db}, " ")
	if err = session.Start(command); err != nil {
		return safety, err
	}
	log("正在传送并认证归档：" + db)
	h := sha256.New()
	buf := make([]byte, 128*1024)
	var header [4]byte
	for {
		n, readErr := plain.Read(buf)
		if n > 0 {
			binary.BigEndian.PutUint32(header[:], uint32(n))
			if _, err = input.Write(header[:]); err != nil {
				return safety, err
			}
			if _, err = input.Write(buf[:n]); err != nil {
				return safety, err
			}
			h.Write(buf[:n])
		}
		if readErr != nil {
			if readErr != io.EOF {
				return safety, readErr
			}
			break
		}
		if err = ctx.Err(); err != nil {
			return safety, err
		}
	}
	if hex.EncodeToString(digest.Sum(nil)) != checksum {
		return safety, diagnostics.With("RESTORE_REVIEW", errors.New("归档在校验后发生变化，已中止恢复"))
	}
	if err = ctx.Err(); err != nil {
		return safety, err
	}
	commit := append([]byte{0, 0, 0, 0}, h.Sum(nil)...)
	if _, err = input.Write(commit); err != nil {
		return safety, err
	}
	if err = input.Close(); err != nil {
		return safety, err
	}
	if err = session.Wait(); err != nil {
		return safety, fmt.Errorf("数据库恢复未确认完成，请核实目标库。回滚前快照 %s: %w", safety, err)
	}
	if result.String() != "restored\n" {
		return safety, diagnostics.With("RESTORE_REVIEW", errors.New("远端未确认恢复结果，请检查目标库"))
	}
	log("已完成数据库恢复：" + db)
	return safety, nil
}
