// Package snapshot writes and verifies the file index inside a published backup.
package snapshot

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"ybub/models"
)

const indexName = "checksums.ndjson"

type File struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type Index struct {
	mu      sync.Mutex
	file    *os.File
	hash    hash.Hash
	encoder *json.Encoder
	summary models.Integrity
}

func Create(root *os.Root) (*Index, error) {
	file, err := root.OpenFile(indexName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	return &Index{file: file, hash: h, encoder: json.NewEncoder(io.MultiWriter(file, h))}, nil
}

func (i *Index) Add(record File) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.encoder.Encode(record); err != nil {
		return err
	}
	i.summary.Files++
	i.summary.Bytes += record.Bytes
	return nil
}

func (i *Index) Finish() (*models.Integrity, error) {
	i.summary.IndexSHA256 = hex.EncodeToString(i.hash.Sum(nil))
	return &i.summary, errors.Join(i.file.Sync(), i.file.Close())
}

// Verify opens files relative to the snapshot root and reads large files in cancellable chunks.
func Verify(ctx context.Context, root *os.Root, want models.Integrity) error {
	index, err := root.Open(indexName)
	if err != nil {
		return err
	}
	defer index.Close()
	data, err := root.OpenRoot("data")
	if err != nil {
		return err
	}
	defer data.Close()
	h := sha256.New()
	scanner := bufio.NewScanner(io.TeeReader(index, h))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	seen := make(map[string]bool)
	var bytes int64
	buffer := make([]byte, 128*1024)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var record File
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return err
		}
		if !fs.ValidPath(record.Path) || record.Path == "." || !filepath.IsLocal(filepath.FromSlash(record.Path)) || seen[record.Path] {
			return errors.New("快照校验清单包含无效或重复的路径")
		}
		seen[record.Path] = true
		name, err := filepath.Localize(record.Path)
		if err != nil {
			return err
		}
		info, err := data.Lstat(name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() != record.Bytes {
			return fmt.Errorf("文件大小或类型已变化：%s", record.Path)
		}
		f, err := data.Open(name)
		if err != nil {
			return err
		}
		digest := sha256.New()
		count, copyErr := io.CopyBuffer(digest, contextReader{ctx, f}, buffer)
		if err := errors.Join(copyErr, f.Close()); err != nil {
			return err
		}
		if count != record.Bytes || hex.EncodeToString(digest.Sum(nil)) != record.SHA256 {
			return fmt.Errorf("文件校验失败：%s", record.Path)
		}
		bytes += count
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if int64(len(seen)) != want.Files || bytes != want.Bytes || hex.EncodeToString(h.Sum(nil)) != want.IndexSHA256 {
		return errors.New("校验清单与快照摘要不一致")
	}
	return fs.WalkDir(data.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && !seen[path] {
			return fmt.Errorf("发现清单外的文件：%s", path)
		}
		return ctx.Err()
	})
}

type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.source.Read(p)
}
