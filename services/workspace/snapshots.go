package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"ybub/internal/snapshot"
	"ybub/internal/tasks"
	"ybub/models"
)

func (w *Workspace) ListSnapshots(id string) ([]models.Snapshot, error) {
	if _, err := w.conf.GetProject(id); err != nil {
		return nil, err
	}
	dir := filepath.Join(w.conf.BackupDirectory(), fmt.Sprintf("%x", sha256.Sum256([]byte(id))))
	items := []models.Snapshot{}
	root, err := os.OpenRoot(dir)
	if errors.Is(err, os.ErrNotExist) {
		return items, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		name := filepath.Join(entry.Name(), "manifest.json")
		file, err := root.Open(name)
		if err != nil {
			return nil, fmt.Errorf("读取 %s: %w", name, err)
		}
		var manifest models.Snapshot
		err = json.NewDecoder(io.LimitReader(file, 64*1024)).Decode(&manifest)
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("解析 %s: %w", name, err)
		}
		if manifest.ProjectID != id {
			return nil, fmt.Errorf("快照 %s 的项目不匹配", entry.Name())
		}
		manifest.Directory = filepath.Join(dir, entry.Name())
		manifest.ID = entry.Name()
		items = append(items, manifest)
	}
	slices.SortFunc(items, func(a, b models.Snapshot) int { return b.Completed.Compare(a.Completed) })
	return items, nil
}

func (w *Workspace) VerifySnapshot(projectID, snapshotID string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	p, err := w.conf.GetProject(projectID)
	if err != nil {
		return "", err
	}
	if snapshotID == "" || strings.HasPrefix(snapshotID, ".") || strings.ContainsAny(snapshotID, "/\\") || !filepath.IsLocal(snapshotID) {
		return "", errors.New("快照标识无效")
	}
	base := w.conf.BackupDirectory()
	task := models.Task{SnapshotID: snapshotID, Kind: "verify", Title: "校验本地快照", ServerID: p.ServerID, ProjectID: p.ID, Target: p.Name}
	return w.jobs.Start(task, "verify:"+p.ID, 2*time.Hour, func(ctx context.Context, log func(string)) (tasks.Result, error) {
		parent, err := os.OpenRoot(base)
		if err != nil {
			return tasks.Result{}, err
		}
		defer parent.Close()
		project, err := parent.OpenRoot(fmt.Sprintf("%x", sha256.Sum256([]byte(projectID))))
		if err != nil {
			return tasks.Result{}, err
		}
		defer project.Close()
		root, err := project.OpenRoot(snapshotID)
		if err != nil {
			return tasks.Result{}, err
		}
		defer root.Close()
		f, err := root.Open("manifest.json")
		if err != nil {
			return tasks.Result{}, err
		}
		defer f.Close()
		var m models.Snapshot
		if err := json.NewDecoder(io.LimitReader(f, 64*1024)).Decode(&m); err != nil {
			return tasks.Result{}, err
		}
		if m.ProjectID != projectID || m.Integrity == nil {
			return tasks.Result{}, errors.New("此快照没有可用的完整性摘要")
		}
		log(fmt.Sprintf("正在校验 %d 个文件", m.Integrity.Files))
		if err := snapshot.Verify(ctx, root, *m.Integrity); err != nil {
			return tasks.Result{}, err
		}
		log(fmt.Sprintf("SHA-256 校验通过，共 %d 个文件、%d 字节", m.Integrity.Files, m.Integrity.Bytes))
		return tasks.Result{}, nil
	})
}
