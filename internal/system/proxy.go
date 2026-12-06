package system

// ProxySettings identifies a proxy endpoint and, on macOS, its network service.
type ProxySettings struct {
	Device   string
	Hostname string
	Port     string
}

// ProxySnapshot records the platform settings needed to restore the proxy.
type ProxySnapshot struct {
	Enabled   bool
	HasServer bool
	Server    string
	Mac       *MacProxySnapshot
}

type HardwarePort struct {
	Device    string
	Port      string
	Interface string
}
