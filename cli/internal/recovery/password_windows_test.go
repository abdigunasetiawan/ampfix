package recovery

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPasswordPolicy(t *testing.T) {
	for _, p := range [][]byte{[]byte("a\x00b"), []byte("x\r\n!include bad.ini"), bytes.Repeat([]byte("x"), 257)} {
		_, e := RunWithPassword("", Plan{}, nil, p)
		if e != formatErr || !bytes.Equal(p, make([]byte, len(p))) {
			t.Fatal("invalid password accepted or retained")
		}
	}
	if !validPassword(nil) || !validPassword([]byte("a #!;|\"'\\b")) {
		t.Fatal("valid characters rejected")
	}
}

func TestClientCredentials(t *testing.T) {
	if runClient(exec.Command(os.Args[0], "--invalid"), []byte("private")) != pipeErr {
		t.Fatal("unexpected argument accepted")
	}
}

// TestProtectedFixture is invoked by tests/recovery.ps1 with a synthetic
// stopped database and its throwaway password on a redirected stdin.
func TestProtectedFixture(t *testing.T) {
	root := os.Getenv("AMPFIX_TEST_PROTECTED_ROOT")
	if root == "" {
		t.Skip("run tests/recovery.ps1 for synthetic protected database integration")
	}
	if filepath.Base(root) != "XAMPP" || filepath.Dir(filepath.Clean(os.Getenv("LOCALAPPDATA"))) != filepath.Dir(root) {
		t.Fatal("invalid test root")
	}
	password, e := io.ReadAll(io.LimitReader(os.Stdin, 260))
	if e != nil {
		t.Fatal(e)
	}
	defer clear(password)
	password = bytes.TrimRight(password, "\r\n")
	if len(password) < 20 {
		t.Fatal("missing fixture credential")
	}
	plan, e := Preview(root)
	if e != nil {
		t.Fatal(e)
	}
	wrong := append([]byte{'X'}, password...)
	r, e := RunWithPassword(root, plan, nil, wrong)
	if e != authErr || r.SQL != "" || !bytes.Equal(wrong, make([]byte, len(wrong))) {
		t.Fatal("wrong password was not rejected cleanly", e)
	}
	r, e = RunWithPassword(root, plan, nil, bytes.Clone(password))
	if e != nil || r.SQL == "" {
		t.Fatal("protected recovery failed", e)
	}
	if len(r.Databases) < 2 {
		t.Fatal("missing fixture schemas")
	}
	if e = filepath.WalkDir(plan.Destination, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if bytes.HasPrefix([]byte(d.Name()), []byte("scratch-")) {
				t.Fatal("scratch data left behind")
			}
			return nil
		}
		if d.Name() != "recovered.sql" && d.Name() != "recovered.sql.sha256" {
			t.Fatal("unexpected credential file")
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.Contains(b, password) {
			t.Fatal("credential in output")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
