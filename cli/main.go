package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"ampfix/internal/doctor"
	"ampfix/internal/repair"
)

const version = "1.1.1"

type ui struct {
	askPassword        bool
	interactive        bool
	lang, config, root string
	port               int
	in                 *bufio.Reader
	out                io.Writer
}

func (u *ui) t(id, en string) string {
	if u.lang == "en" {
		return en
	}
	return id
}
func (u *ui) say(id, en string, args ...any) { fmt.Fprintf(u.out, u.t(id, en)+"\n", args...) }
func (u *ui) ask(id, en string) string {
	fmt.Fprint(u.out, u.t(id, en)+" ")
	s, err := u.in.ReadString('\n')
	if err != nil {
		return "0"
	}
	return strings.TrimSpace(s)
}
func language(s string) bool { return s == "id" || s == "en" }
func (u *ui) save(s string) bool {
	if !language(s) {
		return false
	}
	u.lang = s
	if os.MkdirAll(filepath.Dir(u.config), 0700) != nil || os.WriteFile(u.config, []byte(s), 0600) != nil {
		u.say("Bahasa hanya berlaku sampai aplikasi ditutup.", "Language applies to this session only.")
		return false
	}
	u.say("Bahasa Indonesia tersimpan.", "English saved.")
	return true
}
func (u *ui) choose() bool {
	for {
		switch u.pick([]option{{"1", "Bahasa Indonesia", "Bahasa Indonesia"}, {"2", "English", "English"}, {"0", "Keluar / Exit", "Keluar / Exit"}}) {
		case "0":
			return false
		case "1":
			u.save("id")
			return true
		case "2":
			u.save("en")
			return true
		}
	}
}
func valid(root string) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	for _, p := range []string{"xampp-control.exe", "apache/conf/httpd.conf", "mysql/bin/my.ini", "php/php.ini"} {
		if f, e := os.Stat(filepath.Join(root, p)); e == nil && f.Mode().IsRegular() {
			return true
		}
	}
	return false
}
func detect() string {
	for _, drive := range []string{"C", "D", "E"} {
		root := drive + ":\\xampp"
		if valid(root) {
			return root
		}
	}
	return ""
}
func (u *ui) locate() bool {
	s := strings.Trim(u.ask("Tempel lokasi folder XAMPP, misalnya D:\\xampp (0 untuk batal)", "Paste the XAMPP folder path, e.g. D:\\xampp (0 to cancel)"), "\"")
	if valid(s) {
		u.root = filepath.Clean(s)
		return true
	}
	if s != "0" {
		u.missing()
	}
	return false
}
func (u *ui) missing() {
	u.say("Folder XAMPP tidak ditemukan. Pilih folder yang berisi xampp-control.exe.\nContoh: ampfix doctor --path D:\\xampp", "XAMPP not found. Choose the folder containing xampp-control.exe.\nExample: ampfix doctor --path D:\\xampp")
}
func (u *ui) help() {
	u.say("Klik dua kali ampfix.exe untuk menu. Mulai dengan 'doctor' untuk memeriksa tanpa mengubah berkas.", "Double-click ampfix.exe for the menu. Start with 'doctor' to check without changing files.")
	for _, row := range [][3]string{
		{"fix [--dry-run]", "Periksa dan perbaiki otomatis", "Check and fix automatically"},
		{"doctor [--json]", "Periksa XAMPP", "Check XAMPP"},
		{"fix apache --dry-run", "Lihat rencana perubahan port", "Preview port change"},
		{"fix apache [--port 8080]", "Ganti port setelah konfirmasi", "Change port after confirmation"},
		{"fix ssl [--port 8443]", "Ganti port HTTPS, dukung --dry-run", "Change HTTPS port, supports --dry-run"},
		{"fix phpmyadmin [--dry-run]", "Samakan port database", "Match database port"},
		{"ssl backup list", "Cadangan HTTPS", "HTTPS backups"},
		{"ssl restore <id>", "Pulihkan port HTTPS", "Restore HTTPS port"},
		{"phpmyadmin backup list", "Cadangan port phpMyAdmin", "phpMyAdmin backups"},
		{"phpmyadmin restore <id>", "Pulihkan port phpMyAdmin", "Restore phpMyAdmin port"},
		{"fix quit [--dry-run]", "Perbaiki error saat Quit XAMPP", "Fix the XAMPP Quit error"},
		{"quit restore", "Batalkan izin Quit", "Undo the Quit permission"},
		{"mysql backup list", "Cadangan port MySQL", "MySQL port backups"},
		{"mysql restore <id>", "Pulihkan port MySQL", "Restore the MySQL port"},
		{"report", "Simpan laporan tanpa log", "Save report without logs"},
		{"mysql recover --ask-password", "Minta kata sandi root secara tersembunyi", "Prompt privately for root password"},
		{"fix php [--dry-run]", "Aktifkan MySQLi dan PDO MySQL", "Enable MySQLi and PDO MySQL"},
		{"php backup list", "Lihat cadangan PHP", "List PHP backups"},
		{"php restore <id>", "Pulihkan pengaturan PHP", "Restore PHP settings"},
		{"mysql recover [--dry-run]", "Ekspor dari salinan database", "Export from a database copy"},
		{"backup", "Salin konfigurasi Apache", "Back up Apache settings"},
		{"backup list", "Lihat cadangan", "List backups"},
		{"restore <id>", "Pulihkan konfigurasi Apache", "Restore Apache settings"},
		{"config set lang id|en", "Simpan pilihan bahasa", "Save language"},
		{"--path D:\\xampp", "Pilih folder XAMPP", "Choose XAMPP folder"},
		{"--lang id|en", "Ganti bahasa sekali", "Override language once"},
	} {
		fmt.Fprintf(u.out, "  ampfix %-27s %s\n", row[0], u.t(row[1], row[2]))
	}
}
func (u *ui) conflict(code string) bool {
	for _, v := range doctor.Scan(u.root) {
		if v.Code == code {
			return true
		}
	}
	return false
}
func (u *ui) check(machine bool) int {
	if u.interactive {
		u.say("\nMemeriksa port, pengaturan, dan catatan error...", "\nChecking ports, settings and error logs...")
	}
	f := doctor.Scan(u.root)
	if machine {
		if json.NewEncoder(u.out).Encode(f) != nil {
			return 1
		}
	}
	count := 0
	for _, level := range []string{"error", "warn", "ok"} {
		for _, v := range f {
			if v.Level != level {
				continue
			}
			if level != "ok" {
				count++
			}
			if machine {
				continue
			}
			label := map[string]string{"error": u.t("MASALAH", "ERROR"), "warn": u.t("PERIKSA", "CHECK"), "ok": "OK"}[level]
			message := u.t(v.ID, v.EN)
			if v.Code == "AP001" && u.interactive {
				message, _, _ = strings.Cut(message, ". ")
				message += u.t(". Kembali ke menu dan pilih 2 untuk mencoba port lain.", ". Return to the menu and choose 2 to try a different port.")
			}
			if u.interactive && v.Code == "AP002" {
				message += u.t(" Pilih S untuk mengganti port HTTPS.", " Choose S to change the HTTPS port.")
			}
			if u.interactive && v.Code == "PM002" {
				message += u.t(" Pilih P untuk meninjau perubahan.", " Choose P to preview the change.")
			}
			if u.interactive && v.Code == "XC001" {
				message += u.t(" Pilih Q untuk memperbaikinya.", " Choose Q to fix it.")
			}
			fmt.Fprintf(u.out, "\n  [%s] %s\n  %s\n", label, v.Code, message)
		}
	}
	if !machine {
		if count == 0 {
			u.say("\nPemeriksaan selesai. Tidak ada masalah yang terdeteksi.", "\nChecks complete. No issues detected.")
		} else {
			u.say("\nPerlu diperiksa: %d. Tidak ada berkas yang diubah.", "\nItems to check: %d. No files changed.", count)
			if u.interactive && has(f, "AP001", "AP002", "MY001", "PM002", "PH001", "XC001") {
				u.say("Pilih A di menu untuk memperbaikinya sekaligus.", "Choose A in the menu to fix them together.")
			}
		}
	}
	for _, v := range f {
		if v.Level == "error" {
			return 1
		}
	}
	return 0
}
func (u *ui) failure(err error) int {
	u.say("Proses belum selesai. %s", "Could not complete this step. %s", repair.Explain(err, u.lang))
	return 1
}
func (u *ui) confirm() bool {
	s := strings.ToLower(u.ask("Ketik YA lalu Enter untuk lanjut. Enter saja untuk batal.", "Type YES to continue. Press Enter to cancel."))
	if s == u.t("ya", "yes") {
		return true
	}
	u.say("Dibatalkan.", "Cancelled.")
	return false
}
func (u *ui) backup() int {
	id, err := repair.Backup(u.root)
	if err != nil {
		return u.failure(err)
	}
	u.saved(id)
	return 0
}
func (u *ui) saved(id string) {
	u.say("Cadangan konfigurasi Apache tersimpan. Database tidak termasuk.", "Apache settings saved. Databases are not included.")
	if u.interactive {
		u.say("Untuk mengembalikan pengaturan ini, pilih menu 4 lalu cari %s.", "To undo changes, choose option 4 and look for %s.", id)
		return
	}
	fmt.Fprintln(u.out, filepath.Join(u.root, ".ampfix", "backups", id))
	fmt.Fprintf(u.out, "ampfix restore %s --path \"%s\"\n", id, u.root)
}
func (u *ui) fix(dry bool) int {
	diff, err := repair.Preview(u.root, u.port)
	if err != nil {
		return u.failure(err)
	}
	u.say("Rencana perubahan httpd.conf (belum disimpan)\n- baris lama, + baris baru", "Preview of httpd.conf (not saved)\n- old line, + new line")
	fmt.Fprintln(u.out, diff)
	u.say("Alamat proyek setelah Apache dimulai ulang: http://localhost:%d/nama-proyek/", "After restarting Apache, open http://localhost:%d/your-project/", u.port)
	if dry {
		return 0
	}
	u.say("AmpFix akan mencadangkan pengaturan lama dan mengubah port Apache. Pastikan ini instalasi XAMPP tepercaya.", "AmpFix will back up your settings and change the Apache port. Continue only with a trusted XAMPP installation.")
	if !u.confirm() {
		return 0
	}
	id, err := repair.ApplyPreview(u.root, u.port, diff)
	if err != nil {
		if id != "" {
			u.saved(id)
		}
		return u.failure(err)
	}
	u.saved(id)
	u.say("Buka XAMPP Control Panel. Klik Stop pada Apache jika aktif, lalu Start.\nCoba buka http://localhost:%d/", "Open XAMPP Control Panel. Click Stop for Apache if running, then Start.\nTry http://localhost:%d/", u.port)
	return 0
}
func (u *ui) restore(id string) int {
	ids, err := repair.List(u.root)
	if err != nil {
		return u.failure(err)
	}
	if len(ids) == 0 {
		u.say("Belum ada cadangan. Buat lewat menu 3.", "No backups yet. Use option 3 to create one.")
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
		n, _ := strconv.Atoi(u.ask("Pilih nomor cadangan (0 untuk batal)", "Choose a backup number (0 to cancel)"))
		if n < 1 || n > len(ids) {
			return 0
		}
		id = ids[n-1]
	}
	found := false
	for _, s := range ids {
		if id == s {
			found = true
		}
	}
	if !found {
		u.say("ID tidak ditemukan. Coba ampfix backup list.", "ID not found. Try ampfix backup list.")
		return 1
	}
	u.say("Pulihkan httpd.conf dari %s? Pengaturan sekarang akan dicadangkan dulu.", "Restore httpd.conf from %s? Current settings will be backed up first.", id)
	if !u.confirm() {
		return 0
	}
	if err := repair.Restore(u.root, id); err != nil {
		return u.failure(err)
	}
	u.say("Pengaturan dipulihkan. Mulai ulang Apache lewat XAMPP Control Panel.", "Settings restored. Restart Apache in XAMPP Control Panel.")
	return 0
}
