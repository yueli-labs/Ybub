package agentbridge

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"slices"
	"sync"
	"time"
	"ybub/internal/diagnostics"
	"ybub/models"
	"ybub/services/workspace"
)

type previewInput struct {
	List      string `json:"list,omitempty" jsonschema:"changes (default) for planned transfers, or retained for destination-only files. Both lists use the same previewId."`
	ProjectID string `json:"projectId"`
	Direction string `json:"direction" jsonschema:"pull from server or push to server"`
	Mode      string `json:"mode,omitempty" jsonschema:"quick (default) uses the file index; full recalculates every SHA-256."`
	PreviewID string `json:"previewId,omitempty" jsonschema:"Immutable preview returned on the first page. Pass it on subsequent pages."`
	Offset    int    `json:"offset,omitempty" jsonschema:"Zero-based change offset. Continuations never rescan."`
	PageSize  int    `json:"pageSize,omitempty" jsonschema:"1 to 100 changes per page; default 100."`
}
type syncPage struct {
	models.SyncPreview
	PreviewID  string `json:"previewId"`
	Total      int    `json:"totalChanges"`
	NextOffset int    `json:"nextOffset,omitempty"`
}
type savedPreview struct {
	id, project string
	owner       *mcp.ServerSession
	expires     time.Time
	plan        models.SyncPreview
}
type previewStore struct {
	mu    sync.Mutex
	items []savedPreview // newest last, immutable once published
}

func (s *previewStore) remember(project string, owner *mcp.ServerSession, plan models.SyncPreview) savedPreview {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := savedPreview{uuid.NewString(), project, owner, time.Now().Add(10 * time.Minute), plan}
	s.items = append(s.items, v)
	count := 0
	for i := len(s.items) - 1; i >= 0; i-- {
		count += len(s.items[i].plan.Changes) + len(s.items[i].plan.RetainedFiles)
		if len(s.items)-i > 16 || count > 400000 || time.Now().After(s.items[i].expires) {
			s.items = slices.Delete(s.items, 0, i+1)
			break
		}
	}
	return v
}
func (s *previewStore) lookup(in previewInput, owner *mcp.ServerSession) (savedPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.items) - 1; i >= 0; i-- {
		v := s.items[i]
		if time.Now().After(v.expires) {
			break
		}
		if v.project != in.ProjectID || v.plan.Direction != in.Direction || (in.Mode != "" && in.Mode != v.plan.Scan.Mode) {
			continue
		}
		if in.PreviewID != "" && in.PreviewID == v.id || in.PreviewID == "" && v.owner == owner && v.plan.Scan.Mode == previewMode(in.Mode) {
			return v, nil
		}
	}
	return savedPreview{}, errors.New("预览不存在、已过期或与请求不符，请从第一页重新检查")
}
func previewMode(mode string) string {
	if mode == "" {
		return "quick"
	}
	return mode
}
func registerPreview(server *mcp.Server, w *workspace.Workspace) {
	var cache previewStore
	mcp.AddTool(server, &mcp.Tool{Name: "preview_sync", Description: "Read-only file comparison. Quick mode reuses indexed SHA-256; full rehashes both sides. For stable pagination pass the returned previewId and nextOffset. Approved writes still recheck both trees.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in previewInput) (result *mcp.CallToolResult, output syncPage, toolErr error) {
		defer func() { toolErr = diagnostics.ToolError(toolErr, "preview_sync") }()
		var page syncPage
		if in.Offset < 0 || in.PageSize < 0 || in.PageSize > 100 {
			return nil, page, errors.New("预览分页超出范围")
		}
		if in.List != "" && in.List != "changes" && in.List != "retained" {
			return nil, page, errors.New("请选择 changes 或 retained 文件清单")
		}
		mode := previewMode(in.Mode)
		if mode != "quick" && mode != "full" {
			return nil, page, errors.New("检查模式应为 quick 或 full")
		}
		if in.PageSize == 0 {
			in.PageSize = 100
		}
		var v savedPreview
		var err error
		if in.Offset > 0 || in.PreviewID != "" {
			v, err = cache.lookup(in, req.Session)
		} else {
			check := w.PreviewSync
			if mode == "full" {
				check = w.VerifySync
			}
			plan, e := check(ctx, in.ProjectID, in.Direction)
			if e != nil {
				return nil, page, e
			}
			v = cache.remember(in.ProjectID, req.Session, plan)
		}
		if err != nil {
			return nil, page, err
		}
		rows := v.plan.Changes
		if in.List == "retained" {
			rows = v.plan.RetainedFiles
		}
		total := len(rows)
		if in.Offset > total {
			return nil, page, errors.New("预览分页超出范围")
		}
		end := min(total, in.Offset+in.PageSize)
		page = syncPage{SyncPreview: v.plan, PreviewID: v.id, Total: len(v.plan.Changes)}
		page.RetainedFiles = nil
		if in.List == "retained" {
			page.Changes = []models.SyncChange{}
			page.RetainedFiles = rows[in.Offset:end]
		} else {
			page.Changes = rows[in.Offset:end]
		}
		if end < total {
			page.NextOffset = end
		}
		return nil, page, nil
	})
}
