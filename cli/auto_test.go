package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ampfix/internal/doctor"
	"ampfix/internal/quitfix"

	"golang.org/x/sys/windows"
)

// The test binary doubles as mysqld.exe, so the port has the expected owner,
// and as php.exe for the syntax check.
func TestMain(m *testing.M) {
	if strings.EqualFold(filepath.Base(os.Args[0]), "php.exe") {
		os.Exit(0) // Accepts any syntax check.
	}
	if addr := os.Getenv("AMPFIX_TEST_LISTEN"); addr != "" {
		if _, err := net.Listen("tcp", addr); err != nil {
			os.Exit(1)
		}
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Each step answers one prompt.
type steps []func() string

func (s *steps) Read(p []byte) (int, error) {
	if len(*s) == 0 {
		return 0, io.EOF
	}
	text := (*s)[0]()
	*s = (*s)[1:]
	return copy(p, text), nil
}

func busy(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l.Addr().(*net.TCPAddr).Port
}

func TestAutoFix(t *testing.T) {
	root := t.TempDir()
	path := func(name string) string { return filepath.Join(root, filepath.FromSlash(name)) }
	write := func(name, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path(name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path(name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	content := func(name string) string {
		b, err := os.ReadFile(path(name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	web, db := busy(t), busy(t)
	apache := fmt.Sprintf("Listen %d\r\nServerName localhost:%d\r\n", web, web)
	my := fmt.Sprintf("[client]\r\nport=%d\r\n[mysqld]\r\nport=%d\r\n", db, db)
	pma := fmt.Sprintf("<?php\r\n$i = 0;\r\n$i++;\r\n$cfg['Servers'][$i]['host'] = '127.0.0.1';\r\n$cfg['Servers'][$i]['port'] = '%d';\r\n", db)
	write("apache/conf/httpd.conf", apache)
	write("mysql/bin/my.ini", my)
	write("phpMyAdmin/config.inc.php", pma)
	write("php/php.ini", "[PHP]\r\nextension=mysqli\r\nextension=pdo_mysql\r\n")
	write(quitfix.Name, "x")
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;BA)(A;;FR;;;BU)")
	if err != nil {
		t.Fatal(err)
	}
	acl, _, _ := sd.DACL()
	if err = windows.SetNamedSecurityInfo(path(quitfix.Name), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	run := func(in io.Reader, args ...string) (string, int) {
		out.Reset()
		u := ui{in: bufio.NewReader(in), out: &out, config: path("language")}
		status := u.run(append([]string{"--path", root, "--lang", "id"}, args...))
		return out.String(), status
	}
	unchanged := func() {
		t.Helper()
		if ok, _ := quitfix.Writable(root); ok || content("apache/conf/httpd.conf") != apache || content("mysql/bin/my.ini") != my {
			t.Fatal("changed without approval")
		}
	}

	text, status := run(strings.NewReader("YA\n"), "fix", "--dry-run")
	for _, want := range []string{"Ganti port Apache", "Ganti port MySQL", "izin mengubah xampp-control.ini", "Belum ada yang diubah"} {
		if status != 0 || !strings.Contains(text, want) {
			t.Fatal(want, status, text)
		}
	}
	unchanged()
	if text, _ = run(strings.NewReader("\n"), "fix"); !strings.Contains(text, "Dibatalkan") {
		t.Fatal(text)
	}
	unchanged()

	exe, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	write("mysql/bin/mysqld.exe", string(exe))
	write("php/php.exe", string(exe))
	startMySQL := func() string {
		_, port, _ := strings.Cut(content("mysql/bin/my.ini"), "[mysqld]\r\nport=")
		addr := "127.0.0.1:" + strings.TrimSpace(port)
		cmd := exec.Command(path("mysql/bin/mysqld.exe"))
		cmd.Env = append(os.Environ(), "AMPFIX_TEST_LISTEN="+addr)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
		for range 100 {
			if c, err := net.Dial("tcp", addr); err == nil {
				c.Close()
				return "\n"
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("helper did not listen")
		return ""
	}
	in := steps{func() string { return "A\n" }, func() string { return "YA\n" }, startMySQL, func() string { return "0\n" }, func() string { return "0\n" }}
	text, _ = run(&in)
	for _, want := range []string{"[BERES] Ganti port Apache ke ", "[BERES] Ganti port MySQL ke ", "[BERES] Beri akun", "[BERES] Samakan port phpMyAdmin", "klik Start di Apache dan MySQL", "klik Start di Apache."} {
		if !strings.Contains(text, want) {
			t.Fatal(want, text)
		}
	}
	if strings.Contains(text, "GAGAL") || strings.Count(text, "Ketik YA") != 1 {
		t.Fatal(text)
	}
	if ok, err := quitfix.Writable(root); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if has(doctor.Scan(root), "AP001", "MY001", "PM002", "XC001") {
		t.Fatal(doctor.Scan(root))
	}
	if text, _ = run(strings.NewReader("B\n4\n1\nYA\n0\n")); !strings.Contains(text, "Port MySQL dipulihkan") || content("mysql/bin/my.ini") != my {
		t.Fatal(text)
	}
}
