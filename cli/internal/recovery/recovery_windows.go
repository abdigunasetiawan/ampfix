// Package recovery exports student databases from a disposable MariaDB copy.
// It never runs the original service or executes the resulting SQL.
package recovery

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Plan struct {
	Source, Destination string
	Files               int
	Bytes, Required     int64
	fingerprint         [32]byte
}

type Result struct {
	Dir, SQL, SHA256 string
	Databases        []string
	Mode             int
}

type reason struct{ id, en string }

func (r *reason) Error() string { return r.en }

var (
	cleanupErr = &reason{"Folder sementara masih ada di folder hasil. Jangan bagikan isinya. Minta asisten lab memeriksa folder scratch.", "Temporary data remains in the output folder. Keep it private. Ask a lab assistant to review the scratch folder."}
	authErr    = &reason{"Akses root ditolak. Periksa kata sandi dan coba kembali dari menu pemulihan atau tambahkan --ask-password. Jangan mereset kata sandi.", "Root access denied. Check your password and retry from the recovery menu or add --ask-password. Do not reset your password."}
	formatErr  = &reason{"Gunakan kata sandi root satu baris hingga 256 byte tanpa karakter kontrol. Jika tidak sesuai, minta bantuan asisten lab.", "Use a single-line root password of up to 256 bytes with no control characters. Otherwise ask your lab assistant."}
	pipeErr    = &reason{"Koneksi privat ke alat MariaDB gagal. Hentikan proses pemulihan dan minta bantuan asisten lab.", "Private communication with MariaDB tools failed. Stop recovery and ask your lab assistant."}
	pathErr    = &reason{"Pilih folder XAMPP standar di drive lokal. Tautan, tabel eksternal, dan lokasi data khusus tidak didukung.", "Choose a standard local XAMPP folder. Linked files, external tables and custom data paths are unsupported."}
	busy       = &reason{"Hentikan MySQL dari XAMPP Control Panel, tutup program yang memakai data, lalu coba lagi. Jangan paksa proses berhenti.", "Stop MySQL from XAMPP Control Panel and close apps using its files. Do not force-stop a process."}
	space      = &reason{"Ruang kosong di drive profil Windows belum cukup atau tidak bisa diperiksa. Jangan hapus berkas database.", "Insufficient or unknown free space on your Windows profile drive. Keep your database files."}
	changed    = &reason{"Data berubah atau salinannya berbeda. Pastikan MySQL tetap berhenti lalu ulangi pemeriksaan.", "Data changed or the copy did not match. Keep MySQL stopped and check again."}
	failed     = &reason{"Salinan MariaDB gagal dibuka. Simpan data asli dan minta bantuan asisten lab.", "Cannot open the MariaDB copy. Keep the original data and ask your lab assistant."}
	noData     = &reason{"Tidak ditemukan database pengguna yang bisa diekspor.", "No user databases found to export."}
	exportErr  = &reason{"Ekspor gagal atau tidak lengkap. Jangan impor berkas sementara. Minta bantuan asisten lab.", "Export failed or is incomplete. Do not import temporary files. Ask a lab assistant."}
)

func Explain(err error, lang string) string {
	if err == nil {
		return ""
	}
	var r *reason
	if !errors.As(err, &r) {
		r = &reason{"Periksa izin baca data dan izin tulis folder profil Windows.", "Check read access to the data and write access to your Windows profile."}
	}
	if lang == "id" {
		return r.id
	}
	return r.en
}

type entry struct {
	rel  string
	file *os.File
	size int64
}
type snapshot struct {
	Plan
	mysql string
	files []entry
	dirs  []string
}

func (s *snapshot) close() {
	for _, e := range s.files {
		e.file.Close()
	}
}
func Preview(root string) (Plan, error) {
	s, e := inspect(root)
	if e != nil {
		return Plan{}, e
	}
	defer s.close()
	return s.Plan, nil
}
func inspect(root string) (*snapshot, error) {
	return inventory(root, true)
}
func inventory(root string, reserveCopy bool) (*snapshot, error) {
	local := os.Getenv("LOCALAPPDATA")
	if !localPath(root) || !localPath(local) || filepath.Dir(filepath.Clean(root)) == filepath.Clean(root) {
		return nil, pathErr
	}
	root = filepath.Clean(root)
	s := &snapshot{mysql: filepath.Join(root, "mysql")}
	s.Source = filepath.Join(s.mysql, "data")
	s.Destination = filepath.Join(local, "AmpFix", "Recovery")
	if !safePath(s.Source) || !safePath(s.Destination) || overlap(root, s.Destination) {
		return nil, pathErr
	}
	if !stopped() {
		return nil, busy
	}
	for _, name := range []string{"mysqld.exe", "mysql.exe", "mysqldump.exe", "mysqladmin.exe"} {
		bin := filepath.Join(s.mysql, "bin", name)
		if !safePath(bin) || !regular(bin) {
			return nil, pathErr
		}
	}
	if !regular(filepath.Join(s.Source, "ibdata1")) || !standardConfig(s.mysql) {
		return nil, pathErr
	}
	info, err := os.Stat(filepath.Join(s.Source, "mysql"))
	if err != nil || !info.IsDir() {
		return nil, pathErr
	}
	hash := sha256.New()
	err = filepath.WalkDir(s.Source, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !plain(path) {
			return pathErr
		}
		rel, e := filepath.Rel(s.Source, path)
		if e != nil || !filepath.IsLocal(rel) {
			return pathErr
		}
		if d.IsDir() {
			s.dirs = append(s.dirs, rel)
			fmt.Fprintln(hash, rel)
			return nil
		}
		name := strings.ToLower(d.Name())
		switch filepath.Ext(name) {
		case ".isl", ".sym", ".par", ".mrg":
			return pathErr
		}
		if strings.HasPrefix(name, "#sql") || strings.HasPrefix(name, "ddl_recovery") && name != "ddl_recovery.log" {
			return pathErr
		}
		f, e := guard(path)
		if e != nil {
			return e
		}
		info, e := f.Stat()
		if e != nil {
			f.Close()
			return e
		}
		s.files = append(s.files, entry{rel, f, info.Size()})
		s.Files++
		s.Bytes += info.Size()
		fmt.Fprintln(hash, rel, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		s.close()
		return nil, err
	}
	copy(s.fingerprint[:], hash.Sum(nil))
	s.Required = 5*s.Bytes + (384 << 20)
	needed := s.Required
	if !reserveCopy {
		needed -= s.Bytes
	}
	if needed <= 0 || !available(local, needed) {
		s.close()
		return nil, space
	}
	return s, nil
}
func regular(path string) bool { f, e := os.Lstat(path); return e == nil && f.Mode().IsRegular() }
func standardConfig(mysql string) bool {
	ini := filepath.Join(mysql, "bin", "my.ini")
	if !safePath(ini) {
		return false
	}
	data, err := os.ReadFile(ini)
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "!include") {
			return false
		}
		key, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(key)), "-", "_")
		switch key {
		case "datadir", "innodb_data_home_dir", "innodb_log_group_home_dir", "aria_log_dir_path", "innodb_undo_directory":
			v = strings.Trim(strings.TrimSpace(v), "'\"")
			if !strings.EqualFold(filepath.Clean(v), filepath.Join(mysql, "data")) {
				return false
			}
		}
	}
	return true
}
func checksum(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func copyOne(src *os.File, size int64, to string) (string, error) {
	if _, e := src.Seek(0, 0); e != nil {
		return "", e
	}
	f, e := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), src)
	if e == nil {
		e = f.Sync()
	}
	if closeErr := f.Close(); e != nil || closeErr != nil || n != size {
		return "", changed
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func (s *snapshot) clone(dir string, tick func(string)) error {
	tick("copy")
	dest := filepath.Join(dir, "data")
	for _, d := range s.dirs {
		if err := os.Mkdir(filepath.Join(dest, d), 0700); err != nil {
			return err
		}
	}
	sums := map[string]string{}
	for _, f := range s.files {
		// Ignore generated state with embedded file paths, replication metadata and old server configuration.
		if filepath.Dir(f.rel) == "." {
			name := strings.ToLower(f.rel)
			if !(strings.HasPrefix(name, "ibdata") || strings.HasPrefix(name, "ib_logfile") || strings.HasPrefix(name, "aria_log") || strings.HasPrefix(name, "undo")) {
				continue
			}
		}
		dst := filepath.Join(dest, f.rel)
		sum, e := copyOne(f.file, f.size, dst)
		if e != nil {
			return e
		}
		sums[dst] = sum
	}
	tick("verify")
	for path, want := range sums {
		if got, e := checksum(path); e != nil || got != want {
			return changed
		}
	}
	return nil
}
func Run(root string, plan Plan, progress func(string)) (Result, error) {
	return RunWithPassword(root, plan, progress, nil)
}

// RunWithPassword uses the supplied root password for the disposable copy only.
// It consumes and clears the supplied bytes, even when validation fails.
func RunWithPassword(root string, plan Plan, progress func(string), password []byte) (Result, error) {
	defer clear(password)
	var r Result
	if !validPassword(password) {
		return r, formatErr
	}
	if progress == nil {
		progress = func(string) {}
	}
	s, e := inspect(root)
	if e != nil {
		return r, e
	}
	defer s.close()
	if s.Plan != plan {
		return r, changed
	}
	if e = os.MkdirAll(s.Destination, 0700); e != nil {
		return r, e
	}
	if !safePath(s.Destination) || overlap(root, s.Destination) {
		return r, pathErr
	}
	r.Dir, e = privateDir(s.Destination)
	if e != nil {
		return r, e
	}
	for mode := 0; mode <= 1; mode++ {
		if mode == 1 {
			progress("retry")
		}
		r.Mode = mode
		work, e := os.MkdirTemp(r.Dir, "scratch-")
		if e != nil {
			return r, e
		}
		created, err := os.Lstat(work)
		if err != nil || !created.IsDir() || !safePath(work) || overlap(root, work) {
			return r, pathErr
		}
		e = func() (outcome error) {
			defer func() {
				// Never clean a substituted directory or follow a replaced parent.
				now, err := os.Lstat(work)
				if err != nil || !os.SameFile(created, now) || !safePath(work) || overlap(root, work) || os.RemoveAll(work) != nil {
					outcome = cleanupErr
				}
			}()
			if e := s.clone(work, progress); e != nil {
				return e
			}
			// A new source file or directory invalidates our inventory, even
			// though all pre-existing files remain write-locked.
			current, err := inventory(root, false)
			if err != nil {
				return err
			}
			current.close()
			if current.Plan != s.Plan {
				return changed
			}
			return salvage(s.mysql, work, &r, progress, password)
		}()
		if e == nil {
			progress("finish")
			return r, nil
		}
		if e != failed || mode == 1 {
			return r, e
		}
	}
	return r, failed
}
