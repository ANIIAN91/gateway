package ops

import (
	"os"
	"os/exec"
	"strings"
)

type BitwardenSSHStatus struct {
	SSHAuthSockConfigured bool   `json:"ssh_auth_sock_configured"`
	SSHAuthSockPath       string `json:"ssh_auth_sock_path,omitempty"`
	SSHAuthSockExists     bool   `json:"ssh_auth_sock_exists"`
	SSHAuthSockIsSocket   bool   `json:"ssh_auth_sock_is_socket"`
	BWSessionConfigured   bool   `json:"bw_session_configured"`
	BWCLIAvailable        bool   `json:"bw_cli_available"`
	Ready                 bool   `json:"ready"`
}

type BitwardenSSHChecker struct {
	Stat     func(string) (os.FileInfo, error)
	LookPath func(string) (string, error)
}

func CheckBitwardenSSHConfig(sshAuthSock, bwSession string) BitwardenSSHStatus {
	return BitwardenSSHChecker{}.Check(sshAuthSock, bwSession)
}

func (c BitwardenSSHChecker) Check(sshAuthSock, bwSession string) BitwardenSSHStatus {
	stat := c.Stat
	if stat == nil {
		stat = os.Stat
	}
	lookPath := c.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}

	sshAuthSock = strings.TrimSpace(sshAuthSock)
	bwSession = strings.TrimSpace(bwSession)

	status := BitwardenSSHStatus{
		SSHAuthSockConfigured: sshAuthSock != "",
		SSHAuthSockPath:       sshAuthSock,
		BWSessionConfigured:   bwSession != "",
	}
	if _, err := lookPath("bw"); err == nil {
		status.BWCLIAvailable = true
	}
	if sshAuthSock == "" {
		return status
	}

	info, err := stat(sshAuthSock)
	if err == nil {
		status.SSHAuthSockExists = true
		status.SSHAuthSockIsSocket = info.Mode()&os.ModeSocket != 0
	}
	status.Ready = status.SSHAuthSockConfigured && status.SSHAuthSockExists && status.SSHAuthSockIsSocket
	return status
}
