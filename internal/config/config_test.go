package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MuZiJin701/wx-mini-video/internal/certificate"
)

func TestResolveDataDirPortableThenHome(t *testing.T) {
	root := t.TempDir()
	progDir := filepath.Join(root, "program")
	homeDir := filepath.Join(root, "home")
	if err := os.MkdirAll(progDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(progDir, "wx-mini-video.exe")

	// No data/ next to executable -> installed mode ~/.wx-mini-video.
	loc, err := ResolveDataDir(exe, homeDir)
	if err != nil {
		t.Fatalf("ResolveDataDir(home) unexpected error: %v", err)
	}
	if loc.Source != DataSourceHome || loc.Root != filepath.Join(homeDir, HomeDataDir) {
		t.Fatalf("got %+v, want home data dir", loc)
	}

	// Create writable data/ next to executable -> portable mode wins.
	portable := filepath.Join(progDir, "data")
	if err := os.MkdirAll(portable, 0o755); err != nil {
		t.Fatal(err)
	}
	loc, err = ResolveDataDir(exe, homeDir)
	if err != nil {
		t.Fatalf("ResolveDataDir(portable) unexpected error: %v", err)
	}
	if loc.Source != DataSourcePortable || loc.Root != portable {
		t.Fatalf("got %+v, want portable %q", loc, portable)
	}
}

func TestResolveDataDirFailsWhenBothTiersUnavailable(t *testing.T) {
	missingRoot := filepath.Join(t.TempDir(), "missing")
	if _, err := ResolveDataDir(filepath.Join(missingRoot, "wx-mini-video.exe"), missingRoot); err == nil {
		t.Fatal("expected error when neither portable data/ nor home directory is writable")
	}
}

func TestResolveDataDirRejectsPortableFileEvenWithWritableHome(t *testing.T) {
	program, home := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(program, "data"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveDataDir(filepath.Join(program, "wx-mini-video"), home); err == nil {
		t.Fatal("expected portable data file to block installed mode")
	}
}

func TestResolveDataDirFailsWhenPortablePathCannotBeInspected(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "invalid\x00", "wx-mini-video")
	if _, err := ResolveDataDir(exe, t.TempDir()); err == nil {
		t.Fatal("expected portable path inspection error to block installed mode")
	}
}

func TestResolveDataDirRejectsUnsafeLinks(t *testing.T) {
	testResolveDataDirRejectsLinks(t, func(t *testing.T, target, link string) {
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
	})
}

func testResolveDataDirRejectsLinks(t *testing.T, makeLink func(*testing.T, string, string)) {
	t.Helper()
	for _, where := range []string{"portable data", "installed data", "home before creation"} {
		t.Run(where, func(t *testing.T) {
			program, target := t.TempDir(), t.TempDir()
			home := filepath.Join(t.TempDir(), "home")
			if where == "home before creation" {
				makeLink(t, target, home)
			} else {
				if err := os.Mkdir(home, 0o755); err != nil {
					t.Fatal(err)
				}
				link := filepath.Join(home, HomeDataDir)
				if where == "portable data" {
					link = filepath.Join(program, "data")
				}
				makeLink(t, target, link)
			}
			if _, err := ResolveDataDir(filepath.Join(program, "wx-mini-video"), home); err == nil {
				t.Fatal("expected linked directory to be rejected")
			}
		})
	}
}

func TestMacBundleProgramDirResolvesOutsideApp(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "wx-mini-video.app", "Contents", "MacOS", "wx-mini-video")
	if got := ProgramDir(exe); got != root {
		t.Fatalf("ProgramDir() = %q, want %q", got, root)
	}
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	loc, err := ResolveDataDir(exe, filepath.Join(root, "home"))
	if err != nil {
		t.Fatalf("ResolveDataDir() error = %v", err)
	}
	if loc.Source != DataSourcePortable || loc.Root != filepath.Join(root, "data") {
		t.Fatalf("got %+v, want portable data dir outside .app", loc)
	}
}

func TestLoadOrCreateGeneratesDefaultConfigJSON(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	cfg := NewInDataDir(dataDir, DataSourcePortable, "v0.3.0", "release")
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatalf("LoadOrCreate() error = %v", err)
	}
	if !cfg.Existing {
		t.Fatal("expected Existing=true after LoadOrCreate")
	}
	if _, err := os.Stat(filepath.Join(dataDir, ConfigFileName)); err != nil {
		t.Fatalf("config.json not created: %v", err)
	}
	settings := cfg.Settings()
	if settings.DataDir != dataDir || settings.DataSource != DataSourcePortable {
		t.Fatalf("settings data location = (%q, %q)", settings.DataDir, settings.DataSource)
	}
	if settings.Appearance != "system" || settings.ProxyPort != 2023 || settings.SegmentConcurrency != 6 {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
	if settings.DownloadDir != filepath.Join(dataDir, "downloads") {
		t.Fatalf("default DownloadDir = %q", settings.DownloadDir)
	}
}

func TestLoadOrCreateRejectsInvalidConfigs(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{"unknown top key", `{"version":1,"unknown":true}`},
		{"unknown nested key", `{"version":1,"target":{"app_id":"wx1","name":"legacy"}}`},
		{"duplicate key", `{"version":1,"appearance":"dark","appearance":"light"}`},
		{"duplicate nested key", `{"version":1,"proxy":{"port":2023,"port":2024}}`},
		{"bad version", `{"version":2}`},
		{"bad appearance", `{"version":1,"appearance":"rainbow"}`},
		{"bad port", `{"version":1,"proxy":{"port":70000}}`},
		{"bad mode", `{"version":1,"download":{"mode":"fast"}}`},
		{"unpaired cert", `{"version":1,"cert":{"file":"a.pem"}}`},
		{"non object root", `[1,2,3]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dataDir, ConfigFileName), []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg := NewInDataDir(dataDir, DataSourceHome, "test", "debug")
			if err := cfg.LoadOrCreate(); err == nil {
				t.Fatalf("LoadOrCreate() accepted invalid config: %s", tc.content)
			}
		})
	}
}

func TestUpdateAppearancePersistsAtomically(t *testing.T) {
	dataDir := t.TempDir()
	cfg := NewInDataDir(dataDir, DataSourceHome, "test", "debug")
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if err := cfg.UpdateAppearance("dark"); err != nil {
		t.Fatalf("UpdateAppearance() error = %v", err)
	}
	reloaded := NewInDataDir(dataDir, DataSourceHome, "test", "debug")
	if err := reloaded.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Settings().Appearance; got != "dark" {
		t.Fatalf("reloaded Appearance = %q, want dark", got)
	}
	if err := reloaded.UpdateAppearance("invalid"); err == nil {
		t.Fatal("UpdateAppearance should reject invalid appearance")
	}
}

func TestExplicitCertificatesNeverFallBackAndDefaultInDataDir(t *testing.T) {
	certDir := t.TempDir()
	cert, err := certificate.LoadOrCreate(certDir)
	if err != nil {
		t.Fatal(err)
	}
	customDir := t.TempDir()
	certPath, keyPath := filepath.Join(customDir, "custom.pem"), filepath.Join(customDir, "custom.key")
	if err := os.WriteFile(certPath, cert.Cert, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, cert.PrivateKey, 0o600); err != nil {
		t.Fatal(err)
	}

	dataDir := t.TempDir()
	cfgPath := filepath.Join(dataDir, ConfigFileName)
	if err := os.WriteFile(cfgPath, []byte(`{"version":1,"cert":{"file":"`+filepath.ToSlash(certPath)+`","key":"`+filepath.ToSlash(filepath.Join(customDir, "missing.key"))+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := NewInDataDir(dataDir, DataSourcePortable, "test", "debug")
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cfg.LoadCertFiles(); err == nil {
		t.Fatal("missing explicit private key silently fell back")
	}

	if err := os.WriteFile(cfgPath, []byte(`{"version":1,"cert":{"file":"`+filepath.ToSlash(certPath)+`","key":"`+filepath.ToSlash(keyPath)+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	got, warn, err := cfg.LoadCertFiles()
	if err != nil || warn != "" || string(got.Cert) != string(cert.Cert) {
		t.Fatalf("explicit root not selected: warn=%q err=%v", warn, err)
	}

	defaultDir := t.TempDir()
	defaultCfg := NewInDataDir(defaultDir, DataSourcePortable, "test", "debug")
	if err := defaultCfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := defaultCfg.LoadCertFiles(); err != nil {
		t.Fatalf("default LoadCertFiles() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(defaultDir, "certificates", "root-ca.pem")); err != nil {
		t.Fatalf("expected root-ca.pem inside data dir: %v", err)
	}
}

func TestSettingsKeepsExplicitDownloadDirAndPaths(t *testing.T) {
	dataDir := t.TempDir()
	explicit := filepath.Join(t.TempDir(), "media")
	raw := `{"version":1,"download":{"dir":"` + filepath.ToSlash(explicit) + `"},"target":{"app_id":"wx123"}}`
	if err := os.WriteFile(filepath.Join(dataDir, ConfigFileName), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := NewInDataDir(dataDir, DataSourceHome, "test", "debug")
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	settings := cfg.Settings()
	if settings.DownloadDir != filepath.ToSlash(explicit) && !strings.EqualFold(settings.DownloadDir, explicit) {
		t.Fatalf("DownloadDir = %q, want %q", settings.DownloadDir, explicit)
	}
	if settings.Target.AppID != "wx123" {
		t.Fatalf("AppID = %q", settings.Target.AppID)
	}
	if cfg.HistoryPath() != filepath.Join(dataDir, "history.jsonl") ||
		cfg.FFmpegLogsDir() != filepath.Join(dataDir, "logs", "ffmpeg") ||
		cfg.ToolsDir() != filepath.Join(dataDir, "tools") ||
		cfg.PublicCertPath() != filepath.Join(dataDir, "WxMiniVideoRoot.cer") {
		t.Fatalf("unexpected data dir subpaths: %s", dataDir)
	}
}
