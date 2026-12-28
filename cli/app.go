package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func (u *ui) menu() int {
	u.interactive = true
	if u.lang == "" && !u.choose() {
		return 0
	}
	for {
		fmt.Fprintln(u.out, "\n  AmpFix  /  XAMPP                         "+version)
		fmt.Fprintln(u.out, "  --------------------------------------------------")
		if valid(u.root) {
			fmt.Fprintln(u.out, "  "+u.root)
		} else {
			u.missing()
		}
		s := u.pick(choices)
		switch s {
		case "0":
			return 0
		case "5":
			u.locate()
			continue
		case "6":
			u.choose()
			continue
		case "A", "1", "2", "3", "4", "7", "8", "9", "S", "P", "Q", "B", "R":
			if !valid(u.root) && !u.locate() {
				continue
			}
		default:
			u.say("Pilih salah satu tombol di menu.", "Choose a menu shortcut.")
			continue
		}
		switch s {
		case "A":
			u.auto(false)
		case "1":
			u.check(false)
		case "2":
			if !u.conflict("AP001") {
				u.say("Tidak terdeteksi konflik port Apache (AP001). Biarkan port seperti semula dan periksa lewat menu 1.", "No Apache port conflict (AP001) detected. Keep the current port and check option 1.")
				break
			}
			p := u.ask("Port baru (tekan Enter untuk 8080, 0 untuk batal):", "New port (Enter for 8080, 0 to cancel):")
			if p == "0" {
				continue
			}
			if p == "" {
				p = "8080"
			}
			n, e := strconv.Atoi(p)
			if e != nil || n < 1024 || n > 65535 {
				u.say("Gunakan angka 1024 sampai 65535.", "Use a number from 1024 to 65535.")
				continue
			}
			u.port = n
			u.fix(false)
		case "3":
			u.backup()
		case "4":
			u.restore("")
		case "7":
			u.fixPHP(false)
		case "8":
			u.restorePHP("")
		case "9":
			u.rescue(false)
		case "P":
			u.addon(false, false, "")
		case "Q":
			u.fixQuit(false)
		case "B":
			key := u.ask("1 untuk HTTPS, 2 untuk phpMyAdmin, 3 untuk izin Quit, 4 untuk port MySQL, 0 untuk batal", "1 for HTTPS, 2 for phpMyAdmin, 3 for Quit permission, 4 for the MySQL port, 0 to cancel")
			if key == "4" {
				u.restoreMySQL("")
			}
			if key == "3" {
				u.restoreQuit()
			}
			if key == "1" || key == "2" {
				u.addon(key == "1", false, "pick")
			}
		case "R":
			u.report()
		case "S":
			if !u.conflict("AP002") {
				u.say("Tidak terdeteksi konflik HTTPS. Periksa lewat menu 1.", "No HTTPS conflict detected. Check option 1.")
				break
			}
			p := u.ask("Port HTTPS baru (Enter untuk 8443, 0 untuk batal)", "New HTTPS port (Enter for 8443, 0 to cancel)")
			if p == "0" {
				continue
			}
			if p == "" {
				p = "8443"
			}
			n, e := strconv.Atoi(p)
			if e != nil || n < 1024 || n > 65535 {
				u.say("Gunakan angka 1024 sampai 65535.", "Use a number from 1024 to 65535.")
				break
			}
			u.port = n
			u.addon(true, false, "")
		}
		if u.ask("\nTekan Enter untuk kembali ke menu.", "\nPress Enter to return to the menu.") == "0" {
			return 0
		}
	}
}
func systemLanguage() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id == 0x421 {
		return "id"
	}
	return "en"
}
func (u *ui) run(args []string) int {
	var words []string
	dry, machine, explicit, customPort := false, false, false, false
	u.port = 8080
	data, _ := os.ReadFile(u.config)
	if language(string(data)) {
		u.lang = string(data)
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--ask-password":
			u.askPassword = true
		case "--dry-run":
			dry = true
		case "--json":
			machine = true
		case "--lang", "--path", "--port":
			key := args[i]
			i++
			if i == len(args) {
				u.help()
				return 2
			}
			v := args[i]
			switch key {
			case "--lang":
				if !language(v) {
					fmt.Fprintln(u.out, "--lang id | en")
					return 2
				}
				u.lang = v
			case "--path":
				explicit = true
				u.root = filepath.Clean(v)
			case "--port":
				customPort = true
				n, e := strconv.Atoi(v)
				if e != nil || n < 1024 || n > 65535 {
					fmt.Fprintln(u.out, "--port 1024-65535")
					return 2
				}
				u.port = n
			}
		default:
			words = append(words, args[i])
		}
	}
	if !explicit {
		u.root = detect()
	}
	if len(words) == 0 && !u.askPassword && !dry && !machine && !customPort {
		return u.menu()
	}
	if u.lang == "" {
		u.lang = systemLanguage()
	}
	cmd := strings.Join(words, " ")
	if cmd == "fix ssl" && !customPort {
		u.port = 8443
	}
	validDry := cmd == "fix" || cmd == "fix ssl" || cmd == "fix phpmyadmin" || cmd == "fix apache" || cmd == "fix php" || cmd == "fix quit" || cmd == "mysql recover"
	if (u.askPassword && cmd != "mysql recover") || (dry && !validDry) || (customPort && cmd != "fix apache" && cmd != "fix ssl") || (machine && cmd != "doctor" && cmd != "status") {
		u.help()
		return 2
	}
	switch cmd {
	case "--version", "version":
		fmt.Fprintln(u.out, "AmpFix "+version)
		return 0
	case "--help", "help", "-h":
		u.help()
		return 0
	case "config set lang id", "config set lang en":
		if u.save(words[len(words)-1]) {
			return 0
		}
		return 1
	}
	if !valid(u.root) {
		if machine {
			fmt.Fprintln(u.out, "[]")
		} else {
			u.missing()
		}
		return 2
	}
	if !machine {
		fmt.Fprintln(u.out, "XAMPP  "+u.root)
	}
	switch cmd {
	case "doctor", "status":
		return u.check(machine)
	case "fix":
		return u.auto(dry)
	case "mysql backup list":
		return u.restoreMySQL("list")
	case "report":
		return u.report()
	case "fix ssl", "fix phpmyadmin":
		return u.addon(cmd == "fix ssl", dry, "")
	case "ssl backup list", "phpmyadmin backup list":
		return u.addon(words[0] == "ssl", false, "list")
	case "backup":
		return u.backup()
	case "backup list":
		return u.restore("list")
	case "fix apache":
		return u.fix(dry)
	case "fix php":
		return u.fixPHP(dry)
	case "fix quit":
		return u.fixQuit(dry)
	case "quit restore":
		return u.restoreQuit()
	case "php backup list":
		return u.restorePHP("list")
	case "mysql recover":
		return u.rescue(dry)
	}
	if len(words) == 3 && (words[0] == "ssl" || words[0] == "phpmyadmin") && words[1] == "restore" {
		return u.addon(words[0] == "ssl", false, words[2])
	}
	if len(words) == 3 && words[0] == "mysql" && words[1] == "restore" {
		return u.restoreMySQL(words[2])
	}
	if len(words) == 3 && words[0] == "php" && words[1] == "restore" {
		return u.restorePHP(words[2])
	}
	if len(words) == 2 && words[0] == "restore" {
		return u.restore(words[1])
	}
	u.help()
	return 2
}
func main() {
	base, err := os.UserConfigDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	u := ui{config: filepath.Join(base, "AmpFix", "language"), in: bufio.NewReader(os.Stdin), out: os.Stdout}
	os.Exit(u.run(os.Args[1:]))
}
