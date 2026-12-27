package doctor

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsLoopbackListener(t *testing.T) {
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	port := socket.Addr().(*net.TCPAddr).Port
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, pid := range openPorts()[port] {
		if pid == os.Getpid() && strings.EqualFold(filepath.Clean(processPath(pid)), filepath.Clean(exe)) {
			return
		}
	}
	t.Fatalf("could not identify this test process listening on port %d", port)
}
