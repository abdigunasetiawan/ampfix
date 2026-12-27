package sslfix

import (
	"errors"
	"strings"
)

type guidance struct{ en, id string }

func (g *guidance) Error() string { return g.en }

var (
	errPath    = &guidance{"Check the local XAMPP folder and Apache configuration files. Linked files are unsupported.", "Periksa folder XAMPP lokal dan berkas pengaturan Apache. Berkas tertaut tidak didukung."}
	errFormat  = &guidance{"Ask your lab assistant to check httpd.conf and httpd-ssl.conf. AmpFix requires one standard HTTPS site.", "Minta asisten lab memeriksa httpd.conf dan httpd-ssl.conf. AmpFix memerlukan satu situs HTTPS standar."}
	errRange   = &guidance{"Choose a port from 1024 to 65535, such as 8443.", "Pilih port 1024 hingga 65535, misalnya 8443."}
	errSame    = &guidance{"HTTPS already uses this port. Choose another one.", "HTTPS sudah memakai port ini. Pilih angka lain."}
	errPort    = &guidance{"This port is in use or unavailable. Try another port or check the conflicting app first.", "Port ini sedang dipakai atau tidak tersedia. Coba angka lain atau periksa aplikasi yang memakai port tersebut."}
	errBackup  = &guidance{"Missing or damaged HTTPS backup. Choose another one.", "Cadangan HTTPS hilang atau rusak. Pilih cadangan lain."}
	errChanged = &guidance{"Settings differ. Check your current files before trying again.", "Pengaturan berbeda. Periksa berkas saat ini sebelum mencoba lagi."}
	errSyntax  = &guidance{"Apache could not validate the settings. Check httpd.exe and the Apache error log with a lab assistant.", "Apache gagal memeriksa pengaturan. Periksa httpd.exe dan log Apache bersama asisten lab."}
	errBusy    = &guidance{"Another Apache repair is in progress. Please wait.", "Perbaikan Apache sedang berlangsung. Tunggu sampai selesai."}
	errUndo    = &guidance{"Automatic rollback failed. Keep Apache stopped and ask a lab assistant to restore httpd-ssl.conf from .ampfix/ssl using this ID", "Pemulihan otomatis gagal. Biarkan Apache berhenti dan minta asisten lab memulihkan httpd-ssl.conf dari .ampfix/ssl dengan ID ini"}
)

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
	if lang == "id" {
		return "Periksa izin akses folder XAMPP dan ruang penyimpanan."
	}
	return "Check XAMPP folder permissions and available disk space."
}
