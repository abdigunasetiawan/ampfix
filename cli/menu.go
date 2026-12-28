package main

import (
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/term"
	"os"
	"strings"
)

type option struct{ key, id, en string }

var choices = []option{
	{"A", "Periksa dan perbaiki otomatis (mulai di sini)", "Check and fix automatically (start here)"},
	{"1", "Periksa saja, tanpa mengubah", "Check only, no changes"},
	{"Q", "Perbaiki error saat Quit XAMPP (XC001)", "Fix the XAMPP Quit error (XC001)"},
	{"2", "Ganti port Apache (AP001)", "Change Apache port (AP001)"},
	{"S", "Ganti port HTTPS (AP002)", "Change HTTPS port (AP002)"},
	{"P", "Samakan port phpMyAdmin (PM002)", "Match phpMyAdmin port (PM002)"},
	{"7", "Aktifkan koneksi PHP ke MySQL (PH001)", "Enable PHP support for MySQL (PH001)"},
	{"9", "Selamatkan data MySQL ke file SQL", "Rescue MySQL data to an SQL file"},
	{"R", "Simpan laporan untuk asisten lab", "Save report for your lab assistant"},
	{"3", "Cadangkan pengaturan Apache", "Back up Apache settings"},
	{"4", "Pulihkan pengaturan Apache", "Restore Apache settings"},
	{"8", "Pulihkan pengaturan PHP", "Restore PHP settings"},
	{"B", "Batalkan perubahan HTTPS, MySQL, phpMyAdmin, atau izin Quit", "Undo HTTPS, MySQL, phpMyAdmin or Quit changes"},
	{"5", "Pilih folder XAMPP", "Choose XAMPP folder"},
	{"6", "Bahasa / Language", "Bahasa / Language"},
	{"0", "Keluar", "Exit"},
}

func (u *ui) pick(items []option) string {
	if u.out == os.Stdout && term.IsTerminal(int(os.Stdin.Fd())) {
		if key := u.arrows(items); key != "" {
			return key
		}
	}
	for _, o := range items {
		fmt.Fprintf(u.out, "  %s  %s\n", o.key, u.t(o.id, o.en))
	}
	return strings.ToUpper(u.ask("Ketik pilihan lalu Enter:", "Type a choice and press Enter:"))
}
func (u *ui) arrows(items []option) string {
	out := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if windows.GetConsoleMode(out, &mode) != nil || windows.SetConsoleMode(out, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
		return ""
	}
	defer windows.SetConsoleMode(out, mode)
	fd := int(os.Stdin.Fd())
	st, e := term.MakeRaw(fd)
	if e != nil {
		return ""
	}
	defer term.Restore(fd, st)
	defer fmt.Fprint(u.out, "\x1b[0m")
	return u.navigate(items)
}
func (u *ui) navigate(items []option) string {
	selected := 0
	for {
		fmt.Fprint(u.out, "\x1b[2J\x1b[H\x1b[1;36m  AmpFix   \x1b[0m"+version+"\r\n")
		if u.root != "" {
			fmt.Fprintf(u.out, "  %s\r\n", u.root)
		} else {
			fmt.Fprint(u.out, u.t("  Pilih folder XAMPP", "  Choose your XAMPP folder")+"\r\n")
		}
		fmt.Fprint(u.out, "  "+u.t("Panah atas/bawah atau tombol pilihan, lalu Enter", "Use arrows or a shortcut, then Enter")+"\r\n\r\n")
		for i, o := range items {
			mark := "   "
			if i == selected {
				mark = "\x1b[7m > "
			}
			fmt.Fprintf(u.out, "%s%s  %s  \x1b[0m\r\n", mark, o.key, u.t(o.id, o.en))
		}
		b, err := u.in.ReadByte()
		if err != nil || b == 3 {
			return "0"
		}
		switch b {
		case '\r', '\n':
			fmt.Fprint(u.out, "\r\n")
			return items[selected].key
		case 27:
			t, e := u.in.ReadByte()
			if e != nil {
				return "0"
			}
			if t != '[' && t != 'O' {
				continue
			}
			c, e := u.in.ReadByte()
			if e != nil {
				return "0"
			}
			switch c {
			case 'A':
				selected = (selected + len(items) - 1) % len(items)
			case 'B':
				selected = (selected + 1) % len(items)
			}
		default:
			for i, v := range items {
				if strings.EqualFold(string(b), v.key) {
					selected = i
					break
				}
			}
		}
	}
}
