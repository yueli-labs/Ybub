package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sync/semaphore"
	"maps"
	"os"
	"path/filepath"
	"ybub/internal/safefile"
	"ybub/models"
)

// Both inventories live on the desktop. The remote scanner never writes an index into a deployment.
type syncIndex struct {
	Scope           string
	Local, Remote   tree
	RemoteSignature string
	Common          map[string]string
}

func (s *SSHService) lockIndex(ctx context.Context, project string) (func(), error) {
	gate, _ := s.syncLocks.LoadOrStore(project, semaphore.NewWeighted(1))
	lock := gate.(*semaphore.Weighted)
	if err := lock.Acquire(ctx, 1); err != nil {
		return nil, err
	}
	return func() { lock.Release(1) }, nil
}

func indexFile(base, project string) string {
	return filepath.Join(base, ".ybub-sync-index", fmt.Sprintf("%x.json", sha256.Sum256([]byte(project))))
}

func readIndex(path, scope string, full bool) (syncIndex, error) {
	empty := syncIndex{Scope: scope, Common: map[string]string{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return empty, nil
	}
	if err != nil {
		return empty, err
	}
	var idx syncIndex
	if err = json.Unmarshal(b, &idx); err != nil {
		if full {
			return empty, nil
		}
		return empty, fmt.Errorf("读取同步索引失败，请执行完整 SHA-256 校验重建: %w", err)
	}
	if idx.Scope != scope {
		return empty, nil
	}
	return idx, nil
}

func (i syncIndex) save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(i)
	if err != nil {
		return err
	}
	return safefile.Write(path, b)
}

// A baseline records a content hash witnessed on both sides. A preview never advances a divergent file.
func commonHashes(previous map[string]string, local, remote tree) map[string]string {
	common := map[string]string{}
	for k, h := range previous {
		_, l := local[k]
		_, r := remote[k]
		if l || r {
			common[k] = h
		}
	}
	for k, l := range local {
		if r, ok := remote[k]; ok && !l.Dir && !r.Dir && l.Hash == r.Hash {
			common[k] = l.Hash
		}
	}
	return common
}
func changedOn(path string, local, remote tree, common map[string]string) string {
	l, r := local[path], remote[path]
	if h, ok := common[path]; ok {
		switch {
		case l.Hash == h:
			return "remote"
		case r.Hash == h:
			return "local"
		default:
			return "both"
		}
	}
	if l.Path == "" {
		return "remote-only"
	}
	if r.Path == "" {
		return "local-only"
	}
	return "unknown"
}

func (s *SSHService) scanPair(ctx context.Context, root *os.Root, peer *filePeer, host models.Server, p models.Project, full bool) (tree, tree, syncIndex, models.SyncScan, error) {
	stats := models.SyncScan{Mode: "quick"}
	if full {
		stats.Mode = "full"
	}
	scope, _ := json.Marshal([]any{p.ID, host.ID, host.Host, host.Port, host.Username, root.Name(), p.SyncRemote})
	path := indexFile(s.Config.BackupDirectory(), p.ID)
	previous, err := readIndex(path, string(scope), full)
	if err != nil {
		return nil, nil, syncIndex{}, stats, err
	}
	local, err := localTree(ctx, root, previous.Local, full, &stats)
	if err != nil {
		return nil, nil, syncIndex{}, stats, err
	}
	remote, sig, err := peer.inventory(previous.Remote, previous.RemoteSignature, full, &stats)
	if err != nil {
		return nil, nil, syncIndex{}, stats, err
	}
	idx := syncIndex{Scope: string(scope), Local: local, Remote: remote, RemoteSignature: sig, Common: commonHashes(previous.Common, local, remote)}
	if sig != previous.RemoteSignature || !maps.Equal(local, previous.Local) || !maps.Equal(remote, previous.Remote) || !maps.Equal(idx.Common, previous.Common) || previous.Local == nil {
		if err = idx.save(path); err != nil {
			return nil, nil, syncIndex{}, stats, err
		}
	}
	return local, remote, idx, stats, nil
}
