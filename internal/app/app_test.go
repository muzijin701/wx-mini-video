package app

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/muzijin701/wx-mini-video/internal/config"
	"github.com/muzijin701/wx-mini-video/internal/minidownload"
	"github.com/muzijin701/wx-mini-video/internal/miniprogram"
)

func TestConfiguredFFmpegPathKeepsExplicitConfig(t *testing.T) {
	got := configuredFFmpegPath(`D:\tools\ffmpeg.exe`)
	if got != `D:\tools\ffmpeg.exe` {
		t.Fatalf("configuredFFmpegPath() = %q", got)
	}
}

func TestConfiguredFFmpegPathLeavesEmptyConfigUnmanaged(t *testing.T) {
	got := configuredFFmpegPath("")
	if got != "" {
		t.Fatalf("configuredFFmpegPath() = %q", got)
	}
}

func TestConfiguredFFmpegPathTreatsLegacyDefaultAsUnmanaged(t *testing.T) {
	if got := configuredFFmpegPath("ffmpeg"); got != "" {
		t.Fatalf("configuredFFmpegPath() = %q", got)
	}
}

func TestLocateFFmpegPriority(t *testing.T) {
	root := t.TempDir()
	configured := writeFFmpegFile(t, filepath.Join(root, "configured", "ffmpeg.exe"))
	bundled := writeFFmpegFile(t, filepath.Join(root, "package", "ffmpeg", "ffmpeg.exe"))
	managed := writeFFmpegFile(t, filepath.Join(root, "downloads", "ffmpeg.exe"))
	cases := []struct {
		name       string
		configured string
		bundled    string
		managed    string
		wantPath   string
		wantSource string
	}{
		{"explicit config wins", configured, bundled, managed, configured, ffmpegSourceConfigured},
		{"bundled before managed", "", bundled, managed, bundled, ffmpegSourceBundled},
		{"managed fallback", "", "", managed, managed, ffmpegSourceManaged},
		{"nothing available", "", "", "", "", ""},
		{"broken explicit config hides fallbacks", filepath.Join(root, "missing", "ffmpeg.exe"), bundled, managed, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stubFFmpegLocations(t, tc.bundled, tc.managed)
			r := newTestRuntime(t, config.AppSettings{DownloadDir: filepath.Join(root, "downloads"), FFmpegPath: tc.configured})
			path, source := r.locateFFmpeg()
			if path != tc.wantPath || source != tc.wantSource {
				t.Fatalf("locateFFmpeg() = (%q, %q), want (%q, %q)", path, source, tc.wantPath, tc.wantSource)
			}
		})
	}
}

func TestHasFFmpegSelectsPathForDownloader(t *testing.T) {
	root := t.TempDir()
	bundled := writeFFmpegFile(t, filepath.Join(root, "package", "ffmpeg", "ffmpeg.exe"))
	managed := writeFFmpegFile(t, filepath.Join(root, "downloads", "ffmpeg.exe"))
	for _, tc := range []struct {
		name     string
		bundled  string
		managed  string
		want     string
		wantPath bool
	}{
		{"bundled", bundled, managed, bundled, true},
		{"managed", "", managed, managed, true},
		{"none", "", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubFFmpegLocations(t, tc.bundled, tc.managed)
			r := newTestRuntime(t, config.AppSettings{DownloadDir: filepath.Join(root, "downloads")})
			if got := r.HasFFmpeg(); got != tc.wantPath {
				t.Fatalf("HasFFmpeg() = %v, want %v", got, tc.wantPath)
			}
			if r.Downloader.FFmpegPath != tc.want {
				t.Fatalf("Downloader.FFmpegPath = %q, want %q", r.Downloader.FFmpegPath, tc.want)
			}
		})
	}
}

func TestEnsureFFmpegPrefersBundledWithoutDownloading(t *testing.T) {
	root := t.TempDir()
	bundled := writeFFmpegFile(t, filepath.Join(root, "package", "ffmpeg", "ffmpeg.exe"))
	managed := writeFFmpegFile(t, filepath.Join(root, "downloads", "ffmpeg.exe"))
	stubFFmpegLocations(t, bundled, managed)
	r := newTestRuntime(t, config.AppSettings{DownloadDir: filepath.Join(root, "downloads")})

	var states []minidownload.FFmpegState
	err := r.EnsureFFmpeg(context.Background(), func(state minidownload.FFmpegState) {
		states = append(states, state)
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Downloader.FFmpegPath != bundled {
		t.Fatalf("Downloader.FFmpegPath = %q, want bundled %q", r.Downloader.FFmpegPath, bundled)
	}
	if len(states) != 1 || states[0].State != "found" || states[0].Path != bundled {
		t.Fatalf("progress states = %+v, want single found state", states)
	}
}

func TestEnsureFFmpegRejectsBrokenConfiguredPath(t *testing.T) {
	root := t.TempDir()
	bundled := writeFFmpegFile(t, filepath.Join(root, "package", "ffmpeg", "ffmpeg.exe"))
	stubFFmpegLocations(t, bundled, "")
	r := newTestRuntime(t, config.AppSettings{
		DownloadDir: filepath.Join(root, "downloads"),
		FFmpegPath:  filepath.Join(root, "missing", "ffmpeg.exe"),
	})

	err := r.EnsureFFmpeg(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "download.ffmpeg") {
		t.Fatalf("EnsureFFmpeg() error = %v, want actionable configuration error", err)
	}
	if r.Downloader.FFmpegPath != "" {
		t.Fatalf("Downloader.FFmpegPath = %q, want no fallback after broken explicit config", r.Downloader.FFmpegPath)
	}
}

func TestPreflightChecksDescribeFFmpegSource(t *testing.T) {
	root := t.TempDir()
	bundled := writeFFmpegFile(t, filepath.Join(root, "package", "ffmpeg", "ffmpeg.exe"))
	for _, tc := range []struct {
		name       string
		bundled    string
		configured string
		want       string
	}{
		{"bundled", bundled, "", "ffmpeg 可用（随包）"},
		{"download later", "", "", "随包无 ffmpeg"},
		{"broken config", bundled, filepath.Join(root, "missing", "ffmpeg.exe"), "配置的 download.ffmpeg 不可用"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubFFmpegLocations(t, tc.bundled, "")
			r := newTestRuntime(t, config.AppSettings{
				DownloadDir:   filepath.Join(root, strings.ReplaceAll(tc.name, " ", "-")),
				FFmpegPath:    tc.configured,
				ProxyHostname: "127.0.0.1",
				ProxyPort:     0,
			})
			checks := strings.Join(r.PreflightChecks(), "\n")
			if !strings.Contains(checks, tc.want) {
				t.Fatalf("PreflightChecks() = %q, want %q", checks, tc.want)
			}
		})
	}
}

func TestDownloadDirForTargetPrefersExistingTargetDir(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(root, "wx123")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := newTestRuntime(t, config.AppSettings{DownloadDir: root})

	if got := r.downloadDirForTarget("wx123"); got != targetDir {
		t.Fatalf("downloadDirForTarget() = %q, want %q", got, targetDir)
	}
	if got := r.downloadDirForTarget("  "); got != root {
		t.Fatalf("empty target dir = %q, want download root", got)
	}
	if got := r.downloadDirForTarget("wx-missing"); got != root {
		t.Fatalf("missing target dir = %q, want download root", got)
	}
	if got, want := r.downloadDirForTarget("CON"), root; got != want {
		t.Fatalf("reserved target dir = %q, want %q", got, want)
	}
	if err := os.MkdirAll(filepath.Join(root, "_CON"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, want := r.downloadDirForTarget("CON"), filepath.Join(root, "_CON"); got != want {
		t.Fatalf("sanitized target dir = %q, want %q", got, want)
	}
}

func newTestRuntime(t *testing.T, settings config.AppSettings) *Runtime {
	t.Helper()
	return &Runtime{
		Settings:   settings,
		Downloader: minidownload.New(settings.DownloadDir),
	}
}

func TestNewRuntimeWiresLiveResolutionToStore(t *testing.T) {
	dataDir := t.TempDir()
	cfg := config.NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	r := NewRuntime(cfg)
	t.Cleanup(func() { _ = r.Close() })
	if r.Store == nil || r.Downloader == nil {
		t.Fatal("NewRuntime should create a store and downloader")
	}
	if r.Downloader.HistoryPath != filepath.Join(dataDir, "history.jsonl") {
		t.Fatalf("HistoryPath = %q, want under data dir", r.Downloader.HistoryPath)
	}
	if r.Downloader.FFmpegLogDir != filepath.Join(dataDir, "logs", "ffmpeg") {
		t.Fatalf("FFmpegLogDir = %q, want under data dir", r.Downloader.FFmpegLogDir)
	}
	if r.toolsDir() != filepath.Join(dataDir, "tools") {
		t.Fatalf("toolsDir() = %q, want under data dir", r.toolsDir())
	}
	if r.publicCertPath() != filepath.Join(dataDir, "WxMiniVideoRoot.cer") {
		t.Fatalf("publicCertPath() = %q, want under data dir", r.publicCertPath())
	}
	if r.AppLogPath() != filepath.Join(dataDir, "logs", "app.log") {
		t.Fatalf("AppLogPath() = %q, want under data dir", r.AppLogPath())
	}
	if r.Downloader.OnLiveResolved == nil {
		t.Fatal("NewRuntime should wire Downloader.OnLiveResolved")
	}
	r.Store.SetTarget(miniprogram.Target{AppID: "wx123"})
	_, generation := r.Store.Observe("wx123")
	mediaURL := "https://play-t-live.example.com/7559_esd.flv"
	if _, ok := r.Store.AddForTarget(generation, miniprogram.Candidate{AppID: "wx123", URL: mediaURL, Kind: "video", Suffix: ".flv", Live: true}, nil); !ok {
		t.Fatal("target candidate should be admitted")
	}
	r.Downloader.OnLiveResolved(miniprogram.CandidateID("wx123", mediaURL), false)
	candidate, ok := r.Store.Get(miniprogram.CandidateID("wx123", mediaURL))
	if !ok || candidate.Live {
		t.Fatalf("live resolution write-back = %#v, want finite video", candidate)
	}
}

func TestRuntimeLogAppAndSaveAppearanceIsolateDownloadsDir(t *testing.T) {
	dataDir := t.TempDir()
	cfg := config.NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	r := NewRuntime(cfg)
	t.Cleanup(func() { _ = r.Close() })

	r.LogApp("代理已启动")
	if err := r.SaveAppearance("dark"); err != nil {
		t.Fatalf("SaveAppearance() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "logs", "app.log")); err != nil {
		t.Fatalf("app.log missing in data dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(r.Settings.DownloadDir, "wx-mini-video.log")); !os.IsNotExist(err) {
		t.Fatalf("legacy log file should not exist in downloads dir")
	}
	if _, err := os.Stat(filepath.Join(r.Settings.DownloadDir, "ui.json")); !os.IsNotExist(err) {
		t.Fatalf("legacy ui.json should not exist in downloads dir")
	}
}

func TestRuntimeLiveResolutionToleratesMissingStore(t *testing.T) {
	(&Runtime{}).setLiveResolved("candidate", true)
}

func TestTerminalDiagnosticsSummarizeUnexpectedHTTPData(t *testing.T) {
	cfg := config.NewInDataDir(t.TempDir())
	runtime := NewRuntime(cfg)
	t.Cleanup(func() { _ = runtime.Close() })

	var terminal bytes.Buffer
	original := log.Writer()
	log.SetOutput(&terminal)
	t.Cleanup(func() { log.SetOutput(original) })
	restore := runtime.CaptureTerminalDiagnostics()

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, out, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		if _, err := out.WriteString("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nOK\xffprivate-payload"); err != nil {
			t.Error(err)
		}
		if err := out.Flush(); err != nil {
			t.Error(err)
		}
	}))
	defer origin.Close()
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	resp, err := client.Get(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || string(body) != "OK" {
		t.Fatalf("body = %q, err = %v", body, err)
	}

	t.Cleanup(restore)
	deadline := time.Now().Add(3 * time.Second)
	for {
		output, err := os.ReadFile(runtime.AppLogPath())
		if bytes.Contains(output, []byte("Unexpected data on an idle HTTP connection")) {
			if bytes.Contains(output, []byte("private-payload")) || terminal.Len() != 0 {
				t.Fatal("HTTP response bytes reached the terminal or app.log")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("HTTP summary was not written: %q, err = %v", output, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	restore()
	if log.Writer() != &terminal {
		t.Fatal("closing terminal capture did not restore the standard logger")
	}
}

func TestCaptureTerminalDiagnosticsToleratesNilRuntime(t *testing.T) {
	var terminal bytes.Buffer
	original := log.Writer()
	log.SetOutput(&terminal)
	t.Cleanup(func() { log.SetOutput(original) })

	restore := (*Runtime)(nil).CaptureTerminalDiagnostics()
	log.Print("suppressed diagnostic")
	restore()

	if terminal.Len() != 0 {
		t.Fatalf("diagnostic leaked to terminal: %q", terminal.String())
	}
	if log.Writer() != &terminal {
		t.Fatal("closing nil-runtime capture did not restore the standard logger")
	}
}

func TestOpenDownloadDirBlocksUnavailablePathAndRecoversWithoutRestart(t *testing.T) {
	origOpen := openPathFn
	t.Cleanup(func() { openPathFn = origOpen })
	var opened string
	openPathFn = func(path string) error {
		opened = path
		return nil
	}

	root := t.TempDir()
	blocker := filepath.Join(root, "drive-offline")
	if err := os.WriteFile(blocker, []byte("not a dir"), 0o600); err != nil {
		t.Fatal(err)
	}
	downloadDir := filepath.Join(blocker, "videos")

	// Startup succeeds even when download.dir is temporarily unavailable.
	dataDir := t.TempDir()
	cfgRaw := `{"version":2,"download":{"dir":"` + filepath.ToSlash(downloadDir) + `"}}`
	if err := os.WriteFile(filepath.Join(dataDir, config.ConfigFileName), []byte(cfgRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatalf("LoadOrCreate() should succeed with unavailable download.dir: %v", err)
	}
	r := NewRuntime(cfg)
	t.Cleanup(func() { _ = r.Close() })

	// OpenDownloadDir fails cleanly with path & keeps original config.
	err := r.OpenDownloadDir("")
	if err == nil || !strings.Contains(err.Error(), downloadDir) {
		t.Fatalf("OpenDownloadDir(unavailable) = %v, want path error", err)
	}
	if opened != "" {
		t.Fatalf("openPathFn should not be called when unavailable, got %q", opened)
	}
	if r.Settings.DownloadDir != downloadDir {
		t.Fatalf("DownloadDir changed unexpectedly: %q", r.Settings.DownloadDir)
	}

	// Simulate drive becoming available -> retry succeeds without restart.
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	if err := r.OpenDownloadDir(""); err != nil {
		t.Fatalf("OpenDownloadDir(recovered) error = %v", err)
	}
	if opened != downloadDir {
		t.Fatalf("opened = %q, want %q", opened, downloadDir)
	}
}

func writeFFmpegFile(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("ffmpeg"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func stubFFmpegLocations(t *testing.T, bundled, managed string) {
	t.Helper()
	oldBundled, oldManaged := bundledFFmpegPath, managedFFmpegPath
	bundledFFmpegPath = func() string { return bundled }
	managedFFmpegPath = func(string) string { return managed }
	t.Cleanup(func() {
		bundledFFmpegPath, managedFFmpegPath = oldBundled, oldManaged
	})
}
