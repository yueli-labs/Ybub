package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/pkg/sftp"
	"golang.org/x/sync/errgroup"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"ybub/internal/diagnostics"
	"ybub/internal/snapshot"
	"ybub/models"
)

const maxConcurrentDownloads = 5

func (s *SSHService) Backup(ctx context.Context, request models.Project, progress func(string)) (publishedID string, result error) {
	project, err := s.Config.GetProject(request.ID)
	if err != nil {
		return "", err
	}
	if err := project.ValidateInspection(); err != nil {
		return "", err
	}
	if project.DataPath == "" && project.DatabaseBackup == nil {
		return "", errors.New("项目未配置数据路径")
	}
	if _, busy := s.backups.LoadOrStore(project.ID, struct{}{}); busy {
		return "", errors.New("该项目正在备份，请等待完成")
	}
	defer s.backups.Delete(project.ID)
	progress("开始备份 " + project.Name)
	defer func() {
		if result != nil {
			if err := s.Config.RecordBackup(project.ID, time.Now(), diagnostics.Describe(result, "backup").Code); err != nil {
				result = errors.Join(result, err)
			}

		}
	}()
	server, err := s.Config.GetServer(project.ServerID)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	client, err := s.getSSHClient(ctx, *server)
	if err != nil {
		return "", err
	}
	defer client.Close()
	stopTransport := context.AfterFunc(ctx, func() {
		_ = client.Close()
	})
	defer stopTransport()

	base := s.Config.BackupDirectory()
	if err := os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return "", err
	}
	defer root.Close()
	// Display names and remote paths never form a local path component.
	digest := sha256.Sum256([]byte(project.ID))
	identity := hex.EncodeToString(digest[:])
	if err := root.MkdirAll(identity, 0700); err != nil {
		return "", err
	}
	projectRoot, err := root.OpenRoot(identity)
	if err != nil {
		return "", err
	}
	defer projectRoot.Close()
	runID := uuid.NewString()
	partial := ".incomplete-" + runID
	if err := projectRoot.Mkdir(partial, 0700); err != nil {
		return "", err
	}
	defer func() {
		if result != nil {
			_ = projectRoot.RemoveAll(partial)
		}
	}()
	runRoot, err := projectRoot.OpenRoot(partial)
	if err != nil {
		return "", err
	}
	defer func() { _ = runRoot.Close() }()
	if err := runRoot.Mkdir("data", 0700); err != nil {
		return "", err
	}
	dataRoot, err := runRoot.OpenRoot("data")
	if err != nil {
		return "", err
	}
	index, err := snapshot.Create(runRoot)
	if err != nil {
		dataRoot.Close()
		return "", err
	}
	source := project.DataPath
	if db := project.DatabaseBackup; db != nil {
		source = db.Engine + "/" + project.Name + "/" + db.Service
		err = exportDatabases(ctx, client, *project, dataRoot, index, progress)
	} else {
		var sftpClient *sftp.Client
		sftpClient, err = sftp.NewClient(client)
		if err == nil {
			err = s.downloadDirectory(ctx, sftpClient, dataRoot, project.DataPath, progress, cancel, index)
			_ = sftpClient.Close()
		}
	}
	integrity, indexErr := index.Finish()
	closeErr := dataRoot.Close()
	if err = errors.Join(err, closeErr, indexErr); err != nil {
		return "", err
	}
	completed := time.Now()
	manifest, err := json.MarshalIndent(models.Snapshot{ProjectID: project.ID, ProjectName: project.Name, ServerID: project.ServerID, Source: source, Completed: completed, Integrity: integrity}, "", "  ")
	if err != nil {
		return "", err
	}
	if err := runRoot.WriteFile("manifest.json", manifest, 0600); err != nil {
		return "", err
	}
	// Close directory handles before rename, including on Windows.
	if err := runRoot.Close(); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	final := completed.Format("20060102_150405") + "-" + runID
	if err := projectRoot.Rename(partial, final); err != nil {
		return "", err
	}
	if err := s.Config.RecordBackup(project.ID, completed, ""); err != nil {
		return final, fmt.Errorf("备份文件已保存，但状态写入失败: %w", err)
	}
	progress("快照已保存 · " + final)
	return final, nil
}

func (s *SSHService) downloadDirectory(ctx context.Context, client *sftp.Client, local *os.Root, remote string, progress func(string), abort context.CancelFunc, index *snapshot.Index) error {
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentDownloads)
	var walk func(string, string, int) error
	walk = func(remote, relative string, depth int) error {
		if err := groupCtx.Err(); err != nil {
			return err
		}
		if depth > 256 {
			return errors.New("远程目录层级过深")
		}
		entries, err := client.ReadDir(remote)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := groupCtx.Err(); err != nil {
				return err
			}
			name := entry.Name()
			if name == "." || name == ".." || !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\") {
				return fmt.Errorf("不安全的远程文件名: %q", name)
			}
			remoteFile, localFile := path.Join(remote, name), filepath.Join(relative, name)
			if entry.IsDir() {
				if err := local.MkdirAll(localFile, 0700); err != nil {
					return err
				}
				if err := walk(remoteFile, localFile, depth+1); err != nil {
					return err
				}
			} else if entry.Mode().IsRegular() {
				group.Go(func() error {
					if err := groupCtx.Err(); err != nil {
						return err
					}
					if err := s.downloadFile(client, local, remoteFile, localFile, entry, progress, index); err != nil {
						abort()
						return err
					}
					return nil
				})
			} else {
				return fmt.Errorf("备份不支持符号链接或特殊文件: %s", remoteFile)
			}
		}
		return nil
	}
	walkErr := walk(remote, "", 0)
	if walkErr != nil {
		abort()
	}
	return errors.Join(walkErr, group.Wait())
}

func (s *SSHService) downloadFile(client *sftp.Client, root *os.Root, remote, local string, expected os.FileInfo, progress func(string), index *snapshot.Index) error {
	source, err := client.Open(remote)
	if err != nil {
		return err
	}
	defer source.Close()
	destination, err := root.OpenFile(local, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	digest := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(destination, digest), source)
	syncErr := destination.Sync()
	closeErr := destination.Close()
	if err := errors.Join(copyErr, syncErr, closeErr); err != nil {
		return fmt.Errorf("下载 %s: %w", remote, err)
	}
	after, err := source.Stat()
	if err != nil {
		return err
	}
	if written != expected.Size() || written != after.Size() || !expected.ModTime().Equal(after.ModTime()) {
		return fmt.Errorf("文件在备份期间发生变化：%s", remote)
	}
	if err := index.Add(snapshot.File{Path: filepath.ToSlash(local), Bytes: written, SHA256: hex.EncodeToString(digest.Sum(nil))}); err != nil {
		return err
	}
	progress(fmt.Sprintf("%s · %d B", remote, written))
	return nil
}
