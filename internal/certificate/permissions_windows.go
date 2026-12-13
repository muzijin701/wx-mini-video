//go:build windows

package certificate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const filePersistentACLs = 0x00000008

func restrictCertificatePath(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || isReparsePoint(info) {
		return "", fmt.Errorf("拒绝使用符号链接或重解析点保存根证书: %s", path)
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return "", fmt.Errorf("根证书路径不是普通文件: %s", path)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return "", err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return "", err
	}
	err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
	if err == nil {
		return "", nil
	}
	if isUnsupportedACLFilesystem(path, err) {
		return fmt.Sprintf("当前磁盘不支持 NTFS 访问控制，根证书私钥将以未受限权限保存在 %s；请勿将包含 certificates/ 的目录分享给他人", path), nil
	}
	return "", err
}

func isReparsePoint(info os.FileInfo) bool {
	attrs, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attrs.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func isUnsupportedACLFilesystem(path string, secErr error) bool {
	if errors.Is(secErr, windows.ERROR_INVALID_FUNCTION) || errors.Is(secErr, windows.ERROR_NOT_SUPPORTED) {
		return true
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	vol := filepath.VolumeName(abs)
	if vol == "" {
		return false
	}
	root := vol + `\`
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return false
	}
	var flags uint32
	if err := windows.GetVolumeInformation(rootPtr, nil, 0, nil, nil, &flags, nil, 0); err != nil {
		return false
	}
	_ = unsafe.Sizeof(flags)
	return flags&filePersistentACLs == 0
}
