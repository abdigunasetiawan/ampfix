package quitfix

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func describe(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return sd.String()
}

// Administrators can write, everyone else can only read: the state that breaks Quit.
func locked(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, Name)
	if err := os.WriteFile(path, []byte("[Common]\r\nLanguage=en\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	protect(t, path, "D:P(A;;FA;;;BA)(A;;FR;;;BU)")
	return root, path
}

func protect(t *testing.T, path, sddl string) {
	t.Helper()
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatal(err)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
}

func TestApplyAndRestore(t *testing.T) {
	root, path := locked(t)
	before := describe(t, path)
	folder := describe(t, root)
	if ok, err := Writable(root); err != nil || ok {
		t.Fatal(ok, err)
	}
	for range 2 {
		if err := Apply(root); err != nil {
			t.Fatal(err)
		}
	}
	if ok, err := Writable(root); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if after := describe(t, path); strings.Contains(after, ";WD)") || strings.Count(after, "(A;;0x1301bf;;;") != 1 || !strings.Contains(after, "(A;;FA;;;BA)") || !strings.Contains(after, "(A;;FR;;;BU)") {
		t.Fatal(after)
	}
	// What the panel does on Quit.
	if err := os.WriteFile(path, []byte("saved"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Restore(root); err != nil {
		t.Fatal(err)
	}
	if after := describe(t, path); after != before {
		t.Fatal(before, after)
	}
	if describe(t, root) != folder {
		t.Fatal("folder permissions changed")
	}
}

// AmpFix 1.1.0 left Everyone with Full control.
func TestReplacesEveryone(t *testing.T) {
	const old = "D:P(A;;FA;;;WD)(A;;FA;;;BA)"
	root, path := locked(t)
	protect(t, path, old)
	if open, err := OpenToAll(root); err != nil || !open {
		t.Fatal(open, err)
	}
	if err := Apply(root); err != nil {
		t.Fatal(err)
	}
	if open, err := OpenToAll(root); err != nil || open {
		t.Fatal(open, err)
	}
	if ok, err := Writable(root); err != nil || !ok || strings.Contains(describe(t, path), ";WD)") {
		t.Fatal(ok, err, describe(t, path))
	}
	protect(t, path, old)
	if err := Restore(root); err != nil || !strings.HasSuffix(describe(t, path), "(A;;FA;;;BA)") || strings.Contains(describe(t, path), ";WD)") {
		t.Fatal(err, describe(t, path))
	}
	// A permission AmpFix did not add stays.
	protect(t, path, "D:P(A;;FR;;;WD)(A;;FA;;;BA)")
	if err := Restore(root); !errors.Is(err, errNone) || !strings.Contains(describe(t, path), "(A;;FR;;;WD)") {
		t.Fatal(err, describe(t, path))
	}
	if err := Apply(root); err != nil || !strings.Contains(describe(t, path), "(A;;FR;;;WD)") {
		t.Fatal(err, describe(t, path))
	}
}

func TestAccount(t *testing.T) {
	sid, err := account()
	if err != nil {
		t.Fatal(err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil || !sid.Equals(user.User.Sid) {
		t.Fatal("tests run as the signed-in person", sid, err)
	}
	if name := Account(); !strings.Contains(name, "\\") {
		t.Fatal(name)
	}
}

func TestWritable(t *testing.T) {
	root, path := locked(t)
	for sddl, want := range map[string]bool{
		"D:P(A;;FA;;;BA)":                            false,
		"D:P(A;;FA;;;BA)(A;;FR;;;WD)":                false,
		"D:P(A;;FA;;;BA)(A;;0x1301bf;;;AU)":          true,
		"D:P(D;;0x2;;;BU)(A;;FA;;;WD)":               false,
		"D:P(A;;FA;;;BA)(A;OICIIO;FA;;;WD)":          false,
		"D:P(A;;FR;;;BU)(A;;0x116;;;IU)(A;;FA;;;BA)": true,
	} {
		protect(t, path, sddl)
		if ok, err := Writable(root); err != nil || ok != want {
			t.Errorf("%s: %v %v", sddl, ok, err)
		}
	}
}

func TestRejectsRedirectedFile(t *testing.T) {
	root, path := locked(t)
	if err := os.Link(path, filepath.Join(root, "second")); err != nil {
		t.Skip(err)
	}
	before := describe(t, path)
	if err := Apply(root); !errors.Is(err, errPath) || describe(t, path) != before {
		t.Fatal(err)
	}
	for _, bad := range []string{t.TempDir(), "relative"} {
		if err := Apply(bad); !errors.Is(err, errPath) {
			t.Fatal(bad, err)
		}
	}
}
