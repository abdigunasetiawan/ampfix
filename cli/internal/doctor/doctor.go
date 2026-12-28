// Package doctor checks a Windows XAMPP installation without running its
// executables or changing any files. Findings never include raw log lines.
package doctor

import (
	"ampfix/internal/pmafix"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Finding struct {
	Code, Level, ID, EN string
}

// Scan takes a single snapshot of listening ports for all checks.
func Scan(root string) []Finding {
	path, err := filepath.Abs(root)
	if root == "" || err != nil {
		return missingXAMPP()
	}
	return system{path, openPorts(), processPath}.scan()
}

func missingXAMPP() []Finding {
	return []Finding{{"SYS002", "error", "Folder XAMPP tidak ditemukan. Pilih folder yang berisi apache dan mysql.", "XAMPP folder not found. Choose the folder containing apache and mysql."}}
}

func (s system) scan() []Finding {
	if info, err := os.Stat(s.root); err != nil || !info.IsDir() {
		return missingXAMPP()
	}
	http := s.read("apache/conf/httpd.conf", false)
	findings := s.apachePorts(apache, http, "httpd.conf")
	if sslInclude.MatchString(http) {
		tls := s.apachePorts(ssl, s.read("apache/conf/extra/httpd-ssl.conf", false), "httpd-ssl.conf")
		// A stopped Apache normally leaves both ports idle. One Start tip is enough.
		if !(len(tls) == 1 && tls[0].Code == "AP011" && findings[0].Code == "AP010") {
			findings = append(findings, tls...)
		}
	}
	port := mysqlPort(s.read("mysql/bin/my.ini", false))
	if port == 0 {
		findings = append(findings, Finding{"MY002", "warn", "Port MySQL belum terbaca. Cek port di bagian [mysqld] pada mysql/bin/my.ini.", "MySQL port unknown. Check port under [mysqld] in mysql/bin/my.ini."})
	} else {
		findings = append(findings, s.checkPort(mysql, port))
	}
	findings = append(findings, s.php(), s.phpMyAdmin(port))
	if quitBlocked(s.root) {
		findings = append(findings, Finding{"XC001", "warn", "XAMPP belum punya izin menyimpan xampp-control.ini, jadi error bisa muncul saat Quit.", "XAMPP cannot save xampp-control.ini, so an error may appear on Quit."})
	}
	return append(findings, s.logs()...)
}

// Limit reads from user-selected installations. Only inspect recent logs.
func (s system) read(name string, log bool) string {
	f, err := os.Open(filepath.Join(s.root, name))
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	const limit = 1024 * 1024
	if log {
		if time.Since(info.ModTime()) > 24*time.Hour {
			return ""
		}
		if info.Size() > 65536 {
			if _, err := f.Seek(-65536, io.SeekEnd); err != nil {
				return ""
			}
		}
	} else if info.Size() > limit {
		return ""
	}
	b, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(string(b), "\ufeff")
}

func (s system) logs() []Finding {
	var result []Finding
	web := strings.ToLower(s.read("apache/logs/error.log", true))
	if strings.LastIndex(web, "syntax error") > strings.LastIndex(web, "resuming normal operations") {
		result = append(result, Finding{"AP004", "warn", "Log Apache mencatat kesalahan konfigurasi. Klik Logs di baris Apache dan cari 'Syntax error' untuk melihat nama berkas dan nomor baris.", "Apache logged a configuration error. Click Logs next to Apache and find 'Syntax error' for the file and line number."})
	}
	if strings.Contains(web, "php startup: unable to load dynamic library") {
		result = append(result, Finding{"PH003", "warn", "PHP pernah gagal memuat ekstensi. Cari 'PHP Startup' di apache/logs/error.log untuk melihat namanya.", "PHP failed to load an extension. Look for 'PHP Startup' in apache/logs/error.log to see its name."})
	}
	db := strings.ToLower(s.read("mysql/data/mysql_error.log", true))
	if start := strings.LastIndex(db, "ready for connections"); start >= 0 {
		db = db[start:]
	}
	if strings.Contains(db, "[error] innodb") || strings.Contains(db, "[error] aria") {
		result = append(result, Finding{"MY003", "warn", "Log MySQL mencatat masalah penyimpanan. Jangan hapus berkas di mysql/data. Tunjukkan log terbaru kepada asisten praktikum.", "MySQL logged a storage issue. Keep all files in mysql/data and ask your lab assistant to review the recent log."})
	}
	return result
}

var sslInclude = regexp.MustCompile(`(?im)^[ \t]*include(?:optional)?[ \t]+[^\r\n#]*httpd-ssl\.conf`)

func (s system) apachePorts(svc service, data, filename string) []Finding {
	var result []Finding
	seen := map[int]bool{}
	for _, line := range strings.Split(data, "\n") {
		args := strings.Fields(line)
		if len(args) < 2 || !strings.EqualFold(args[0], "Listen") {
			continue
		}
		port := portNumber(args[1][strings.LastIndexByte(args[1], ':')+1:])
		if port > 0 && !seen[port] {
			seen[port] = true
			result = append(result, s.checkPort(svc, port))
		}
	}
	if len(result) == 0 {
		return []Finding{{"AP003", "warn", "Port " + svc.name + " belum terbaca. Cek baris Listen di " + filename + ".", "Could not read the " + svc.name + " port. Check Listen in " + filename + "."}}
	}
	return result
}

func mysqlPort(data string) int {
	server, port := false, 0
	for _, line := range strings.Split(data, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line, _, _ = strings.Cut(line, ";")
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			server = strings.EqualFold(line, "[mysqld]")
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && server && strings.EqualFold(strings.TrimSpace(key), "port") {
			port = portNumber(strings.Trim(strings.TrimSpace(value), "'\""))
		}
	}
	return port
}

var mysqli = regexp.MustCompile(`(?im)^[ \t]*extension[ \t]*=[ \t]*["']?(?:php_)?mysqli(?:\.dll)?["']?[ \t]*(?:;.*)?\r?$`)

var pdoMySQL = regexp.MustCompile(strings.Replace(mysqli.String(), "mysqli", "pdo_mysql", 1))

func (s system) php() Finding {
	data := s.read("php/php.ini", false)
	if data == "" {
		return Finding{"PH002", "warn", "php/php.ini belum terbaca. Periksa lokasi instalasi PHP.", "Cannot read php/php.ini. Check the PHP installation folder."}
	}
	var missing []string
	if !mysqli.MatchString(data) {
		missing = append(missing, "MySQLi")
	}
	if !pdoMySQL.MatchString(data) {
		missing = append(missing, "PDO MySQL")
	}
	if len(missing) > 0 {
		return Finding{"PH001", "warn", strings.Join(missing, " dan ") + " belum terlihat aktif di php.ini. Jika proyek perlu MySQL, pilih menu 7 untuk meninjau perbaikan.", strings.Join(missing, " and ") + " missing from active php.ini directives. If your project needs MySQL, use option 7 to preview a fix."}
	}
	return Finding{"PHP-OK", "ok", "MySQLi dan PDO MySQL diaktifkan di php.ini.", "PHP lists MySQLi and PDO MySQL as enabled in php.ini."}
}

// Read only literal port assignments. Never execute PHP or print credentials.
var pmaPort = regexp.MustCompile(`(?im)^[ \t]*\$cfg\[['"]Servers['"]\]\[[^\]\r\n]+\]\[['"]port['"]\]\s*=\s*['"]?([0-9]+)['"]?\s*;`)

func (s system) phpMyAdmin(db int) Finding {
	data := s.read("phpMyAdmin/config.inc.php", false)
	if data == "" {
		return Finding{"PM001", "warn", "Konfigurasi phpMyAdmin belum terbaca. Cek phpMyAdmin/config.inc.php.", "Could not read phpMyAdmin settings. Check phpMyAdmin/config.inc.php."}
	}
	if port, ok := pmafix.Port(data); ok && db != 0 && port != db {
		return Finding{"PM002", "warn", fmt.Sprintf("Port phpMyAdmin (%d) berbeda dari MySQL (%d).", port, db), fmt.Sprintf("phpMyAdmin port %d differs from MySQL port %d.", port, db)}
	}
	if matches := pmaPort.FindAllStringSubmatch(data, 2); len(matches) == 1 && db != 0 {
		if port := portNumber(matches[0][1]); port != db {
			return Finding{"PM002", "warn", fmt.Sprintf("Port phpMyAdmin (%d) berbeda dari MySQL (%d). Jika koneksi gagal, cek config.inc.php.", port, db), fmt.Sprintf("phpMyAdmin port %d differs from MySQL port %d. If the connection fails, check config.inc.php.", port, db)}
		}
	}
	return Finding{"PMA-OK", "ok", "Konfigurasi phpMyAdmin bisa dibaca.", "phpMyAdmin settings are readable."}
}
