package mysqlfix

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const sample = "# port=1\r\n[client]\r\nport=3306\r\nsocket=\"x3306\"\r\n[mysqld]\r\nport = 3306 # 3306\r\ndatadir=\"C:/xampp/mysql/data\"\r\n[mysqldump]\r\nquick\r\n"

func TestParse(t *testing.T) {
	cfg, err := parse([]byte(sample))
	if err != nil || cfg.port != 3306 {
		t.Fatal(cfg.port, err)
	}
	want := strings.NewReplacer("\nport=3306", "\nport=3307", "port = 3306 # 3306", "port = 3307 # 3306").Replace(sample)
	if got := string(cfg.edit(3307)); got != want {
		t.Fatal(got)
	}
	for _, bad := range []string{
		"", "[client]\nport=3306\n", sample + "!include other.ini\n", sample + "[mysqld]\nport=3308\n",
		sample + "[mariadb]\nport=3308\n", "[mysqld]\nport='3306'\n", "[mysqld]\nport=70000\n",
	} {
		if _, err := parse([]byte(bad)); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	// A client that points elsewhere is not ours to change.
	cfg, err = parse([]byte("[client]\nport=9\n[mysqld]\nport=3306\n"))
	if err != nil || string(cfg.edit(3307)) != "[client]\nport=9\n[mysqld]\nport=3307\n" {
		t.Fatal(err)
	}
}

func TestApplyRestore(t *testing.T) {
	root := t.TempDir()
	conf := filepath.Join(root, "mysql", "bin", "my.ini")
	if err := os.MkdirAll(filepath.Dir(conf), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(conf, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	expectFile := func(s string) {
		t.Helper()
		if b, err := os.ReadFile(conf); err != nil || string(b) != s {
			t.Fatal(string(b), err)
		}
	}
	write(sample)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	diff, err := Preview(root, port)
	if err != nil || !strings.Contains(diff, "+ port="+strconv.Itoa(port)) || strings.Contains(diff, "datadir") {
		t.Fatal(diff, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".ampfix")); !os.IsNotExist(err) {
		t.Fatal("preview wrote files")
	}
	write(sample + "\r\n")
	if _, err := ApplyPreview(root, port, diff); err != errChanged {
		t.Fatal(err)
	}
	write(sample)
	id, err := ApplyPreview(root, port, diff)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse([]byte(sample))
	changed := string(cfg.edit(port))
	expectFile(changed)
	if ids, err := List(root); err != nil || len(ids) != 1 || ids[0] != id {
		t.Fatal(ids, err)
	}
	write(changed + "extra\r\n")
	if err := Restore(root, id); err != errChanged {
		t.Fatal(err)
	}
	write(changed)
	if err := Restore(root, id); err != nil {
		t.Fatal(err)
	}
	expectFile(sample)
	if Restore(root, "..") != errBackup {
		t.Fatal("bad id")
	}
}
