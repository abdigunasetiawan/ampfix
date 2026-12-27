package main

import (
	"ampfix/internal/repair"
	"bufio"
	"bytes"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestStudentFlow(t *testing.T) {
	root := t.TempDir()
	conf := filepath.Join(root, "apache", "conf", "httpd.conf")
	original := "Listen 80\r\nServerName localhost:80\r\n"
	if err := os.MkdirAll(filepath.Dir(conf), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(conf, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(input string, args ...string) string {
		var b bytes.Buffer
		u := ui{in: bufio.NewReader(strings.NewReader(input)), out: &b, config: filepath.Join(root, "language")}
		if status := u.run(append([]string{"--path", root}, args...)); status != 0 {
			t.Fatal(status, b.String())
		}
		return b.String()
	}
	if out := run("1\n0\n"); !strings.Contains(out, "mulai di sini") {
		t.Fatal(out)
	}
	if out := run("", "--help", "--lang", "en"); !strings.Contains(out, "Double-click") {
		t.Fatal(out)
	}
	if out := run("", "--help"); !strings.Contains(out, "Klik dua kali") {
		t.Fatal(out)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	l.Close()
	args := []string{"fix", "apache", "--port", port}
	run("", append(args, "--dry-run")...)
	run("\n", args...)
	if _, err := os.Stat(filepath.Join(root, ".ampfix")); !os.IsNotExist(err) {
		t.Fatal("unexpected backup")
	}
	expect := func(want string) {
		t.Helper()
		b, e := os.ReadFile(conf)
		if e != nil || string(b) != want {
			t.Fatal(e, string(b))
		}
	}
	expect(original)
	if _, e := repair.ApplyPreview(root, l.Addr().(*net.TCPAddr).Port, "outdated preview"); e == nil {
		t.Fatal("accepted stale preview")
	}
	run("YA\n", args...)
	expect(strings.ReplaceAll(original, "80", port))
	ids, e := repair.List(root)
	if e != nil || len(ids) != 1 {
		t.Fatal(ids, e)
	}
	run("yes\n", "restore", ids[0], "--lang", "en")
	expect(original)
}
