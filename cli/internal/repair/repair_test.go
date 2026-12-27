package repair

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const original = "# Listen 81\r\nListen 80\r\nServerName localhost:80\r\n"

func fixture(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "apache", "conf")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(dir, "httpd.conf")
	if err := os.WriteFile(conf, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	return root, conf
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("got %q (%v), want %q", got, err, want)
	}
}

func TestApplyAndRestore(t *testing.T) {
	root, conf := fixture(t)
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	if _, err := Apply(root, port); !errors.Is(err, errPort) {
		t.Fatalf("busy port: %v", err)
	}
	l.Close()
	diff, err := Preview(root, port)
	if err != nil || !strings.Contains(diff, fmt.Sprintf("+ Listen %d", port)) {
		t.Fatalf("diff: %q %v", diff, err)
	}
	assertFile(t, conf, original)
	if _, err := os.Stat(filepath.Join(root, ".ampfix")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("dry run created files")
	}
	id, err := Apply(root, port)
	if err != nil {
		t.Fatal(err)
	}
	modified := strings.ReplaceAll(original, "80", fmt.Sprint(port))
	assertFile(t, conf, modified)
	if err := Restore(root, id); err != nil {
		t.Fatal(err)
	}
	assertFile(t, conf, original)
	ids, err := List(root)
	if err != nil || len(ids) != 2 {
		t.Fatalf("backups %v %v", ids, err)
	}
	for _, item := range ids {
		if item != id {
			assertFile(t, filepath.Join(root, ".ampfix", "backups", item, "httpd.conf"), modified)
		}
	}
}

func TestInvalidBackup(t *testing.T) {
	root, conf := fixture(t)
	id, err := Backup(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".ampfix", "backups", id, "httpd.conf")
	if err := os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, inval := range []string{id, "../" + id, "..", "A:/other", ""} {
		if !errors.Is(Restore(root, inval), errBackup) {
			t.Fatalf("accepted %q", inval)
		}
	}
	ids, err := List(root)
	if len(ids) != 0 || err != nil {
		t.Fatalf("listed bad backup: %v %v", ids, err)
	}
	assertFile(t, conf, original)
}

func TestFailedValidationRollsBack(t *testing.T) {
	root, conf := fixture(t)
	a, err := openApache(root)
	if err != nil {
		t.Fatal(err)
	}
	next := []byte("Listen 8181")
	calls := 0
	id, err := a.commit(next, func(path string) error {
		calls++
		assertFile(t, path, string(next))
		if path == conf {
			return errSyntax
		}
		return nil
	})
	if calls != 2 || !errors.Is(err, errSyntax) || id == "" {
		t.Fatal(calls, err, id)
	}
	assertFile(t, conf, original)
}

func TestValidationDoesNotReplaceConcurrentEdit(t *testing.T) {
	root, conf := fixture(t)
	a, err := openApache(root)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.commit([]byte("Listen 8181"), func(path string) error {
		return os.WriteFile(conf, []byte("Listen 9090"), 0644)
	})
	if !errors.Is(err, errChanged) {
		t.Fatal(err)
	}
	assertFile(t, conf, "Listen 9090")
}

func TestRefuseUnsafeChanges(t *testing.T) {
	for _, config := range []string{"#Listen 80", "Listen 443", "Listen 0", "Listen 99999", "Listen 80\nListen 81", "Listen $PORT", "Listen 8080", "Listen 80\n<VirtualHost *:80>\nServerName test:80\n</VirtualHost>"} {
		if _, _, err := plan([]byte(config), 8080); err == nil {
			t.Errorf("accepted %q", config)
		}
	}
	if _, _, err := plan([]byte(original), 0); !errors.Is(err, errRange) || !strings.Contains(Explain(err, "id"), "Pilih") {
		t.Fatal(err)
	}
	in := []byte("  Listen 127.0.0.1:80 http # private\nServerName site:80\nServerName other:9999")
	out, diff, err := plan(in, 8181)
	if err != nil || !bytes.Equal(out, bytes.ReplaceAll(in, []byte(":80"), []byte(":8181"))) || strings.Contains(diff, "private") {
		t.Fatal(err, string(out), diff)
	}
}

func TestRefuseBackupLink(t *testing.T) {
	root, conf := fixture(t)
	dest := filepath.Join(root, "destination")
	if err := os.Mkdir(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		// Junctions require no developer-mode or administrator privileges.
		cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", ".ampfix", "destination")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	} else if err := os.Symlink(dest, filepath.Join(root, ".ampfix")); err != nil {
		t.Fatal(err)
	}
	if _, err := Backup(root); !errors.Is(err, errPath) {
		t.Fatal(err)
	}
	assertFile(t, conf, original)
}

func TestInvalidApacheBinary(t *testing.T) {
	root, conf := fixture(t)
	a, err := openApache(root)
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "apache", "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "httpd.exe"), []byte("invalid"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := a.replace([]byte("Listen 8181")); !errors.Is(err, errSyntax) {
		t.Fatal(err)
	}
	assertFile(t, conf, original)
}
