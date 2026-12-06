package system

import (
	"errors"
	"fmt"
	"net"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	internetSettingsKeyPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	proxyEnableValue        = "ProxyEnable"
	proxyServerValue        = "ProxyServer"
)

var setInternetOption = windows.NewLazySystemDLL("wininet.dll").NewProc("InternetSetOptionW")

func CaptureProxySnapshot() (*ProxySnapshot, error) {
	return captureProxySnapshotAt(internetSettingsKeyPath)
}

func captureProxySnapshotAt(path string) (*ProxySnapshot, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return &ProxySnapshot{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取系统代理注册表失败: %w", err)
	}
	defer key.Close()

	enabled, _, err := key.GetIntegerValue(proxyEnableValue)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return nil, fmt.Errorf("读取系统代理开关失败: %w", err)
	}
	server, _, err := key.GetStringValue(proxyServerValue)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return nil, fmt.Errorf("读取系统代理地址失败: %w", err)
	}
	return &ProxySnapshot{Enabled: enabled != 0, HasServer: server != "", Server: server}, nil
}

func EnableProxy(settings ProxySettings) error {
	host, port := settings.Hostname, settings.Port
	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = "2023"
	}
	state := ProxySnapshot{Enabled: true, HasServer: true, Server: host + ":" + port}
	if err := writeProxyAt(internetSettingsKeyPath, &state, "设置"); err != nil {
		return err
	}
	refreshInternetSettings()
	return nil
}

func DisableProxy(_ ProxySettings) error {
	if err := writeProxyAt(internetSettingsKeyPath, nil, "设置"); err != nil {
		return err
	}
	refreshInternetSettings()
	return nil
}

func RestoreProxySnapshot(snapshot *ProxySnapshot) error {
	if err := restoreProxySnapshotAt(internetSettingsKeyPath, snapshot); err != nil {
		return err
	}
	refreshInternetSettings()
	return nil
}

func restoreProxySnapshotAt(path string, snapshot *ProxySnapshot) error {
	return writeProxyAt(path, snapshot, "恢复")
}

func writeProxyAt(path string, snapshot *ProxySnapshot, action string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		key, _, err = registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	}
	if err != nil {
		return fmt.Errorf("打开系统代理注册表失败: %w", err)
	}
	defer key.Close()

	var enabled uint32
	if snapshot != nil && snapshot.Enabled {
		enabled = 1
	}
	if err := key.SetDWordValue(proxyEnableValue, enabled); err != nil {
		return fmt.Errorf("%s系统代理开关失败: %w", action, err)
	}
	switch {
	case snapshot == nil:
		return nil
	case snapshot.HasServer:
		if err := key.SetStringValue(proxyServerValue, snapshot.Server); err != nil {
			return fmt.Errorf("%s系统代理地址失败: %w", action, err)
		}
	default:
		if err := key.DeleteValue(proxyServerValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("清理系统代理地址失败: %w", err)
		}
	}
	return nil
}

func refreshInternetSettings() {
	const (
		settingsChanged = 39 // INTERNET_OPTION_SETTINGS_CHANGED
		refresh         = 37 // INTERNET_OPTION_REFRESH
	)
	setInternetOption.Call(0, settingsChanged, 0, 0)
	setInternetOption.Call(0, refresh, 0, 0)
}

func FetchCurProxy(_ ProxySettings) (*ProxySettings, error) {
	return fetchCurrentProxyAt(internetSettingsKeyPath)
}

func fetchCurrentProxyAt(path string) (*ProxySettings, error) {
	state, err := captureProxySnapshotAt(path)
	if err != nil {
		return nil, err
	}
	if !state.Enabled || !state.HasServer {
		return nil, nil
	}

	address := selectProxyAddress(state.Server)
	if address == "" {
		return nil, nil
	}
	if strings.HasPrefix(address, "[") {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("解析系统代理地址失败: %w", err)
		}
		if host == "" || port == "" {
			return nil, nil
		}
		return &ProxySettings{Hostname: host, Port: port}, nil
	}
	separator := strings.LastIndexByte(address, ':')
	if separator < 1 || separator == len(address)-1 {
		return nil, fmt.Errorf("解析系统代理地址失败: %s", address)
	}
	return &ProxySettings{Hostname: address[:separator], Port: address[separator+1:]}, nil
}

func selectProxyAddress(server string) string {
	items := strings.Split(server, ";")
	for _, scheme := range []string{"http", "https"} {
		for _, item := range items {
			name, address, ok := strings.Cut(strings.TrimSpace(item), "=")
			if ok && strings.EqualFold(name, scheme) {
				if address = strings.TrimSpace(address); address != "" {
					return address
				}
				break
			}
		}
	}
	for _, item := range items {
		if _, address, ok := strings.Cut(item, "="); ok {
			if address = strings.TrimSpace(address); address != "" {
				return address
			}
			break
		}
	}
	return strings.TrimSpace(server)
}
