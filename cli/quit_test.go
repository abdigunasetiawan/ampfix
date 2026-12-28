package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ampfix/internal/quitfix"

	"golang.org/x/sys/windows"
)

func TestQuitFlow(t *testing.T) {
	root := t.TempDir()
	ini := filepath.Join(root, quitfix.Name)
	for _, p := range []string{filepath.Join(root, "xampp-control.exe"), ini} {
		if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;BA)(A;;FR;;;BU)")
	if err != nil {
		t.Fatal(err)
	}
	acl, _, _ := sd.DACL()
	if err = windows.SetNamedSecurityInfo(ini, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
	run := func(input string, args ...string) string {
		t.Helper()
		var b bytes.Buffer
		u := ui{in: bufio.NewReader(strings.NewReader(input)), out: &b, config: filepath.Join(root, "language")}
		u.run(append([]string{"--path", root, "--lang", "id"}, args...))
		return b.String()
	}
	allowed := func(want bool) {
		t.Helper()
		if ok, err := quitfix.Writable(root); err != nil || ok != want {
			t.Fatal(ok, err)
		}
	}
	if out := run("1\n0\n"); !strings.Contains(out, "[PERIKSA] XC001") || !strings.Contains(out, "Pilih Q") {
		t.Fatal(out)
	}
	run("YA\n", "fix", "quit", "--dry-run")
	run("\n", "fix", "quit")
	allowed(false)
	if out := run("Q\nYA\n\n1\n0\n"); !strings.Contains(out, "Izin tersimpan") || strings.Contains(out, "XC001 ") || strings.Contains(out, "[PERIKSA] XC001") {
		t.Fatal(out)
	}
	allowed(true)
	if out := run("", "fix", "quit"); !strings.Contains(out, "sudah sesuai") {
		t.Fatal(out)
	}
	run("B\n3\nYA\n0\n")
	allowed(false)
}
