package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"ampfix/internal/doctor"
	"ampfix/internal/mysqlfix"
	"ampfix/internal/phpfix"
	"ampfix/internal/pmafix"
	"ampfix/internal/quitfix"
	"ampfix/internal/repair"
	"ampfix/internal/sslfix"
)

// A fix is planned from a preview and applied only after one confirmation.
type fix struct {
	code, action string
	apply        func() error
	explain      func(error, string) string
}

// freePort returns the first port whose preview succeeds.
func freePort(first int, preview func(int) (string, error)) (port int, diff string, err error) {
	for port = first; port < first+10; port++ {
		if diff, err = preview(port); err == nil {
			return
		}
	}
	return
}

func has(findings []doctor.Finding, codes ...string) bool {
	return slices.ContainsFunc(findings, func(f doctor.Finding) bool { return slices.Contains(codes, f.Code) })
}

// fixFor returns nil for findings AmpFix cannot repair.
func (u *ui) fixFor(code string, findings []doctor.Finding) (*fix, error, func(error, string) string) {
	switch code {
	case "AP001":
		port, diff, err := freePort(8080, func(n int) (string, error) { return repair.Preview(u.root, n) })
		return &fix{code, fmt.Sprintf(u.t("Ganti port Apache ke %d. Alamat proyek menjadi http://localhost:%d/nama-proyek/", "Move Apache to port %d. Projects open at http://localhost:%d/your-project/"), port, port),
			func() error { _, err := repair.ApplyPreview(u.root, port, diff); return err }, repair.Explain}, err, repair.Explain
	case "AP002":
		port, diff, err := freePort(8443, func(n int) (string, error) { return sslfix.Preview(u.root, n) })
		return &fix{code, fmt.Sprintf(u.t("Ganti port HTTPS Apache ke %d.", "Move Apache HTTPS to port %d."), port),
			func() error { _, err := sslfix.ApplyPreview(u.root, port, diff); return err }, sslfix.Explain}, err, sslfix.Explain
	case "MY001":
		port, diff, err := freePort(3307, func(n int) (string, error) { return mysqlfix.Preview(u.root, n) })
		return &fix{code, fmt.Sprintf(u.t("Ganti port MySQL ke %d. phpMyAdmin ikut disesuaikan setelah MySQL aktif.\n     Di proyekmu, ubah port database menjadi %d.", "Move MySQL to port %d. phpMyAdmin will be matched once MySQL is running.\n     In your projects, change the database port to %d."), port, port),
			func() error { _, err := mysqlfix.ApplyPreview(u.root, port, diff); return err }, mysqlfix.Explain}, err, mysqlfix.Explain
	case "PH001":
		diff, err := phpfix.Preview(u.root)
		return &fix{code, u.t("Aktifkan MySQLi dan PDO MySQL di php.ini.", "Enable MySQLi and PDO MySQL in php.ini."),
			func() error { _, err := phpfix.ApplyPreview(u.root, diff); return err }, phpfix.Explain}, err, phpfix.Explain
	case "PM002":
		diff, err := pmafix.Preview(u.root)
		action := u.t("Samakan port phpMyAdmin dengan MySQL.", "Match the phpMyAdmin port to MySQL.")
		if !safeTarget(findings) {
			action = u.t("Samakan port phpMyAdmin setelah MySQL aktif.", "Match the phpMyAdmin port once MySQL is running.")
		}
		return &fix{code, action, func() error { _, err := pmafix.ApplyPreview(u.root, diff); return err }, pmafix.Explain}, err, pmafix.Explain
	case "XC001":
		return &fix{code, u.t("Beri izin penuh kepada Everyone hanya untuk xampp-control.ini. Quit jadi tidak error.\n     Semua akun di komputer ini akan bisa mengubah berkas itu.", "Give Everyone Full control of xampp-control.ini only. Quit then works.\n     Every account on this computer will be able to edit that file."),
			func() error { return quitfix.Apply(u.root) }, quitfix.Explain}, nil, nil
	}
	return nil, nil, nil
}

// problem keeps the cause and drops advice meant for the separate menus.
func (u *ui) problem(f doctor.Finding) string {
	switch f.Code {
	case "PH001":
		return u.t("Modul MySQL untuk PHP belum aktif di php.ini.", "The PHP modules for MySQL are not enabled in php.ini.")
	case "XC001":
		return u.t("XAMPP belum punya izin menyimpan xampp-control.ini saat Quit.", "XAMPP cannot save xampp-control.ini on Quit.")
	case "AP001", "AP002", "MY001":
		s, _, _ := strings.Cut(u.t(f.ID, f.EN), ". ")
		return s + "."
	case "MY003":
		return u.t(f.ID, f.EN) + u.t(" Menu 9 bisa mencoba menyelamatkan datanya.", " Option 9 can try to rescue the data.")
	}
	return u.t(f.ID, f.EN)
}

// auto checks XAMPP, repairs what it can after one confirmation, then checks
// again once the user has started the services.
func (u *ui) auto(dry bool) int {
	matchPMA, failed := false, false
	for round := 0; ; round++ {
		u.say("\nMemeriksa Apache, MySQL, dan pengaturan XAMPP...", "\nChecking Apache, MySQL and XAMPP settings...")
		findings := doctor.Scan(u.root)
		running := safeTarget(findings)
		var fixes []fix
		var causes, manual []string
		ask := false
		// HTTPS goes first: its preview also covers httpd.conf, which AP001 edits.
		for _, code := range []string{"AP002", "AP001", "MY001", "PM002", "PH001", "XC001"} {
			i := slices.IndexFunc(findings, func(f doctor.Finding) bool { return f.Code == code })
			if i < 0 || code == "PM002" && matchPMA && !running {
				continue
			}
			plan, err, explain := u.fixFor(code, findings)
			if err != nil {
				manual = append(manual, u.problem(findings[i])+" "+explain(err, u.lang))
				continue
			}
			fixes = append(fixes, *plan)
			causes = append(causes, u.problem(findings[i]))
			ask = ask || code != "PM002" || !matchPMA
		}
		for _, f := range findings {
			switch f.Code {
			case "AP001", "AP002", "MY001", "PM002", "PH001", "XC001", "AP010", "AP011", "MY010":
			default:
				if f.Level != "ok" {
					manual = append(manual, u.problem(f))
				}
			}
		}
		if len(manual) > 0 {
			u.say("\nPerlu dicek sendiri", "\nNeeds your attention")
			for _, s := range manual {
				fmt.Fprintln(u.out, "  - "+s)
			}
		}
		if len(fixes) > 0 {
			u.say("\nBisa diperbaiki AmpFix", "\nAmpFix can fix")
			for i, f := range fixes {
				fmt.Fprintf(u.out, "  %d. %s\n     %s\n", i+1, causes[i], f.action)
			}
			if dry {
				u.say("\nBelum ada yang diubah.", "\nNothing changed.")
				return 0
			}
			if ask {
				u.say("\nPengaturan lama dicadangkan dulu. Database dan folder proyek tidak diubah.\nLanjutkan hanya untuk instalasi XAMPP tepercaya.", "\nExisting settings are backed up first. Databases and projects stay unchanged.\nContinue only with a trusted XAMPP installation.")
				if !u.confirm() {
					return 0
				}
			}
			fmt.Fprintln(u.out)
			failed = false
			for _, f := range fixes {
				if f.code == "PM002" && !safeTarget(doctor.Scan(u.root)) {
					matchPMA = true // Wait until XAMPP owns the MySQL port.
					continue
				}
				name, _, _ := strings.Cut(strings.TrimSuffix(f.action, "."), ". ")
				if err := f.apply(); err != nil {
					failed = true
					fmt.Fprintf(u.out, "  [%s] %s (%s)\n     %s\n", u.t("GAGAL", "FAILED"), name, f.code, f.explain(err, u.lang))
					continue
				}
				fmt.Fprintf(u.out, "  [%s] %s (%s)\n", u.t("BERES", "FIXED"), name, f.code)
				matchPMA = matchPMA || f.code == "MY001"
			}
			if u.interactive {
				u.say("Untuk membatalkan: menu 4 (Apache), 8 (PHP), atau B (lainnya).", "To undo: option 4 (Apache), 8 (PHP) or B (the rest).")
			}
		} else if dry {
			u.say("\nTidak ada yang perlu diperbaiki AmpFix.", "\nNothing for AmpFix to fix.")
			return 0
		}
		changed := func(codes ...string) bool {
			return slices.ContainsFunc(fixes, func(f fix) bool { return slices.Contains(codes, f.code) })
		}
		var start []string
		if has(findings, "AP010") || changed("AP001", "AP002", "PH001") {
			start = append(start, "Apache")
		}
		// Damaged storage needs MySQL to stay stopped for option 9.
		if has(findings, "MY010") && !has(findings, "MY003") || changed("MY001") {
			start = append(start, "MySQL")
		}
		if len(start) == 0 {
			switch {
			case failed:
				u.say("\nSebagian belum bisa diperbaiki. Baca keterangan di atas.", "\nSome items could not be fixed. See the details above.")
				return 1
			case len(manual) > 0:
				u.say("\nPemeriksaan selesai. Lihat bagian yang perlu dicek sendiri.", "\nChecks complete. See the items that need your attention.")
				return 1
			}
			u.say("\nSelesai. Apache dan MySQL aktif.", "\nAll done. Apache and MySQL are running.")
			return 0
		}
		names := strings.Join(start, u.t(" dan ", " and "))
		u.say("\nBuka XAMPP Control Panel, lalu klik Start di %s. Jika sudah berjalan, klik Stop dulu.", "\nOpen XAMPP Control Panel and click Start next to %s. If already running, click Stop first.", names)
		if round > 0 {
			u.say("Jika tetap gagal, klik Logs di XAMPP atau pilih menu R dan tunjukkan laporannya ke asisten lab.", "If it still fails, click Logs in XAMPP or choose option R and show the report to your lab assistant.")
		}
		if u.ask("Setelah itu tekan Enter untuk memeriksa lagi, atau 0 untuk selesai.", "Then press Enter to check again, or 0 to finish.") == "0" {
			if failed || len(manual) > 0 {
				return 1
			}
			return 0
		}
	}
}

func (u *ui) restoreMySQL(id string) int {
	fail := func(err error) int {
		u.say("Proses belum selesai. %s", "Could not complete this step. %s", mysqlfix.Explain(err, u.lang))
		return 1
	}
	ids, err := mysqlfix.List(u.root)
	if err != nil {
		return fail(err)
	}
	if id == "" || id == "list" {
		if len(ids) == 0 {
			u.say("Belum ada cadangan MySQL.", "No MySQL backups yet.")
			return 0
		}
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
	u.say("Kembalikan port MySQL dari %s? Isi database tidak diubah.", "Restore the MySQL port from %s? Databases stay unchanged.", id)
	if !u.confirm() {
		return 0
	}
	if err := mysqlfix.Restore(u.root, id); err != nil {
		return fail(err)
	}
	u.say("Port MySQL dipulihkan. Mulai ulang MySQL, lalu pilih A untuk menyesuaikan phpMyAdmin.", "MySQL port restored. Restart MySQL, then choose A to match phpMyAdmin.")
	return 0
}
