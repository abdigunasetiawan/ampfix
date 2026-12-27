// Package pmafix synchronizes a single phpMyAdmin loopback TCP port with XAMPP.
// Dynamic PHP, multiple servers and changes to authentication are out of scope.
package pmafix

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type issue struct{ id, en string }

func (e *issue) Error() string { return e.en }

var (
	errConfig  = &issue{"Periksa config.inc.php bersama asisten. AmpFix hanya menangani satu server lokal di 127.0.0.1 melalui TCP.", "Ask your lab assistant to check config.inc.php. Only a single local TCP server at 127.0.0.1 is supported."}
	errDB      = &issue{"Port server MySQL tidak jelas. Cek bagian [mysqld] di mysql/bin/my.ini.", "MySQL port is unclear. Check [mysqld] in mysql/bin/my.ini."}
	errPath    = &issue{"Periksa lokasi XAMPP. Gunakan berkas lokal asli tanpa tautan.", "Check the XAMPP folder. Choose local files without links."}
	errChanged = &issue{"Pengaturan berubah. Periksa kembali sebelum melanjutkan.", "Settings changed. Review them before continuing."}
	errBackup  = &issue{"Cadangan port tidak tersedia atau rusak. Pilih cadangan lain.", "Port backup missing or damaged. Choose another backup."}
	errSyntax  = &issue{"PHP tidak dapat memeriksa config.inc.php. Minta asisten memeriksa PHP dan sintaks berkas.", "PHP could not validate config.inc.php. Ask a lab assistant to check PHP and file syntax."}
	errUndo    = &issue{"Periksa config.inc.php dengan asisten sebelum menggunakan phpMyAdmin. Pemulihan otomatis tidak bisa dipastikan.", "Have a lab assistant check config.inc.php before using phpMyAdmin. Automatic restoration could not be verified."}
	errBusy    = &issue{"Perubahan lain sedang berjalan. Tutup editor dan coba lagi.", "Another change is in progress. Close any editor and try again."}
)

func Explain(err error, lang string) string {
	if err == nil {
		return ""
	}
	x, ok := err.(*issue)
	if !ok {
		x = &issue{"Periksa izin akses folder XAMPP dan ruang kosong pada drive.", "Check XAMPP folder permissions and free disk space."}
	}
	if lang == "id" {
		return x.id
	}
	return x.en
}

var (
	server  = regexp.MustCompile("^(\\$cfg\\[['\"]Servers['\"]\\]\\[(\\$i|1)\\])\\[['\"]([A-Za-z0-9_]+)['\"]\\]\\s*=\\s*(.+?)\\s*;\\s*(?://.*|#.*|/\\*[^*]*\\*/)?$")
	global  = regexp.MustCompile("^\\$cfg\\[['\"]([A-Za-z0-9_]+)['\"]\\]\\s*=\\s*(.+?)\\s*;\\s*(?://.*|#.*|/\\*[^*]*\\*/)?$")
	literal = regexp.MustCompile("^(?:'(?:[^'\\\\]|\\\\.)*'|\"(?:[^\"\\\\$]|\\\\.)*\"|[0-9]+|true|false|null)$")
	number  = regexp.MustCompile("^(?:[1-9][0-9]{0,4}|'[1-9][0-9]{0,4}'|\"[1-9][0-9]{0,4}\"|''|\"\")$")
	initI   = regexp.MustCompile("^\\$i\\s*=\\s*([01])\\s*;$")
)

type config struct {
	data string
	// start and end delimit the literal, or the insertion point before host.
	start, end      int
	prefix, newline string
	value           string
}

func (c config) port() int {
	n, _ := strconv.Atoi(strings.Trim(c.value, "'\""))
	if n == 0 {
		return 3306
	}
	return n
}
func (c config) row(v string) string { return c.prefix + "['port'] = " + v + ";" + c.newline }
func (c config) change(v string) (string, error) {
	if v != "" && !number.MatchString(v) {
		return "", errConfig
	}
	s, e := c.start, c.end
	if c.value == "" {
		if v == "" {
			return "", errChanged
		}
		v = c.row(v)
	} else if v == "" {
		// Deletion is allowed only for an exact line created by this repair.
		row := c.row(c.value)
		s -= strings.Index(row, " = ") + 3
		e = s + len(row)
		if s < 0 || e > len(c.data) || c.data[s:e] != row {
			return "", errChanged
		}
	}
	return c.data[:s] + v + c.data[e:], nil
}
func parse(data string) (config, error) {
	c := config{data: data, newline: "\n"}
	if strings.ContainsAny(data, "\x00") || !strings.HasPrefix(data, "<?php") {
		return c, errConfig
	}
	if strings.Contains(data, "\r\n") {
		c.newline = "\r\n"
	}
	seen := map[string]bool{}
	idx := -1
	offset := 0
	block, closed := false, false
	for _, line := range strings.SplitAfter(data, "\n") {
		// A bare CR can terminate a PHP line comment and hide a directive
		// from an LF-oriented parser. Accept CRLF and LF only.
		if strings.Contains(strings.TrimSuffix(line, "\r\n"), "\r") {
			return c, errConfig
		}
		pos := offset
		offset += len(line)
		t := strings.TrimSpace(line)
		if pos == 0 && t == "<?php" {
			continue
		}
		if t == "" {
			continue
		}
		if closed {
			return c, errConfig
		}
		if block || strings.HasPrefix(t, "/*") {
			if stop := strings.Index(t, "*/"); stop >= 0 {
				if stop != len(t)-2 {
					return c, errConfig
				}
				block = false
			} else {
				block = true
			}
			continue
		}
		if t == "?>" {
			closed = true
			continue
		}
		if strings.Contains(t, "?>") {
			return c, errConfig
		}
		if strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") {
			continue
		}
		if m := initI.FindStringSubmatch(t); m != nil && idx == -1 && c.prefix == "" {
			idx, _ = strconv.Atoi(m[1])
			continue
		}
		if (t == "$i++;" || t == "++$i;") && idx == 0 && c.prefix == "" {
			idx = 1
			continue
		}
		if m := global.FindStringSubmatch(t); m != nil && m[1] != "Servers" && literal.MatchString(m[2]) {
			continue
		}
		m := server.FindStringSubmatchIndex(t)
		if m == nil {
			return c, errConfig
		}
		prefix, index, key, val := t[m[2]:m[3]], t[m[4]:m[5]], t[m[6]:m[7]], t[m[8]:m[9]]
		if !literal.MatchString(val) || seen[key] || index == "$i" && idx != 1 || c.prefix != "" && c.prefix != prefix {
			return c, errConfig
		}
		seen[key] = true
		c.prefix = prefix
		switch key {
		case "host":
			if strings.Trim(val, "'\"") != "127.0.0.1" {
				return c, errConfig
			}
			if c.value == "" {
				c.start = pos
				c.end = pos
			}
		case "socket", "controlhost", "controlport":
			return c, errConfig
		case "connect_type":
			if strings.ToLower(strings.Trim(val, "'\"")) != "tcp" {
				return c, errConfig
			}
		case "port":
			if !number.MatchString(val) {
				return c, errConfig
			}
			c.value = val
			c.start = pos + strings.Index(line, t) + m[8]
			c.end = c.start + len(val)
			if c.port() > 65535 {
				return c, errConfig
			}
		}
	}
	if block || !seen["host"] {
		return c, errConfig
	}
	return c, nil
}

// Port reports the explicit TCP port, or the standard assumed default.
func Port(data string) (int, bool) {
	c, e := parse(data)
	if e != nil {
		return 0, false
	}
	return c.port(), true
}

func mysqlPort(ini string) (int, error) {
	if strings.ContainsAny(strings.ReplaceAll(ini, "\r\n", "\n"), "\r\x00") {
		return 0, errDB
	}
	section := ""
	port := 0
	for _, line := range strings.Split(ini, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line, _, _ = strings.Cut(line, ";")
		line = strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(line, "!") {
			return 0, errDB
		}
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.ReplaceAll(strings.TrimSpace(k), "_", "-")
		if k == "skip-networking" || k == "loose-port" || strings.HasPrefix(k, "--") {
			return 0, errDB
		}
		if k != "port" || section == "[client]" || section == "[mysql]" || section == "[mysqldump]" {
			continue
		}
		v = strings.TrimSpace(v)
		if !ok || section != "[mysqld]" || port != 0 || !number.MatchString(v) {
			return 0, errDB
		}
		port, _ = strconv.Atoi(strings.Trim(v, "'\""))
		if port < 1 || port > 65535 {
			return 0, errDB
		}
	}
	if port == 0 {
		return 0, errDB
	}
	return port, nil
}

func (p *install) plan() (next, diff string, err error) {
	ini, err := read(p.ini)
	if err != nil {
		return "", "", errDB
	}
	port, err := mysqlPort(ini)
	if err != nil {
		return "", "", err
	}
	c, err := parse(p.before)
	if err != nil {
		return "", "", err
	}
	if port == c.port() {
		return p.before, "", nil
	}
	val := strconv.Itoa(port)
	if c.value == "" || strings.HasPrefix(c.value, "'") {
		val = "'" + val + "'"
	} else if strings.HasPrefix(c.value, "\"") {
		val = "\"" + val + "\""
	}
	next, err = c.change(val)
	if err != nil {
		return "", "", err
	}
	if n, ok := Port(next); !ok || n != port {
		return "", "", errConfig
	}
	revision := sha256.Sum256([]byte(p.before + "\x00" + ini))
	return next, fmt.Sprintf("config.inc.php [%x]\n- port %d\n+ port %d\n", revision[:8], c.port(), port), nil
}

// Preview only reads the two configurations. Never evaluate PHP when diagnosing.
func Preview(root string) (string, error) {
	p, e := open(root)
	if e != nil {
		return "", e
	}
	_, diff, e := p.plan()
	return diff, e
}
func ApplyPreview(root, diff string) (string, error) {
	p, e := open(root)
	if e != nil {
		return "", e
	}
	next, actual, e := p.plan()
	if e != nil {
		return "", e
	}
	if diff == "" || actual != diff {
		return "", errChanged
	}
	return p.commit(next, diff, p.lint)
}
