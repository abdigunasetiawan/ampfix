package doctor

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

type listeners map[int][]int

func portNumber(value string) int {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > 65535 {
		return 0
	}
	return n
}

// Windows netstat -ano. A listening TCP socket has a wildcard peer
// with port zero. Avoid matching translated state names.
func parseListeners(output string) listeners {
	result := listeners{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 5 || fields[0] != "TCP" || (fields[2] != "0.0.0.0:0" && fields[2] != "[::]:0") {
			continue
		}
		addr := fields[1]
		port := portNumber(addr[strings.LastIndexByte(addr, ':')+1:])
		pid, err := strconv.Atoi(fields[4])
		if port != 0 && err == nil && pid > 0 {
			result[port] = append(result[port], pid)
		}
	}
	return result
}

type service struct {
	name, panel, code, idle, executable string
	actionID, actionEN                  string
}

var apache = service{"Apache", "Apache", "AP001", "AP010", "apache/bin/httpd.exe",
	"Untuk melihat pilihan port lain, jalankan ampfix fix apache --dry-run.",
	"Run ampfix fix apache --dry-run to preview a different port."}
var ssl = service{"Apache HTTPS", "Apache", "AP002", "AP011", "apache/bin/httpd.exe",
	"Periksa aplikasi ini sebelum mengubah port HTTPS di httpd-ssl.conf.",
	"Check this app before changing the HTTPS port in httpd-ssl.conf."}
var mysql = service{"MySQL", "MySQL", "MY001", "MY010", "mysql/bin/mysqld.exe",
	"Cek apakah MySQL lain sedang berjalan di Task Manager. Jangan hapus data.",
	"Check Task Manager for another MySQL instance. Keep your data files."}

type system struct {
	root  string
	ports listeners
	image func(int) string
}

func (s system) checkPort(svc service, port int) Finding {
	tag := fmt.Sprintf("%s (%d)", svc.name, port)
	if s.ports == nil {
		return Finding{"SYS001", "warn", tag + " belum bisa diperiksa. Cek Netstat di XAMPP Control Panel.", tag + " could not be checked. Open Netstat in XAMPP Control Panel."}
	}
	owners := s.ports[port]
	if len(owners) == 0 {
		return Finding{svc.idle, "warn",
			tag + " belum aktif. Klik Start di baris " + svc.panel + " di XAMPP Control Panel.",
			tag + " is inactive. Click Start next to " + svc.panel + " in XAMPP Control Panel."}
	}
	unknown := 0
	var owner string
	for _, pid := range owners {
		path := s.image(pid)
		if path == "" {
			unknown = pid
			continue
		}
		if strings.EqualFold(filepath.Clean(path), filepath.Join(s.root, svc.executable)) ||
			(svc.code == "MY001" && strings.EqualFold(filepath.Clean(path), filepath.Join(s.root, "mysql/bin/mariadbd.exe"))) {
			return Finding{svc.panel + "-OK", "ok", tag + " aktif.", tag + " is running."}
		}
		owner = fmt.Sprintf("%s (PID %d)", filepath.Base(path), pid)
	}
	if unknown != 0 {
		return Finding{"SYS003", "warn",
			fmt.Sprintf("%s sedang dipakai. Cek PID %d di tab Details pada Task Manager untuk mengetahui aplikasinya.", tag, unknown),
			fmt.Sprintf("%s is in use. Look up PID %d under Details in Task Manager to identify the app.", tag, unknown)}
	}
	return Finding{svc.code, "error", tag + " dipakai " + owner + ". " + svc.actionID, tag + " is occupied by " + owner + ". " + svc.actionEN}
}
