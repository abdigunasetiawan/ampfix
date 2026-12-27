package pmafix

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type install struct{ conf, ini, php, store, before string }

func safe(path string) error {
	for {
		name, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			return errPath
		}
		attrs, err := syscall.GetFileAttributes(name)
		if err != nil && !errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) && !errors.Is(err, syscall.ERROR_PATH_NOT_FOUND) {
			return errPath
		}
		if err == nil && attrs&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return errPath
		}
		parent := filepath.Dir(path)
		if parent == path {
			return nil
		}
		path = parent
	}
}

func regular(path string) error {
	if err := safe(path); err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var info syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &info) != nil || info.NumberOfLinks != 1 || info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return errPath
	}
	return nil
}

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
	var nonce [8]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return "", e
	}
	path := filepath.Join(parent, time.Now().Format("20060102-150405")+fmt.Sprintf("-%x", nonce))
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return "", e
	}
	if e = syscall.CreateDirectory(p, &a); e != nil {
		return "", e
	}
	return path, nil
}

func read(path string) (string, error) {
	if regular(path) != nil {
		return "", errPath
	}
	f, e := os.Stat(path)
	if e != nil || f.Size() == 0 || f.Size() > 2<<20 {
		return "", errPath
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return "", errPath
	}
	return string(b), nil
}
func open(root string) (*install, error) {
	if !filepath.IsAbs(root) || len(filepath.VolumeName(root)) != 2 || strings.ContainsAny(root[2:], ":\x00") {
		return nil, errPath
	}
	root = filepath.Clean(root)
	if filepath.Dir(root) == root {
		return nil, errPath
	}
	volume, e := syscall.UTF16PtrFromString(root[:3])
	if e != nil {
		return nil, errPath
	}
	kernel := syscall.NewLazyDLL("kernel32.dll")
	drive, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(volume)))
	var flags uint32
	ok, _, _ := kernel.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(volume)), 0, 0, 0, 0, uintptr(unsafe.Pointer(&flags)), 0, 0)
	if drive != 3 || ok == 0 || flags&8 == 0 {
		return nil, errPath
	} // FILE_PERSISTENT_ACLS
	p := &install{conf: filepath.Join(root, "phpMyAdmin", "config.inc.php"), ini: filepath.Join(root, "mysql", "bin", "my.ini"), php: filepath.Join(root, "php", "php.exe"), store: filepath.Join(root, ".ampfix", "pma")}
	if safe(p.store) != nil {
		return nil, errPath
	}
	p.before, e = read(p.conf)
	if e != nil {
		return nil, errPath
	}
	return p, nil
}

// Store only a port token and pre/post fingerprints. No PHP, password or user
// name is retained. The inverse patch can only change the numeric port.
var validID = regexp.MustCompile("^[0-9]{8}-[0-9]{6}-[a-f0-9]{16}$")
var hashText = regexp.MustCompile("^[a-f0-9]{64}$")

func sum(data string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(data))) }
func (p *install) load(id string) ([]string, error) {
	if !validID.MatchString(id) {
		return nil, errBackup
	}
	data, e := read(filepath.Join(p.store, id, "port.undo"))
	if e != nil {
		return nil, errBackup
	}
	fields := strings.Split(data, "\n")
	if len(fields) != 4 || fields[0] != "" && !number.MatchString(fields[0]) || !hashText.MatchString(fields[1]) || !hashText.MatchString(fields[2]) || sum(strings.Join(fields[:3], "\n")) != fields[3] {
		return nil, errBackup
	}
	return fields, nil
}
func write(path, data string) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.WriteString(data)
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e != nil {
		// Cleanup only the new file we created with O_EXCL.
		_ = os.Remove(path)
	}
	return e
}
func (p *install) snapshot(next string) (string, error) {
	c, e := parse(p.before)
	if e != nil {
		return "", e
	}
	dir, e := privateDir(p.store)
	if e != nil {
		return "", e
	}
	id := filepath.Base(dir)
	meta := c.value + "\n" + sum(p.before) + "\n" + sum(next)
	if write(filepath.Join(dir, "port.undo"), meta+"\n"+sum(meta)) != nil {
		return "", errBackup
	}
	if f, err := p.load(id); err != nil || strings.Join(f[:3], "\n") != meta {
		return "", errBackup
	}
	return id, nil
}
func List(root string) ([]string, error) {
	p, e := open(root)
	if e != nil {
		return nil, e
	}
	files, e := os.ReadDir(p.store)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	var ids []string
	for _, f := range files {
		if f.IsDir() {
			if _, err := p.load(f.Name()); err == nil {
				ids = append(ids, f.Name())
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	return ids, nil
}
func Restore(root, id string) error {
	p, e := open(root)
	if e != nil {
		return e
	}
	f, e := p.load(id)
	if e != nil {
		return e
	}
	if sum(p.before) != f[2] {
		return errChanged
	}
	c, e := parse(p.before)
	if e != nil {
		return e
	}
	next, e := c.change(f[0])
	if e != nil || sum(next) != f[1] {
		return errBackup
	}
	if _, e = parse(next); e != nil {
		return e
	}
	_, e = p.commit(next, "", p.lint)
	return e
}

// Lint via stdin. Ignore all diagnostics because they can quote source text.
func (p *install) lint(data string) error {
	if regular(p.php) != nil {
		return errSyntax
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.php, "-n", "-l")
	sys := os.Getenv("SystemRoot")
	cmd.Env = []string{"SystemRoot=" + sys, "PATH=" + filepath.Join(sys, "System32")}
	cmd.Dir = filepath.Dir(p.php)
	cmd.Stdin = strings.NewReader(data)
	if cmd.Run() != nil {
		return errSyntax
	}
	return nil
}

// Stage in the ACL-protected snapshot folder, never in phpMyAdmin's web root.
// ReplaceFileW keeps the original DACL, unlike renaming a private staging file.
func (p *install) swap(id, old, next string) error {
	temp := filepath.Join(p.store, id, "pending.php")
	if safe(temp) != nil {
		return errPath
	}
	if e := write(temp, next); e != nil {
		return e
	}
	defer os.Remove(temp)
	if b, e := read(temp); e != nil || b != next {
		return errChanged
	}
	if b, e := read(p.conf); e != nil || b != old {
		return errChanged
	}
	original, _ := syscall.UTF16PtrFromString(p.conf)
	staged, _ := syscall.UTF16PtrFromString(temp)
	ok, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("ReplaceFileW").Call(uintptr(unsafe.Pointer(original)), uintptr(unsafe.Pointer(staged)), 0, 0, 0, 0)
	if ok == 0 {
		if b, err := read(p.conf); err != nil || b != old {
			return errUndo
		}
		return e
	}
	return nil
}
func (p *install) commit(next, diff string, check func(string) error) (string, error) {
	if err := check(next); err != nil {
		return "", err
	}
	if safe(p.store) != nil || os.MkdirAll(p.store, 0700) != nil || safe(p.store) != nil {
		return "", errPath
	}
	lock := filepath.Join(p.store, "write.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		return "", errBusy
	}
	defer os.Remove(lock)
	if b, err := read(p.conf); err != nil || b != p.before {
		return "", errChanged
	}
	if diff != "" {
		if target, d, e := p.plan(); e != nil || target != next || d != diff {
			return "", errChanged
		}
	}
	id, err := p.snapshot(next)
	if err != nil {
		return "", err
	}
	if err = p.swap(id, p.before, next); err != nil {
		return id, err
	}
	if b, e := read(p.conf); e != nil || b != next {
		return id, errUndo
	}
	err = check(next)
	if b, e := read(p.conf); e != nil || b != next {
		// An editor saved something else during validation. Never
		// overwrite that independent edit while attempting rollback.
		return id, errUndo
	}
	if err != nil {
		if p.swap(id, next, p.before) != nil {
			return id, errUndo
		}
		if b, e := read(p.conf); e != nil || b != p.before {
			return id, errUndo
		}
	}
	return id, err
}
