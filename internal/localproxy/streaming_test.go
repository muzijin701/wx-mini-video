package localproxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestMediaStreamsAsSoonAsHeadersArrive(t *testing.T) {
	const chunk = "first bytes"
	for _, tc := range []struct {
		name, contentType string
		declared, length  int
	}{
		{"live FLV", "video/x-flv", -1, 1024},
		{"large video", "video/mp4", 6 << 20, 6 << 20},
		{"chunked audio", "audio/mpeg", -1, 6 << 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sendChunk, sendRest := make(chan struct{}), make(chan struct{})
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				if tc.declared >= 0 {
					w.Header().Set("Content-Length", strconv.Itoa(tc.declared))
				}
				w.WriteHeader(http.StatusOK)
				w.(http.Flusher).Flush()
				select {
				case <-sendChunk:
				case <-r.Context().Done():
					return
				}
				_, _ = io.WriteString(w, chunk)
				w.(http.Flusher).Flush()
				select {
				case <-sendRest:
				case <-r.Context().Done():
					return
				}
				writeRepeated(w, tc.length-len(chunk))
			}))
			t.Cleanup(origin.Close)
			observed := make(chan Observation, 2)
			_, proxy, roots := startProxy(t, Config{Observer: func(obs Observation) func(Body) {
				observed <- obs
				return nil
			}}, nil)
			res, err := proxyClient(t, proxy, roots).Get(origin.URL + "/stream")
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			obs := receive(t, observed)
			if obs.Response.Header.Get("Content-Type") != tc.contentType || obs.Response.ContentLength != int64(tc.declared) {
				t.Fatalf("observation response = %+v", obs.Response)
			}
			close(sendChunk)
			first := make([]byte, len(chunk))
			if _, err := io.ReadFull(res.Body, first); err != nil || string(first) != chunk {
				t.Fatalf("first chunk = %q, %v", first, err)
			}
			close(sendRest)
			if n, err := io.Copy(io.Discard, res.Body); err != nil || n != int64(tc.length-len(chunk)) {
				t.Fatalf("stream tail = %d bytes, %v", n, err)
			}
			if len(observed) != 0 {
				t.Fatal("header observer was notified twice")
			}
		})
	}
}

func writeRepeated(w io.Writer, count int) {
	block := bytes.Repeat([]byte("x"), 32<<10)
	for count > 0 {
		n, err := w.Write(block[:min(count, len(block))])
		if err != nil {
			return
		}
		count -= n
	}
}

func TestBodyCaptureLimitAndForwarding(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, payload string
		length                     int
		chunked                    bool
		wantCaptured               int
	}{
		{"HTML", "text/html", "<video></video>", 0, false, 0},
		{"JSON", "application/json", `{"name":"media"}`, 0, false, 0},
		{"playlist", "application/vnd.apple.mpegurl", "#EXTM3U\n#EXT-X-ENDLIST\n", 0, true, 0},
		{"exact limit", "text/html", "", MaxCaptureBytes, true, MaxCaptureBytes},
		{"declared oversized", "application/json", "", MaxCaptureBytes + 65536, false, 0},
		{"chunked oversized", "text/html", "", MaxCaptureBytes + 65536, true, MaxCaptureBytes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			length, wantCaptured := tc.length, tc.wantCaptured
			if tc.payload != "" {
				length, wantCaptured = len(tc.payload), len(tc.payload)
			}
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				if tc.chunked {
					w.(http.Flusher).Flush()
				} else {
					w.Header().Set("Content-Length", strconv.Itoa(length))
				}
				if tc.payload != "" {
					_, _ = io.WriteString(w, tc.payload)
				} else {
					writeRepeated(w, length)
				}
			}))
			t.Cleanup(origin.Close)
			bodies := make(chan Body, 2)
			_, proxy, roots := startProxy(t, Config{Observer: func(obs Observation) func(Body) {
				if got := obs.Response.Header.Get("Content-Type"); got != tc.contentType {
					t.Errorf("Content-Type = %s", got)
				}
				return func(body Body) { bodies <- body }
			}}, nil)
			res, err := proxyClient(t, proxy, roots).Get(origin.URL)
			if err != nil {
				t.Fatal(err)
			}
			wire := readBody(t, res)
			if len(wire) != length || (tc.payload != "" && string(wire) != tc.payload) {
				t.Fatalf("forwarded body length = %d, want %d", len(wire), length)
			}
			captured := receive(t, bodies)
			if captured.Err != nil || captured.Truncated != (length > MaxCaptureBytes) || len(captured.Data) != wantCaptured || !bytes.Equal(captured.Data, wire[:wantCaptured]) {
				t.Fatalf("capture = %d bytes, truncated=%t, err=%v", len(captured.Data), captured.Truncated, captured.Err)
			}
			if len(bodies) != 0 {
				t.Fatal("expected a single body callback")
			}
		})
	}
}

func TestCaptureForwardsBeforeBodyCallbackAndReportsOverflowBeforeEOF(t *testing.T) {
	const start = "chunk"
	writeOverflow, writeTail := make(chan struct{}), make(chan struct{})
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, start)
		w.(http.Flusher).Flush()
		select {
		case <-writeOverflow:
		case <-r.Context().Done():
			return
		}
		writeRepeated(w, MaxCaptureBytes)
		w.(http.Flusher).Flush()
		select {
		case <-writeTail:
		case <-r.Context().Done():
			return
		}
		_, _ = fmt.Fprint(w, "tail")
	}))
	t.Cleanup(origin.Close)
	bodies := make(chan Body, 1)
	_, proxy, roots := startProxy(t, Config{Observer: func(Observation) func(Body) {
		return func(body Body) { bodies <- body }
	}}, nil)
	res, err := proxyClient(t, proxy, roots).Get(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	first := make([]byte, len(start))
	if _, err := io.ReadFull(res.Body, first); err != nil || string(first) != start || len(bodies) != 0 {
		t.Fatalf("first captured chunk = %q, %v, callbacks=%d", first, err, len(bodies))
	}
	close(writeOverflow)
	if n, err := io.CopyN(io.Discard, res.Body, MaxCaptureBytes); err != nil || n != MaxCaptureBytes {
		t.Fatalf("overflow bytes = %d, %v", n, err)
	}
	if capture := receive(t, bodies); !capture.Truncated || len(capture.Data) != MaxCaptureBytes {
		t.Fatalf("overflow capture = %d bytes, truncated=%t", len(capture.Data), capture.Truncated)
	}
	close(writeTail)
	if tail := readBody(t, res); string(tail) != "tail" {
		t.Fatalf("stream tail = %q", tail)
	}
}
