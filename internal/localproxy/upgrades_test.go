package localproxy

import (
	"bufio"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestWebSocketPassThrough(t *testing.T) {
	for _, secure := range []bool{false, true} {
		name := "plain HTTP"
		if secure {
			name = "inside TLS CONNECT"
		}
		t.Run(name, func(t *testing.T) {
			closed := make(chan struct{})
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Upgrade") != "websocket" || r.Header.Get("Sec-WebSocket-Protocol") != "mini-program" {
					t.Errorf("upgrade headers = %v", r.Header)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				conn, rw, err := http.NewResponseController(w).Hijack()
				if err != nil {
					t.Error(err)
					return
				}
				defer close(closed)
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(testTimeout))
				_, _ = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Protocol: mini-program\r\nSec-WebSocket-Accept: %s\r\n\r\n", websocketAccept(r.Header.Get("Sec-WebSocket-Key")))
				_, _ = rw.Write(websocketFrame("ready", false))
				if err := rw.Flush(); err != nil {
					t.Error(err)
					return
				}
				message, err := readWebsocketFrame(rw, true)
				if err != nil || message != "client frame" {
					t.Errorf("client frame = %q, %v", message, err)
					return
				}
				if _, err := conn.Write(websocketFrame("echo: "+message, false)); err != nil {
					t.Error(err)
					return
				}
				_, _ = io.Copy(io.Discard, conn)
			})
			origin := httptest.NewUnstartedServer(handler)
			if secure {
				origin.StartTLS()
			} else {
				origin.Start()
			}
			t.Cleanup(origin.Close)
			p, proxy, roots := startProxy(t, Config{Observer: func(Observation) func(Body) {
				t.Error("websocket frames entered HTTP observation")
				return nil
			}}, origin)
			target, err := url.Parse(origin.URL)
			if err != nil {
				t.Fatal(err)
			}
			var conn net.Conn
			requestTarget := origin.URL + "/socket"
			if secure {
				conn = tls.Client(connectTo(t, proxy, target.Host), &tls.Config{RootCAs: roots, ServerName: target.Hostname()})
				requestTarget = "/socket"
			} else {
				conn = dialProxy(t, proxy)
			}
			const key = "dGhlIHNhbXBsZSBub25jZQ=="
			request := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Protocol: mini-program\r\n\r\n", requestTarget, target.Host, key)
			// Put the initial frame in the same write to exercise buffered hijacks.
			if _, err := conn.Write(append([]byte(request), websocketFrame("client frame", true)...)); err != nil {
				t.Fatal(err)
			}
			reader := bufio.NewReader(conn)
			res, err := http.ReadResponse(reader, nil)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != http.StatusSwitchingProtocols || res.Header.Get("Sec-WebSocket-Accept") != websocketAccept(key) || res.Header.Get("Sec-WebSocket-Protocol") != "mini-program" {
				t.Fatalf("upgrade response = %s, %v", res.Status, res.Header)
			}
			for _, want := range []string{"ready", "echo: client frame"} {
				if got, err := readWebsocketFrame(reader, false); err != nil || got != want {
					t.Fatalf("server frame = %q, %v, want %q", got, err, want)
				}
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
			receive(t, closed)
			if _, err := reader.ReadByte(); err == nil {
				t.Fatal("websocket still open after proxy closed")
			}
		})
	}
}

func websocketAccept(key string) string {
	hash := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(hash[:])
}

func websocketFrame(message string, masked bool) []byte {
	frame := []byte{0x81, byte(len(message))}
	data := []byte(message)
	if masked {
		mask := []byte{1, 2, 3, 4}
		frame[1] |= 0x80
		frame = append(frame, mask...)
		for i := range data {
			data[i] ^= mask[i%len(mask)]
		}
	}
	return append(frame, data...)
}

func readWebsocketFrame(reader io.Reader, masked bool) (string, error) {
	var header [2]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return "", err
	}
	length := header[1] & 0x7f
	if header[0] != 0x81 || (header[1]&0x80 != 0) != masked || length > 125 {
		return "", fmt.Errorf("unexpected frame header %x", header)
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(reader, mask[:]); err != nil {
			return "", err
		}
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(reader, data); err != nil {
		return "", err
	}
	for i := range data {
		data[i] ^= mask[i%len(mask)]
	}
	return string(data), nil
}

func TestUpstreamProxyHTTPAndHTTPSCONNECT(t *testing.T) {
	const auth = "Basic dGVzdDpzZWNyZXQ="
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Authorization") != "" {
			t.Error("upstream credentials leaked to origin")
		}
		_, _ = io.WriteString(w, "from TLS origin")
	}))
	defer origin.Close()
	target := strings.TrimPrefix(origin.URL, "https://")
	types := make(chan string, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Authorization") != auth {
			t.Error("missing upstream credentials")
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		if r.Method != http.MethodConnect {
			types <- r.URL.String()
			_, _ = io.WriteString(w, "from upstream HTTP proxy")
			return
		}
		types <- r.Host
		if r.Host != target {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		originConn, err := net.DialTimeout("tcp", target, testTimeout)
		if err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer originConn.Close()
		conn, rw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		if _, err := rw.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			t.Error(err)
			return
		}
		if err := rw.Flush(); err != nil {
			t.Error(err)
			return
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = io.Copy(originConn, rw)
			_ = originConn.Close()
		}()
		_, _ = io.Copy(conn, originConn)
		_ = conn.Close()
		<-done
	}))
	t.Cleanup(upstream.Close)
	upstreamURL := strings.Replace(upstream.URL, "http://", "http://test:secret@", 1)
	_, proxy, roots := startProxy(t, Config{UpstreamProxy: upstreamURL}, origin)
	client := proxyClient(t, proxy, roots)
	const httpURL = "http://media.example.com/path?auth=some%2Bvalue"
	response, err := client.Get(httpURL)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(readBody(t, response)); got != "from upstream HTTP proxy" || receive(t, types) != httpURL {
		t.Fatalf("HTTP upstream result = %q", got)
	}
	response, err = client.Get(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(readBody(t, response)); got != "from TLS origin" || receive(t, types) != target {
		t.Fatalf("HTTPS upstream result = %q", got)
	}
}
