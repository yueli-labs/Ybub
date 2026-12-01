package agentbridge

import (
	"context"
	"errors"
	"time"
	"ybub/internal/diagnostics"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"ybub/internal/tasks"
	"ybub/models"
	"ybub/services/workspace"
)

type projectInput struct {
	ProjectID string `json:"projectId" jsonschema:"Existing project ID from list_projects."`
}
type taskInput struct {
	TaskID string `json:"taskId" jsonschema:"Task ID returned by a project operation."`
}
type snapshotInput struct {
	ProjectID  string `json:"projectId"`
	SnapshotID string `json:"snapshotId" jsonschema:"Snapshot ID returned by get_task or list_snapshots."`
}
type accepted struct {
	TaskID string `json:"taskId"`
}

type projectInfo struct {
	SyncConfigured   bool                   `json:"syncConfigured"`
	DatabaseBackup   *models.DatabaseBackup `json:"databaseBackup,omitempty"`
	InspectOnly      bool                   `json:"inspectOnly"`
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	ServerID         string                 `json:"serverId"`
	ServerName       string                 `json:"serverName"`
	BackupConfigured bool                   `json:"backupConfigured"`
}
type projectsResult struct {
	Projects []projectInfo `json:"projects"`
}

type snapshotInfo struct {
	ID        string            `json:"id"`
	Completed time.Time         `json:"completedAt"`
	Integrity *models.Integrity `json:"integrity,omitempty"`
}
type snapshotsResult struct {
	Snapshots []snapshotInfo `json:"snapshots"`
}

type taskInfo struct {
	ID         string     `json:"id"`
	ProjectID  string     `json:"projectId"`
	Kind       string     `json:"kind"`
	State      string     `json:"state"`
	Archived   bool       `json:"archived"`
	Started    time.Time  `json:"startedAt"`
	Finished   *time.Time `json:"finishedAt,omitempty"`
	SnapshotID string     `json:"snapshotId,omitempty"`
}
type taskDetail struct {
	Recovery *models.Recovery `json:"recovery,omitempty"`
	taskInfo
	Observation *models.Observation `json:"observation,omitempty"`
	Error       string              `json:"error,omitempty"`
}
type historyResult struct {
	Tasks []taskInfo `json:"tasks"`
}

func summary(t models.Task) taskInfo {
	return taskInfo{ID: t.ID, ProjectID: t.ProjectID, Kind: t.Kind, State: t.State, Archived: t.Archived, Started: t.Started, Finished: t.Finished, SnapshotID: t.SnapshotID}
}

func addTool[In, Out any](s *mcp.Server, name, description string, readOnly bool, run func(In) (Out, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly}}, func(_ context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		out, err := run(in)
		return nil, out, diagnostics.ToolError(err, name)
	})
}

func newServer(w *workspace.Workspace, jobs *tasks.Registry) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "ybub", Version: "1.0.0"}, &mcp.ServerOptions{Instructions: "Use list_projects to resolve configured project IDs. Operations return taskId; poll get_task until terminal. After a successful backup use its snapshotId for verify_snapshot. Task IDs and states are shared with the desktop workspace."})
	addTool(s, "list_projects", "List configured Compose projects with their server names and whether a backup source is configured.", true, func(struct{}) (projectsResult, error) {
		names := map[string]string{}
		for _, host := range w.ListServers() {
			names[host.ID] = host.Name
		}
		result := projectsResult{Projects: []projectInfo{}}
		for _, p := range w.ListProjects() {
			result.Projects = append(result.Projects, projectInfo{SyncConfigured: p.SyncLocal != "" && p.SyncRemote != "", ID: p.ID, Name: p.Name, ServerID: p.ServerID, ServerName: names[p.ServerID], BackupConfigured: p.DataPath != "" || p.DatabaseBackup != nil, InspectOnly: p.InspectOnly, DatabaseBackup: p.DatabaseBackup})
		}
		return result, nil
	})
	addTool(s, "inspect_services", "Queue a fresh Compose service inspection. Poll get_task for containers, images, ports, health, and the observation timestamp.", false, func(in projectInput) (accepted, error) {
		id, err := w.RunCompose(in.ProjectID, "inspect")
		return accepted{id}, err
	})
	addTool(s, "start_project", "Run docker compose up -d for an existing project. Compose may create or recreate containers. Poll get_task for the verified service state.", false, func(in projectInput) (accepted, error) {
		id, err := w.RunCompose(in.ProjectID, "up")
		return accepted{id}, err
	})
	addTool(s, "backup_project", "Back up the configured data source for a project. Poll get_task for completion and the exact published snapshotId.", false, func(in projectInput) (accepted, error) {
		id, err := w.StartBackup(in.ProjectID)
		return accepted{id}, err
	})
	addTool(s, "list_snapshots", "List local snapshots for a project, newest first. Snapshots with integrity metadata support verification.", true, func(in projectInput) (snapshotsResult, error) {
		items, err := w.ListSnapshots(in.ProjectID)
		result := snapshotsResult{Snapshots: []snapshotInfo{}}
		for _, item := range items {
			result.Snapshots = append(result.Snapshots, snapshotInfo{ID: item.ID, Completed: item.Completed, Integrity: item.Integrity})
		}
		return result, err
	})
	addTool(s, "verify_snapshot", "Verify the selected local snapshot against its file hashes. Poll get_task for success or failure.", false, func(in snapshotInput) (accepted, error) {
		id, err := w.VerifySnapshot(in.ProjectID, in.SnapshotID)
		return accepted{id}, err
	})
	addTool(s, "list_tasks", "List retained project tasks, newest first, for this project. Includes work started from the desktop.", true, func(in projectInput) (historyResult, error) {
		if in.ProjectID == "" {
			return historyResult{}, errors.New("需要项目 ID")
		}
		result := historyResult{Tasks: []taskInfo{}}
		for _, t := range jobs.ProjectHistory(in.ProjectID) {
			result.Tasks = append(result.Tasks, summary(t))
		}
		return result, nil
	})
	addTool(s, "get_task", "Get one project task's state, available service observation, failure reason, recovery guidance or snapshot ID. Archived tasks keep their outcome and may have fewer details.", true, func(in taskInput) (taskDetail, error) {
		t, ok := jobs.ProjectTask(in.TaskID)
		if !ok {
			return taskDetail{}, errors.New("项目任务不存在或已超出保留范围")
		}
		return taskDetail{taskInfo: summary(t), Recovery: t.Recovery, Observation: t.Observation, Error: t.Error}, nil
	})
	managementTools(s, w)
	return s
}
