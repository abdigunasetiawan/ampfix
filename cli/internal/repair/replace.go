package repair

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func (a *apache) validate(conf string) error {
	bin := filepath.Join(a.dir, "bin", "httpd.exe")
	if err := safe(bin); err != nil {
		return err
	}
	if _, err := os.Stat(bin); errors.Is(err, os.ErrNotExist) {
		// A configuration-only installation has no Apache syntax checker.
		return nil
	} else if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-d", a.dir, "-f", conf, "-t")
	cmd.Dir = a.dir
	if err := cmd.Run(); err != nil {
		return errSyntax
	}
	return nil
}

func (a *apache) replace(next []byte) (string, error) {
	return a.commit(next, a.validate)
}

func (a *apache) commit(next []byte, check func(string) error) (string, error) {
	if err := a.prepare(); err != nil {
		return "", err
	}
	lock := filepath.Join(a.store, "write.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", errBusy
		}
		return "", err
	}
	defer os.Remove(lock)

	id, err := a.snapshot()
	if err != nil {
		return "", err
	}
	if err := a.swap(a.data, next, check); err != nil {
		return id, err
	}
	readBack, err := read(a.conf)
	if err == nil && bytes.Equal(readBack, next) {
		err = check(a.conf)
	} else {
		err = errChanged
	}
	if err != nil {
		if undo := a.swap(next, a.data, nil); undo != nil {
			return id, fmt.Errorf("%w (%s): %v", errUndo, id, undo)
		}
		if restored, e := read(a.conf); e != nil || !bytes.Equal(restored, a.data) {
			return id, fmt.Errorf("%w (%s)", errUndo, id)
		}
		return id, err
	}
	return id, nil
}

// Stage beside the destination so that replacing it does not cross volumes.
// Refuse to overwrite another editor's changes, even during rollback.
func (a *apache) swap(expected, next []byte, check func(string) error) error {
	f, err := os.CreateTemp(filepath.Dir(a.conf), ".ampfix-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err := writeAndClose(f, next); err != nil {
		return err
	}
	if err := os.Chmod(name, a.mode); err != nil {
		return err
	}
	if check != nil {
		if err := check(name); err != nil {
			return err
		}
	}
	if staged, err := read(name); err != nil || !bytes.Equal(staged, next) {
		return errChanged
	}
	if current, err := read(a.conf); err != nil || !bytes.Equal(current, expected) {
		return errChanged
	}
	return os.Rename(name, a.conf)
}
