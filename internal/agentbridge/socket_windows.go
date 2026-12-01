package agentbridge

import (
	"context"
	"errors"
	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
	"net"
)

func pipeIdentity(id string) (string, *windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", nil, err
	}
	sid := user.User.Sid
	return `\\.\pipe\ybub-mcp-` + sid.String() + "-" + id, sid, nil
}

func listenLocal(id string) (net.Listener, error) {
	name, sid, err := pipeIdentity(id)
	if err != nil {
		return nil, err
	}
	return winio.ListenPipe(name, &winio.PipeConfig{
		SecurityDescriptor: "O:" + sid.String() + "D:P(D;;GA;;;NU)(A;;GA;;;" + sid.String() + ")",
		MessageMode:        true, InputBufferSize: 65536, OutputBufferSize: 65536,
	})
}

func dialLocal(ctx context.Context, id string) (net.Conn, error) {
	name, sid, err := pipeIdentity(id)
	if err != nil {
		return nil, err
	}
	conn, err := winio.DialPipeAccess(ctx, name, windows.GENERIC_READ|windows.GENERIC_WRITE|windows.READ_CONTROL)
	if err != nil {
		return nil, err
	}
	fd, ok := conn.(interface{ Fd() uintptr })
	if !ok {
		conn.Close()
		return nil, errors.New("无法核对本机管道所有者")
	}
	sd, err := windows.GetSecurityInfo(windows.Handle(fd.Fd()), windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		conn.Close()
		return nil, err
	}
	owner, _, err := sd.Owner()
	if err != nil || !owner.Equals(sid) {
		conn.Close()
		return nil, errors.New("本机管道所有者与当前账户不匹配")
	}
	return conn, nil
}
