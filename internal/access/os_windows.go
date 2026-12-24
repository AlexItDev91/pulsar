package access

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"unsafe"
)

func configRoot() (string, error) {
	root, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	return filepath.Join(root, "Pulsar"), e
}
func sshPath() string {
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return ""
	}
	return filepath.Join(dir, "OpenSSH", "ssh.exe")
}
func private(path string, info os.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	sd, e := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if e != nil {
		return false
	}
	me, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return false
	}
	owner, _, e := sd.Owner()
	if e != nil || !owner.Equals(me.User.Sid) {
		return false
	}
	acl, _, e := sd.DACL()
	if e != nil || acl == nil {
		return false
	}
	for i := uint32(0); i < uint32(acl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if windows.GetAce(acl, i, &ace) != nil {
			return false
		}
		if ace.Header.AceType == windows.ACCESS_DENIED_ACE_TYPE {
			continue
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return false
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !sid.Equals(owner) && !sid.IsWellKnown(windows.WinLocalSystemSid) && !sid.IsWellKnown(windows.WinBuiltinAdministratorsSid) {
			return false
		}
	}
	return true
}
