package main

import "ampfix/internal/quitfix"

func (u *ui) quitFailure(err error) int {
	u.say("Proses belum selesai. %s", "Could not complete this step. %s", quitfix.Explain(err, u.lang))
	return 1
}

func (u *ui) fixQuit(dry bool) int {
	ok, err := quitfix.Writable(u.root)
	if err != nil {
		return u.quitFailure(err)
	}
	broad, err := quitfix.OpenToAll(u.root)
	if err != nil {
		return u.quitFailure(err)
	}
	who := quitfix.Account()
	if broad {
		u.say("Semua akun di komputer ini (Everyone) bisa mengubah berkas ini:\n  %s\\%s\nBerkas itu menentukan program yang dibuka XAMPP, jadi sebaiknya dibatasi.\nAmpFix akan mengganti izin Everyone dengan izin untuk akun %s saja. Quit tetap bisa dipakai akun itu.", "Every account on this computer (Everyone) can edit this file:\n  %s\\%s\nIt sets which programs XAMPP opens, so access should be limited.\nAmpFix will replace the Everyone permission with access for %s only. Quit keeps working for that account.", u.root, quitfix.Name, who)
	} else if ok {
		u.say("Izin xampp-control.ini sudah sesuai. Tidak ada yang diubah.", "Permissions on xampp-control.ini are already fine. Nothing changed.")
		return 0
	}
	if !broad {
		u.say("XAMPP menyimpan pengaturan ke xampp-control.ini saat Quit, tetapi Windows menolaknya.\nAmpFix akan memberi akun %s izin mengubah berkas ini saja:\n  %s\\%s\nAkun lain tidak diberi izin. Isi berkasnya tidak diubah.", "XAMPP saves its settings to xampp-control.ini on Quit, but Windows blocks it.\nAmpFix will let %s edit this file only:\n  %s\\%s\nNo other account gets access. The file contents stay unchanged.", who, u.root, quitfix.Name)
	}
	if dry || !u.confirm() {
		return 0
	}
	if err := quitfix.Apply(u.root); err != nil {
		return u.quitFailure(err)
	}
	u.say("Izin tersimpan. Buka XAMPP Control Panel dan coba Quit lagi.", "Permissions saved. Open XAMPP Control Panel and try Quit again.")
	if u.interactive {
		u.say("Untuk membatalkan, pilih menu B lalu 3.", "To undo, choose option B, then 3.")
	}
	return 0
}

func (u *ui) restoreQuit() int {
	u.say("Hapus izin yang dipasang AmpFix di xampp-control.ini? Error saat Quit bisa muncul lagi.", "Remove the permission AmpFix added to xampp-control.ini? The Quit error may return.")
	if !u.confirm() {
		return 0
	}
	if err := quitfix.Restore(u.root); err != nil {
		return u.quitFailure(err)
	}
	u.say("Izin dari AmpFix dihapus.", "AmpFix permission removed.")
	return 0
}
