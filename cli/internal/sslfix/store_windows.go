package sslfix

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
	p := &install{dir: filepath.Join(root, "apache"), store: filepath.Join(root, ".ampfix", "ssl")}
	p.conf = filepath.Join(p.dir, "conf", "extra", "httpd-ssl.conf")
	p.mainPath = filepath.Join(p.dir, "conf", "httpd.conf")
	main, err := read(p.mainPath)
	if err != nil || bytes.IndexByte(main, 0) >= 0 {
		return nil, errPath
	}
	p.main = main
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
	data, err := read(filepath.Join(dir, "httpd-ssl.conf"))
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
	for name, data := range map[string][]byte{"httpd-ssl.conf": p.before, "sha256": []byte(fmt.Sprintf("%x", sha256.Sum256(p.before)))} {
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
