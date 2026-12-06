package controller

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/muzijin701/wx-mini-video/internal/certificate"
	"github.com/muzijin701/wx-mini-video/internal/system"
)

func TestIsOwnProxySnapshot(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "plain", raw: "127.0.0.1:2023", want: true},
		{name: "per scheme", raw: "http=127.0.0.1:2023;https=127.0.0.1:2023", want: true},
		{name: "other proxy", raw: "proxy.example.com:8080", want: false},
		{name: "longer port", raw: "http=127.0.0.1:20230", want: false},
		{name: "address suffix", raw: "https=localhost:2023.example.com:8080", want: false},
		{name: "mixed proxies", raw: "http=proxy.example.com:8080;https=127.0.0.1:2023", want: false},
		{name: "spaces", raw: "http=127.0.0.1:2023; https=localhost:2023", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isOwnProxySnapshot(&system.ProxySnapshot{
				Enabled:   true,
				HasServer: true,
				Server:    tc.raw,
			}, "127.0.0.1", "2023")
			if got != tc.want {
				t.Fatalf("isOwnProxySnapshot(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestStartRollsBackPartiallyEnabledProxy(t *testing.T) {
	c := NewServer(Config{Hostname: "127.0.0.1", SetSystemProxy: true, SkipInstallRootCert: true}, testRootCertificate(t), nil)
	snapshot := &system.ProxySnapshot{Enabled: true, HasServer: true, Server: "proxy.example.com:8080"}
	c.system.capture = func() (*system.ProxySnapshot, error) { return snapshot, nil }
	enableErr := errors.New("proxy address write failed")
	c.system.enable = func(system.ProxySettings) error { return enableErr }
	restored := 0
	rollbackErr := errors.New("proxy restore failed")
	c.system.restore = func(got *system.ProxySnapshot) error {
		if got != snapshot {
			t.Fatalf("restored snapshot = %#v, want %#v", got, snapshot)
		}
		restored++
		if restored == 1 {
			return rollbackErr
		}
		return nil
	}
	if err := c.Start(); !errors.Is(err, enableErr) || !errors.Is(err, rollbackErr) {
		t.Fatalf("Start() = %v, want setup and rollback errors", err)
	}
	if restored != 1 || c.proxy != nil || c.proxyState != snapshot {
		t.Fatalf("failed rollback lost cleanup state: restores=%d, proxy=%v, snapshot=%v", restored, c.proxy, c.proxyState)
	}
	if err := c.Stop(); err != nil || restored != 2 || c.proxyState != nil {
		t.Fatalf("retry cleanup = %v, restores=%d, snapshot=%v", err, restored, c.proxyState)
	}
	if err := c.Stop(); err != nil || restored != 2 {
		t.Fatalf("Stop after cleanup = %v, restores=%d", err, restored)
	}
}

func TestStartLeavesSystemProxyAloneWithoutSnapshot(t *testing.T) {
	c := NewServer(Config{Hostname: "127.0.0.1", SetSystemProxy: true, SkipInstallRootCert: true}, testRootCertificate(t), nil)
	c.system.capture = func() (*system.ProxySnapshot, error) { return nil, errors.New("snapshot unavailable") }
	c.system.enable = func(system.ProxySettings) error {
		t.Fatal("must not change system proxy without a captured snapshot")
		return nil
	}
	c.system.restore = func(*system.ProxySnapshot) error {
		t.Fatal("must not change system proxy without a captured snapshot")
		return nil
	}
	if err := c.Start(); err == nil {
		t.Fatal("Start succeeded without a proxy snapshot")
	}
	if c.proxy != nil {
		t.Fatal("failed start left proxy open")
	}
	if err := c.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestSystemProxyLifecycle(t *testing.T) {
	for _, mode := range []string{"existing proxy", "own stale proxy", "macOS"} {
		t.Run(mode, func(t *testing.T) {
			cert := testRootCertificate(t)
			server := NewServer(Config{Hostname: "127.0.0.1", SetSystemProxy: true, SkipInstallRootCert: true}, cert, nil)
			defer server.Stop()
			var capture, enable, restore, check int
			snapshot := &system.ProxySnapshot{Enabled: true, HasServer: true, Server: "other.example:1234"}
			server.system.capture = func() (*system.ProxySnapshot, error) {
				capture++
				port := strconv.Itoa(server.listener.Addr().(*net.TCPAddr).Port)
				switch mode {
				case "own stale proxy":
					snapshot.Server = "http=localhost:" + port + "; https=127.0.0.1:" + port
				case "macOS":
					snapshot = &system.ProxySnapshot{Mac: &system.MacProxySnapshot{
						Service: "Wi-Fi", Interface: "en0",
						HTTPS: system.MacWebProxy{Enabled: true, Server: "127.0.0.1", Port: port},
					}}
				}
				return snapshot, nil
			}
			server.system.enable = func(settings system.ProxySettings) error {
				enable++
				if capture != 1 || settings.Hostname != "127.0.0.1" || settings.Port != strconv.Itoa(server.listener.Addr().(*net.TCPAddr).Port) {
					t.Fatalf("system proxy enabled with %+v, captures=%d", settings, capture)
				}
				if mode == "macOS" && (settings.Device != "Wi-Fi" || snapshot.Mac.HTTPS.Enabled) {
					t.Fatal("macOS snapshot was not prepared before enabling")
				}
				return nil
			}
			server.system.restore = func(got *system.ProxySnapshot) error {
				restore++
				if mode == "own stale proxy" {
					if got.Enabled || got.HasServer {
						t.Fatalf("restored stale proxy: %+v", got)
					}
				} else if got != snapshot {
					t.Fatalf("restored wrong snapshot: %+v", got)
				}
				return nil
			}
			changed := errors.New("network changed")
			server.system.checkNetwork = func(got *system.MacProxySnapshot) error {
				check++
				if got != snapshot.Mac {
					t.Fatal("checked wrong macOS service")
				}
				return changed
			}
			if err := server.Start(); err != nil {
				t.Fatal(err)
			}
			if err := server.CheckNetwork(); (mode == "macOS" && !errors.Is(err, changed)) || (mode != "macOS" && err != nil) {
				t.Fatalf("CheckNetwork = %v", err)
			}
			client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}
			res, err := client.Get("http://" + server.listener.Addr().String() + "/cert")
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if err != nil || !bytes.Equal(body, cert.Cert) || res.Header.Get("Content-Type") != "application/x-x509-ca-cert" {
				t.Fatalf("public certificate download = %d bytes, %v", len(body), err)
			}
			for range 2 {
				if err := server.Stop(); err != nil {
					t.Fatal(err)
				}
			}
			if err := server.CheckNetwork(); err != nil || capture != 1 || enable != 1 || restore != 1 || (check == 1) != (mode == "macOS") {
				t.Fatalf("calls = capture:%d enable:%d restore:%d check:%d after Stop: %v", capture, enable, restore, check, err)
			}
		})
	}
}

func TestMacOSConflictingProxyPreventsStartup(t *testing.T) {
	server := NewServer(Config{Hostname: "127.0.0.1", SetSystemProxy: true, SkipInstallRootCert: true}, testRootCertificate(t), nil)
	server.system.capture = func() (*system.ProxySnapshot, error) {
		return &system.ProxySnapshot{Mac: &system.MacProxySnapshot{
			Service: "Wi-Fi", HTTP: system.MacWebProxy{Enabled: true, Server: "other.example", Port: "8080"},
		}}, nil
	}
	server.system.enable = func(system.ProxySettings) error {
		t.Fatal("macOS proxy changed after Prepare rejected the snapshot")
		return nil
	}
	server.system.restore = func(*system.ProxySnapshot) error {
		t.Fatal("macOS proxy restored despite no changes")
		return nil
	}
	if err := server.Start(); err == nil || server.proxy != nil || server.listener != nil {
		t.Fatalf("startup error=%v proxy=%v listener=%v", err, server.proxy, server.listener)
	}
}

func testRootCertificate(t *testing.T) *certificate.CertFileAndKeyFile {
	t.Helper()
	cert, err := certificate.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return cert
}
