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
	if ok {
		u.say("Izin xampp-control.ini sudah sesuai. Tidak ada yang diubah.", "Permissions on xampp-control.ini are already fine. Nothing changed.")
		return 0
	}
	u.say("XAMPP menyimpan pengaturan ke xampp-control.ini saat Quit, tetapi Windows menolaknya.\nAmpFix akan memberi izin penuh (Full control) kepada Everyone hanya untuk berkas ini:\n  %s\\%s\nSemua akun di komputer ini akan bisa mengubah berkas tersebut. Isinya tidak diubah.", "XAMPP saves its settings to xampp-control.ini on Quit, but Windows blocks it.\nAmpFix will give Everyone Full control of this file only:\n  %s\\%s\nEvery account on this computer will be able to edit it. Its contents stay unchanged.", u.root, quitfix.Name)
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
	u.say("Hapus izin Everyone dari xampp-control.ini? Error saat Quit bisa muncul lagi.", "Remove the Everyone permission from xampp-control.ini? The Quit error may return.")
	if !u.confirm() {
		return 0
	}
	if err := quitfix.Restore(u.root); err != nil {
		return u.quitFailure(err)
	}
	u.say("Izin Everyone dihapus.", "Everyone permission removed.")
	return 0
}
