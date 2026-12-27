package recovery

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func makeFixture(t *testing.T) (string, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "xampp")
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	for _, rel := range []string{"bin/mysql.exe", "bin/mysqld.exe", "bin/mysqladmin.exe", "bin/mysqldump.exe", "data/ibdata1", "data/ib_logfile0", "data/aria_log_control", "data/ib_buffer_pool", "data/server.pid", "data/ddl_recovery.log", "data/my.ini", "data/mysql/user.frm", "data/student/schedule.ibd"} {
		f := filepath.Join(root, "mysql", rel)
		if e := os.MkdirAll(filepath.Dir(f), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(f, []byte("fixture "+rel), 0600); e != nil {
			t.Fatal(e)
		}
	}
	return root, filepath.Join(root, "mysql", "data")
}

func TestLockedSourceAndVerifiedCopy(t *testing.T) {
	if !stopped() {
		t.Skip("MariaDB currently running")
	}
	root, source := makeFixture(t)
	p, e := Preview(root)
	if e != nil {
		t.Fatal(e)
	}
	if p.Source != source || p.Files == 0 || p.Bytes <= 0 || p.Required <= p.Bytes {
		t.Fatal(p)
	}
	if _, e = os.Stat(p.Destination); !os.IsNotExist(e) {
		t.Fatal("preview wrote files")
	}
	s, e := inspect(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.close()
	if e := os.WriteFile(filepath.Join(source, "ibdata1"), []byte("poison"), 0600); e == nil {
		t.Fatal("source not locked")
	}
	work := t.TempDir()
	if e := s.clone(work, func(string) {}); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"my.ini", "ib_buffer_pool", "ddl_recovery.log", "server.pid"} {
		if _, err := os.Stat(filepath.Join(work, "data", name)); !os.IsNotExist(err) {
			t.Fatal(name)
		}
	}
	got, e := os.ReadFile(filepath.Join(work, "data", "student", "schedule.ibd"))
	if e != nil || string(got) != "fixture data/student/schedule.ibd" {
		t.Fatal(e, string(got))
	}
	tamper := t.TempDir()
	e = s.clone(tamper, func(k string) {
		if k == "verify" {
			if e := os.WriteFile(filepath.Join(tamper, "data", "ibdata1"), []byte("bad"), 0600); e != nil {
				t.Fatal(e)
			}
		}
	})
	if e != changed {
		t.Fatal("copy mismatch not caught", e)
	}
}
func TestRefusesLinksUnsafePathsBusyAndStalePlan(t *testing.T) {
	if !stopped() {
		t.Skip("MariaDB currently running")
	}
	root, source := makeFixture(t)
	p, e := Preview(root)
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.OpenFile(filepath.Join(source, "ibdata1"), os.O_WRONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := Preview(root); e != busy {
		t.Fatal(e)
	}
	f.Close()
	if e := os.WriteFile(filepath.Join(source, "more"), []byte("new"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Run(root, p, nil); e != changed {
		t.Fatal(e)
	}
	link := filepath.Join(source, "student", "x.isl")
	if e := os.WriteFile(link, []byte("C:/external"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Preview(root); e != pathErr {
		t.Fatal(e)
	}
	if e := os.Remove(link); e != nil {
		t.Fatal(e)
	}
	hard := filepath.Join(source, "student", "x.ibd")
	if e := os.Link(filepath.Join(source, "ibdata1"), hard); e != nil {
		t.Fatal(e)
	}
	if _, e := Preview(root); e != pathErr {
		t.Fatal(e)
	}
	if e := os.Remove(hard); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "mysql", "bin", "my.ini"), []byte("[mysqld]\ndatadir=C:/other"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Preview(root); e != pathErr {
		t.Fatal(e)
	}
	t.Setenv("LOCALAPPDATA", source)
	if _, e := Preview(root); e != pathErr {
		t.Fatal(e)
	}
}
func TestFailureNoSQL(t *testing.T) {
	if !stopped() {
		t.Skip("MariaDB currently running")
	}
	root, source := makeFixture(t)
	p, e := Preview(root)
	if e != nil {
		t.Fatal(e)
	}
	r, e := Run(root, p, nil)
	if e == nil || r.SQL != "" || r.Dir == "" {
		t.Fatal(r, e)
	}
	if entries, e := os.ReadDir(r.Dir); e != nil || len(entries) > 0 {
		t.Fatal(entries, e)
	}
	if b, e := os.ReadFile(filepath.Join(source, "ibdata1")); e != nil || string(b) != "fixture data/ibdata1" {
		t.Fatal(e)
	}
}
func TestJobAndNames(t *testing.T) {
	h, e := serverJob()
	if e != nil {
		t.Fatal(e)
	}
	syscall.CloseHandle(h)
	if _, e := databases("mysql\r\n--help\r\n"); e != exportErr {
		t.Fatal(e)
	}
	if _, e := databases("sys\ninformation_schema\nperformance_schema\n"); e != noData {
		t.Fatal(e)
	}
	got, e := databases("mysql\r\nlesson_1\r\ncourse-1\r\n")
	if e != nil || strings.Join(got, " ") != "lesson_1 course-1" {
		t.Fatal(got, e)
	}
	if strings.Contains(Explain(errors.New("private-student-data"), "id"), "private-student-data") {
		t.Fatal("details leaked")
	}
}
