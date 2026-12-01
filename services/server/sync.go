package server

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
	"golang.org/x/text/unicode/norm"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"ybub/internal/diagnostics"
	"ybub/models"
)

//go:embed syncpeer.py
var syncPeer string

const transferPrefix = ".ybub-transfer-"

type fileState struct {
	Stamp string `json:"stamp,omitempty"`
	Path  string `json:"path,omitempty"`
	Dir   bool   `json:"dir,omitempty"`
	Bytes int64  `json:"bytes"`
	Hash  string `json:"hash,omitempty"`
}
type peerMessage struct {
	fileState
	Signature string `json:"signature,omitempty"`
	Same      bool   `json:"same,omitempty"`
	Op        string `json:"op,omitempty"`
	Before    string `json:"before,omitempty"`
	OK        bool   `json:"ok,omitempty"`
	Error     string `json:"error,omitempty"`
}
type filePeer struct {
	input   io.WriteCloser
	output  *bufio.Reader
	session *ssh.Session
}

func pythonCommand(script string) string {
	return "python3 -c '" + strings.ReplaceAll(script, "'", "'\\''") + "'"
}
func connectPeer(client *ssh.Client, dir string) (*filePeer, error) {
	sess, err := client.NewSession()
	if err != nil {
		return nil, err
	}
	in, err := sess.StdinPipe()
	if err != nil {
		sess.Close()
		return nil, err
	}
	out, err := sess.StdoutPipe()
	if err != nil {
		sess.Close()
		return nil, err
	}
	if err = sess.Start(pythonCommand(syncPeer)); err != nil {
		sess.Close()
		return nil, err
	}
	p := &filePeer{in, bufio.NewReaderSize(out, 64*1024), sess}
	if err = json.NewEncoder(in).Encode(dir); err != nil {
		sess.Close()
		return nil, err
	}
	return p, nil
}
func (p *filePeer) reply() (peerMessage, error) {
	var msg peerMessage
	line, err := p.output.ReadSlice('\n')
	if err != nil {
		return msg, fmt.Errorf("远端同步通道: %w", err)
	}
	if err = json.Unmarshal(line, &msg); err != nil {
		return msg, err
	}
	if msg.Error != "" {
		return msg, errors.New(msg.Error)
	}
	return msg, nil
}
func (p *filePeer) ack() error {
	msg, err := p.reply()
	if err != nil {
		return err
	}
	if !msg.OK {
		return errors.New("远端同步响应无效")
	}
	return nil
}
func (p *filePeer) send(op string, e fileState, before string) error {
	return json.NewEncoder(p.input).Encode(peerMessage{Op: op, fileState: e, Before: before})
}

type tree map[string]fileState

func addEntry(t tree, e fileState) error {
	if len(t) >= 200000 {
		return errors.New("同步目录超过 200000 项，请缩小到业务子目录")
	}
	if !fs.ValidPath(e.Path) || e.Path == "." || strings.ContainsAny(e.Path, "\\\r\n\x00") || (!e.Dir && (len(e.Hash) != 64 || e.Bytes < 0)) {
		return errors.New("无效的同步文件信息")
	}
	if _, err := filepath.Localize(e.Path); err != nil {
		return err
	}
	if _, ok := t[e.Path]; ok {
		return errors.New("发现重复的同步路径")
	}
	t[e.Path] = e
	return nil
}
func localTree(ctx context.Context, root *os.Root, cached tree, full bool, stats *models.SyncScan) (tree, error) {
	entries := tree{}
	err := fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if d.Name() == ".DS_Store" || strings.HasPrefix(d.Name(), transferPrefix) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return addEntry(entries, fileState{Path: name, Dir: true})
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("不支持链接或特殊文件 %s", name)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if old, ok := cached[name]; !full && ok && !old.Dir && old.Bytes == info.Size() && old.Stamp == localStamp(info) {
			stats.LocalReused++
			return addEntry(entries, old)
		}
		e, err := hashLocal(ctx, root, name)
		if err != nil {
			return err
		}
		stats.LocalHashed++
		return addEntry(entries, e)
	})
	return entries, err
}

type cancelReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancelReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b)
}
func hashLocal(ctx context.Context, root *os.Root, name string) (fileState, error) {
	e := fileState{Path: name}
	path := filepath.FromSlash(name)
	st, err := root.Lstat(path)
	if err != nil {
		return e, err
	}
	if !st.Mode().IsRegular() {
		return e, fmt.Errorf("不是普通文件 %s", name)
	}
	f, err := root.Open(path)
	if err != nil {
		return e, err
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil {
		return e, err
	}
	if !before.Mode().IsRegular() || !os.SameFile(st, before) {
		return e, diagnostics.With("SYNC_REVIEW", errors.New("扫描期间本机文件已变化，请重新检查"))
	}
	e.Stamp = localStamp(before)
	h := sha256.New()
	e.Bytes, err = io.Copy(h, cancelReader{ctx, f})
	if err != nil {
		return e, err
	}
	after, err := root.Lstat(path)
	if err != nil {
		return e, err
	}
	if !os.SameFile(before, after) || e.Stamp != localStamp(after) || e.Bytes != after.Size() {
		return e, diagnostics.With("SYNC_REVIEW", errors.New("扫描期间本机文件已变化，请重新检查"))
	}
	e.Hash = hex.EncodeToString(h.Sum(nil))
	return e, err
}
func (p *filePeer) inventory(cached tree, signature string, full bool, stats *models.SyncScan) (tree, string, error) {
	hashAll := full || cached == nil
	if err := json.NewEncoder(p.input).Encode(map[string]any{"op": "scan", "full": hashAll, "signature": signature}); err != nil {
		return nil, "", err
	}
	t := tree{}
	var missing []fileState
	var sig string
	for {
		m, err := p.reply()
		if err != nil {
			return nil, "", err
		}
		if m.OK {
			sig = m.Signature
			if m.Same {
				if hashAll || sig == "" || sig != signature {
					return nil, "", errors.New("远端目录签名不符")
				}
				for _, e := range cached {
					if !e.Dir {
						stats.RemoteReused++
					}
				}
				return cached, sig, nil
			}
			break
		}
		e := m.fileState
		if !e.Dir && !hashAll {
			if old, ok := cached[e.Path]; ok && !old.Dir && old.Stamp == e.Stamp && old.Bytes == e.Bytes {
				e.Hash = old.Hash
				stats.RemoteReused++
			} else {
				missing = append(missing, e)
				if len(missing)+len(t) > 200000 {
					return nil, "", errors.New("同步目录超过 200000 项")
				}
				continue
			}
		} else if !e.Dir {
			stats.RemoteHashed++
		}
		if err := addEntry(t, e); err != nil {
			return nil, "", err
		}
	}
	for i := 0; i < len(missing); i += 256 {
		batch := missing[i:min(i+256, len(missing))]
		if err := json.NewEncoder(p.input).Encode(map[string]any{"op": "hash", "files": batch}); err != nil {
			return nil, "", err
		}
		for _, want := range batch {
			m, err := p.reply()
			if err != nil {
				return nil, "", err
			}
			if m.Path != want.Path || m.Stamp != want.Stamp || m.Bytes != want.Bytes || m.Dir {
				return nil, "", diagnostics.With("SYNC_REVIEW", errors.New("远端文件在扫描中变化，请重新检查"))
			}
			if err := addEntry(t, m.fileState); err != nil {
				return nil, "", err
			}
			stats.RemoteHashed++
		}
		if err := p.ack(); err != nil {
			return nil, "", err
		}
	}
	return t, sig, nil
}
func planSync(p models.Project, host models.Server, dir string, src, dst tree) (models.SyncPreview, error) {
	plan := models.SyncPreview{Direction: dir, Local: p.SyncLocal, Remote: p.SyncRemote, Changes: []models.SyncChange{}}
	folded := map[string]string{}
	for _, t := range []tree{src, dst} {
		for key := range t {
			alias := strings.ToLower(norm.NFC.String(key))
			if old, ok := folded[alias]; ok && old != key {
				return plan, fmt.Errorf("两端文件名大小写或字符形式冲突：%s 与 %s", old, key)
			}
			folded[alias] = key
		}
	}
	for key, e := range src {
		old, ok := dst[key]
		if ok && old.Dir != e.Dir {
			return plan, fmt.Errorf("文件与目录同名：%s", key)
		}
		if ok && old.Hash == e.Hash && old.Bytes == e.Bytes {
			if !e.Dir {
				plan.Unchanged++
			}
			continue
		}
		action := "新增"
		if e.Dir {
			action = "新建目录"
		} else if ok {
			action = "覆盖"
		}
		plan.Changes = append(plan.Changes, models.SyncChange{Path: key, Action: action, Bytes: e.Bytes})
		plan.Bytes += e.Bytes
	}
	for key, e := range dst {
		if _, ok := src[key]; !ok && !e.Dir {
			plan.Retained++
			plan.RetainedFiles = append(plan.RetainedFiles, models.SyncChange{Path: key, Action: "保留", Bytes: e.Bytes})
		}
	}
	sort.Slice(plan.Changes, func(i, j int) bool { return plan.Changes[i].Path < plan.Changes[j].Path })
	sort.Slice(plan.RetainedFiles, func(i, j int) bool { return plan.RetainedFiles[i].Path < plan.RetainedFiles[j].Path })
	h := sha256.New()
	encoder := json.NewEncoder(h)
	err := encoder.Encode([]any{p.ID, host.ID, host.Host, host.Port, host.Username, p.SyncLocal, p.SyncRemote, dir})
	// The approval describes content. A metadata-only touch can require rehashing but cannot change that approval.
	for _, entries := range []tree{src, dst} {
		if err != nil {
			break
		}
		err = encoder.Encode(len(entries))
		for _, key := range slices.Sorted(maps.Keys(entries)) {
			if err != nil {
				break
			}
			e := entries[key]
			e.Stamp = ""
			err = encoder.Encode(e)
		}
	}
	plan.Digest = hex.EncodeToString(h.Sum(nil))
	return plan, err
}
func takeFile(ctx context.Context, root *os.Root, peer *filePeer, e, old fileState) error {
	name := filepath.FromSlash(e.Path)
	if err := peer.send("get", e, ""); err != nil {
		return err
	}
	if err := peer.ack(); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(name), transferPrefix+uuid.NewString())
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	h := sha256.New()
	_, err = io.CopyN(io.MultiWriter(f, h), cancelReader{ctx, peer.output}, e.Bytes)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != e.Hash {
		return diagnostics.With("SYNC_REVIEW", errors.New("源文件已变化，请重新预览"))
	}
	if old.Path == "" {
		return root.Link(tmp, name)
	}
	current, err := hashLocal(ctx, root, e.Path)
	if err != nil {
		return err
	}
	if current != old {
		return diagnostics.With("SYNC_REVIEW", errors.New("本机目标已变化，请重新预览"))
	}
	st, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if err = root.Chmod(tmp, st.Mode().Perm()); err != nil {
		return err
	}
	return root.Rename(tmp, name)
}
func sendFile(ctx context.Context, root *os.Root, peer *filePeer, e, old fileState) error {
	name := filepath.FromSlash(e.Path)
	st, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != e.Bytes {
		return diagnostics.With("SYNC_REVIEW", errors.New("源文件已变化，请重新预览"))
	}
	f, err := root.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = peer.send("put", e, old.Hash); err != nil {
		return err
	}
	if err = peer.ack(); err != nil {
		return err
	}
	if _, err = io.CopyN(peer.input, cancelReader{ctx, f}, e.Bytes); err != nil {
		return err
	}
	return peer.ack()
}
func (s *SSHService) Sync(ctx context.Context, host models.Server, p models.Project, dir, approved string, full bool, log func(string)) (result models.SyncPreview, resultErr error) {
	var blank models.SyncPreview
	if err := p.ValidateSync(); err != nil {
		return blank, err
	}
	if p.SyncLocal == "" {
		return blank, errors.New("请先配置同步目录")
	}
	if dir != "pull" && dir != "push" {
		return blank, errors.New("同步方向无效")
	}
	unlock, err := s.lockIndex(ctx, p.ID)
	if err != nil {
		return blank, err
	}
	defer unlock()
	local, err := filepath.EvalSymlinks(p.SyncLocal)
	if err != nil {
		return blank, err
	}
	for _, protect := range []string{s.Config.BackupDirectory(), filepath.Dir(s.Config.KnownHostsPath())} {
		if containsDir(local, protect) || containsDir(protect, local) {
			return blank, errors.New("同步目录与 YBub 配置或快照目录重叠")
		}
	}
	root, err := os.OpenRoot(local)
	if err != nil {
		return blank, err
	}
	defer root.Close()
	client, err := s.getSSHClient(ctx, host)
	if err != nil {
		return blank, err
	}
	defer client.Close()
	peer, err := connectPeer(client, p.SyncRemote)
	if err != nil {
		return blank, err
	}
	defer peer.session.Close()
	defer peer.input.Close()
	a, b, idx, stats, err := s.scanPair(ctx, root, peer, host, p, full || approved != "")
	if err != nil {
		return blank, err
	}
	src, dst := a, b
	if dir == "pull" {
		src, dst = b, a
	}
	plan, err := planSync(p, host, dir, src, dst)
	plan.Scan = stats
	for i, c := range plan.Changes {
		plan.Changes[i].ChangedOn = changedOn(c.Path, a, b, idx.Common)
	}
	for i, c := range plan.RetainedFiles {
		plan.RetainedFiles[i].ChangedOn = changedOn(c.Path, a, b, idx.Common)
	}
	if err != nil || approved == "" {
		return plan, err
	}
	if plan.Digest != approved {
		return blank, diagnostics.With("SYNC_REVIEW", errors.New("目录、配置或文件自预览后已变化，请重新预览"))
	}
	dirty := false
	defer func() {
		if dirty {
			resultErr = errors.Join(resultErr, idx.save(indexFile(s.Config.BackupDirectory(), p.ID)))
		}
	}()
	for i, c := range plan.Changes {
		if err := ctx.Err(); err != nil {
			return blank, err
		}
		e, old := src[c.Path], dst[c.Path]
		if e.Dir {
			if dir == "pull" {
				err = root.Mkdir(filepath.FromSlash(e.Path), 0700)
			} else if err = peer.send("mkdir", e, ""); err == nil {
				err = peer.ack()
			}
		} else if dir == "pull" {
			err = takeFile(ctx, root, peer, e, old)
		} else {
			err = sendFile(ctx, root, peer, e, old)
		}
		if err != nil {
			return blank, fmt.Errorf("已完成 %d/%d 项，%s: %w", i, len(plan.Changes), c.Path, err)
		}
		if !e.Dir && idx.Common[c.Path] != e.Hash {
			idx.Common[c.Path] = e.Hash
			dirty = true
		}
		if log != nil {
			log(fmt.Sprintf("%d/%d · %s %s", i+1, len(plan.Changes), c.Action, c.Path))
		}
	}
	return plan, nil
}
func containsDir(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}
