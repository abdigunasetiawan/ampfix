package recovery

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")

func randomID() string {
	var id [16]byte
	if _, e := rand.Read(id[:]); e != nil {
		panic(e)
	}
	return fmt.Sprintf("%x", id)
}
func localPath(p string) bool {
	if !filepath.IsAbs(p) || len(filepath.VolumeName(p)) != 2 || strings.ContainsAny(p[2:], ":\x00") {
		return false
	}
	root, _ := syscall.UTF16PtrFromString(p[:2] + "\\")
	kind, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(root)))
	return kind == 3
}
func overlap(root, destination string) bool {
	f, e := os.Stat(root)
	if e != nil {
		return true
	}
	for p := destination; ; p = filepath.Dir(p) {
		other, err := os.Stat(p)
		if err == nil && os.SameFile(f, other) {
			return true
		}
		if err != nil && !os.IsNotExist(err) {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
	}
}
func plain(path string) bool {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return false
	}
	a, e := syscall.GetFileAttributes(p)
	return e == nil && a&syscall.FILE_ATTRIBUTE_REPARSE_POINT == 0
}
func safePath(path string) bool {
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		_, err := os.Lstat(p)
		if !errors.Is(err, os.ErrNotExist) && !plain(p) {
			return false
		}
		if p == filepath.Dir(p) {
			return true
		}
	}
}

// Windows rejects this open if any writer has the file open; holding the
// handle denies new writers and deletes through the whole recovery attempt.
func guard(path string) (*os.File, error) {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, pathErr
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if e != nil {
		return nil, busy
	}
	var info syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(h, &info) != nil || info.NumberOfLinks != 1 || info.FileAttributes&(syscall.FILE_ATTRIBUTE_REPARSE_POINT|syscall.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		syscall.CloseHandle(h)
		return nil, pathErr
	}
	return os.NewFile(uintptr(h), path), nil
}
func stopped() bool {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = syscall.Process32First(h, &p); e == nil; e = syscall.Process32Next(h, &p) {
		switch strings.ToLower(syscall.UTF16ToString(p.ExeFile[:])) {
		case "mysqld.exe", "mariadbd.exe", "mysqld-nt.exe":
			return false
		}
	}
	return e == syscall.ERROR_NO_MORE_FILES
}
func available(folder string, required int64) bool {
	p, e := syscall.UTF16PtrFromString(folder)
	if e != nil {
		return false
	}
	var free uint64
	ok, _, _ := kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	return ok != 0 && free >= uint64(required)
}

// Avoid inherited read access for other users of shared lab computers.
func privateDir(parent string) (string, error) {
	token, e := syscall.OpenCurrentProcessToken()
	if e != nil {
		return "", e
	}
	defer token.Close()
	user, e := token.GetTokenUser()
	if e != nil {
		return "", e
	}
	sid, e := user.User.Sid.String()
	if e != nil {
		return "", e
	}
	sddl, _ := syscall.UTF16PtrFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;" + sid + ")")
	var sd uintptr
	ok, _, e := syscall.NewLazyDLL("advapi32.dll").NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW").Call(uintptr(unsafe.Pointer(sddl)), 1, uintptr(unsafe.Pointer(&sd)), 0)
	if ok == 0 {
		return "", e
	}
	defer syscall.LocalFree(syscall.Handle(sd))
	var a syscall.SecurityAttributes
	a.Length = uint32(unsafe.Sizeof(a))
	a.SecurityDescriptor = sd
	path := filepath.Join(parent, time.Now().Format("20060102-150405")+"-"+randomID()[:12])
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return "", e
	}
	if e = syscall.CreateDirectory(p, &a); e != nil {
		return "", e
	}
	return path, nil
}

// Kill the disposable server even if the console window is closed mid-export.
func serverJob() (syscall.Handle, error) {
	job, _, e := kernel.NewProc("CreateJobObjectW").Call(0, 0)
	if job == 0 {
		return 0, e
	}
	h := syscall.Handle(job)
	// JOBOBJECT_EXTENDED_LIMIT_INFORMATION on Windows x64: LimitFlags at offset 16.
	var info [144]byte
	info[17] = 0x20 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	ok, _, e := kernel.NewProc("SetInformationJobObject").Call(job, 9, uintptr(unsafe.Pointer(&info[0])), unsafe.Sizeof(info))
	if ok == 0 {
		syscall.CloseHandle(h)
		return 0, e
	}
	return h, nil
}
func attach(job syscall.Handle, pid int) error {
	h, e := syscall.OpenProcess(0x101, false, uint32(pid))
	if e != nil {
		return e
	}
	defer syscall.CloseHandle(h)
	ok, _, e := kernel.NewProc("AssignProcessToJobObject").Call(uintptr(job), uintptr(h))
	if ok == 0 {
		return e
	}
	return nil
}
