package main

import (
	"ampfix/internal/doctor"
	"ampfix/internal/pmafix"
	"ampfix/internal/sslfix"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func (u *ui) addon(ssl, dry bool, action string) int {
	preview, apply, list, restore, explain := pmafix.Preview, pmafix.ApplyPreview, pmafix.List, pmafix.Restore, pmafix.Explain
	name, component := "phpMyAdmin", "phpmyadmin"
	if ssl {
		name, component = "HTTPS", "ssl"
		preview = func(root string) (string, error) { return sslfix.Preview(root, u.port) }
		apply = func(root, diff string) (string, error) { return sslfix.ApplyPreview(root, u.port, diff) }
		list, restore, explain = sslfix.List, sslfix.Restore, sslfix.Explain
	}
	fail := func(err error) int {
		u.say("Proses terhenti. %s", "Operation stopped. %s", explain(err, u.lang))
		return 1
	}
	if action != "" {
		ids, err := list(u.root)
		if err != nil {
			return fail(err)
		}
		if action == "list" || action == "pick" {
			if len(ids) == 0 {
				u.say("Belum ada cadangan %s.", "No %s backups yet.", name)
				return 0
			}
			for i, id := range ids {
				fmt.Fprintf(u.out, "%d  %s\n", i+1, id)
			}
			if action == "list" {
				return 0
			}
			n, _ := strconv.Atoi(u.ask("Pilih nomor cadangan (0 untuk batal)", "Choose backup number (0 to cancel)"))
			if n < 1 || n > len(ids) {
				return 0
			}
			action = ids[n-1]
		}
		if !slices.Contains(ids, action) {
			u.say("ID belum ditemukan.", "Backup ID not found.")
			return 1
		}
		u.say("Kembalikan pengaturan port %s dari %s?", "Restore %s port settings from %s?", name, action)
		if !u.confirm() {
			return 0
		}
		if err := restore(u.root, action); err != nil {
			return fail(err)
		}
	} else {
		diff, err := preview(u.root)
		if err != nil {
			return fail(err)
		}
		if diff == "" {
			u.say("Pengaturan sudah cocok.", "Settings already match.")
			return 0
		}
		if ssl {
			u.say("Port HTTPS baru untuk Apache: %d. Sertifikat tidak berubah.", "New Apache HTTPS port: %d. Certificates stay unchanged.", u.port)
		} else {
			u.say("AmpFix menyesuaikan port phpMyAdmin dengan MySQL. Kata sandi dan data tidak diubah.", "AmpFix matches phpMyAdmin to the MySQL port. Passwords and data stay unchanged.")
		}
		fmt.Fprintln(u.out, diff)
		if dry {
			return 0
		}
		u.say("Pengaturan lama akan dicadangkan. Lanjutkan hanya untuk instalasi tepercaya.", "Existing settings will be backed up. Continue only for a trusted installation.")
		if !u.confirm() {
			return 0
		}
		if !ssl && !safeTarget(doctor.Scan(u.root)) {
			u.say("AmpFix belum bisa memastikan pemilik port MySQL. Jalankan MySQL dari XAMPP yang dipilih dan periksa menu 1.", "Cannot verify the MySQL port owner. Start MySQL from this XAMPP installation and check option 1.")
			return 1
		}
		id, err := apply(u.root, diff)
		if id != "" {
			u.say("Cadangan menu B: %s", "Backup for option B: %s", id)
			if !u.interactive {
				fmt.Fprintf(u.out, "ampfix %s restore %s --path \"%s\"\n", component, id, u.root)
			}
		}
		if err != nil {
			return fail(err)
		}
	}
	if ssl {
		u.say("Pengaturan tersimpan. Mulai ulang Apache di XAMPP Control Panel.", "Settings saved. Restart Apache in XAMPP Control Panel.")
		if action == "" {
			fmt.Fprintf(u.out, "https://localhost:%d/\n", u.port)
		}
	} else {
		u.say("Buka ulang phpMyAdmin lewat tombol Admin di baris MySQL.", "Reopen phpMyAdmin using Admin on the MySQL row.")
	}
	return 0
}

func safeTarget(f []doctor.Finding) bool {
	for _, v := range f {
		if v.Code == "MySQL-OK" && v.Level == "ok" {
			return true
		}
	}
	return false
}

// Only fixed codes and levels are shareable. Raw diagnostics may contain paths or process names.
func reportData(findings []doctor.Finding, lang string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "AmpFix %s | Windows x64\r\n", version)
	if lang == "en" {
		b.WriteString("Check results (no logs or file paths)\r\n")
	} else {
		b.WriteString("Hasil pemeriksaan (tanpa log atau lokasi berkas)\r\n")
	}
	for _, f := range findings {
		switch f.Code {
		case "AP001", "AP002", "AP003", "AP004", "AP010", "AP011", "MY001", "MY002", "MY003", "MY010", "PH001", "PH002", "PM001", "PM002", "SYS001", "SYS002", "SYS003", "XC001", "PMA-OK", "PHP-OK", "Apache-OK", "MySQL-OK":
			level := map[string]string{"ok": "OK", "warn": "PERIKSA", "error": "MASALAH"}[f.Level]
			if lang == "en" {
				level = map[string]string{"ok": "OK", "warn": "CHECK", "error": "ERROR"}[f.Level]
			}
			if level != "" {
				fmt.Fprintf(&b, "%-10s %s\r\n", level, f.Code)
			}
		}
	}
	return b.String()
}
func (u *ui) report() int {
	base, err := os.UserHomeDir()
	if err != nil {
		return 1
	}
	p := filepath.Join(base, "AmpFix-Reports")
	if os.MkdirAll(p, 0700) != nil {
		u.say("Folder laporan tidak bisa dibuat.", "Cannot create report folder.")
		return 1
	}
	data := reportData(doctor.Scan(u.root), u.lang)
	f, err := os.CreateTemp(p, "AmpFix-*.txt")
	if err == nil {
		_, err = f.WriteString(data)
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
	}
	if err != nil {
		u.say("Gagal menyimpan laporan.", "Could not save report.")
		return 1
	}
	fmt.Fprintln(u.out, data)
	u.say("Laporan tersimpan di %s\nBagikan file TXT ini saja ke asisten lab.", "Report saved to %s\nShare only this TXT file with your lab assistant.", f.Name())
	return 0
}
