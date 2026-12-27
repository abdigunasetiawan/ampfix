package recovery

import (
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

// MariaDB option files are line-oriented. Reject ambiguous bytes rather than
// allowing an extra directive or truncation by the client's C string parser.
func validPassword(p []byte) bool {
	if len(p) > 256 {
		return false
	}
	for _, v := range p {
		if v < 32 || v == 127 {
			return false
		}
	}
	return true
}

func clientOptions(p []byte) []byte {
	b := make([]byte, 0, 32+2*len(p))
	b = append(b, "[client]\npassword=\""...)
	for _, v := range p {
		if v == '\\' || v == '"' {
			b = append(b, '\\')
		}
		b = append(b, v)
	}
	return append(b, "\"\n"...)
}

// Each client receives one in-memory --defaults-file. Use a local, single-use
// pipe and check its reader's PID before sending any credentials. No secret
// goes into process arguments, environment or filesystem, even on interruption.
func runClient(cmd *exec.Cmd, password []byte) error {
	if len(password) == 0 {
		return cmd.Run()
	}
	if !validPassword(password) {
		return formatErr
	}
	if len(cmd.Args) < 2 || cmd.Args[1] != "--no-defaults" {
		return pipeErr
	}
	name := "AmpFixConfig" + randomID()
	path, _ := syscall.UTF16PtrFromString("\\\\.\\pipe\\" + name)
	const outbound = 2
	const firstInstance = 0x80000
	const rejectRemote = 8
	const nonblocking = 1
	h, _, _ := kernel.NewProc("CreateNamedPipeW").Call(uintptr(unsafe.Pointer(path)), outbound|firstInstance, rejectRemote|nonblocking, 1, 4096, 0, 0, 0)
	if syscall.Handle(h) == syscall.InvalidHandle {
		return pipeErr
	}
	defer func() {
		if syscall.Handle(h) != syscall.InvalidHandle {
			syscall.CloseHandle(syscall.Handle(h))
		}
	}()
	// The extended local path keeps MariaDB from normalizing away the dot.
	cmd.Args[1] = "--defaults-file=\\\\?\\pipe\\" + name
	if err := cmd.Start(); err != nil {
		return pipeErr
	}
	fail := func() error { cmd.Process.Kill(); cmd.Wait(); return pipeErr }
	connect := kernel.NewProc("ConnectNamedPipe")
	deadline := time.Now().Add(3 * time.Second)
	for {
		ok, _, e := connect.Call(h, 0)
		if ok != 0 || e == syscall.Errno(535) {
			break
		} // ERROR_PIPE_CONNECTED
		if e != syscall.Errno(536) || time.Now().After(deadline) {
			return fail()
		} // ERROR_PIPE_LISTENING
		time.Sleep(5 * time.Millisecond)
	}
	var pid uint32
	ok, _, _ := kernel.NewProc("GetNamedPipeClientProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
	if ok == 0 || int(pid) != cmd.Process.Pid {
		return fail()
	}
	opts := clientOptions(password)
	var written uint32
	e := syscall.WriteFile(syscall.Handle(h), opts, &written, nil)
	clear(opts)
	if e != nil || int(written) != len(opts) {
		return fail()
	}
	// Closing the writer delivers EOF after queued bytes. Do not disconnect
	// first: DisconnectNamedPipe would discard any unread bytes.
	syscall.CloseHandle(syscall.Handle(h))
	h = uintptr(syscall.InvalidHandle)
	return cmd.Wait()
}
