package system

import "errors"

func CaptureProxySnapshot() (*ProxySnapshot, error) {
	return macCaptureProxy()
}

func RestoreProxySnapshot(snapshot *ProxySnapshot) error {
	return macRestoreProxy(snapshot)
}

func EnableProxy(settings ProxySettings) error {
	return macEnableProxy(settings)
}

func DisableProxy(settings ProxySettings) error {
	service := settings.Device
	if service == "" {
		return errors.New("未指定网络服务，未更改系统代理")
	}
	return RunMacAdmin([][]string{
		{"/usr/sbin/networksetup", "-setwebproxystate", service, "off"},
		{"/usr/sbin/networksetup", "-setsecurewebproxystate", service, "off"},
	})
}

func FetchCurProxy(_ ProxySettings) (*ProxySettings, error) {
	state, err := macCaptureProxy()
	if err != nil {
		return nil, err
	}
	service, http := state.Mac.Service, state.Mac.HTTP
	if !http.Enabled {
		return nil, nil
	}
	return &ProxySettings{Device: service, Hostname: http.Server, Port: http.Port}, nil
}
