package pmafix

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = "<?php\r\n/* Local */\r\n$cfg['blowfish_secret']='private-secret'; /* set your own secret */\r\n$i = 0;\r\n$i++;\r\n$cfg['Servers'][$i]['password'] = 'leave-alone';\r\n$cfg['Servers'][$i]['host'] = '127.0.0.1';\r\n$cfg['Servers'][$i]['connect_type'] = 'tcp';\r\n?>"

func put(t *testing.T, path, s string) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
}
func fixture(t *testing.T) (string, *install) {
	t.Helper()
	root := t.TempDir()
	put(t, filepath.Join(root, "phpMyAdmin", "config.inc.php"), sample)
	put(t, filepath.Join(root, "mysql", "bin", "my.ini"), "[client]\nport=3306\n[mysqld]\nport = 3308 ; new")
	p, e := open(root)
	if e != nil {
		t.Fatal(e)
	}
	return root, p
}
func TestPort(t *testing.T) {
	if n, ok := Port(sample); !ok || n != 3306 {
		t.Fatal(n, ok)
	}
	for _, s := range []string{strings.Replace(sample, "127.0.0.1", "localhost", 1), strings.Replace(sample, "tcp", "socket", 1), strings.Replace(sample, "$i++;", "$i++; $i++;", 1), sample + "echo 'unsafe';", strings.Replace(sample, "?>", "$cfg['Servers'][$i]['host']='127.0.0.1';\n?>", 1), strings.Replace(sample, "?>", "$cfg['Servers'][$i]['port']=getenv('PORT');\n?>", 1), strings.Replace(sample, "?>", "$cfg['Servers'][2]['port']='3307';\n?>", 1)} {
		if _, ok := Port(s); ok {
			t.Fatal("ambiguous server accepted")
		}
	}
	for _, s := range []string{"port=3309", "[mysqld]\nport=3309\nport=3310", "[mysqld]\nport=3307\n!include other.ini", "[mysqld]\nport=3309\nskip-networking"} {
		if _, e := mysqlPort(s); e == nil {
			t.Fatal(s)
		}
	}
}
func TestExplicit(t *testing.T) {
	root, p := fixture(t)
	for _, v := range []string{"3307", "'3307'", "\"3307\"", "''"} {
		s := strings.Replace(sample, "?>", "  $cfg['Servers'][$i]['port'] = "+v+"; // keep\n?>", 1)
		put(t, p.conf, s)
		p, e := open(root)
		if e != nil {
			t.Fatal(e)
		}
		n, d, e := p.plan()
		if e != nil || d == "" {
			t.Fatal(e)
		}
		c, e := parse(n)
		if e != nil || c.port() != 3308 {
			t.Fatal(e)
		}
		old, e := c.change(v)
		if e != nil || old != s {
			t.Fatal("roundtrip failed", e)
		}
	}
}
func TestProtectedBackup(t *testing.T) {
	root, p := fixture(t)
	d, e := Preview(root)
	if e != nil || !strings.Contains(d, "3308") || strings.Contains(d, "leave-alone") || strings.Contains(d, "private-secret") {
		t.Fatal(e)
	}
	if _, e := os.Stat(p.store); !os.IsNotExist(e) {
		t.Fatal("preview wrote a backup")
	}
	next, _, _ := p.plan()
	id, e := p.commit(next, d, func(string) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	if s, e := read(p.conf); e != nil || s != next || !strings.Contains(s, "leave-alone") {
		t.Fatal("credentials altered")
	}
	if list, e := List(root); e != nil || len(list) != 1 || list[0] != id {
		t.Fatal(list, e)
	}
	patch := filepath.Join(p.store, id, "port.undo")
	if b, e := read(patch); e != nil || strings.Contains(b, "private-secret") || strings.Contains(b, "leave-alone") {
		t.Fatal("bad backup")
	}
	if d, e := Preview(root); e != nil || d != "" {
		t.Fatal(d, e)
	}
	put(t, p.conf, strings.Replace(next, "leave-alone", "rotated", 1))
	if e = Restore(root, id); e != errChanged {
		t.Fatal(e)
	}
	put(t, patch, "bogus")
	if e = Restore(root, id); e != errBackup {
		t.Fatal(e)
	}
	if e = Restore(root, "../above"); e != errBackup {
		t.Fatal(e)
	}
}
func TestRefusalsAndRollback(t *testing.T) {
	root, p := fixture(t)
	n, d, e := p.plan()
	if e != nil {
		t.Fatal(e)
	}
	if _, e := ApplyPreview(root, d); e != errSyntax {
		t.Fatal(e)
	}
	calls := 0
	id, e := p.commit(n, d, func(string) error {
		calls++
		if calls == 2 {
			return errSyntax
		}
		return nil
	})
	if id == "" || e != errSyntax || calls != 2 {
		t.Fatal(e)
	}
	if b, e := read(p.conf); e != nil || b != sample {
		t.Fatal("rollback failed")
	}
	put(t, p.ini, "[mysqld]\nport=3309\n")
	if _, e := ApplyPreview(root, d); e != errChanged {
		t.Fatal(e)
	}
	if e := os.Link(p.conf, filepath.Join(root, "copy")); e != nil {
		t.Fatal(e)
	}
	if _, e := Preview(root); e != errPath {
		t.Fatal(e)
	}
	if strings.Contains(Explain(errors.New("private-secret"), "id"), "private-secret") {
		t.Fatal("leak")
	}
}
func TestLocalPHP(t *testing.T) {
	dir := os.Getenv("AMPFIX_TEST_PHP")
	if dir == "" {
		t.Skip("set AMPFIX_TEST_PHP to trusted PHP 8 folder")
	}
	root, p := fixture(t)
	for _, name := range []string{"php.exe", "php8ts.dll"} {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		put(t, filepath.Join(root, "php", name), string(b))
	}
	if p.lint("<?php function ( ;") != errSyntax {
		t.Fatal("invalid PHP accepted")
	}
	diff, e := Preview(root)
	if e != nil {
		t.Fatal(e)
	}
	id, e := ApplyPreview(root, diff)
	if e != nil {
		t.Fatal(e)
	}
	if e := Restore(root, id); e != nil {
		t.Fatal(e)
	}
	if b, e := read(p.conf); e != nil || b != sample {
		t.Fatal("not identical")
	}
}
