package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRescueCliBoundaries(t *testing.T) {
	root := t.TempDir()
	ini := "[PHP]\r\nextension_dir=ext\r\n;extension=mysqli\r\nextension=pdo_mysql\r\n"
	files := map[string]string{"php/php.ini": ini, "php/php.exe": "not executable", "php/ext/php_mysqli.dll": "", "php/ext/php_pdo_mysql.dll": ""}
	for path, data := range files {
		target := filepath.Join(root, path)
		if e := os.MkdirAll(filepath.Dir(target), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(target, []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	for _, tc := range []struct {
		lang, cmd, input, want string
		status                 int
	}{
		{"id", "fix php --dry-run", "YA\n", "+ extension=mysqli", 0},
		{"en", "fix php", "\n", "Cancelled", 0},
		{"id", "fix php", "yes\n", "Dibatalkan", 0},
		{"en", "fix php", "", "Cancelled", 0},
		{"en", "fix php --port 8080", "YES\n", "Preview port change", 2},
		{"id", "php backup list", "", "Belum ada", 0},
		{"id", "mysql recover --dry-run", "YA\n", "Ekspor belum selesai", 1},
		{"en", "mysql recover", "YES\n", "Export incomplete", 1},
	} {
		var b bytes.Buffer
		u := ui{in: bufio.NewReader(strings.NewReader(tc.input)), out: &b, config: filepath.Join(root, "language")}
		args := append([]string{"--path", root, "--lang", tc.lang}, strings.Fields(tc.cmd)...)
		status := u.run(args)
		if status != tc.status || !strings.Contains(b.String(), tc.want) {
			t.Errorf("%s got %d: %s", tc.cmd, status, b.String())
		}
	}
	for path, data := range files {
		if b, e := os.ReadFile(filepath.Join(root, path)); e != nil || string(b) != data {
			t.Fatal("changed", path, e)
		}
	}
	if _, e := os.Stat(filepath.Join(root, ".ampfix")); !os.IsNotExist(e) {
		t.Fatal("unexpected backup")
	}
}
