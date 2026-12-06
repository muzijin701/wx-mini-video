package localproxy

import (
	"bufio"
	"crypto/tls"
	"net"
	"net/http"
	"time"
)

func (p *Proxy) connect(w http.ResponseWriter, r *http.Request) {
	host, port := r.URL.Hostname(), r.URL.Port()
	if host == "" {
		http.Error(w, "Missing CONNECT destination", http.StatusBadRequest)
		return
	}
	if port == "" {
		port = "443"
	}
	raw, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	conn := raw.(*trackedConn)
	defer conn.Close()
	if _, err := rw.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	if err := rw.Flush(); err != nil {
		return
	}

	// Preserve any bytes that arrived with CONNECT. A cleartext HTTP tunnel uses
	// the same forwarding path as TLS after decryption.
	_ = conn.SetReadDeadline(time.Now().Add(p.server.ReadHeaderTimeout))
	prefix, err := rw.Reader.Peek(1)
	if err != nil {
		return
	}
	_ = conn.SetReadDeadline(time.Time{})
	var client net.Conn = &bufferedConn{Conn: conn, reader: rw.Reader}
	scheme := "http"
	if prefix[0] == 0x16 { // TLS handshake record
		scheme = "https"
		client = tls.Server(client, &tls.Config{
			GetCertificate: p.leaves.GetCertificate(host),
			NextProtos:     []string{"h2", "http/1.1"},
		})
	}
	authority := net.JoinHostPort(host, port)
	server := p.newHTTPServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destination := *r.URL
		destination.Scheme, destination.Host = scheme, authority
		p.serveForward(w, r, destination)
	}))
	_ = server.Serve(&tunnelListener{raw: conn, client: client})
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(b []byte) (int, error) { return c.reader.Read(b) }

// ReverseProxy copies upgraded traffic from the hijacked connection. Keep the
// reader so frames already read alongside the upgrade request are also forwarded.
type upgradeWriter struct{ http.ResponseWriter }

func (w upgradeWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	return &bufferedConn{Conn: conn, reader: rw.Reader}, rw, nil
}

func (w upgradeWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// The inner server uses the existing socket. Its listener exits when that socket
// closes, including when a websocket hijacks it or the proxy shuts down.
type tunnelListener struct {
	raw    *trackedConn
	client net.Conn
}

func (l *tunnelListener) Accept() (net.Conn, error) {
	if l.client != nil {
		conn := l.client
		l.client = nil
		return conn, nil
	}
	<-l.raw.done
	return nil, net.ErrClosed
}

func (l *tunnelListener) Close() error   { return l.raw.Close() }
func (l *tunnelListener) Addr() net.Addr { return l.raw.LocalAddr() }
