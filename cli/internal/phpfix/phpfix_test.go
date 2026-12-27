package phpfix

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (string, *install) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "php")
	if err := os.MkdirAll(filepath.Join(dir, "ext"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"php.exe", "ext/php_pdo_mysql.dll", "ext/php_mysqli.dll"} {
		put(t, filepath.Join(dir, s), []byte("fake"))
	}
	put(t, filepath.Join(dir, "php.ini"), []byte("[PHP]\r\nextension_dir=\""+filepath.Join(dir, "ext")+"\"\r\nextension_dir = \"ext\"\r\n;   extension=mysqli\r\n;extension=mysqli ; secret\r\nextension=pdo_mysql\r\n[Date]\r\n"))
	p, err := open(root)
	if err != nil {
		t.Fatal(err)
	}
	return root, p
}

func same(t *testing.T, path string, want []byte) {
	t.Helper()
	if b, err := os.ReadFile(path); err != nil || !bytes.Equal(want, b) {
		t.Fatalf("%s changed unexpectedly: %v", path, err)
	}
}

func TestPreview(t *testing.T) {
	root, p := fixture(t)
	diff, err := Preview(root)
	if err != nil || strings.Contains(diff, "secret") || strings.Contains(diff, "pdo_mysql") || !strings.Contains(diff, "+ extension=mysqli") {
		t.Fatal(diff, err)
	}
	next, _, _ := p.plan()
	if !bytes.Equal(next, bytes.Replace(p.before, []byte(";extension=mysqli"), []byte("extension=mysqli"), 1)) {
		t.Fatal(string(next))
	}
	if _, e := ApplyPreview(root, "stale"); e != errChanged {
		t.Fatal(e)
	}
	if _, e := ApplyPreview(root, diff); e != errProbe {
		t.Fatal(e)
	}
	same(t, p.conf, p.before)
	if _, e := os.Stat(p.store); !os.IsNotExist(e) {
		t.Fatal("unexpected storage write")
	}
	put(t, p.conf, next)
	if diff, err := Preview(root); err != nil || diff != "" {
		t.Fatal(diff, err)
	}
}

func TestMissingAndDuplicate(t *testing.T) {
	_, p := fixture(t)
	p.before = []byte("[PHP]\r\nextension_dir=ext\r\n[Date]\r\n")
	next, _, err := p.plan()
	if err != nil || string(next) != "[PHP]\r\nextension_dir=ext\r\nextension=mysqli\r\nextension=pdo_mysql\r\n[Date]\r\n" {
		t.Fatal(string(next), err)
	}
	for _, s := range []string{"extension=mysqli\nextension=php_mysqli.dll", "extension_dir=../ext", "extension_dir=other", "extension=C:/php_mysqli.dll", "extension=$module", "extension=\"unclosed", "[PATH=/]", "unknown text", ";extension=mysqli\n;extension=mysqli"} {
		p.before = []byte("[PHP]\nextension_dir=ext\n" + s)
		if _, _, err := p.plan(); err == nil {
			t.Fatal("unexpectedly accepted", s)
		}
	}
}

func TestVerifyRollbackAndCorruption(t *testing.T) {
	root, p := fixture(t)
	data, _, _ := p.plan()
	count := 0
	id, e := p.commit(data, func([]byte) error {
		count++
		if count == 2 {
			return errProbe
		}
		return nil
	})
	if count != 2 || id == "" || e != errProbe {
		t.Fatal(count, id, e)
	}
	same(t, p.conf, p.before)
	ids, e := List(root)
	if e != nil || len(ids) != 1 || ids[0] != id {
		t.Fatal(ids, e)
	}
	put(t, filepath.Join(p.store, id, "php.ini"), []byte("tampered"))
	if e := Restore(root, id); e != errBackup {
		t.Fatal(e)
	}
	if e := Restore(root, ".."); e != errBackup {
		t.Fatal(e)
	}
	ids, e = List(root)
	if e != nil || len(ids) != 0 {
		t.Fatal(ids, e)
	}
	same(t, p.conf, p.before)
}

func TestConcurrentEdit(t *testing.T) {
	root, p := fixture(t)
	next, _, _ := p.plan()
	id, e := p.commit(next, func([]byte) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	changed := append(next, []byte("; new edits")...)
	put(t, p.conf, changed)
	if e := Restore(root, id); e != errChanged {
		t.Fatal(e)
	}
	same(t, p.conf, changed)
}

func TestRejectLinks(t *testing.T) {
	root, p := fixture(t)
	target := filepath.Join(root, "backups")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", ".ampfix", "backups")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	if _, e := Preview(root); e != errPath {
		t.Fatal(e)
	}
	if err := os.Remove(filepath.Join(root, ".ampfix")); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(p.conf, filepath.Join(root, "linked.ini")); err != nil {
		t.Fatal(err)
	}
	if _, e := Preview(root); e != errPath {
		t.Fatal(e)
	}
}

func TestLocalPHP(t *testing.T) {
	dir := os.Getenv("AMPFIX_TEST_PHP")
	if dir == "" {
		t.Skip("set AMPFIX_TEST_PHP to a trusted PHP 8 directory for the optional DLL test")
	}
	root, p := fixture(t)
	for _, s := range []string{"php.exe", "php8ts.dll", "ext/php_pdo_mysql.dll", "ext/php_mysqli.dll"} {
		b, e := os.ReadFile(filepath.Join(dir, s))
		if e != nil {
			t.Fatal(e)
		}
		put(t, filepath.Join(p.dir, s), b)
	}
	diff, e := Preview(root)
	if e != nil {
		t.Fatal(e)
	}
	id, e := ApplyPreview(root, diff)
	if id == "" || e != nil {
		t.Fatal(id, e)
	}
	if d, e := Preview(root); e != nil || d != "" {
		t.Fatal(d, e)
	}
	if err := Restore(root, id); err != nil {
		t.Fatal(err)
	}
	same(t, p.conf, p.before)
	if ids, e := List(root); len(ids) != 2 || e != nil {
		t.Fatal(ids, e)
	}
}
