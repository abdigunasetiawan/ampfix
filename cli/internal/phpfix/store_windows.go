package phpfix

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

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

func read(path string) ([]byte, error) {
	if err := regular(path); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > 2<<20 || info.Size() == 0 {
		return nil, errPath
	}
	return os.ReadFile(path)
}

func open(root string) (*install, error) {
	if !filepath.IsAbs(root) || len(filepath.VolumeName(root)) != 2 || strings.ContainsAny(root[2:], ":;\"$") {
		return nil, errPath
	}
	root = filepath.Clean(root)
	if root == filepath.Dir(root) {
		return nil, errPath
	}
	p := &install{dir: filepath.Join(root, "php"), store: filepath.Join(root, ".ampfix", "php")}
	p.conf = filepath.Join(p.dir, "php.ini")
	data, err := read(p.conf)
	if err != nil {
		return nil, errPath
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, errFormat
	}
	p.before = data
	if err := safe(p.store); err != nil {
		return nil, err
	}
	return p, nil
}

var validID = regexp.MustCompile("^[0-9]{8}-[0-9]{6}-[0-9]{9}-[a-f0-9]{8}$")

func (p *install) load(id string) ([]byte, error) {
	if !validID.MatchString(id) {
		return nil, errBackup
	}
	dir := filepath.Join(p.store, id)
	data, err := read(filepath.Join(dir, "php.ini"))
	if err != nil {
		return nil, errBackup
	}
	sum, err := read(filepath.Join(dir, "sha256"))
	if err != nil || string(sum) != fmt.Sprintf("%x", sha256.Sum256(data)) {
		return nil, errBackup
	}
	return data, nil
}

func save(f *os.File, data []byte) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

func (p *install) snapshot() (string, error) {
	var salt [4]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", err
	}
	id := strings.Replace(time.Now().Format("20060102-150405.000000000"), ".", "-", 1) + fmt.Sprintf("-%x", salt)
	dir := filepath.Join(p.store, id)
	if err := os.Mkdir(dir, 0700); err != nil {
		return "", err
	}
	for name, data := range map[string][]byte{"php.ini": p.before, "sha256": []byte(fmt.Sprintf("%x", sha256.Sum256(p.before)))} {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return "", err
		}
		if err := save(f, data); err != nil {
			return "", err
		}
	}
	if b, err := p.load(id); err != nil || !bytes.Equal(b, p.before) {
		return "", errBackup
	}
	return id, nil
}

func (p *install) swap(previous, data []byte) error {
	if err := safe(p.dir); err != nil {
		return err
	}
	file, err := os.CreateTemp(p.dir, ".ampfix-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err := save(file, data); err != nil {
		return err
	}
	if b, err := read(name); err != nil || !bytes.Equal(b, data) {
		return errChanged
	}
	if b, err := read(p.conf); err != nil || !bytes.Equal(b, previous) {
		return errChanged
	}
	return os.Rename(name, p.conf)
}

func (p *install) commit(next []byte, check func([]byte) error) (string, error) {
	if err := check(next); err != nil {
		return "", err
	}
	if err := safe(p.store); err != nil {
		return "", err
	}
	if err := os.MkdirAll(p.store, 0700); err != nil {
		return "", err
	}
	lock := filepath.Join(p.store, "write.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		if os.IsExist(err) {
			return "", errBusy
		}
		return "", err
	}
	defer os.Remove(lock)
	if b, err := read(p.conf); err != nil || !bytes.Equal(b, p.before) {
		return "", errChanged
	}
	id, err := p.snapshot()
	if err != nil {
		return "", err
	}
	if err = p.swap(p.before, next); err != nil {
		return id, err
	}
	actual, err := read(p.conf)
	if err != nil || !bytes.Equal(actual, next) {
		return id, errUndo
	}
	if err = check(actual); err != nil {
		if p.swap(next, p.before) != nil {
			return id, errUndo
		}
		if b, e := read(p.conf); e != nil || !bytes.Equal(b, p.before) {
			return id, errUndo
		}
	}
	return id, err
}

func List(root string) ([]string, error) {
	p, err := open(root)
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(p.store)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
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

// Reject restore if it would overwrite unrelated edits to php.ini.
func Restore(root, id string) error {
	p, err := open(root)
	if err != nil {
		return err
	}
	target, err := p.load(id)
	if err != nil {
		return err
	}
	prior := *p
	prior.before = target
	a, _, err := p.plan()
	if err != nil {
		return err
	}
	b, _, err := prior.plan()
	if err != nil {
		return err
	}
	if !bytes.Equal(a, b) || bytes.Equal(target, p.before) {
		return errChanged
	}
	_, err = p.commit(target, p.probe)
	return err
}
