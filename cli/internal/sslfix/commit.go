package sslfix

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Validate against a temporary main config whose SSL Include points to the
// staged file. Never overwrite the user's main configuration.
func (p *install) validate(candidate string) error {
	bin := filepath.Join(p.dir, "bin", "httpd.exe")
	if regular(bin) != nil {
		return errSyntax
	}
	main := p.mainPath
	if candidate != p.conf {
		lines := strings.Split(string(p.main), "\n")
		lines[p.include] = "Include \"conf/extra/" + filepath.Base(candidate) + "\""
		tmp, e := os.CreateTemp(filepath.Dir(main), ".ampfix-main-*.tmp")
		if e != nil {
			return e
		}
		main = tmp.Name()
		defer os.Remove(main)
		if err := save(tmp, []byte(strings.Join(lines, "\n"))); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-d", p.dir, "-f", main, "-t")
	cmd.Dir = p.dir
	if cmd.Run() != nil {
		return errSyntax
	}
	return nil
}
func sameFile(path string, want []byte) bool {
	b, e := read(path)
	return e == nil && bytes.Equal(b, want)
}

func (p *install) swap(prev, next []byte, check func(string) error) error {
	if safe(p.conf) != nil {
		return errPath
	}
	f, e := os.CreateTemp(filepath.Dir(p.conf), ".ampfix-ssl-*.tmp")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if e = save(f, next); e != nil {
		return e
	}
	if check != nil {
		if !sameFile(p.mainPath, p.main) {
			return errChanged
		}
		if e = check(name); e != nil {
			return e
		}
		if !sameFile(p.mainPath, p.main) {
			return errChanged
		}
	}
	if !sameFile(name, next) || !sameFile(p.conf, prev) {
		return errChanged
	}
	return os.Rename(name, p.conf)
}
func (p *install) commit(next []byte, check func(string) error) (string, error) {
	if safe(p.store) != nil {
		return "", errPath
	}
	if err := os.MkdirAll(p.store, 0700); err != nil {
		return "", err
	}
	// Use the same write lock as HTTP repairs, since validation reads both files.
	locks := filepath.Join(filepath.Dir(p.store), "backups")
	if safe(locks) != nil {
		return "", errPath
	}
	if err := os.MkdirAll(locks, 0700); err != nil {
		return "", err
	}
	lock := filepath.Join(locks, "write.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		if os.IsExist(err) {
			return "", errBusy
		}
		return "", err
	}
	defer os.Remove(lock)
	if !sameFile(p.mainPath, p.main) || !sameFile(p.conf, p.before) {
		return "", errChanged
	}
	id, err := p.snapshot()
	if err != nil {
		return "", err
	}
	if err = p.swap(p.before, next, check); err != nil {
		return id, err
	}
	err = check(p.conf)
	if !sameFile(p.conf, next) || !sameFile(p.mainPath, p.main) {
		err = errChanged
	}
	if err != nil {
		if p.swap(next, p.before, nil) != nil || !sameFile(p.conf, p.before) {
			return id, fmt.Errorf("%w (%s)", errUndo, id)
		}
	}
	return id, err
}
