package localproxy

import (
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

const testTimeout = 10 * time.Second

func testRoot(t *testing.T) (certPEM, keyPEM []byte, roots *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		IsCA:         true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
		NotBefore: now.Add(-48 * time.Hour), NotAfter: now.Add(365 * 24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	roots = x509.NewCertPool()
	roots.AppendCertsFromPEM(certPEM)
	return certPEM, keyPEM, roots
}

func startProxy(t *testing.T, cfg Config, origin *httptest.Server) (*Proxy, *url.URL, *x509.CertPool) {
	t.Helper()
	var roots *x509.CertPool
	cfg.RootCertificate, cfg.RootKey, roots = testRoot(t)
	p, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if origin != nil && origin.Certificate() != nil {
		pool := x509.NewCertPool()
		pool.AddCert(origin.Certificate())
		p.transport.TLSClientConfig = &tls.Config{RootCAs: pool}
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error, 1)
	go func() { stopped <- p.Serve(listener) }()
	t.Cleanup(func() {
		if err := p.Close(); err != nil {
			t.Error(err)
		}
		if err := receive(t, stopped); !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("Serve returned %v", err)
		}
	})
	return p, &url.URL{Scheme: "http", Host: listener.Addr().String()}, roots
}

func proxyClient(t *testing.T, proxy *url.URL, roots *x509.CertPool) *http.Client {
	t.Helper()
	transport := &http.Transport{
		Proxy: http.ProxyURL(proxy), TLSClientConfig: &tls.Config{RootCAs: roots}, DisableCompression: true,
	}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport, Timeout: testTimeout}
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(testTimeout):
		t.Fatal("timed out waiting for network event")
		var zero T
		return zero
	}
}

func readBody(t *testing.T, response *http.Response) []byte {
	t.Helper()
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestHTTPForwardingAndDetachedObservation(t *testing.T) {
	const requestPath = "/media%2Fid?sig=signed;query&token=%2B"
	const payload = "response bytes"
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "payload" || r.Method != http.MethodPost || r.RequestURI != requestPath {
			t.Errorf("origin request %s %s, body %q, err %v", r.Method, r.RequestURI, body, err)
		}
		if r.Header.Get("Authorization") != "origin token" || r.Header.Get("Accept-Encoding") != "gzip, br" || r.UserAgent() != "" {
			t.Errorf("origin request headers %v", r.Header)
		}
		if r.Header.Get("X-Forwarded-For") != "client-supplied" || r.Header.Get("X-Forwarded-Proto") != "" || r.Header.Get("Proxy-Authorization") != "" {
			t.Errorf("origin forwarding headers %v", r.Header)
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Content-Disposition", `attachment; filename="test.mp4"`)
		w.Header().Set("Content-Range", "bytes 0-13/200")
		w.Header().Set("Trailer", "X-Origin-Checksum")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, payload)
		w.Header().Set("X-Origin-Checksum", "origin-checksum")
	}))
	defer origin.Close()

	observed := make(chan Observation, 1)
	_, addr, roots := startProxy(t, Config{Observer: func(obs Observation) func(Body) {
		if obs.Request.Header.Get("Authorization") != "origin token" || obs.Response.Header.Get("Content-Type") != "video/mp4" {
			t.Errorf("unexpected observation headers: %+v", obs)
		}
		obs.Request.Header.Set("Authorization", "ignored")
		obs.Response.Header.Set("Content-Type", "ignored")
		observed <- obs
		return nil
	}}, nil)
	req, err := http.NewRequest(http.MethodPost, origin.URL+requestPath, strings.NewReader("payload"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header = http.Header{
		"Authorization": {"origin token"}, "Accept-Encoding": {"gzip, br"}, "User-Agent": {""},
		"X-Forwarded-For": {"client-supplied"}, "X-Forwarded-Proto": {"remove-me"},
		"Connection": {"X-Forwarded-Proto"}, "Proxy-Authorization": {"proxy secret"},
	}
	res, err := proxyClient(t, addr, roots).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, res); string(body) != payload || res.StatusCode != http.StatusPartialContent || res.Header.Get("Content-Type") != "video/mp4" || res.Trailer.Get("X-Origin-Checksum") != "origin-checksum" {
		t.Fatalf("response = %d %q, headers %v, trailers %v", res.StatusCode, body, res.Header, res.Trailer)
	}
	obs := receive(t, observed)
	if obs.Request.URL != origin.URL+requestPath || obs.Request.Method != http.MethodPost || obs.Response.StatusCode != http.StatusPartialContent || obs.Response.Header.Get("Content-Range") != "bytes 0-13/200" || obs.Response.Header.Get("Content-Disposition") != `attachment; filename="test.mp4"` {
		t.Fatalf("observation = %+v", obs)
	}
}

func TestMissingOriginHeadersStayAbsent(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Date"] = nil
		w.Header()["Content-Type"] = nil
		_, _ = io.WriteString(w, "body without a media type")
	}))
	t.Cleanup(origin.Close)
	_, proxy, roots := startProxy(t, Config{}, nil)
	res, err := proxyClient(t, proxy, roots).Get(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, res); res.Header.Get("Content-Type") != "" || res.Header.Get("Date") != "" || string(body) != "body without a media type" {
		t.Fatalf("forwarded headers %v, body %q", res.Header, body)
	}
}

func dialProxy(t *testing.T, addr *url.URL) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr.Host, testTimeout)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetDeadline(time.Now().Add(testTimeout))
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func connectTo(t *testing.T, proxy *url.URL, target string) net.Conn {
	t.Helper()
	conn := dialProxy(t, proxy)
	if _, err := fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("CONNECT response = %s", response.Status)
	}
	if reader.Buffered() != 0 {
		t.Fatal("unexpected bytes before TLS handshake")
	}
	return conn
}

func TestCONNECTMITMAndLeafCertificates(t *testing.T) {
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.URL.RequestURI())
	}))
	defer origin.Close()
	originURL, err := url.Parse(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	p, proxyURL, roots := startProxy(t, Config{}, origin)
	for _, tc := range []struct {
		name, target, serverName, wantName string
	}{
		{"SNI takes precedence", originURL.Host, "media.example.com", "media.example.com"},
		{"no SNI with DNS CONNECT host", "fallback.example.com:443", "", "fallback.example.com"},
		{"no SNI with IPv4 CONNECT host", originURL.Host, "", originURL.Hostname()},
		{"no SNI with IPv6 CONNECT host", "[::1]:443", "", "::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &tls.Config{RootCAs: roots, ServerName: tc.serverName}
			if tc.serverName == "" {
				// Verify manually while leaving ServerName empty in the ClientHello.
				cfg.InsecureSkipVerify = true
				cfg.VerifyConnection = func(cs tls.ConnectionState) error {
					_, err := cs.PeerCertificates[0].Verify(x509.VerifyOptions{Roots: roots, DNSName: tc.wantName})
					return err
				}
			}
			conn := tls.Client(connectTo(t, proxyURL, tc.target), cfg)
			defer conn.Close()
			if err := conn.Handshake(); err != nil {
				t.Fatal(err)
			}
			leaf := conn.ConnectionState().PeerCertificates[0]
			if ip := net.ParseIP(tc.wantName); ip != nil && (len(leaf.IPAddresses) != 1 || !ip.Equal(leaf.IPAddresses[0]) || len(leaf.DNSNames) != 0) {
				t.Fatalf("IP SANs %v, DNS SANs %v", leaf.IPAddresses, leaf.DNSNames)
			}
			if tc.target == originURL.Host {
				if _, err := fmt.Fprintf(conn, "GET /media?sig=token HTTP/1.1\r\nHost: %s\r\n\r\n", tc.target); err != nil {
					t.Fatal(err)
				}
				res, err := http.ReadResponse(bufio.NewReader(conn), nil)
				if err != nil {
					t.Fatal(err)
				}
				if body := readBody(t, res); string(body) != "/media?sig=token" || res.StatusCode != http.StatusOK {
					t.Fatalf("inner response %d %q", res.StatusCode, body)
				}
			}
		})
	}
	first, err := p.leaves.certificate("media.example.com")
	if err != nil {
		t.Fatal(err)
	}
	again, err := p.leaves.certificate("MEDIA.EXAMPLE.COM.")
	if err != nil || first != again {
		t.Fatalf("cache missed normalized host: %v", err)
	}
	if first.Leaf.NotAfter.Sub(first.Leaf.NotBefore) != 91*24*time.Hour || time.Since(first.Leaf.NotBefore.Add(24*time.Hour)) > time.Minute {
		t.Fatalf("leaf validity = %s to %s", first.Leaf.NotBefore, first.Leaf.NotAfter)
	}
	if bytes.Equal(first.Leaf.RawSubjectPublicKeyInfo, p.leaves.root.RawSubjectPublicKeyInfo) {
		t.Fatal("leaf reused CA signing key")
	}
	second, err := p.leaves.certificate("another.example.com")
	if err != nil || first == second || !bytes.Equal(first.Leaf.RawSubjectPublicKeyInfo, second.Leaf.RawSubjectPublicKeyInfo) {
		t.Fatalf("leaf cache/key not scoped as expected: %v", err)
	}
}

func TestCloseEndsMITMAndRejectsNewConnections(t *testing.T) {
	p, addr, roots := startProxy(t, Config{}, nil)
	pending := connectTo(t, addr, "pending.example.com:443")
	active := tls.Client(connectTo(t, addr, "active.example.com:443"), &tls.Config{RootCAs: roots, ServerName: "active.example.com"})
	if err := active.Handshake(); err != nil {
		t.Fatal(err)
	}
	var closers sync.WaitGroup
	for range 8 {
		closers.Add(1)
		go func() {
			defer closers.Done()
			if err := p.Close(); err != nil {
				t.Error(err)
			}
		}()
	}
	closers.Wait()
	for _, conn := range []net.Conn{pending, active} {
		if _, err := conn.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("connection did not close promptly: %v", err)
		}
	}
	if len(p.leaves.cache) != 0 {
		t.Fatal("closed proxy retained leaf cache")
	}
	if _, err := p.leaves.certificate("new.example.com"); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("closed manager issued a certificate: %v", err)
	}
	if conn, err := net.DialTimeout("tcp", addr.Host, testTimeout); err == nil {
		_ = conn.Close()
		t.Fatal("closed listener accepted a new connection")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("Serve after Close = %v", err)
	}
}

func TestHTTP2ForwardingInsideCONNECT(t *testing.T) {
	origin := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Proto)
	}))
	origin.EnableHTTP2 = true
	origin.StartTLS()
	t.Cleanup(origin.Close)
	observed := make(chan Observation, 1)
	_, proxy, roots := startProxy(t, Config{Observer: func(obs Observation) func(Body) {
		observed <- obs
		return nil
	}}, origin)
	client := proxyClient(t, proxy, roots)
	client.Transport.(*http.Transport).ForceAttemptHTTP2 = true
	res, err := client.Get(origin.URL + "/media")
	if err != nil {
		t.Fatal(err)
	}
	if body := readBody(t, res); res.ProtoMajor != 2 || string(body) != "HTTP/2.0" {
		t.Fatalf("HTTP/2 client protocol = %s, origin protocol = %q", res.Proto, body)
	}
	if obs := receive(t, observed); obs.Request.URL != origin.URL+"/media" {
		t.Fatalf("HTTP/2 observation URL = %q", obs.Request.URL)
	}
}
