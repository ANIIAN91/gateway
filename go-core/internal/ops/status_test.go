package ops

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckBitwardenSSHConfigNeedsSSHAuthSock(t *testing.T) {
	status := BitwardenSSHChecker{
		LookPath: func(string) (string, error) { return "", os.ErrNotExist },
	}.Check("", "")

	if status.Ready || status.SSHAuthSockConfigured || status.SSHAuthSockExists {
		t.Fatalf("expected missing SSH_AUTH_SOCK status: %#v", status)
	}
	if status.BWCLIAvailable {
		t.Fatalf("expected bw CLI to be unavailable in test status: %#v", status)
	}
}

func TestCheckBitwardenSSHConfigReportsReadySocketWithoutSessionLeak(t *testing.T) {
	socketPath := filepath.Join(t.TempDir(), "agent.sock")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	status := BitwardenSSHChecker{
		LookPath: func(string) (string, error) { return "/usr/bin/bw", nil },
	}.Check(socketPath, "secret-session")

	if !status.Ready || !status.SSHAuthSockExists || !status.SSHAuthSockIsSocket {
		t.Fatalf("expected ready SSH agent socket status: %#v", status)
	}
	if !status.BWSessionConfigured || !status.BWCLIAvailable {
		t.Fatalf("expected redacted Bitwarden flags: %#v", status)
	}
	if status.SSHAuthSockPath != socketPath {
		t.Fatalf("expected socket path only, got %#v", status)
	}
}

func TestCheckBitwardenSSHConfigRejectsRegularFile(t *testing.T) {
	socketPath := filepath.Join(t.TempDir(), "agent.sock")
	if err := os.WriteFile(socketPath, []byte("not a socket"), 0o600); err != nil {
		t.Fatal(err)
	}

	status := BitwardenSSHChecker{
		LookPath: func(string) (string, error) { return "", os.ErrNotExist },
	}.Check(socketPath, "")

	if status.Ready {
		t.Fatalf("regular files must not count as SSH agent sockets: %#v", status)
	}
	if !status.SSHAuthSockExists || status.SSHAuthSockIsSocket {
		t.Fatalf("unexpected regular file status: %#v", status)
	}
}
