package repair

import (
	"errors"
	"os"
	"strings"
)

type guidance struct{ en, id string }

func (g *guidance) Error() string { return g.en }

var (
	errRange   = &guidance{"Choose a port between 1024 and 65535, such as 8080.", "Pilih angka port dari 1024 sampai 65535, misalnya 8080."}
	errListen  = &guidance{"AmpFix needs one standard HTTP Listen line. Ask your instructor to review httpd.conf.", "AmpFix perlu satu baris Listen untuk HTTP. Minta bantuan dosen untuk memeriksa httpd.conf."}
	errSame    = &guidance{"Apache already uses this port. Choose another one.", "Apache sudah memakai port ini. Pilih angka lain."}
	errPort    = &guidance{"This port is busy or unavailable. Try another port.", "Port ini sedang dipakai atau tidak tersedia. Coba angka lain."}
	errPath    = &guidance{"Choose the original local XAMPP folder without links.", "Pilih folder XAMPP asli di komputer ini tanpa tautan ke folder lain."}
	errBackup  = &guidance{"The backup is missing or damaged. Choose another ID from ampfix backup list.", "Cadangan tidak ada atau rusak. Pilih ID lain dari ampfix backup list."}
	errSyntax  = &guidance{"Apache could not validate the new settings. Check httpd.conf and the Apache error log.", "Apache gagal memeriksa pengaturan baru. Periksa httpd.conf dan log error Apache."}
	errBusy    = &guidance{"Another repair may be running. Wait for it to finish.", "Perbaikan lain mungkin masih berjalan. Tunggu sampai selesai."}
	errChanged = &guidance{"The file changed during repair. Close your editor and review the preview again.", "Berkas berubah saat perbaikan. Tutup editor lalu periksa lagi pratinjaunya."}
	errUndo    = &guidance{"Rollback failed. Keep Apache stopped. Copy the backup below from .ampfix/backups to apache/conf/httpd.conf.", "Pemulihan gagal. Jangan jalankan Apache dulu. Salin httpd.conf dari folder .ampfix/backups sesuai ID berikut ke apache/conf/httpd.conf."}
)

// Explain returns localized guidance, retaining a port or backup ID when known.
func Explain(err error, lang string) string {
	if err == nil {
		return ""
	}
	var g *guidance
	if errors.As(err, &g) {
		if lang == "id" {
			return strings.Replace(err.Error(), g.en, g.id, 1)
		}
		return err.Error()
	}
	if errors.Is(err, os.ErrNotExist) {
		if lang == "id" {
			return "Pastikan folder XAMPP yang dipilih berisi apache/conf/httpd.conf."
		}
		return "Check that the XAMPP folder contains apache/conf/httpd.conf."
	}
	if lang == "id" {
		return "Periksa izin akses folder XAMPP dan ruang kosong di komputer. " + err.Error()
	}
	return "Check your XAMPP folder permissions and free disk space. " + err.Error()
}
