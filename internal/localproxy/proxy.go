package localproxy

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Hostname        string
	RootCertificate []byte
	RootKey         []byte
	UpstreamProxy   string
	Observer        Observer
}

var httpErrorLog = log.New(io.Discard, "", 0)

// Proxy owns the HTTP listener, CONNECT sessions, upgraded connections and transport.
type Proxy struct {
	server    *http.Server
	forward   *httputil.ReverseProxy
	transport *http.Transport
	leaves    *LeafCertificates
	observer  Observer
	hostname  string
	rootPEM   []byte
	lifetime  context.Context
	cancel    context.CancelFunc

	mu          sync.Mutex
	connections map[*trackedConn]struct{}
	closed      bool
	closeOnce   sync.Once
	closeErr    error
}

func New(cfg Config) (*Proxy, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// Keep encodings as negotiated by the client. The transport uses HTTP/1.1 for websockets.
	transport.DisableCompression = true
	transport.Proxy = nil
	if cfg.UpstreamProxy != "" {
		upstream, err := url.Parse(cfg.UpstreamProxy)
		if err != nil || upstream.Hostname() == "" {
			return nil, fmt.Errorf("invalid upstream proxy URL")
		}
		switch upstream.Scheme {
		case "http", "https", "socks5", "socks5h":
			transport.Proxy = http.ProxyURL(upstream)
		default:
			return nil, fmt.Errorf("unsupported upstream proxy scheme %q", upstream.Scheme)
		}
	}
	leaves, err := NewLeafCertificates(cfg.RootCertificate, cfg.RootKey)
	if err != nil {
		return nil, err
	}
	lifetime, cancel := context.WithCancel(context.Background())
	p := &Proxy{
		transport: transport, leaves: leaves, observer: cfg.Observer,
		hostname: cfg.Hostname, rootPEM: append([]byte(nil), cfg.RootCertificate...),
		lifetime: lifetime, cancel: cancel, connections: make(map[*trackedConn]struct{}),
	}
	dial := transport.DialContext
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(p.lifetime, cancel)
		defer stop()
		conn, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return p.track(conn)
	}
	p.forward = &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			// Signed media URLs and client-provided end-to-end headers must survive forwarding.
			r.Out.URL.RawQuery = r.In.URL.RawQuery
			for _, name := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto"} {
				if values := r.In.Header.Values(name); len(values) > 0 && !connectionNamesHeader(r.In.Header, name) {
					r.Out.Header[name] = append([]string(nil), values...)
				}
			}
		},
		ModifyResponse: p.observe,
		FlushInterval:  -1,
		ErrorLog:       httpErrorLog,
	}
	p.server = p.newHTTPServer(http.HandlerFunc(p.serveHTTP))
	return p, nil
}

func connectionNamesHeader(header http.Header, name string) bool {
	for _, value := range header.Values("Connection") {
		for _, token := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(token), name) {
				return true
			}
		}
	}
	return false
}

func (p *Proxy) newHTTPServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler: handler, ReadHeaderTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context { return p.lifetime },
		ErrorLog:    httpErrorLog,
	}
}

// Serve takes ownership of listener and blocks until it stops serving.
func (p *Proxy) Serve(listener net.Listener) error {
	err := p.server.Serve(trackedListener{Listener: listener, proxy: p})
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return http.ErrServerClosed
	}
	return err
}

func (p *Proxy) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.connect(w, r)
		return
	}
	if r.URL.IsAbs() && r.URL.Hostname() != "" {
		destination := *r.URL
		switch destination.Scheme {
		case "ws":
			destination.Scheme = "http"
		case "wss":
			destination.Scheme = "https"
		}
		if destination.Scheme == "http" || destination.Scheme == "https" {
			p.serveForward(w, r, destination)
			return
		}
	}
	if !r.URL.IsAbs() && p.serveStatus(w, r) {
		return
	}
	http.Error(w, "Expected an absolute HTTP proxy URL", http.StatusBadRequest)
}

func (p *Proxy) serveStatus(w http.ResponseWriter, r *http.Request) bool {
	host := (&url.URL{Host: r.Host}).Hostname()
	ip := net.ParseIP(host)
	if !strings.EqualFold(host, p.hostname) && !strings.EqualFold(host, "localhost") && (ip == nil || !ip.IsLoopback()) {
		return false
	}
	switch r.URL.Path {
	case "/cert":
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="WxMiniVideoRoot.cer"`)
		_, _ = w.Write(p.rootPEM)
	case "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<html><head><title>wx-mini-video</title></head><body><h1>微信小程序视频代理运行中</h1><p><a href="/cert">下载根证书</a></p></body></html>`)
	default:
		return false
	}
	return true
}

// Close ends active traffic, releases the listener and transport, and discards the leaf cache.
func (p *Proxy) Close() error {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.closed = true
		connections := p.connections
		p.connections = nil
		p.mu.Unlock()

		p.cancel()
		p.leaves.Close()
		for conn := range connections {
			_ = conn.Close()
		}
		p.transport.CloseIdleConnections()
		p.closeErr = p.server.Close()
	})
	return p.closeErr
}

func (p *Proxy) track(conn net.Conn) (*trackedConn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		_ = conn.Close()
		return nil, net.ErrClosed
	}
	tracked := &trackedConn{Conn: conn, proxy: p, done: make(chan struct{})}
	p.connections[tracked] = struct{}{}
	return tracked, nil
}

type trackedListener struct {
	net.Listener
	proxy *Proxy
}

func (l trackedListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return l.proxy.track(conn)
}

type trackedConn struct {
	net.Conn
	proxy *Proxy
	done  chan struct{}
	once  sync.Once
	err   error
}

func (c *trackedConn) Close() error {
	c.once.Do(func() {
		c.err = c.Conn.Close()
		c.proxy.mu.Lock()
		delete(c.proxy.connections, c)
		c.proxy.mu.Unlock()
		close(c.done)
	})
	return c.err
}
