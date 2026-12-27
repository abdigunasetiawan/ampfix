package sslfix

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mainFixture = "Listen 80\r\nServerName localhost:80\r\nLoadModule ssl_module modules/mod_ssl.so\r\nInclude conf/extra/httpd-ssl.conf\r\n"
const sslFixture = "# private comment 443\r\nListen 443\r\n<VirtualHost _default_:443>\r\n  ServerName www.example.com:443\t\r\nSSLEngine on\r\n</VirtualHost>\r\n"

func put(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}
func setup(t *testing.T) (string, *install) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "XAMPP test")
	put(t, filepath.Join(root, "apache/conf/httpd.conf"), []byte(mainFixture))
	put(t, filepath.Join(root, "apache/conf/extra/httpd-ssl.conf"), []byte(sslFixture))
	p, e := open(root)
	if e != nil {
		t.Fatal(e)
	}
	return root, p
}
func port(t *testing.T) int {
	t.Helper()
	l, e := net.Listen("tcp", ":0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
func TestPreviewAndGuard(t *testing.T) {
	root, p := setup(t)
	n := port(t)
	diff, e := Preview(root, n)
	if e != nil || strings.Contains(diff, "private") || strings.Count(diff, fmt.Sprint(n)) < 3 {
		t.Fatal(diff, e)
	}
	if _, e := os.Stat(p.store); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if _, e := ApplyPreview(root, n, ""); !errors.Is(e, errChanged) {
		t.Fatal(e)
	}
	put(t, p.mainPath, append(p.main, []byte("# edit")...))
	if _, e := ApplyPreview(root, n, diff); !errors.Is(e, errChanged) {
		t.Fatal(e)
	}
	if !sameFile(p.conf, p.before) {
		t.Fatal("unexpected write")
	}
}
func TestUnsupported(t *testing.T) {
	root, p := setup(t)
	n := port(t)
	for _, s := range []string{
		sslFixture + sslFixture,
		sslFixture + "Listen 443",
		strings.ReplaceAll(sslFixture, "SSLEngine on", "SSLEngine off"),
		strings.ReplaceAll(sslFixture, "com:443", "com:444"),
		strings.ReplaceAll(sslFixture, "Listen 443", "Listen 127.0.0.1:443"),
		sslFixture + "Include other.conf",
	} {
		put(t, p.conf, []byte(s))
		if _, e := Preview(root, n); !errors.Is(e, errFormat) {
			t.Fatal(s, e)
		}
	}
	put(t, p.conf, p.before)
	put(t, p.mainPath, []byte(strings.ReplaceAll(mainFixture, "Listen 80", fmt.Sprintf("Listen %d", n))))
	if _, e := Preview(root, n); !errors.Is(e, errPort) {
		t.Fatal(e)
	}
	put(t, p.mainPath, p.main)
	ln, e := net.Listen("tcp", ":0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	if _, e := Preview(root, ln.Addr().(*net.TCPAddr).Port); !errors.Is(e, errPort) {
		t.Fatal(e)
	}
}
func TestValidationAndRollback(t *testing.T) {
	root, p := setup(t)
	next, _, e := p.plan(port(t))
	if e != nil {
		t.Fatal(e)
	}
	steps := 0
	id, e := p.commit(next, func(path string) error {
		steps++
		if !sameFile(path, next) {
			t.Fatal("unexpected candidate")
		}
		if path == p.conf {
			return errSyntax
		}
		return nil
	})
	if e != errSyntax || steps != 2 || !sameFile(p.conf, p.before) || !sameFile(p.mainPath, p.main) {
		t.Fatal(id, e, steps)
	}
	ids, e := List(root)
	if e != nil || len(ids) != 1 || ids[0] != id {
		t.Fatal(ids, e)
	}
	put(t, filepath.Join(p.store, id, "httpd-ssl.conf"), []byte("tampered"))
	if err := Restore(root, id); err != errBackup {
		t.Fatal(err)
	}
	if err := Restore(root, "../"+id); err != errBackup {
		t.Fatal(err)
	}
	if ids, e := List(root); e != nil || len(ids) != 0 {
		t.Fatal(ids, e)
	}
}
func TestConcurrentEdits(t *testing.T) {
	root, p := setup(t)
	next, _, e := p.plan(port(t))
	if e != nil {
		t.Fatal(e)
	}
	edited := append(p.before, []byte("# new comment")...)
	id, e := p.commit(next, func(string) error { put(t, p.conf, edited); return nil })
	if e != errChanged || !sameFile(p.conf, edited) {
		t.Fatal(e)
	}
	if e := Restore(root, id); e != errChanged {
		t.Fatal(e)
	}
}
func TestHardLinkAndMissingApache(t *testing.T) {
	root, p := setup(t)
	n := port(t)
	diff, e := Preview(root, n)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := ApplyPreview(root, n, diff); e != errSyntax {
		t.Fatal(e)
	}
	if !sameFile(p.conf, p.before) {
		t.Fatal("config changed without validator")
	}
	if e = os.Link(p.conf, filepath.Join(root, "link")); e != nil {
		t.Fatal(e)
	}
	if _, e := Preview(root, n); e != errPath {
		t.Fatal(e)
	}
}

// Copy only executable files. Neither live configs nor private keys are staged.
func TestApacheBinary(t *testing.T) {
	src := os.Getenv("AMPFIX_TEST_APACHE")
	if src == "" {
		t.Skip("set AMPFIX_TEST_APACHE to a trusted XAMPP Apache directory")
	}
	root, p := setup(t)
	dlls, e := filepath.Glob(filepath.Join(src, "bin", "*.dll"))
	if e != nil {
		t.Fatal(e)
	}
	for _, path := range append(dlls, filepath.Join(src, "bin", "httpd.exe"), filepath.Join(src, "modules", "mod_ssl.so")) {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		put(t, filepath.Join(p.dir, filepath.Base(filepath.Dir(path)), filepath.Base(path)), b)
	}
	if e := os.Mkdir(filepath.Join(p.dir, "logs"), 0700); e != nil {
		t.Fatal(e)
	}
	old, n := port(t), port(t)
	if old == n {
		t.Fatal("port reuse")
	}
	before := bytes.ReplaceAll(p.before, []byte("443"), []byte(fmt.Sprint(old)))
	put(t, p.conf, before)
	diff, e := Preview(root, n)
	if e != nil {
		t.Fatal(e)
	}
	id, e := ApplyPreview(root, n, diff)
	if e != nil {
		t.Fatal(e)
	}
	if !sameFile(p.mainPath, p.main) || sameFile(p.conf, before) {
		t.Fatal("unexpected configuration")
	}
	if e = Restore(root, id); e != nil {
		t.Fatal(e)
	}
	if !sameFile(p.mainPath, p.main) || !sameFile(p.conf, before) {
		t.Fatal("not restored")
	}
	ids, e := List(root)
	if e != nil || len(ids) != 2 {
		t.Fatal(e, ids)
	}
}
func TestStandardPreview(t *testing.T) {
	src := os.Getenv("AMPFIX_TEST_APACHE")
	if src == "" {
		t.Skip("set AMPFIX_TEST_APACHE to the standard local Apache directory for a read-only preview")
	}
	root := filepath.Dir(src)
	diff, e := Preview(root, port(t))
	if e != nil || !strings.Contains(diff, "Listen") {
		t.Fatal(e)
	}
}
