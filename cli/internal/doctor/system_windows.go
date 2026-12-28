package doctor

import (
	"ampfix/internal/quitfix"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var queryImage = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")

func processPath(pid int) string {
	if pid == 4 {
		return "System"
	}
	const queryLimitedInformation = 0x1000
	handle, err := syscall.OpenProcess(queryLimitedInformation, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(handle)
	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	if ok, _, _ := queryImage.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}

func quitBlocked(root string) bool {
	ok, err := quitfix.Writable(root)
	return err == nil && !ok
}

func openPorts() listeners {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "netstat.exe")
	if !filepath.IsAbs(path) {
		return nil
	}
	data, err := exec.CommandContext(ctx, path, "-ano").Output()
	if err != nil {
		return nil
	}
	return parseListeners(string(data))
}
