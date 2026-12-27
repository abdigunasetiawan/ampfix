package phpfix

import "errors"

type issue struct{ id, en string }

func (e *issue) Error() string { return e.en }

var (
	errPath    = &issue{"Pilih folder XAMPP lokal yang asli. Pastikan php/php.ini tersedia dan bukan tautan.", "Choose the original local XAMPP folder. Check that php/php.ini exists and is not linked."}
	errFormat  = &issue{"Format php.ini tidak standar atau ada setelan ganda. Minta asisten praktikum memeriksanya.", "The php.ini file is nonstandard or contains duplicate settings. Ask a lab assistant to review it."}
	errDir     = &issue{"Cek extension_dir di php.ini bersama asisten. Folder yang didukung adalah php/ext di instalasi ini.", "Check extension_dir in php.ini with your lab assistant. Only the php/ext folder in this installation is supported."}
	errDLL     = &issue{"Periksa php.exe, php_mysqli.dll dan php_pdo_mysql.dll di XAMPP. Gunakan berkas asli dari versi PHP yang sama.", "Check php.exe, php_mysqli.dll and php_pdo_mysql.dll in XAMPP. Use original files from the same PHP version."}
	errProbe   = &issue{"PHP gagal memeriksa kedua ekstensi atau format php.ini. Minta bantuan asisten untuk mengecek versi PHP dan DLL.", "PHP could not verify both extensions or the php.ini format. Ask a lab assistant to check PHP and DLL versions."}
	errBackup  = &issue{"Cadangan PHP tidak ditemukan atau isinya berubah. Pilih cadangan lain.", "PHP backup missing or altered. Choose another backup."}
	errChanged = &issue{"Pengaturan PHP telah berubah. Tutup editor, lalu periksa kembali. Perubahan lain harus diperiksa manual sebelum pemulihan.", "PHP settings changed. Close the editor and check again. Other edits need manual review before restore."}
	errBusy    = &issue{"Ada proses perbaikan PHP lain. Tunggu sampai selesai.", "Another PHP repair may be running. Wait for it to finish."}
	errUndo    = &issue{"Pemulihan otomatis gagal. Jangan mulai ulang Apache. Minta asisten memeriksa cadangan di .ampfix/php.", "Automatic rollback failed. Keep Apache stopped. Ask a lab assistant to review the backup in .ampfix/php."}
)

func Explain(err error, lang string) string {
	if err == nil {
		return ""
	}
	var e *issue
	if !errors.As(err, &e) {
		e = &issue{"Periksa izin folder PHP dan ruang kosong. Pastikan php.ini tidak terkunci.", "Check PHP folder permissions and free space. Make sure php.ini is not locked."}
	}
	if lang == "id" {
		return e.id
	}
	return e.en
}
