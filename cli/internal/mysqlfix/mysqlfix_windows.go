// Package mysqlfix moves XAMPP MySQL to a free port in mysql/bin/my.ini.
// It never opens the data folder, passwords or a running server.
package mysqlfix

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
)

type install struct {
	dir, conf, store string
	before           []byte
}

type issue struct{ id, en string }

func (e *issue) Error() string { return e.en }

var (
	errPath    = &issue{"Pilih folder XAMPP lokal yang asli. Pastikan mysql/bin/my.ini tersedia dan bukan tautan.", "Choose the original local XAMPP folder. Check that mysql/bin/my.ini exists and is not linked."}
	errFormat  = &issue{"AmpFix perlu satu baris port di bagian [mysqld] pada my.ini. Minta asisten lab memeriksanya.", "AmpFix needs one port line under [mysqld] in my.ini. Ask your lab assistant to review it."}
	errPort    = &issue{"Port ini sedang dipakai atau tidak tersedia.", "This port is in use or unavailable."}
	errBackup  = &issue{"Cadangan MySQL tidak ditemukan atau isinya berubah. Pilih cadangan lain.", "MySQL backup missing or altered. Choose another backup."}
	errChanged = &issue{"Pengaturan MySQL telah berubah. Tutup editor, lalu periksa kembali.", "MySQL settings changed. Close the editor and check again."}
	errBusy    = &issue{"Ada proses perbaikan MySQL lain. Tunggu sampai selesai.", "Another MySQL repair may be running. Wait for it to finish."}
	errUndo    = &issue{"Pemulihan otomatis gagal. Jangan jalankan MySQL dulu. Minta asisten memeriksa cadangan di .ampfix/mysql.", "Automatic rollback failed. Keep MySQL stopped. Ask a lab assistant to review the backup in .ampfix/mysql."}
)

func Explain(err error, lang string) string {
	var e *issue
	if !errors.As(err, &e) {
		e = &issue{"Periksa izin akses folder XAMPP dan ruang kosong. Pastikan my.ini tidak terkunci.", "Check XAMPP folder permissions and free space. Make sure my.ini is not locked."}
	}
	if lang == "en" {
		return e.en
	}
	return e.id
}

var (
	group    = regexp.MustCompile(`^\[([^\]]+)\]\s*(?:[#;].*)?$`)
	portKey  = regexp.MustCompile(`(?i)^port\s*(?:=|$)`)
	portLine = regexp.MustCompile(`(?i)^port\s*=\s*([1-9][0-9]{0,4})\s*(?:#.*)?$`)
)

type layout struct {
	port  int
	lines []string
	edits []int
}

// Only [mysqld] sets the server port. [client] follows when it used the same one.
func parse(data []byte) (layout, error) {
	cfg := layout{lines: strings.Split(string(data), "\n")}
	name, client, clientPort := "", -1, 0
	for i, raw := range cfg.lines {
		line := strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if line[0] == '!' {
			return cfg, errFormat // Included files may set the port as well.
		}
		if m := group.FindStringSubmatch(line); m != nil {
			name = strings.ToLower(m[1])
			continue
		}
		if !portKey.MatchString(line) {
			continue
		}
		m := portLine.FindStringSubmatch(line)
		if m == nil {
			return cfg, errFormat
		}
		n, _ := strconv.Atoi(m[1])
		switch {
		case n > 65535:
			return cfg, errFormat
		case name == "mysqld" && cfg.port == 0:
			cfg.port = n
			cfg.edits = append(cfg.edits, i)
		case name == "client" && client < 0:
			client, clientPort = i, n
		default:
			return cfg, errFormat
		}
	}
	if cfg.port == 0 {
		return cfg, errFormat
	}
	if client >= 0 && clientPort == cfg.port {
		cfg.edits = append(cfg.edits, client)
	}
	return cfg, nil
}

func (c layout) edit(port int) []byte {
	lines := append([]string(nil), c.lines...)
	for _, i := range c.edits {
		at := strings.Index(lines[i], "=")
		lines[i] = lines[i][:at] + strings.Replace(lines[i][at:], strconv.Itoa(c.port), strconv.Itoa(port), 1)
	}
	return []byte(strings.Join(lines, "\n"))
}

func available(port int) error {
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return errPort
	}
	return l.Close()
}

func (p *install) plan(port int) ([]byte, string, error) {
	if port < 1024 || port > 65535 {
		return nil, "", errPort
	}
	cfg, err := parse(p.before)
	if err != nil {
		return nil, "", err
	}
	if cfg.port == port {
		return nil, "", errPort
	}
	sum := sha256.Sum256(p.before)
	return cfg.edit(port), fmt.Sprintf("my.ini [%x]\n- port=%d\n+ port=%d\n", sum[:8], cfg.port, port), nil
}

func expect(port int) func([]byte) error {
	return func(data []byte) error {
		if cfg, err := parse(data); err != nil || cfg.port != port {
			return errFormat
		}
		return nil
	}
}

// Preview changes nothing.
func Preview(root string, port int) (string, error) {
	p, err := open(root)
	if err != nil {
		return "", err
	}
	_, diff, err := p.plan(port)
	if err != nil {
		return "", err
	}
	return diff, available(port)
}

// ApplyPreview returns the backup ID and refuses edits other than those approved.
func ApplyPreview(root string, port int, diff string) (string, error) {
	p, err := open(root)
	if err != nil {
		return "", err
	}
	next, proposed, err := p.plan(port)
	if err != nil {
		return "", err
	}
	if diff == "" || diff != proposed {
		return "", errChanged
	}
	if err := available(port); err != nil {
		return "", err
	}
	return p.commit(next, expect(port))
}

// Restore refuses to overwrite edits other than the port.
func Restore(root, id string) error {
	p, err := open(root)
	if err != nil {
		return err
	}
	target, err := p.load(id)
	if err != nil {
		return err
	}
	current, err := parse(p.before)
	if err != nil {
		return err
	}
	old, err := parse(target)
	if err != nil {
		return err
	}
	if current.port == old.port || !bytes.Equal(current.edit(old.port), target) {
		return errChanged
	}
	_, err = p.commit(target, expect(old.port))
	return err
}
