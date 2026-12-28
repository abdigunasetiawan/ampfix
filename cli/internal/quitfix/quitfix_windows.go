// Package quitfix lets XAMPP Control Panel save xampp-control.ini on Quit.
// The panel rewrites that file while closing and shows "Cannot create file ...
// Access is denied" when the Windows account may not write it.
package quitfix

import (
	"errors"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const Name = "xampp-control.ini"

var (
	errPath  = errors.New("unsupported path")
	errAdmin = errors.New("administrator rights required")
	errKept  = errors.New("permission unchanged")
	errNone  = errors.New("no AmpFix permission")
)

// AmpFix 1.1.0 gave this to Everyone. It is only recognised now, never granted.
const fullControl = windows.STANDARD_RIGHTS_REQUIRED | windows.SYNCHRONIZE | 0x1ff

// Modify: read, write and replace, without changing permissions or ownership.
const modify = fullControl &^ (windows.WRITE_DAC | windows.WRITE_OWNER | 0x40)

// Write, append and attribute rights needed to replace the file contents.
const needed = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | windows.FILE_WRITE_ATTRIBUTES | windows.FILE_WRITE_EA

// open pins the real file. AmpFix may run as administrator while ordinary users
// can edit the XAMPP folder, so a link must never redirect the change elsewhere.
func open(root string, access uint32) (windows.Handle, error) {
	if !filepath.IsAbs(root) {
		return 0, errPath
	}
	path := filepath.Join(root, Name)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, errPath
	}
	h, err := windows.CreateFile(name, access|windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return 0, errAdmin
		}
		return 0, errPath
	}
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil || info.NumberOfLinks != 1 || info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 || !samePath(h, name) {
		windows.CloseHandle(h)
		return 0, errPath
	}
	return h, nil
}

func samePath(h windows.Handle, name *uint16) bool {
	real, long := make([]uint16, 32768), make([]uint16, 32768)
	if n, err := windows.GetFinalPathNameByHandle(h, &real[0], uint32(len(real)), 0); err != nil || n == 0 {
		return false
	}
	if n, err := windows.GetLongPathName(name, &long[0], uint32(len(long))); err != nil || n == 0 {
		return false
	}
	return strings.EqualFold(strings.TrimPrefix(windows.UTF16ToString(real), `\\?\`), windows.UTF16ToString(long))
}

func dacl(h windows.Handle) (*windows.ACL, error) {
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return nil, err
	}
	acl, _, err := sd.DACL()
	return acl, err
}

var querySession = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

func session(class uintptr) string {
	var text *uint16
	var size uint32
	// 0 is this computer and 0xffffffff the current session.
	if ok, _, _ := querySession.Call(0, 0xffffffff, class, uintptr(unsafe.Pointer(&text)), uintptr(unsafe.Pointer(&size))); ok == 0 || text == nil {
		return ""
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(text)))
	return windows.UTF16PtrToString(text)
}

// account is the person signed in to Windows. When PowerShell is elevated with
// another administrator's password, the process belongs to that administrator,
// but XAMPP is still opened by the signed-in person.
func account() (*windows.SID, error) {
	const userName, domainName = 5, 7
	if name := session(userName); name != "" {
		sid, _, kind, err := windows.LookupSID("", session(domainName)+"\\"+name)
		if err == nil && kind == windows.SidTypeUser {
			return sid, nil
		}
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid, nil
}

// Account names the Windows account that Apply gives access to.
func Account() string {
	sid, err := account()
	if err != nil {
		return "?"
	}
	name, domain, _, err := sid.LookupAccount("")
	if err != nil {
		return sid.String()
	}
	return domain + "\\" + name
}

// Everyday accounts only. Administrator rights do not help a panel opened normally.
func accounts() ([]*windows.SID, error) {
	var ids []*windows.SID
	for _, kind := range []windows.WELL_KNOWN_SID_TYPE{windows.WinWorldSid, windows.WinBuiltinUsersSid, windows.WinAuthenticatedUserSid, windows.WinInteractiveSid} {
		id, err := windows.CreateWellKnownSid(kind)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	user, err := account()
	if err != nil {
		return nil, err
	}
	return append(ids, user), nil
}

func writable(h windows.Handle) (bool, error) {
	acl, err := dacl(h)
	if err != nil {
		return false, err
	}
	if acl == nil {
		return true, nil // Windows treats a missing list as full access.
	}
	ids, err := accounts()
	if err != nil {
		return false, err
	}
	var allowed, denied windows.ACCESS_MASK
	for i := uint32(0); ; i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(acl, i, &ace) != nil {
			break
		}
		if ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 || ace.Header.AceType > windows.ACCESS_DENIED_ACE_TYPE {
			continue
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		for _, id := range ids {
			if sid.Equals(id) {
				if ace.Header.AceType == windows.ACCESS_DENIED_ACE_TYPE {
					denied |= ace.Mask &^ allowed
				} else {
					allowed |= ace.Mask &^ denied
				}
				break
			}
		}
	}
	return allowed&needed == needed, nil
}

// Writable reports whether Quit can save settings. It changes nothing.
func Writable(root string) (bool, error) {
	h, err := open(root, windows.READ_CONTROL)
	if errors.Is(err, errAdmin) {
		return false, nil // Not even readable, so Quit cannot write it either.
	}
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(h)
	return writable(h)
}

// explicit collects what this file itself allows an account, without the folder's permissions.
func explicit(acl *windows.ACL, sid *windows.SID) (mask windows.ACCESS_MASK) {
	for i := uint32(0); ; i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(acl, i, &ace) != nil {
			return
		}
		if ace.Header.AceType == windows.ACCESS_ALLOWED_ACE_TYPE && ace.Header.AceFlags&windows.INHERITED_ACE == 0 && (*windows.SID)(unsafe.Pointer(&ace.SidStart)).Equals(sid) {
			mask |= ace.Mask
		}
	}
}

func openForAll(acl *windows.ACL, everyone *windows.SID) bool {
	return acl != nil && explicit(acl, everyone)&windows.FILE_WRITE_DATA != 0
}

// OpenToAll reports whether Everyone may edit the file, as AmpFix 1.1.0 allowed.
func OpenToAll(root string) (bool, error) {
	h, err := open(root, windows.READ_CONTROL)
	if errors.Is(err, errAdmin) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(h)
	acl, err := dacl(h)
	if err != nil {
		return false, err
	}
	everyone, err := windows.CreateWellKnownSid(windows.WinWorldSid)
	return err == nil && openForAll(acl, everyone), err
}

func entry(sid *windows.SID, mode windows.ACCESS_MODE) windows.EXPLICIT_ACCESS {
	return windows.EXPLICIT_ACCESS{
		AccessPermissions: modify,
		AccessMode:        mode,
		Trustee:           windows.TRUSTEE{TrusteeForm: windows.TRUSTEE_IS_SID, TrusteeType: windows.TRUSTEE_IS_UNKNOWN, TrusteeValue: windows.TrusteeValueFromSID(sid)},
	}
}

func change(root string, grant bool) error {
	h, err := open(root, windows.READ_CONTROL|windows.WRITE_DAC)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	old, err := dacl(h)
	if err != nil {
		return err
	}
	if old == nil {
		return nil
	}
	everyone, err := windows.CreateWellKnownSid(windows.WinWorldSid)
	if err != nil {
		return err
	}
	user, err := account()
	if err != nil {
		return err
	}
	var entries []windows.EXPLICIT_ACCESS
	if grant {
		entries = append(entries, entry(user, windows.GRANT_ACCESS))
		if openForAll(old, everyone) {
			entries = append(entries, entry(everyone, windows.REVOKE_ACCESS))
		}
	} else {
		// Take back only what AmpFix gives: this version's or 1.1.0's permission.
		if explicit(old, user) == modify {
			entries = append(entries, entry(user, windows.REVOKE_ACCESS))
		}
		if explicit(old, everyone) == fullControl {
			entries = append(entries, entry(everyone, windows.REVOKE_ACCESS))
		}
		if len(entries) == 0 {
			return errNone
		}
	}
	acl, err := windows.ACLFromEntries(entries, old)
	if err != nil {
		return err
	}
	if err = windows.SetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		return err
	}
	if grant {
		if ok, err := writable(h); err != nil || !ok {
			return errKept
		}
	}
	return nil
}

// Apply lets the signed-in account edit xampp-control.ini only, and closes the
// file to Everyone if it was open. File contents, other permissions and the rest
// of the XAMPP folder stay unchanged.
func Apply(root string) error { return change(root, true) }

// Restore removes the permission AmpFix added to xampp-control.ini.
func Restore(root string) error { return change(root, false) }

func Explain(err error, lang string) string {
	id, en := "Izin xampp-control.ini tidak bisa diubah.", "Could not change permissions on xampp-control.ini."
	switch {
	case errors.Is(err, errAdmin):
		id, en = "Tutup AmpFix, buka PowerShell sebagai administrator, lalu coba lagi.", "Close AmpFix, open PowerShell as administrator and try again."
	case errors.Is(err, errNone):
		id, en = "Tidak ada izin dari AmpFix di berkas ini. Tidak ada yang diubah.", "AmpFix has not added a permission to this file. Nothing changed."
	case errors.Is(err, errPath):
		id, en = "xampp-control.ini tidak ditemukan atau lokasinya tidak didukung. Buka XAMPP Control Panel sekali, lalu coba lagi.", "xampp-control.ini is missing or its location is unsupported. Open XAMPP Control Panel once and try again."
	}
	if lang == "en" {
		return en
	}
	return id
}
