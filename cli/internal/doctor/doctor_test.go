package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, root, file, data string) string {
	t.Helper()
	p := filepath.Join(root, file)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestScanDiagnostics(t *testing.T) {
	r := t.TempDir()
	fixture(t, r, "apache/conf/httpd.conf", "# Listen 80\r\nListen 127.0.0.1:8081 http\r\nInclude conf/extra/httpd-ssl.conf")
	fixture(t, r, "apache/conf/extra/httpd-ssl.conf", "Listen [::]:8443")
	fixture(t, r, "mysql/bin/my.ini", "[client]\nport=3306\n[mysqld]\n port = 3309 ; configured\n[other]\nport=9999")
	fixture(t, r, "php/php.ini", ";extension=mysqli\n extension = php_mysqli.dll ; enabled\r\nextension=pdo_mysql\r\n")
	fixture(t, r, "phpMyAdmin/config.inc.php", "$cfg['Servers'][$i]['port'] = '3306';\npassword='private-string'")
	fixture(t, r, "mysql/data/mysql_error.log", "[ERROR] InnoDB private-string")
	fixture(t, r, "apache/logs/error.log", "Syntax error on line 24: private-string")
	ports := parseListeners("TCP 0.0.0.0:8081 0.0.0.0:0 LISTENING 540\r\nTCP [::]:8443 [::]:0 LISTENING 101\r\nTCP 0.0.0.0:3309 0.0.0.0:0 LISTENING 300\r\nTCP 127.0.0.1:3309 127.0.0.1:3306 ESTABLISHED 999")
	s := system{r, ports, func(pid int) string {
		switch pid {
		case 101:
			return filepath.Join(r, "other/apache/bin/httpd.exe")
		case 300:
			return filepath.Join(r, "other/mysql/bin/mysqld.exe")
		case 540:
			return filepath.Join(r, "private-string/nginx.exe")
		default:
			t.Fatalf("unexpected PID %d", pid)
			return ""
		}
	}}
	results := s.scan()
	want := []string{"AP001", "AP002", "MY001", "PHP-OK", "PM002", "AP004", "MY003"}
	if len(results) != len(want) {
		t.Fatalf("%+v", results)
	}
	for i, f := range results {
		if f.Code != want[i] || f.EN == "" || f.ID == "" || strings.Contains(f.EN+f.ID, "private-string") {
			t.Errorf("unexpected finding %+v", f)
		}
	}
	for _, label := range []string{"nginx.exe", "540", "8081", "--dry-run"} {
		if !strings.Contains(results[0].ID, label) || !strings.Contains(results[0].EN, label) {
			t.Error(label)
		}
	}
}

func TestListenerClassification(t *testing.T) {
	r := t.TempDir()
	s := system{r, listeners{80: {12}, 443: {90}, 3306: {30}}, func(pid int) string {
		switch pid {
		case 12:
			return filepath.Join(r, "Apache/bin/httpd.exe")
		case 30:
			return filepath.Join(r, "mysql/bin/mariadbd.exe")
		default:
			return ""
		}
	}}
	for _, test := range []struct {
		svc   service
		n     int
		level string
	}{{apache, 80, "ok"}, {ssl, 443, "warn"}, {apache, 8888, "warn"}, {mysql, 3306, "ok"}} {
		if f := s.checkPort(test.svc, test.n); f.Level != test.level {
			t.Errorf("%+v", f)
		}
	}
	s.ports = nil
	if f := s.checkPort(apache, 80); f.Code != "SYS001" {
		t.Fatal(f)
	}
}

func TestIgnoreOldErrors(t *testing.T) {
	r := t.TempDir()
	p := fixture(t, r, "apache/logs/error.log", "Syntax error")
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	fixture(t, r, "mysql/data/mysql_error.log", "[ERROR] InnoDB\nready for connections")
	fixture(t, r, "php/php.ini", ";extension=mysqli\nextension=pdo_mysql")
	s := system{root: r}
	if result := s.logs(); len(result) > 0 {
		t.Fatal(result)
	}
	if result := s.php(); result.Code != "PH001" {
		t.Fatal(result)
	}
}
