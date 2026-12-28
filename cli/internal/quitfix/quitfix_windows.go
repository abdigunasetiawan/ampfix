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
)

const fullControl = windows.STANDARD_RIGHTS_REQUIRED | windows.SYNCHRONIZE | 0x1ff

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
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return append(ids, user.User.Sid), nil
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

func change(root string, mode windows.ACCESS_MODE) error {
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
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{{
		AccessPermissions: fullControl,
		AccessMode:        mode,
		Trustee:           windows.TRUSTEE{TrusteeForm: windows.TRUSTEE_IS_SID, TrusteeType: windows.TRUSTEE_IS_WELL_KNOWN_GROUP, TrusteeValue: windows.TrusteeValueFromSID(everyone)},
	}}, old)
	if err != nil {
		return err
	}
	if err = windows.SetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		return err
	}
	if mode == windows.GRANT_ACCESS {
		if ok, err := writable(h); err != nil || !ok {
			return errKept
		}
	}
	return nil
}

// Apply gives Everyone full control of xampp-control.ini only. File contents,
// other permissions and the rest of the XAMPP folder stay unchanged.
func Apply(root string) error { return change(root, windows.GRANT_ACCESS) }

// Restore removes the Everyone permission from xampp-control.ini.
func Restore(root string) error { return change(root, windows.REVOKE_ACCESS) }

func Explain(err error, lang string) string {
	id, en := "Izin xampp-control.ini tidak bisa diubah.", "Could not change permissions on xampp-control.ini."
	switch {
	case errors.Is(err, errAdmin):
		id, en = "Tutup AmpFix, buka PowerShell sebagai administrator, lalu coba lagi.", "Close AmpFix, open PowerShell as administrator and try again."
	case errors.Is(err, errPath):
		id, en = "xampp-control.ini tidak ditemukan atau lokasinya tidak didukung. Buka XAMPP Control Panel sekali, lalu coba lagi.", "xampp-control.ini is missing or its location is unsupported. Open XAMPP Control Panel once and try again."
	}
	if lang == "en" {
		return en
	}
	return id
}
