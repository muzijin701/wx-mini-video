package certificate

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func restrictCertificatePath(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("拒绝使用符号链接保存根证书: %s", path)
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return "", fmt.Errorf("根证书路径不是普通文件: %s", path)
	}
	targetMode := os.FileMode(0o600)
	if info.IsDir() {
		targetMode = 0o700
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok && int(stat.Uid) != os.Getuid() {
		if err := os.Chmod(path, targetMode); isUnsupportedPermissionErr(err) {
			return unsupportedPermissionWarning(path), nil
		}
		return "", fmt.Errorf("根证书路径不属于当前用户: %s", path)
	}
	if err := os.Chmod(path, targetMode); err != nil {
		if isUnsupportedPermissionErr(err) {
			return unsupportedPermissionWarning(path), nil
		}
		return "", err
	}
	return "", nil
}

func isUnsupportedPermissionErr(err error) bool {
	return errors.Is(err, syscall.ENOTSUP) ||
		errors.Is(err, syscall.EOPNOTSUPP) ||
		errors.Is(err, syscall.ENOSYS) ||
		errors.Is(err, syscall.EINVAL)
}

func unsupportedPermissionWarning(path string) string {
	return fmt.Sprintf("当前文件系统不支持 POSIX 权限控制，根证书私钥将以未受限权限保存在 %s；请勿将包含 data/certificates/ 的目录分享给他人", path)
}
