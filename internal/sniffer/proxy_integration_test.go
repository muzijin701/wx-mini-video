package sniffer

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/muzijin701/wx-mini-video/internal/certificate"
	"github.com/muzijin701/wx-mini-video/internal/localproxy"
	"github.com/muzijin701/wx-mini-video/internal/miniprogram"
)

const targetReferer = "https://servicewechat.com/wx123/1/page-frame.html"

func snifferClient(t *testing.T, observer localproxy.Observer) *http.Client {
	t.Helper()
	root, err := certificate.LoadOrCreate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := localproxy.New(localproxy.Config{RootCertificate: root.Cert, RootKey: root.PrivateKey, Observer: observer})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error, 1)
	go func() { stopped <- proxy.Serve(listener) }()
	transport := &http.Transport{
		Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: listener.Addr().String()}), DisableCompression: true,
	}
	t.Cleanup(func() {
		transport.CloseIdleConnections()
		_ = proxy.Close()
		select {
		case err := <-stopped:
			if !errors.Is(err, http.ErrServerClosed) {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("proxy did not stop")
		}
	})
	return &http.Client{Transport: transport, Timeout: 5 * time.Second}
}

func requestAsTarget(t *testing.T, client *http.Client, rawURL, encoding string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Referer", targetReferer)
	if encoding != "" {
		req.Header.Set("Accept-Encoding", encoding)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func waitForCandidate(t *testing.T, candidates <-chan miniprogram.Candidate) miniprogram.Candidate {
	t.Helper()
	select {
	case candidate := <-candidates:
		return candidate
	case <-time.After(5 * time.Second):
		t.Fatal("candidate was not published")
		return miniprogram.Candidate{}
	}
}

func TestLiveFLVCandidateAppearsBeforeAnyBodyBytes(t *testing.T) {
	writeMedia := make(chan struct{})
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/x-flv")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		select {
		case <-writeMedia:
			_, _ = io.WriteString(w, "FLV")
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			return
		}
		<-r.Context().Done()
	}))
	t.Cleanup(origin.Close)
	store := miniprogram.NewStore()
	added := make(chan miniprogram.Candidate, 1)
	store.OnCandidateAdded = func(c miniprogram.Candidate) { added <- c }
	client := snifferClient(t, CreateMiniProgramSniffer(miniprogram.Target{AppID: "wx123"}, store, t.TempDir()))
	res := requestAsTarget(t, client, origin.URL+"/live.flv", "")
	defer res.Body.Close()
	candidate := waitForCandidate(t, added)
	if candidate.URL != origin.URL+"/live.flv" || !candidate.Live || candidate.Attribution != miniprogram.AttributionConfirmed {
		t.Fatalf("live candidate = %+v", candidate)
	}
	close(writeMedia)
	header := make([]byte, 3)
	if _, err := io.ReadFull(res.Body, header); err != nil || string(header) != "FLV" {
		t.Fatalf("live response bytes = %q, %v", header, err)
	}
}

func TestCompressedJSONObservationPreservesEncodedResponse(t *testing.T) {
	const mediaURL = "https://media.example.com/video.mp4"
	var encoded bytes.Buffer
	compressor := gzip.NewWriter(&encoded)
	if _, err := io.WriteString(compressor, `{"videoUrl":"`+mediaURL+`"}`); err != nil {
		t.Fatal(err)
	}
	if err := compressor.Close(); err != nil {
		t.Fatal(err)
	}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") != "gzip" {
			t.Error("forwarding altered Accept-Encoding")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(encoded.Bytes())
	}))
	t.Cleanup(origin.Close)
	store := miniprogram.NewStore()
	added := make(chan miniprogram.Candidate, 1)
	store.OnCandidateAdded = func(c miniprogram.Candidate) { added <- c }
	client := snifferClient(t, CreateMiniProgramSniffer(miniprogram.Target{AppID: "wx123"}, store, t.TempDir()))
	res := requestAsTarget(t, client, origin.URL+"/feed", "gzip")
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.Header.Get("Content-Encoding") != "gzip" || !bytes.Equal(body, encoded.Bytes()) {
		t.Fatalf("wire response = %d bytes, encoding=%s, err=%v", len(body), res.Header.Get("Content-Encoding"), err)
	}
	if candidate := waitForCandidate(t, added); candidate.URL != mediaURL || candidate.Source != "json" {
		t.Fatalf("JSON candidate = %+v", candidate)
	}
}

func TestPlaylistFallbackRunsAfterForwardingOriginalResponse(t *testing.T) {
	const playlist = "#EXTM3U\n#EXTINF:2,\nsegment.ts\n#EXT-X-ENDLIST\n"
	var requests atomic.Int32
	release := make(chan struct{})
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		if requests.Add(1) == 1 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Header.Get("Referer") != targetReferer {
			t.Error("playlist retry dropped Referer")
		}
		select {
		case <-release:
			_, _ = io.WriteString(w, playlist)
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(origin.Close)
	store := miniprogram.NewStore()
	added := make(chan miniprogram.Candidate, 1)
	store.OnCandidateAdded = func(c miniprogram.Candidate) { added <- c }
	client := snifferClient(t, CreateMiniProgramSniffer(miniprogram.Target{AppID: "wx123"}, store, t.TempDir()))
	res := requestAsTarget(t, client, origin.URL+"/media.m3u8", "")
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("original playlist response = %d", res.StatusCode)
	}
	close(release)
	candidate := waitForCandidate(t, added)
	cached, err := os.ReadFile(candidate.CachedPath)
	if err != nil || string(cached) != playlist || requests.Load() != 2 {
		t.Fatalf("cached playlist = %q, %v, requests=%d", cached, err, requests.Load())
	}
}
