package workspace

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"
	"ybub/internal/diagnostics"
	"ybub/internal/tasks"
	"ybub/internal/uilang"
	"ybub/models"
	"ybub/services/server"

	"github.com/rs/zerolog/log"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// ServiceStartup restores persisted schedules once the desktop bridge is ready.
func (w *Workspace) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	if err := w.jobs.OpenJournal(w.conf.TaskHistoryPath()); err != nil {
		return err
	}
	for _, project := range w.conf.ListProjects() {
		if err := w.scheduler.AddTask(project, w.scheduleBackup); err != nil {
			log.Error().Err(err).Str("project", project.ID).Msg("无法加载备份计划")
		}
	}
	w.scheduler.Start()
	return nil
}
func (w *Workspace) ServiceShutdown() error {
	wait := w.scheduler.Cron.Stop()
	w.jobs.Shutdown()
	<-wait.Done()
	return w.ssh.ServiceShutdown()
}

func (w *Workspace) ListServers() []models.Server {
	servers := w.conf.ListServers()
	for i := range servers {
		servers[i].Password = ""
		servers[i].Status = models.ServerStatusDisconnected
	}
	return servers
}
func validateServer(s models.Server) error {
	if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Username) == "" || strings.TrimSpace(s.Host) == "" || s.Port < 1 || s.Port > 65535 {
		return errors.New("请填写名称、用户名、主机和有效端口")
	}
	if s.Password == "" && s.IdentityFile == "" && s.CredentialRef == "" {
		return errors.New("请输入 SSH 密码或私钥路径")
	}
	return nil
}
func (w *Workspace) CreateServer(s models.Server) error {
	if s.IdentityFile != "" {
		s.Password = ""
	}
	if err := validateServer(s); err != nil {
		return err
	}
	return w.conf.CreateServer(s)
}
func (w *Workspace) UpdateServer(id string, s models.Server) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	old, err := w.conf.GetServer(id)
	if err != nil {
		return err
	}
	if w.jobs.Busy(id, "") {
		return errors.New("请先等待该服务器的任务结束再编辑")
	}
	if s.Password == "" && s.IdentityFile == "" && old.Host == s.Host && old.Port == s.Port && old.Username == s.Username {
		s.CredentialRef = old.CredentialRef
	}
	if s.IdentityFile != "" {
		s.Password = ""
	}
	if err := validateServer(s); err != nil {
		return err
	}
	if err := w.conf.UpdateServer(id, s); err != nil {
		return err
	}
	if old.Host != s.Host || old.Port != s.Port || old.Username != s.Username {
		for _, p := range w.conf.ListProjectsByServerID(id) {
			delete(w.observed, p.ID)
		}
		w.jobs.Invalidate()
	}
	return nil
}
func (w *Workspace) InspectHostKey(id string) (models.HostKeyInfo, error) {
	s, err := w.conf.GetServer(id)
	if err != nil {
		return models.HostKeyInfo{}, err
	}
	return w.ssh.InspectHostKey(*s)
}
func (w *Workspace) ConfirmHostKey(id string, expected models.HostKeyInfo) error {
	s, err := w.conf.GetServer(id)
	if err != nil {
		return err
	}
	if expected.Host != s.Host || expected.Port != s.Port {
		return errors.New("服务器地址已更新，请重新检查主机指纹")
	}
	return w.ssh.ConfirmHostKey(*s, expected.Fingerprint)
}
func (w *Workspace) TestConnection(id string) error {
	s, err := w.conf.GetServer(id)
	if err != nil {
		return err
	}
	return w.ssh.TestConnection(*s)
}
func (w *Workspace) ListProjects() []models.Project {
	w.mu.Lock()
	defer w.mu.Unlock()
	projects := w.conf.ListProjects()
	next := w.scheduler.NextRuns()
	for i := range projects {
		projects[i].NextBackup = nil
		projects[i].LastBackupRecovery = diagnostics.Lookup(projects[i].LastBackupError)
		if date, ok := next[projects[i].ID]; ok {
			projects[i].NextBackup = &date
		}
	}
	return projects
}
func (w *Workspace) TaskChanges(after int64) models.TaskChanges {
	w.mu.Lock()
	defer w.mu.Unlock()
	delta := w.jobs.Changes(after)
	delta.Observations = maps.Clone(w.observed)
	return delta
}
func (w *Workspace) CancelTask(id string) { w.jobs.Cancel(id) }

var actions = map[string]string{"up": "启动项目", "down": "停止项目", "pull": "拉取镜像", "logs": "读取日志", "inspect": "检查容器状态"}

func (w *Workspace) RunCompose(id, action string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	title, ok := actions[action]
	if !ok {
		return "", errors.New("未知 Compose 操作")
	}
	p, err := w.conf.GetProject(id)
	if err != nil {
		return "", err
	}
	if p.InspectOnly && action != "inspect" {
		return "", errors.New("此项目仅支持巡检")
	}
	s, err := w.conf.GetServer(p.ServerID)
	if err != nil {
		return "", err
	}
	task := models.Task{Title: title, Kind: action, ServerID: s.ID, ProjectID: p.ID, Target: s.Name + " / " + p.Name}
	return w.jobs.Start(task, "compose:"+p.ID, 30*time.Minute, func(ctx context.Context, log func(string)) (tasks.Result, error) {
		obs, err := w.ssh.Compose(ctx, *s, *p, action, log)
		if obs != nil {
			w.mu.Lock()
			w.observed[id] = *obs
			w.mu.Unlock()
		}
		return tasks.Result{Observation: obs}, err
	})
}
func (w *Workspace) RunCommand(id, command string, cols, rows int) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if strings.TrimSpace(command) == "" {
		return "", errors.New("命令不能为空")
	}
	s, err := w.conf.GetServer(id)
	if err != nil {
		return "", err
	}
	task := models.Task{Title: command, Kind: "ssh", ServerID: id, Target: s.Name}
	term, err := server.NewTerminal(cols, rows)
	if err != nil {
		return "", err
	}
	var job string
	job, err = w.jobs.Start(task, "terminal:"+id, 30*time.Minute, func(ctx context.Context, log func(string)) (tasks.Result, error) {
		defer func() {
			w.mu.Lock()
			defer w.mu.Unlock()
			delete(w.terminals, job)
		}()
		return tasks.Result{}, w.ssh.ExecuteTerminal(ctx, *s, command, term, log)
	})
	if err == nil {
		w.terminals[job] = term
	}
	return job, err
}
func (w *Workspace) terminal(job string) (*server.Terminal, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if t := w.terminals[job]; t != nil {
		return t, nil
	}
	return nil, errors.New("终端任务已结束")
}
func (w *Workspace) WriteTerminal(ctx context.Context, job, data string) error {
	t, err := w.terminal(job)
	if err != nil {
		return err
	}
	return t.Write(ctx, data)
}
func (w *Workspace) ResizeTerminal(job string, cols, rows int) error {
	t, err := w.terminal(job)
	if err != nil {
		return err
	}
	return t.Resize(cols, rows)
}
func (w *Workspace) scheduleBackup(p models.Project) error {
	_, err := w.startBackup(p.ID, "定时备份")
	if err == nil {
		return nil
	}
	// Rejections occur before a task ID exists. Record a safe outcome on the backup card.
	recordErr := w.conf.RecordBackup(p.ID, time.Now(), diagnostics.Describe(err, "backup").Code)
	return errors.Join(err, recordErr)
}
func (w *Workspace) StartBackup(id string) (string, error) { return w.startBackup(id, "手动备份") }
func (w *Workspace) startBackup(id, title string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	p, err := w.conf.GetProject(id)
	if err != nil {
		return "", err
	}
	if p.InspectOnly && p.DatabaseBackup == nil {
		return "", errors.New("此项目仅支持巡检")
	}
	if p.DataPath == "" && p.DatabaseBackup == nil {
		return "", errors.New("请先配置备份数据目录")
	}
	s, err := w.conf.GetServer(p.ServerID)
	if err != nil {
		return "", err
	}
	task := models.Task{Title: title, Kind: "backup", ServerID: s.ID, ProjectID: id, Target: fmt.Sprintf("%s / %s", s.Name, p.Name)}
	return w.jobs.Start(task, "backup:"+id, 2*time.Hour, func(ctx context.Context, log func(string)) (tasks.Result, error) {
		snapshotID, err := w.ssh.Backup(ctx, *p, log)
		return tasks.Result{SnapshotID: snapshotID}, err
	})
}

// CheckCompose tests the same CLI entry point used for project operations.
func (w *Workspace) CheckCompose(id string) (string, error) {
	host, err := w.conf.GetServer(id)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var version string
	err = w.ssh.Execute(ctx, *host, "docker compose version --short", "", func(line string, stderr bool) {
		if !stderr && version == "" {
			version = strings.TrimSpace(line)
		}
	})
	if err != nil {
		return "", fmt.Errorf("无法读取 Compose 版本，请检查 SSH 连接及 Docker Compose 插件: %w", err)
	}
	if version == "" {
		return "", errors.New("远端未返回 Compose 版本")
	}
	return version, nil
}

func (w *Workspace) ChooseSyncDirectory() (string, error) {
	return application.Get().Dialog.OpenFile().CanChooseFiles(false).CanChooseDirectories(true).SetTitle(uilang.Text("选择本机同步目录", "Choose local sync directory")).PromptForSingleSelection()
}
