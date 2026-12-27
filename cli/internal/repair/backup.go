package repair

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
	"time"
)

type apache struct {
	dir, conf, store string
	data             []byte
	mode             os.FileMode
}

// Check every component, including Windows junctions. IDs are further
// restricted to the exact format we generate before any path is joined.
func safe(path string) error {
	parent := filepath.Dir(path)
	if path != parent {
		if err := safe(parent); err != nil {
			return err
		}
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return errPath
	}
	return nil
}

func read(path string) ([]byte, error) {
	if err := safe(path); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil, errPath
	}
	return os.ReadFile(path)
}

func openApache(root string) (*apache, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errPath
	}
	root, err := filepath.Abs(root)
	if err != nil || root == filepath.Dir(root) || strings.HasPrefix(root, "\\\\") ||
		strings.Contains(root[len(filepath.VolumeName(root)):], ":") {
		return nil, errPath
	}
	dir := filepath.Join(root, "apache")
	conf := filepath.Join(dir, "conf", "httpd.conf")
	data, err := read(conf)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(conf)
	if err != nil {
		return nil, err
	}
	return &apache{dir, conf, filepath.Join(root, ".ampfix", "backups"), data, info.Mode().Perm()}, nil
}

var idFormat = regexp.MustCompile("^[0-9]{8}-[0-9]{6}-[a-f0-9]{8}$")

func (a *apache) load(id string) ([]byte, error) {
	if !idFormat.MatchString(id) {
		return nil, errBackup
	}
	dir := filepath.Join(a.store, id)
	data, err := read(filepath.Join(dir, "httpd.conf"))
	if err != nil {
		return nil, errBackup
	}
	sum, err := read(filepath.Join(dir, "sha256"))
	if err != nil || string(sum) != fmt.Sprintf("%x", sha256.Sum256(data)) {
		return nil, errBackup
	}
	return data, nil
}

func (a *apache) prepare() error {
	if err := safe(a.store); err != nil {
		return err
	}
	return os.MkdirAll(a.store, 0700)
}

func (a *apache) snapshot() (string, error) {
	if err := a.prepare(); err != nil {
		return "", err
	}
	var nonce [4]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	id := time.Now().Format("20060102-150405") + fmt.Sprintf("-%x", nonce)
	dir := filepath.Join(a.store, id)
	if err := os.Mkdir(dir, 0700); err != nil {
		return "", err
	}
	sum := []byte(fmt.Sprintf("%x", sha256.Sum256(a.data)))
	for _, file := range []struct {
		name string
		data []byte
	}{{"httpd.conf", a.data}, {"sha256", sum}} {
		f, err := os.OpenFile(filepath.Join(dir, file.name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		if err := writeAndClose(f, file.data); err != nil {
			return "", err
		}
	}
	if stored, err := a.load(id); err != nil || !bytes.Equal(stored, a.data) {
		return "", errBackup
	}
	return id, nil
}

func writeAndClose(f *os.File, data []byte) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

// Backup saves only Apache's primary configuration.
func Backup(root string) (string, error) {
	a, err := openApache(root)
	if err != nil {
		return "", err
	}
	return a.snapshot()
}

// List returns only complete, verified backups, newest timestamp first.
func List(root string) ([]string, error) {
	a, err := openApache(root)
	if err != nil {
		return nil, err
	}
	if err := safe(a.store); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(a.store)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() {
			if _, err := a.load(e.Name()); err == nil {
				ids = append(ids, e.Name())
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	return ids, nil
}

// Restore makes a fresh snapshot before replacing the current configuration.
func Restore(root, id string) error {
	a, err := openApache(root)
	if err != nil {
		return err
	}
	data, err := a.load(id)
	if err != nil {
		return err
	}
	_, err = a.replace(data)
	return err
}
