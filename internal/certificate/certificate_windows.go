package certificate

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	installCertArgPrefix = "--wx-mini-video-install-cert="
	removeLegacyArg      = "--wx-mini-video-remove-legacy-root"
)

var (
	processElevated      = windows.GetCurrentProcessToken().IsElevated
	launchElevated       = startCertificateHelper
	runCertificateDelete = runCertutil
)

// RunHelper dispatches certificate operations before the application starts.
func RunHelper(args []string) (bool, error) {
	for _, arg := range args {
		if payload, ok := strings.CutPrefix(arg, installCertArgPrefix); ok {
			publicPEM, err := base64.StdEncoding.DecodeString(payload)
			if err != nil {
				return true, err
			}
			return true, addMachineRoot(publicPEM)
		}
		if arg == removeLegacyArg {
			err := deleteLegacyFromBothStores()
			return true, verifyCertificateOperation(LegacyRootThumbprint, false, err)
		}
	}
	return false, nil
}

func installCertificate(publicPEM []byte) error {
	if processElevated() {
		return addMachineRoot(publicPEM)
	}
	thumbprint, err := Thumbprint(publicPEM)
	if err != nil {
		return err
	}
	argument := installCertArgPrefix + base64.StdEncoding.EncodeToString(publicPEM)
	return elevateCertificateOperation(argument, thumbprint, true)
}

func uninstallCertificate(thumbprint string) error {
	if thumbprint != LegacyRootThumbprint {
		return errors.New("只允许按固定指纹清理旧共享根证书")
	}
	if processElevated() {
		return deleteLegacyFromBothStores()
	}
	// UAC can run the helper under another account with its own CurrentUser store.
	_, _ = runCertificateDelete("-user", "-delstore", "Root", thumbprint)
	return elevateCertificateOperation(removeLegacyArg, thumbprint, false)
}

func elevateCertificateOperation(argument, thumbprint string, present bool) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("定位程序失败: %w", err)
	}
	directory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("读取当前目录失败: %w", err)
	}
	helperErr := launchElevated(executable, []string{argument}, directory)
	if err := verifyCertificateOperation(thumbprint, present, helperErr); err != nil {
		if present {
			return fmt.Errorf("安装根证书失败: %w", err)
		}
		return fmt.Errorf("清理旧共享根证书失败: %w", err)
	}
	return nil
}

func verifyCertificateOperation(thumbprint string, present bool, helperErr error) error {
	found, err := CheckHasCertificate(thumbprint)
	switch {
	case err != nil:
		return errors.Join(helperErr, fmt.Errorf("检查证书操作结果失败: %w", err))
	case found == present:
		return nil
	case helperErr != nil:
		return helperErr
	default:
		return fmt.Errorf("证书子进程已成功退出，但证书库未达到预期状态，请核对根证书指纹 %s", thumbprint)
	}
}

func addMachineRoot(publicPEM []byte) error {
	file, err := os.CreateTemp("", "WxMiniVideoRoot-*.cer")
	if err != nil {
		return fmt.Errorf("创建临时公开证书失败: %w", err)
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(publicPEM)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("保存临时公开证书失败: %w", err)
	}
	output, err := runCertutil("-addstore", "Root", file.Name())
	if err != nil {
		return fmt.Errorf("安装证书失败: %w, %s", err, decodeOEMOutput(output))
	}
	return nil
}

func deleteLegacyFromBothStores() error {
	var result error
	for _, options := range [][]string{nil, {"-user"}} {
		args := append(options, "-delstore", "Root", LegacyRootThumbprint)
		output, err := runCertificateDelete(args...)
		if err != nil {
			result = errors.Join(result, fmt.Errorf("删除证书失败: %w, %s", err, decodeOEMOutput(output)))
		}
	}
	return result
}

func runCertutil(args ...string) ([]byte, error) {
	directory, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	return exec.Command(filepath.Join(directory, "certutil.exe"), args...).CombinedOutput()
}

func fetchCertificates() ([]Certificate, error) {
	var roots []Certificate
	for _, location := range []uint32{windows.CERT_SYSTEM_STORE_LOCAL_MACHINE, windows.CERT_SYSTEM_STORE_CURRENT_USER} {
		entries, err := readWindowsRootStore(location)
		if err != nil {
			fallback, fallbackErr := readCertutilRoots()
			if fallbackErr != nil {
				return nil, errors.Join(fmt.Errorf("读取 Windows 根证书库失败: %w", err), fallbackErr)
			}
			return fallback, nil
		}
		roots = append(roots, entries...)
	}
	return roots, nil
}

func readWindowsRootStore(location uint32) ([]Certificate, error) {
	name, _ := windows.UTF16PtrFromString("Root")
	flags := location | windows.CERT_STORE_READONLY_FLAG | windows.CERT_STORE_OPEN_EXISTING_FLAG
	store, err := windows.CertOpenStore(windows.CERT_STORE_PROV_SYSTEM_W, 0, 0, flags, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if err != nil {
		return nil, err
	}
	defer windows.CertCloseStore(store, 0)

	var roots []Certificate
	var previous *windows.CertContext
	for {
		entry, err := windows.CertEnumCertificatesInStore(store, previous)
		if errors.Is(err, syscall.Errno(windows.CRYPT_E_NOT_FOUND)) || errors.Is(err, windows.ERROR_NO_MORE_FILES) {
			return roots, nil
		}
		if err != nil {
			return nil, err
		}
		der := unsafe.Slice(entry.EncodedCert, entry.Length)
		roots = append(roots, Certificate{
			Thumbprint: derThumbprint(der),
			Subject:    readWindowsSubject(entry),
		})
		// The next enumeration call frees this context.
		previous = entry
	}
}

func readWindowsSubject(entry *windows.CertContext) CertificateSubject {
	const (
		x500Name    = 3
		reverseRDNs = 0x02000000
	)
	format := uint32(x500Name | reverseRDNs)
	size := windows.CertGetNameString(entry, windows.CERT_NAME_RDN_TYPE, 0, unsafe.Pointer(&format), nil, 0)
	if size <= 1 {
		return CertificateSubject{}
	}
	name := make([]uint16, size)
	windows.CertGetNameString(entry, windows.CERT_NAME_RDN_TYPE, 0, unsafe.Pointer(&format), &name[0], size)
	return parseCertificateSubject(windows.UTF16ToString(name))
}

func readCertutilRoots() ([]Certificate, error) {
	var roots []Certificate
	for _, options := range [][]string{nil, {"-user"}} {
		output, err := runCertutil(append(options, "-store", "Root")...)
		if err != nil {
			return nil, fmt.Errorf("certutil 获取证书失败: %w, %s", err, decodeOEMOutput(output))
		}
		roots = append(roots, parseCertutilCertificates(decodeOEMOutput(output))...)
	}
	return roots, nil
}

func parseCertificateSubject(subject string) CertificateSubject {
	attributes := make(map[string]string)
	for _, attribute := range strings.Split(subject, ",") {
		if name, value, ok := strings.Cut(strings.TrimSpace(attribute), "="); ok {
			attributes[name] = value
		}
	}
	return CertificateSubject{
		CN: attributes["CN"], OU: attributes["OU"], O: attributes["O"],
		L: attributes["L"], S: attributes["S"], C: attributes["C"],
	}
}

func parseCertutilCertificates(output string) []Certificate {
	var roots []Certificate
	var entry Certificate
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "===============") {
			if entry.Thumbprint != "" || entry.Subject.CN != "" {
				roots = append(roots, entry)
			}
			entry = Certificate{}
			continue
		}
		label, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		switch {
		case label == "Subject" || label == "使用者":
			entry.Subject = parseCertificateSubject(strings.TrimSpace(value))
		case strings.EqualFold(label, "Cert Hash(sha1)") || strings.EqualFold(label, "证书哈希(sha1)"):
			fingerprint := strings.ReplaceAll(strings.TrimSpace(value), " ", "")
			if _, err := hex.DecodeString(fingerprint); err == nil && fingerprint != "" {
				entry.Thumbprint = strings.ToUpper(fingerprint)
			}
		}
	}
	if entry.Thumbprint != "" || entry.Subject.CN != "" {
		roots = append(roots, entry)
	}
	return roots
}

func decodeOEMOutput(data []byte) string {
	if utf8.Valid(data) {
		return strings.TrimSpace(string(data))
	}
	const oemCodePage = 1
	length := int32(len(data))
	size, err := windows.MultiByteToWideChar(oemCodePage, 0, &data[0], length, nil, 0)
	if err == nil && size > 0 {
		chars := make([]uint16, size)
		if _, err := windows.MultiByteToWideChar(oemCodePage, 0, &data[0], length, &chars[0], size); err == nil {
			return strings.TrimSpace(windows.UTF16ToString(chars))
		}
	}
	return strings.TrimSpace(string(data))
}

// Field order and pointer alignment match the Windows SHELLEXECUTEINFOW ABI.
type shellExecuteInfo struct {
	size, mask                        uint32
	window                            windows.Handle
	verb, file, parameters, directory *uint16
	show                              int32
	instance                          windows.Handle
	idList                            unsafe.Pointer
	class                             *uint16
	classKey                          windows.Handle
	hotKey                            uint32
	icon                              windows.Handle
	process                           windows.Handle
}

var shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

func startCertificateHelper(executable string, args []string, directory string) error {
	file, err := windows.UTF16PtrFromString(executable)
	if err != nil {
		return err
	}
	parameters, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(args))
	if err != nil {
		return err
	}
	cwd, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	const (
		keepProcessHandle = 0x00000040 // SEE_MASK_NOCLOSEPROCESS
		waitForLaunch     = 0x00000100 // SEE_MASK_NOASYNC
	)
	info := shellExecuteInfo{
		size: uint32(unsafe.Sizeof(shellExecuteInfo{})),
		mask: keepProcessHandle | waitForLaunch,
		verb: verb, file: file, parameters: parameters, directory: cwd,
	}
	result, _, callErr := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info)))
	if info.process != 0 {
		defer windows.CloseHandle(info.process)
	}
	switch {
	case result == 0 && errors.Is(callErr, windows.ERROR_CANCELLED):
		return fmt.Errorf("已取消管理员授权: %w", callErr)
	case result == 0:
		return fmt.Errorf("启动证书提权子进程失败: %w", callErr)
	case info.process == 0:
		return errors.New("未取得证书提权子进程句柄")
	default:
		return waitForElevatedProcess(info.process, 2*time.Minute)
	}
}

func waitForElevatedProcess(process windows.Handle, timeout time.Duration) error {
	state, err := windows.WaitForSingleObject(process, uint32(timeout/time.Millisecond))
	if err != nil {
		return fmt.Errorf("等待证书子进程失败: %w", err)
	}
	switch state {
	case uint32(windows.WAIT_TIMEOUT):
		return errors.New("等待证书子进程超时，子进程可能仍在运行，请检查系统授权或错误提示")
	case windows.WAIT_OBJECT_0:
	default:
		return fmt.Errorf("等待证书子进程返回未知状态: %d", state)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil {
		return fmt.Errorf("读取证书子进程退出码失败: %w", err)
	}
	if code != 0 {
		return fmt.Errorf("证书子进程失败（退出码 %d），具体原因请查看证书操作错误提示", code)
	}
	return nil
}
