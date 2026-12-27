package main

import (
	"fmt"
	"golang.org/x/term"
	"os"
	"slices"
	"strconv"

	"ampfix/internal/phpfix"
	"ampfix/internal/recovery"
)

func (u *ui) phpError(err error) int {
	u.say("Proses PHP terhenti. %s", "PHP operation stopped. %s", phpfix.Explain(err, u.lang))
	return 1
}
func (u *ui) restartPHP() {
	u.say("Buka XAMPP Control Panel. Jika Apache berjalan, klik Stop lalu Start.\nCoba buka lagi proyek atau phpMyAdmin.", "Open XAMPP Control Panel. If Apache is running, click Stop and then Start.\nTry your project or phpMyAdmin again.")
}
func (u *ui) fixPHP(dry bool) int {
	diff, err := phpfix.Preview(u.root)
	if err != nil {
		return u.phpError(err)
	}
	if diff == "" {
		u.say("MySQLi dan PDO MySQL sudah aktif di php.ini. Tidak ada perubahan.", "MySQLi and PDO MySQL are already enabled in php.ini. No changes.")
		return 0
	}
	u.say("MySQLi dan PDO MySQL membantu PHP terhubung ke database.\nPerubahan yang diusulkan pada php.ini (- lama, + baru)", "MySQLi and PDO MySQL let PHP connect to databases.\nProposed changes in php.ini (- old, + new)")
	fmt.Fprintln(u.out, diff)
	if dry {
		return 0
	}
	u.say("AmpFix akan menguji modul dengan PHP lokal dan mencadangkan php.ini sebelum menyimpan.\nLanjutkan hanya untuk instalasi XAMPP tepercaya.", "AmpFix will test the modules using local PHP and back up php.ini before saving.\nContinue only with a trusted XAMPP installation.")
	if !u.confirm() {
		return 0
	}
	id, err := phpfix.ApplyPreview(u.root, diff)
	if id != "" {
		u.say("Cadangan PHP untuk menu 8: %s", "PHP backup for option 8: %s", id)
		if !u.interactive {
			fmt.Fprintf(u.out, "ampfix php restore %s --path \"%s\"\n", id, u.root)
		}
	}
	if err != nil {
		return u.phpError(err)
	}
	u.say("Pengaturan PHP disimpan.", "PHP settings saved.")
	u.restartPHP()
	return 0
}
func (u *ui) restorePHP(id string) int {
	ids, err := phpfix.List(u.root)
	if err != nil {
		return u.phpError(err)
	}
	if len(ids) == 0 {
		u.say("Belum ada cadangan PHP. AmpFix membuatnya saat mengubah php.ini.", "No PHP backups yet. AmpFix creates one when changing php.ini.")
		if id != "" && id != "list" {
			return 1
		}
		return 0
	}
	if id == "" || id == "list" {
		for i, v := range ids {
			fmt.Fprintf(u.out, "  %d  %s\n", i+1, v)
		}
		if id == "list" {
			return 0
		}
		n, _ := strconv.Atoi(u.ask("Pilih nomor cadangan PHP (0 untuk batal)", "Choose a PHP backup number (0 to cancel)"))
		if n < 1 || n > len(ids) {
			return 0
		}
		id = ids[n-1]
	}
	if !slices.Contains(ids, id) {
		u.say("Cadangan PHP tidak ditemukan.", "PHP backup not found.")
		return 1
	}
	u.say("Pulihkan seluruh php.ini dari %s? Pengaturan saat ini akan dicadangkan dulu.", "Restore the entire php.ini from %s? Current settings will be backed up first.", id)
	if !u.confirm() {
		return 0
	}
	if err := phpfix.Restore(u.root, id); err != nil {
		return u.phpError(err)
	}
	u.say("Pengaturan PHP dipulihkan.", "PHP settings restored.")
	u.restartPHP()
	return 0
}
func (u *ui) recoveryError(err error) int {
	u.say("Ekspor belum selesai. %s", "Export incomplete. %s", recovery.Explain(err, u.lang))
	return 1
}
func (u *ui) rescue(dry bool) int {
	u.say("Penyelamatan data MySQL (MariaDB)\nBiarkan MySQL berhenti selama proses ini. Jika masih berjalan, gunakan ekspor biasa lewat phpMyAdmin.", "MySQL (MariaDB) data rescue\nKeep MySQL stopped throughout recovery. If it runs, use the regular phpMyAdmin export instead.")
	if !u.interactive && !u.askPassword {
		u.say("Akun root memakai kata sandi? Gunakan mysql recover --ask-password.", "If root has a password, use mysql recover --ask-password.")
	}
	plan, err := recovery.Preview(u.root)
	if err != nil {
		return u.recoveryError(err)
	}
	u.say("\nSumber: %s\nFolder hasil: %s\n%d berkas (%.1f MiB). Perkiraan ruang yang diperlukan: %.1f MiB.", "\nSource: %s\nOutput folder: %s\n%d files (%.1f MiB). Estimated space needed: %.1f MiB.", plan.Source, plan.Destination, plan.Files, float64(plan.Bytes)/(1<<20), float64(plan.Required)/(1<<20))
	u.say("AmpFix menjalankan MariaDB pada salinan untuk mengekspor database pengguna ke SQL.\nTidak ada impor ke database asli. Data yang rusak mungkin tidak terbaca.\nSalinan dan SQL bisa berisi data pribadi. Gunakan komputer pribadi dan instalasi tepercaya.", "AmpFix runs MariaDB on a copy to export user databases to SQL.\nNothing is imported into your original database. Damaged data may be missing.\nCopies and SQL can contain private data. Use a private computer and trusted installation.")
	if dry {
		return 0
	}
	if !u.confirm() {
		return 0
	}
	var password []byte
	if u.askPassword || u.interactive {
		fd := int(os.Stdin.Fd())
		if !term.IsTerminal(fd) || u.in.Buffered() != 0 {
			u.say("Gunakan jendela terminal langsung untuk kata sandi.", "Use an interactive terminal for the password.")
			return 1
		}
		fmt.Fprint(u.out, u.t("Kata sandi root MySQL (tersembunyi, Enter jika kosong): ", "MySQL root password (hidden, Enter if empty): "))
		password, err = term.ReadPassword(fd)
		defer clear(password)
		fmt.Fprintln(u.out)
		if err != nil {
			u.say("Input dibatalkan.", "Input cancelled.")
			return 1
		}
	}
	messages := map[string][2]string{
		"copy":   {"Menyalin database ke folder terpisah...", "Copying databases to a separate folder..."},
		"verify": {"Memeriksa salinan data...", "Checking the data copy..."},
		"start":  {"Menjalankan MariaDB pada salinan...", "Starting MariaDB on the copy..."},
		"retry":  {"Mencoba membaca salinan dengan mode darurat 1...", "Trying recovery mode 1 on a copy..."},
		"export": {"Mengekspor database pengguna...", "Exporting user databases..."},
		"finish": {"Memeriksa hasil ekspor...", "Checking the exported file..."},
	}
	result, err := recovery.RunWithPassword(u.root, plan, func(key string) {
		if msg, ok := messages[key]; ok {
			u.say(msg[0], msg[1])
		}
	}, password)
	if result.Dir != "" {
		u.say("Folder kerja: %s", "Workspace: %s", result.Dir)
	}
	if err != nil {
		return u.recoveryError(err)
	}
	u.say("File SQL dibuat untuk %d database.", "SQL file created for %d databases.", len(result.Databases))
	fmt.Fprintf(u.out, "SQL: %s\nSHA-256: %s\n", result.SQL, result.SHA256)
	if result.Mode > 0 {
		u.say("Peringatan: mode darurat %d digunakan. Sebagian baris bisa hilang.", "Warning: recovery mode %d was needed. Rows may be missing.", result.Mode)
	}
	u.say("Jangan impor ke XAMPP asli. Minta asisten praktikum menguji file ini pada instalasi kosong yang terpisah dan memeriksa tabel serta jumlah baris. Simpan data asli.", "Keep your original data. Ask a lab assistant to test this file on a separate empty installation and check tables and row counts. Do not import into the original XAMPP.")
	return 0
}
