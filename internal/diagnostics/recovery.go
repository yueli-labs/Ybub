package diagnostics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"syscall"

	"github.com/skeema/knownhosts"
	"ybub/models"
)

var guidance = map[string]*models.Recovery{
	"RESTORE_KEY":      {Code: "RESTORE_KEY", Zh: "在项目设置中指定与快照公钥配对的 OpenSSH 恢复私钥，再重新选择归档。", En: "Set the matching OpenSSH recovery private key in project settings, then select the archive again."},
	"OPERATION":        {Code: "OPERATION", Zh: "核对错误详情、当前配置和操作目标，再决定是否重试。", En: "Check the error details, current settings and operation target before retrying."},
	"REMOTE_STATE":     {Code: "REMOTE_STATE", Zh: "先刷新容器状态，核对服务器上的实际结果，再决定下一步。", En: "Refresh container status and check the actual result on the server before proceeding."},
	"SSH_HOST_KEY":     {Code: "SSH_HOST_KEY", Zh: "通过服务器控制台或管理员核对指纹，然后在服务器页确认主机身份。", En: "Verify the fingerprint with the server console or administrator, then confirm the host in Servers."},
	"SSH_LOGIN":        {Code: "SSH_LOGIN", Zh: "在服务器设置中核对 SSH 用户名、密码或私钥，并检查服务端允许的登录方式。", En: "Check the username, password or private key in server settings and the authentication methods allowed by the SSH server."},
	"CREDENTIAL_STORE": {Code: "CREDENTIAL_STORE", Zh: "解锁系统凭据库，在服务器设置中重新保存登录密码。", En: "Unlock the system credential store and save the login password again in server settings."},
	"NETWORK":          {Code: "NETWORK", Zh: "检查网络或 VPN、主机地址、SSH 端口及防火墙，然后在服务器页测试连接。", En: "Check the network or VPN, host address, SSH port and firewall, then test the connection in Servers."},
	"DISK_FULL":        {Code: "DISK_FULL", Zh: "检查报错路径所在磁盘的可用空间，释放空间或更换目标目录后重新预览。", En: "Check free space on the drive named in the error. Free space or change the destination before running again."},
	"FILE_ACCESS":      {Code: "FILE_ACCESS", Zh: "核对路径是否存在，以及当前系统账户对该路径的权限。", En: "Check that the path exists and that the current account has the required permissions."},
	"SYNC_REVIEW":      {Code: "SYNC_REVIEW", Zh: "重新检查两端目录并查看最新变更清单。上传仍需两次确认。", En: "Preview both directories again and review the latest changes. Uploads still require two confirmations."},
	"BACKUP":           {Code: "BACKUP", Zh: "检查备份目标的空间和权限，以及项目的数据目录或数据库服务配置，再创建新快照。", En: "Check destination space and permissions, and the configured source directory or database service. Then create a fresh snapshot."},
	"SNAPSHOT_VERIFY":  {Code: "SNAPSHOT_VERIFY", Zh: "暂停使用这个快照恢复。核对备份磁盘和清单，选择另一个校验通过的快照或重新备份。", En: "Do not restore this snapshot. Check the backup disk and manifest, then choose another verified snapshot or create a new backup."},
	"RESTORE_REVIEW":   {Code: "RESTORE_REVIEW", Zh: "保持业务暂停写入，核对目标库和回滚前快照，再决定是否恢复。", En: "Keep application writes paused. Inspect the target database and pre-restore snapshot before deciding how to proceed."},
	"TASK_INTERRUPTED": {Code: "TASK_INTERRUPTED", Zh: "先核对远端执行结果和本地文件，再决定是否重新执行。", En: "Check the remote result and local files before running the operation again."},
	"JOURNAL":          {Code: "JOURNAL", Zh: "检查本机配置目录的空间及写入权限，修复后刷新任务记录。", En: "Check free space and write access in the local configuration directory, then refresh task history."},
	"TASK_BUSY":        {Code: "TASK_BUSY", Zh: "在任务记录中查看正在执行的操作，等它结束后再试。", En: "Open task history and wait for the active operation to finish before trying again."},
	"SHELL_EXIT":       {Code: "SHELL_EXIT", Zh: "检查终端输出、命令参数和远端权限，并在服务器上核实结果。", En: "Review the terminal output, command arguments and remote permissions. Verify the result on the server."},
}

func Lookup(code string) *models.Recovery { return guidance[code] }

type classified struct {
	code  string
	cause error
}

func (e *classified) Error() string       { return e.cause.Error() }
func (e *classified) Unwrap() error       { return e.cause }
func With(code string, cause error) error { return &classified{code, cause} }

func Describe(err error, operation string) *models.Recovery {
	if err == nil {
		return nil
	}
	var tagged *classified
	var network *net.OpError
	switch {
	case knownhosts.IsHostUnknown(err), knownhosts.IsHostKeyChanged(err):
		return Lookup("SSH_HOST_KEY")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return Lookup("TASK_INTERRUPTED")
	case errors.Is(err, syscall.ENOSPC):
		return Lookup("DISK_FULL")
	case errors.As(err, &tagged):
		return Lookup(tagged.code)
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrPermission):
		return Lookup("FILE_ACCESS")
	case errors.As(err, &network):
		return Lookup("NETWORK")
	}
	switch operation {
	case "sync_pull", "sync_push", "preview_sync", "apply_sync":
		return Lookup("SYNC_REVIEW")
	case "verify", "verify_snapshot":
		return Lookup("SNAPSHOT_VERIFY")
	case "restore", "restore_database", "list_restore_targets":
		return Lookup("RESTORE_REVIEW")
	case "backup", "backup_project":
		return Lookup("BACKUP")
	case "up", "down", "pull", "inspect", "logs", "start_project", "inspect_services":
		return Lookup("REMOTE_STATE")
	case "ssh":
		return Lookup("SHELL_EXIT")
	}
	return Lookup("OPERATION")
}

func Marshal(err error) []byte { data, _ := json.Marshal(Describe(err, "")); return data }

// Tool errors are returned before a task ID exists. Keep their original cause.
func ToolError(err error, operation string) error {
	if err == nil {
		return nil
	}
	hint := Describe(err, operation)
	return fmt.Errorf("[%s] %w\n%s", hint.Code, err, hint.En)
}
