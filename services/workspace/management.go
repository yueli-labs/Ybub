package workspace

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"ybub/internal/snapshot"
	"ybub/internal/tasks"
	"ybub/models"
)

func (w *Workspace) configured(id string) (models.Project, models.Server, error) {
	p, err := w.conf.GetProject(id)
	if err != nil {
		return models.Project{}, models.Server{}, err
	}
	s, err := w.conf.GetServer(p.ServerID)
	if err != nil {
		return *p, models.Server{}, err
	}
	return *p, *s, nil
}
func (w *Workspace) PreviewSync(ctx context.Context, projectID, direction string) (models.SyncPreview, error) {
	return w.checkSync(ctx, projectID, direction, false)
}
func (w *Workspace) VerifySync(ctx context.Context, projectID, direction string) (models.SyncPreview, error) {
	return w.checkSync(ctx, projectID, direction, true)
}
func (w *Workspace) checkSync(ctx context.Context, projectID, direction string, full bool) (models.SyncPreview, error) {
	p, s, err := w.configured(projectID)
	if err != nil {
		return models.SyncPreview{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	return w.ssh.Sync(ctx, s, p, direction, "", full, nil)
}
func (w *Workspace) ApplySync(ctx context.Context, projectID, direction, digest string) (string, error) {
	if direction != "pull" && direction != "push" {
		return "", errors.New("同步方向无效")
	}
	if decoded, err := hex.DecodeString(digest); err != nil || len(decoded) != sha256.Size {
		return "", errors.New("请先预览本次同步")
	}
	if direction == "push" {
		if !w.uploadPending.CompareAndSwap(false, true) {
			return "", errors.New("已有上传请求等待确认")
		}
		defer w.uploadPending.Store(false)
		if err := w.reviewUpload(ctx, projectID, digest); err != nil {
			return "", err
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	p, s, err := w.configured(projectID)
	if err != nil {
		return "", err
	}
	if p.SyncLocal == "" || p.SyncRemote == "" {
		return "", errors.New("请先配置同步目录")
	}
	title := "从服务器拉取文件"
	if direction == "push" {
		title = "向服务器推送文件"
	}
	task := models.Task{Title: title, Kind: "sync_" + direction, ServerID: s.ID, ProjectID: p.ID, Target: s.Name + " / " + p.Name}
	return w.jobs.Start(task, "directory-sync", 2*time.Hour, func(ctx context.Context, log func(string)) (tasks.Result, error) {
		plan, err := w.ssh.Sync(ctx, s, p, direction, digest, true, log)
		if err == nil {
			log(fmt.Sprintf("完成 %d 项，%d 字节", len(plan.Changes), plan.Bytes))
		}
		return tasks.Result{}, err
	})
}

type restoreSource struct {
	root     *os.Root
	manifest models.Snapshot
	targets  []models.RestoreTarget
}

func (w *Workspace) restoreSource(p models.Project, s models.Server, id string) (src *restoreSource, err error) {
	if p.DatabaseBackup == nil {
		return nil, errors.New("此项目未配置数据库备份")
	}
	if err = p.ValidateInspection(); err != nil {
		return nil, err
	}
	if id == "" || !filepath.IsLocal(id) || strings.HasPrefix(id, ".") || strings.ContainsAny(id, "/\\") {
		return nil, errors.New("快照标识无效")
	}
	base, err := os.OpenRoot(w.conf.BackupDirectory())
	if err != nil {
		return nil, err
	}
	defer base.Close()
	root, err := base.OpenRoot(filepath.Join(fmt.Sprintf("%x", sha256.Sum256([]byte(p.ID))), id))
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			root.Close()
		}
	}()
	m, err := root.Open("manifest.json")
	if err != nil {
		return nil, err
	}
	defer m.Close()
	src = &restoreSource{root: root, targets: []models.RestoreTarget{}}
	if err = json.NewDecoder(io.LimitReader(m, 64*1024)).Decode(&src.manifest); err != nil {
		return nil, err
	}
	b := p.DatabaseBackup
	if src.manifest.ProjectID != p.ID || src.manifest.ServerID != s.ID || src.manifest.Source != b.Engine+"/"+p.Name+"/"+b.Service || src.manifest.Integrity == nil {
		return nil, errors.New("快照与当前服务器、项目或数据库服务不匹配")
	}
	index, err := root.Open("checksums.ndjson")
	if err != nil {
		return nil, err
	}
	defer index.Close()
	hash := sha256.New()
	scanner := bufio.NewScanner(io.TeeReader(index, hash))
	seen := map[string]bool{}
	for scanner.Scan() {
		var row snapshot.File
		if err = json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, err
		}
		var db string
		switch b.Engine {
		case "postgresql":
			ord, rest, ok := strings.Cut(row.Path, "-")
			n, numErr := strconv.Atoi(ord)
			if !ok || numErr != nil || n < 1 || !strings.HasSuffix(rest, ".dump.age") {
				continue
			}
			db = strings.TrimSuffix(rest, ".dump.age")
			if !slices.Contains(b.Databases, db) {
				continue
			}
		case "vaultwarden-sqlite":
			if row.Path != "db.sqlite3.age" {
				continue
			}
			db = "db.sqlite3"
		}
		if seen[db] || filepath.Base(row.Path) != row.Path {
			return nil, errors.New("快照内的数据库归档有歧义")
		}
		seen[db] = true
		review, _ := json.Marshal([]any{p.ID, p.Name, s.ID, s.Host, s.Port, s.Username, b.Engine, b.Service, db, id, row.Path, row.SHA256, src.manifest.Integrity.IndexSHA256, p.RecoveryKey, s.IdentityFile})
		src.targets = append(src.targets, models.RestoreTarget{Target: s.Name + " / " + p.Name + " / " + db, Database: db, Archive: row.Path, Bytes: row.Bytes, Digest: fmt.Sprintf("%x", sha256.Sum256(review)), SHA256: row.SHA256})
	}
	if err = scanner.Err(); err != nil {
		return nil, err
	}
	if hex.EncodeToString(hash.Sum(nil)) != src.manifest.Integrity.IndexSHA256 {
		return nil, errors.New("快照归档清单校验失败")
	}
	return src, nil
}
func (w *Workspace) RestoreTargets(projectID, snapshotID string) ([]models.RestoreTarget, error) {
	p, s, err := w.configured(projectID)
	if err != nil {
		return nil, err
	}
	src, err := w.restoreSource(p, s, snapshotID)
	if err != nil {
		return nil, err
	}
	defer src.root.Close()
	return src.targets, nil
}
func (w *Workspace) RestoreDatabase(projectID, snapshotID, database, digest string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	p, s, err := w.configured(projectID)
	if err != nil {
		return "", err
	}
	src, err := w.restoreSource(p, s, snapshotID)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(src.targets, func(t models.RestoreTarget) bool { return t.Database == database && t.Digest == digest })
	if i < 0 {
		src.root.Close()
		return "", errors.New("归档或目标已变化，请重新选择")
	}
	selected := src.targets[i]
	task := models.Task{Kind: "restore", Title: "恢复数据库 " + database, Target: s.Name + " / " + p.Name, ServerID: s.ID, ProjectID: p.ID}
	job, err := w.jobs.Start(task, "backup:"+p.ID, 2*time.Hour, func(ctx context.Context, log func(string)) (tasks.Result, error) {
		defer src.root.Close()
		log("校验来源快照：" + snapshotID)
		if err := snapshot.Verify(ctx, src.root, *src.manifest.Integrity); err != nil {
			return tasks.Result{}, err
		}
		file, err := src.root.Open(filepath.Join("data", selected.Archive))
		if err != nil {
			return tasks.Result{}, err
		}
		defer file.Close()
		safety, err := w.ssh.Restore(ctx, s, p, database, file, selected.SHA256, log)
		return tasks.Result{SnapshotID: safety}, err
	})
	if err != nil {
		src.root.Close()
	}
	return job, err
}
