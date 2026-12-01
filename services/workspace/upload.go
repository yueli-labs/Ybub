package workspace

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"ybub/internal/diagnostics"
	"ybub/internal/uilang"

	"github.com/wailsapp/wails/v3/pkg/application"
	"ybub/models"
)

func (w *Workspace) reviewUpload(ctx context.Context, projectID, digest string) error {
	p, s, err := w.configured(projectID)
	if err != nil {
		return err
	}
	scanCtx, cancelScan := context.WithTimeout(ctx, 30*time.Minute)
	plan, err := w.ssh.Sync(scanCtx, s, p, "push", "", false, nil)
	cancelScan()
	if err != nil {
		return err
	}
	if plan.Digest != digest {
		return diagnostics.With("SYNC_REVIEW", errors.New("上传清单已变化，请重新预览"))
	}
	if len(plan.Changes) == 0 {
		return errors.New("没有待上传的文件或目录")
	}
	return confirmUpload(ctx, p, s, plan)
}

func confirmUpload(ctx context.Context, p models.Project, s models.Server, plan models.SyncPreview) error {
	target := fmt.Sprintf("%s / %s\n%s@%s:%d\n%s", s.Name, p.Name, s.Username, s.Host, s.Port, plan.Remote)
	var added, overwritten, dirs int
	var examples []string
	for _, change := range plan.Changes {
		switch change.Action {
		case "新增":
			added++
		case "新建目录":
			dirs++
		case "覆盖":
			overwritten++
			if len(examples) < 3 {
				examples = append(examples, change.Path)
			}
		}
	}
	summary := fmt.Sprintf(uilang.Text("新增 %d 个文件，覆盖 %d 个文件，新建 %d 个目录。", "Add %d files, overwrite %d files, create %d directories."), added, overwritten, dirs)
	first := fmt.Sprintf(uilang.Text("本机来源\n%s\n\n服务器目标\n%s\n\n%s", "Local source\n%s\n\nServer destination\n%s\n\n%s"), plan.Local, target, summary)
	reviewCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if err := askUpload(reviewCtx, uilang.Text("核对上传目标（1/2）", "Review upload destination (1/2)"), first, uilang.Text("目标正确，继续", "Destination verified, continue")); err != nil {
		return err
	}
	last := target + "\n\n" + summary
	if len(examples) > 0 {
		last += uilang.Text("\n将覆盖的路径\n", "\nPaths to overwrite\n") + strings.Join(examples, "\n")
		if overwritten > len(examples) {
			last += fmt.Sprintf(uilang.Text("\n另有 %d 个文件将被覆盖。", "\n%d more files will be overwritten."), overwritten-len(examples))
		}
	}
	return askUpload(reviewCtx, uilang.Text("确认写入服务器（2/2）", "Confirm write to server (2/2)"), last, uilang.Text("确认上传", "Confirm upload"))
}

func askUpload(ctx context.Context, title, message, accept string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	app := application.Get()
	if app == nil {
		return errors.New("请在 YBub 桌面确认上传")
	}
	window, ok := app.Window.GetByName("main")
	if !ok {
		return errors.New("请打开 YBub 主窗口确认上传")
	}
	window.Show()
	window.UnMinimise()
	window.Focus()
	answer := make(chan bool, 1)
	dialog := app.Dialog.Question().SetTitle(title).SetMessage(message).AttachToWindow(window)
	dialog.AddButton(uilang.Text("取消", "Cancel")).SetAsCancel().SetAsDefault().OnClick(func() { answer <- false })
	dialog.AddButton(accept).OnClick(func() { answer <- true })
	go dialog.Show()
	select {
	case yes := <-answer:
		if !yes {
			return errors.New("已取消上传")
		}
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}
