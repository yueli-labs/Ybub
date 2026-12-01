package agentbridge

import (
	"context"
	"errors"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/application"
	"slices"
	"sync/atomic"
	"time"
	"ybub/internal/diagnostics"
	"ybub/internal/uilang"
	"ybub/models"
	"ybub/services/workspace"
)

type syncInput struct {
	ProjectID string `json:"projectId"`
	Direction string `json:"direction"`
	Digest    string `json:"digest" jsonschema:"Digest of the reviewed preview."`
}
type restoreInput struct {
	ProjectID  string `json:"projectId"`
	SnapshotID string `json:"snapshotId"`
	Database   string `json:"database"`
	Digest     string `json:"digest" jsonschema:"Reviewed restore target digest."`
}
type targetList struct {
	Targets []models.RestoreTarget `json:"targets"`
}

func managementTools(s *mcp.Server, w *workspace.Workspace) {
	registerPreview(s, w)
	mcp.AddTool(s, &mcp.Tool{Name: "apply_sync", Description: "Request a transfer for the reviewed direction and digest. Every push requires two separate human confirmations in the desktop app before a task is created. For a read-only check use preview_sync. Poll get_task for accepted transfers."}, func(ctx context.Context, _ *mcp.CallToolRequest, in syncInput) (result *mcp.CallToolResult, output accepted, toolErr error) {
		defer func() { toolErr = diagnostics.ToolError(toolErr, "apply_sync") }()
		id, err := w.ApplySync(ctx, in.ProjectID, in.Direction, in.Digest)
		return nil, accepted{id}, err
	})
	addTool(s, "list_restore_targets", "List the individual databases in a project snapshot eligible for rollback to their original deployment.", true, func(in snapshotInput) (targetList, error) {
		ts, err := w.RestoreTargets(in.ProjectID, in.SnapshotID)
		return targetList{ts}, err
	})
	var pending atomic.Bool
	mcp.AddTool(s, &mcp.Tool{Name: "restore_database", Description: "Request restoration of one selected database. YBub asks the desktop operator before writing. A prior-state backup is created first. Poll get_task; its snapshotId identifies the safety backup."}, func(ctx context.Context, _ *mcp.CallToolRequest, in restoreInput) (result *mcp.CallToolResult, output accepted, toolErr error) {
		defer func() { toolErr = diagnostics.ToolError(toolErr, "restore_database") }()
		ts, err := w.RestoreTargets(in.ProjectID, in.SnapshotID)
		if err != nil {
			return nil, accepted{}, err
		}
		i := slices.IndexFunc(ts, func(t models.RestoreTarget) bool { return t.Database == in.Database && t.Digest == in.Digest })
		if i < 0 {
			return nil, accepted{}, errors.New("请选择已核实的数据库归档")
		}
		if !pending.CompareAndSwap(false, true) {
			return nil, accepted{}, errors.New("已有恢复请求等待确认")
		}
		defer pending.Store(false)
		if application.Get() == nil {
			return nil, accepted{}, errors.New("请打开桌面应用确认恢复")
		}
		decision := make(chan bool, 1)
		d := application.Get().Dialog.Question().SetTitle(uilang.Text("Agent 请求回滚数据库", "Agent requests a database rollback")).SetMessage(fmt.Sprintf(uilang.Text("目标：%s\n来源快照：%s\n请先暂停业务写入。将先备份当前数据，再用归档覆盖目标库中的数据。", "Target: %s\nSource snapshot: %s\nPause application writes first. YBub will back up current data before overwriting the target database from the archive."), ts[i].Target, in.SnapshotID))
		d.AddButton(uilang.Text("取消", "Cancel")).SetAsDefault().SetAsCancel().OnClick(func() {
			select {
			case decision <- false:
			default:
			}
		})
		d.AddButton(uilang.Text("恢复数据库", "Restore database")).OnClick(func() {
			select {
			case decision <- true:
			default:
			}
		})
		go d.Show()
		select {
		case ok := <-decision:
			if !ok {
				return nil, accepted{}, errors.New("已取消恢复")
			}
		case <-ctx.Done():
			return nil, accepted{}, ctx.Err()
		case <-time.After(2 * time.Minute):
			return nil, accepted{}, errors.New("恢复请求已过期")
		}
		if err := ctx.Err(); err != nil {
			return nil, accepted{}, err
		}
		id, err := w.RestoreDatabase(in.ProjectID, in.SnapshotID, in.Database, in.Digest)
		return nil, accepted{id}, err
	})
}
