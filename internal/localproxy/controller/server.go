package controller

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/muzijin701/wx-mini-video/internal/certificate"
	"github.com/muzijin701/wx-mini-video/internal/localproxy"
	"github.com/muzijin701/wx-mini-video/internal/system"
)

type Config struct {
	Hostname            string
	Port                int
	SetSystemProxy      bool
	SkipInstallRootCert bool
	UpstreamProxy       string
}

// Server coordinates the local listener, root trust, and system proxy settings.
type Server struct {
	cfg      Config
	cert     *certificate.CertFileAndKeyFile
	observer localproxy.Observer
	system   systemProxy

	mu         sync.Mutex
	listener   net.Listener
	proxy      *localproxy.Proxy
	proxyState *system.ProxySnapshot
}

type systemProxy struct {
	capture      func() (*system.ProxySnapshot, error)
	enable       func(system.ProxySettings) error
	restore      func(*system.ProxySnapshot) error
	checkNetwork func(*system.MacProxySnapshot) error
}

func NewServer(cfg Config, cert *certificate.CertFileAndKeyFile, observer localproxy.Observer) *Server {
	return &Server{
		cfg: cfg, cert: cert, observer: observer,
		system: systemProxy{
			capture: system.CaptureProxySnapshot, enable: system.EnableProxy,
			restore: system.RestoreProxySnapshot, checkNetwork: (*system.MacProxySnapshot).CheckNetwork,
		},
	}
}

func (s *Server) Start() (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proxy != nil {
		return nil
	}
	if s.proxyState != nil {
		if err := s.stop(); err != nil {
			return err
		}
	}
	addr := net.JoinHostPort(strings.Trim(s.cfg.Hostname, "[]"), strconv.Itoa(s.cfg.Port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("代理端口不可用 %s: %w", addr, err)
	}
	s.listener = listener
	defer func() {
		if err != nil {
			err = errors.Join(err, s.stop())
		}
	}()

	if s.cert == nil {
		return fmt.Errorf("代理根证书未配置")
	}
	proxy, err := localproxy.New(localproxy.Config{
		Hostname: s.cfg.Hostname, RootCertificate: s.cert.Cert, RootKey: s.cert.PrivateKey,
		UpstreamProxy: s.cfg.UpstreamProxy, Observer: s.observer,
	})
	if err != nil {
		return err
	}
	s.proxy = proxy
	if !s.cfg.SkipInstallRootCert {
		if err := ensureRootTrust(s.cert.Cert); err != nil {
			return err
		}
	}
	if s.cfg.SetSystemProxy {
		port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
		if err := s.enableSystemProxy(port); err != nil {
			return err
		}
	}
	failed := make(chan error, 1)
	go func() {
		if err := proxy.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	select {
	case err := <-failed:
		return err
	case <-time.After(200 * time.Millisecond):
		return nil
	}
}

func ensureRootTrust(cert []byte) error {
	thumbprint, err := certificate.Thumbprint(cert)
	if err != nil {
		return err
	}
	existing, err := certificate.CheckHasCertificate(thumbprint)
	if err != nil {
		return fmt.Errorf("检查证书失败: %w", err)
	}
	if existing {
		return nil
	}
	if err := certificate.InstallCertificate(cert); err != nil {
		return fmt.Errorf("安装证书失败: %w", err)
	}
	installed, err := certificate.CheckHasCertificate(thumbprint)
	if err != nil {
		return fmt.Errorf("根证书安装后未能确认信任: %w", err)
	}
	if !installed {
		return fmt.Errorf("根证书已添加但未能确认信任，请在系统证书管理中核对指纹并允许信任后重试")
	}
	return nil
}

func (s *Server) enableSystemProxy(port string) error {
	snapshot, err := s.system.capture()
	if err != nil {
		return fmt.Errorf("读取原系统代理失败: %w", err)
	}
	if snapshot == nil {
		return fmt.Errorf("读取原系统代理失败: 缺少代理快照")
	}
	if isOwnProxySnapshot(snapshot, s.cfg.Hostname, port) {
		snapshot = &system.ProxySnapshot{Enabled: false}
	}
	device := ""
	if snapshot.Mac != nil {
		if err := snapshot.Mac.Prepare(s.cfg.Hostname, port); err != nil {
			return err
		}
		device = snapshot.Mac.Service
	}
	s.proxyState = snapshot
	if err := s.system.enable(system.ProxySettings{Device: device, Hostname: s.cfg.Hostname, Port: port}); err != nil {
		return fmt.Errorf("设置代理失败: %w", err)
	}
	return nil
}

func (s *Server) CheckNetwork() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proxyState != nil && s.proxyState.Mac != nil {
		return s.system.checkNetwork(s.proxyState.Mac)
	}
	return nil
}

func (s *Server) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stop()
}

func (s *Server) stop() error {
	var err error
	if s.proxyState != nil {
		if restoreErr := s.system.restore(s.proxyState); restoreErr != nil {
			err = fmt.Errorf("恢复系统代理失败: %w", restoreErr)
		} else {
			s.proxyState = nil
		}
	}
	if s.proxy != nil {
		if closeErr := s.proxy.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("关闭代理服务失败: %w", closeErr))
		}
		s.proxy = nil
	}
	if s.listener != nil {
		if closeErr := s.listener.Close(); closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
		s.listener = nil
	}
	return err
}

func isOwnProxySnapshot(snapshot *system.ProxySnapshot, hostname, port string) bool {
	if snapshot == nil || !snapshot.Enabled || !snapshot.HasServer {
		return false
	}
	configured := strings.ToLower(net.JoinHostPort(strings.Trim(hostname, "[]"), port))
	legacy := strings.ToLower(hostname + ":" + port)
	for _, entry := range strings.Split(strings.ToLower(snapshot.Server), ";") {
		if _, value, ok := strings.Cut(entry, "="); ok {
			entry = value
		}
		switch strings.TrimSpace(entry) {
		case configured, legacy, "localhost:" + port, "127.0.0.1:" + port:
		default:
			return false
		}
	}
	return true
}
