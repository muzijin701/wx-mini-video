package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/muzijin701/wx-mini-video/internal/certificate"
)

func TestResolveDataDirDefaultsToHomeAndIgnoresProgramDataDir(t *testing.T) {
	root := t.TempDir()
	progDir := filepath.Join(root, "program")
	homeDir := filepath.Join(root, "home")
	cwd := filepath.Join(root, "work")
	for _, d := range []string{progDir, homeDir, cwd, filepath.Join(progDir, "data")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	got, err := ResolveDataDir("", cwd, homeDir)
	if err != nil {
		t.Fatalf("ResolveDataDir(default) unexpected error: %v", err)
	}
	want := filepath.Join(homeDir, HomeDataDir)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestResolveDataDirOverrideResolvesRelativeFromCWD(t *testing.T) {
	root := t.TempDir()
	homeDir := filepath.Join(root, "home")
	cwd := filepath.Join(root, "work")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := ResolveDataDir("./custom/sub", cwd, homeDir)
	if err != nil {
		t.Fatalf("ResolveDataDir(relative) error = %v", err)
	}
	want := filepath.Join(cwd, "custom", "sub")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(homeDir, HomeDataDir)); !os.IsNotExist(err) {
		t.Fatalf("override must not create default home dir")
	}
}

func TestResolveDataDirFailsClosedWithoutFallbackToHome(t *testing.T) {
	homeDir := t.TempDir()
	blocker := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(blocker, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveDataDir(blocker, t.TempDir(), homeDir); err == nil {
		t.Fatal("expected error when --data-dir points to a regular file")
	}
	if _, err := ResolveDataDir(filepath.Join(blocker, "child"), t.TempDir(), homeDir); err == nil {
		t.Fatal("expected error when --data-dir parent is a regular file")
	}
	if _, err := ResolveDataDir("", t.TempDir(), ""); err == nil {
		t.Fatal("expected error when homeDir is empty and no --data-dir override")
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
	for _, where := range []string{"default data", "home before creation", "override data", "override parent"} {
		t.Run(where, func(t *testing.T) {
			target := t.TempDir()
			home := filepath.Join(t.TempDir(), "home")
			cwd := t.TempDir()
			override := ""
			switch where {
			case "home before creation":
				makeLink(t, target, home)
			case "default data":
				if err := os.Mkdir(home, 0o755); err != nil {
					t.Fatal(err)
				}
				makeLink(t, target, filepath.Join(home, HomeDataDir))
			case "override data":
				if err := os.Mkdir(home, 0o755); err != nil {
					t.Fatal(err)
				}
				override = filepath.Join(t.TempDir(), "linked-override")
				makeLink(t, target, override)
			case "override parent":
				if err := os.Mkdir(home, 0o755); err != nil {
					t.Fatal(err)
				}
				parent := filepath.Join(t.TempDir(), "linked-parent")
				makeLink(t, target, parent)
				override = filepath.Join(parent, "child")
			}
			if _, err := ResolveDataDir(override, cwd, home); err == nil {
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
}

func TestLoadOrCreateGeneratesDefaultV2ConfigJSON(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatalf("LoadOrCreate() error = %v", err)
	}
	if !cfg.Existing {
		t.Fatal("expected Existing=true after LoadOrCreate")
	}
	raw, err := os.ReadFile(filepath.Join(dataDir, ConfigFileName))
	if err != nil {
		t.Fatalf("config.json not created: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["version"] != float64(2) {
		t.Fatalf("version = %v, want 2", doc["version"])
	}
	uiObj, ok := doc["ui"].(map[string]any)
	if !ok || uiObj["appearance"] != "system" {
		t.Fatalf("ui = %#v, want appearance=system", doc["ui"])
	}
	if _, hasTop := doc["appearance"]; hasTop {
		t.Fatal("v2 config must not have top-level appearance")
	}
	settings := cfg.Settings()
	if settings.DataDir != dataDir {
		t.Fatalf("settings.DataDir = %q, want %q", settings.DataDir, dataDir)
	}
	if settings.Appearance != "system" || settings.ProxyPort != 2023 || settings.SegmentConcurrency != 6 {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
	if settings.DownloadDir != filepath.Join(dataDir, "downloads") {
		t.Fatalf("default DownloadDir = %q", settings.DownloadDir)
	}
}

func TestLoadOrCreateUpgradesV1InPlaceWithoutBackup(t *testing.T) {
	dataDir := t.TempDir()
	cfgPath := filepath.Join(dataDir, ConfigFileName)
	v1Raw := `{
  "version": 1,
  "appearance": "dark",
  "download": {
    "dir": "videos",
    "segment_concurrency": 8
  },
  "proxy": {
    "port": 2088
  },
  "target": {
    "app_id": "wx123456"
  }
}`
	if err := os.WriteFile(cfgPath, []byte(v1Raw), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatalf("LoadOrCreate(v1) error = %v", err)
	}
	settings := cfg.Settings()
	if settings.Appearance != "dark" || settings.ProxyPort != 2088 || settings.SegmentConcurrency != 8 || settings.Target.AppID != "wx123456" {
		t.Fatalf("upgraded settings lost values: %+v", settings)
	}
	if want := filepath.Join(dataDir, "videos"); settings.DownloadDir != want {
		t.Fatalf("DownloadDir = %q, want %q", settings.DownloadDir, want)
	}

	// Verify in-place replacement to version 2 and NO backup files created.
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != ConfigFileName {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("expected only config.json without backup files, got %v", names)
	}
	upgradedRaw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(upgradedRaw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["version"] != float64(2) {
		t.Fatalf("upgraded version = %v, want 2", doc["version"])
	}
	if _, hasTop := doc["appearance"]; hasTop {
		t.Fatal("upgraded config still has top-level appearance")
	}
	uiObj, ok := doc["ui"].(map[string]any)
	if !ok || uiObj["appearance"] != "dark" {
		t.Fatalf("upgraded ui = %#v, want dark", doc["ui"])
	}
}

func TestLoadOrCreateReadsV2WithoutRewriting(t *testing.T) {
	dataDir := t.TempDir()
	cfgPath := filepath.Join(dataDir, ConfigFileName)
	v2Raw := "{\n  \"version\": 2,\n  \"ui\": {\"appearance\": \"light\"}\n}\n"
	if err := os.WriteFile(cfgPath, []byte(v2Raw), 0o600); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-2 * time.Minute).Truncate(time.Second)
	if err := os.Chtimes(cfgPath, past, past); err != nil {
		t.Fatal(err)
	}

	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatalf("LoadOrCreate(v2) error = %v", err)
	}
	if cfg.Settings().Appearance != "light" {
		t.Fatalf("Appearance = %q, want light", cfg.Settings().Appearance)
	}
	afterRaw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterRaw) != v2Raw {
		t.Fatalf("v2 config was rewritten on startup:\n%s", afterRaw)
	}
	info, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(past) {
		t.Fatalf("v2 config mtime changed: got %v, want %v", info.ModTime(), past)
	}
}

func TestLoadOrCreateRejectsHigherVersionAndLeavesFileIntact(t *testing.T) {
	dataDir := t.TempDir()
	cfgPath := filepath.Join(dataDir, ConfigFileName)
	raw := `{"version":3,"ui":{"appearance":"dark"}}`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := NewInDataDir(dataDir)
	err := cfg.LoadOrCreate()
	if err == nil || !strings.Contains(err.Error(), "更新版本") {
		t.Fatalf("expected newer-version error, got %v", err)
	}
	got, readErr := os.ReadFile(cfgPath)
	if readErr != nil || string(got) != raw {
		t.Fatalf("higher-version config was modified: %q, err=%v", got, readErr)
	}
}

func TestLoadOrCreateRejectsInvalidConfigsAndPreservesOriginal(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{"missing version", `{"ui":{"appearance":"dark"}}`, "version"},
		{"non-integer version", `{"version":"2"}`, "version"},
		{"zero version", `{"version":0}`, "version"},
		{"v1 unknown top key", `{"version":1,"unknown":true}`, "unknown"},
		{"v1 rejects v2 ui key", `{"version":1,"ui":{"appearance":"dark"}}`, "ui"},
		{"v1 unknown nested key", `{"version":1,"target":{"app_id":"wx1","name":"legacy"}}`, "name"},
		{"v1 duplicate key", `{"version":1,"appearance":"dark","appearance":"light"}`, "重复"},
		{"v1 bad appearance", `{"version":1,"appearance":"rainbow"}`, "appearance"},
		{"v2 rejects top appearance", `{"version":2,"appearance":"dark"}`, "appearance"},
		{"v2 unknown top key", `{"version":2,"unknown":true}`, "unknown"},
		{"v2 duplicate nested key", `{"version":2,"proxy":{"port":2023,"port":2024}}`, "重复"},
		{"v2 bad appearance", `{"version":2,"ui":{"appearance":"rainbow"}}`, "ui.appearance"},
		{"v2 bad port", `{"version":2,"proxy":{"port":70000}}`, "proxy.port"},
		{"v2 bad mode", `{"version":2,"download":{"mode":"fast"}}`, "download.mode"},
		{"v2 unpaired cert", `{"version":2,"cert":{"file":"a.pem"}}`, "cert.file"},
		{"non object root", `[1,2,3]`, "JSON 对象"},
		{"syntax error reports line col", "{\n  \"version\": 2,\n  \"ui\": {bad}\n}", "第 3 行"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			cfgPath := filepath.Join(dataDir, ConfigFileName)
			if err := os.WriteFile(cfgPath, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg := NewInDataDir(dataDir)
			err := cfg.LoadOrCreate()
			if err == nil {
				t.Fatalf("LoadOrCreate() accepted invalid config: %s", tc.content)
			}
			if !strings.Contains(err.Error(), cfgPath) || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q should mention path and %q", err.Error(), tc.wantErr)
			}
			got, readErr := os.ReadFile(cfgPath)
			if readErr != nil || string(got) != tc.content {
				t.Fatalf("original invalid config was altered")
			}
		})
	}
}

func TestUpdateAppearancePersistsV2Atomically(t *testing.T) {
	dataDir := t.TempDir()
	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if err := cfg.UpdateAppearance("dark"); err != nil {
		t.Fatalf("UpdateAppearance() error = %v", err)
	}
	reloaded := NewInDataDir(dataDir)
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
	if err := os.WriteFile(cfgPath, []byte(`{"version":2,"cert":{"file":"`+filepath.ToSlash(certPath)+`","key":"`+filepath.ToSlash(filepath.Join(customDir, "missing.key"))+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cfg.LoadCertFiles(); err == nil {
		t.Fatal("missing explicit private key silently fell back")
	}

	if err := os.WriteFile(cfgPath, []byte(`{"version":2,"cert":{"file":"`+filepath.ToSlash(certPath)+`","key":"`+filepath.ToSlash(keyPath)+`"}}`), 0o600); err != nil {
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
	defaultCfg := NewInDataDir(defaultDir)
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

func TestResolveDownloadDirAnchorsRelativePathsToDataDir(t *testing.T) {
	dataDir := t.TempDir()
	explicit := filepath.Join(t.TempDir(), "media")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := resolveDownloadDir("", dataDir), filepath.Join(dataDir, "downloads"); got != want {
		t.Fatalf("empty download.dir = %q, want %q", got, want)
	}
	if got, want := resolveDownloadDir("videos", dataDir), filepath.Join(dataDir, "videos"); got != want {
		t.Fatalf("relative download.dir = %q, want %q", got, want)
	}
	if got, want := resolveDownloadDir("./nested/clips", dataDir), filepath.Join(dataDir, "nested", "clips"); got != want {
		t.Fatalf("relative nested download.dir = %q, want %q", got, want)
	}
	if got, want := resolveDownloadDir("~/Videos", dataDir), filepath.Join(home, "Videos"); got != want {
		t.Fatalf("tilde download.dir = %q, want %q", got, want)
	}
	if got := resolveDownloadDir(filepath.ToSlash(explicit), dataDir); !strings.EqualFold(got, explicit) {
		t.Fatalf("explicit download.dir = %q, want %q", got, explicit)
	}
}

func TestSettingsKeepsExplicitDownloadDirAndPaths(t *testing.T) {
	dataDir := t.TempDir()
	explicit := filepath.Join(t.TempDir(), "media")
	raw := `{"version":2,"download":{"dir":"` + filepath.ToSlash(explicit) + `"},"target":{"app_id":"wx123"}}`
	if err := os.WriteFile(filepath.Join(dataDir, ConfigFileName), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	settings := cfg.Settings()
	if !strings.EqualFold(settings.DownloadDir, explicit) {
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

func TestInspectDownloadDirReadOnlyDoesNotModifyFilesystemOrUpgradeV1(t *testing.T) {
	// Missing dataDir -> returns default downloads path without creating anything.
	missingDir := filepath.Join(t.TempDir(), "not-created-yet")
	got, reason := InspectDownloadDirReadOnly(missingDir)
	if reason != "" || got != filepath.Join(missingDir, "downloads") {
		t.Fatalf("missing dir = (%q, %q)", got, reason)
	}
	if _, err := os.Stat(missingDir); !os.IsNotExist(err) {
		t.Fatal("InspectDownloadDirReadOnly must not create missing dataDir")
	}

	// Valid v1 config -> resolves relative download.dir in memory without upgrading file.
	v1Dir := t.TempDir()
	v1Raw := `{"version":1,"appearance":"dark","download":{"dir":"clips"}}`
	v1Path := filepath.Join(v1Dir, ConfigFileName)
	if err := os.WriteFile(v1Path, []byte(v1Raw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, reason = InspectDownloadDirReadOnly(v1Dir)
	if reason != "" || got != filepath.Join(v1Dir, "clips") {
		t.Fatalf("v1 inspect = (%q, %q)", got, reason)
	}
	afterRaw, err := os.ReadFile(v1Path)
	if err != nil || string(afterRaw) != v1Raw {
		t.Fatal("InspectDownloadDirReadOnly must not upgrade v1 config")
	}

	// Malformed config -> reports explicit reason, never misreports default.
	badDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(badDir, ConfigFileName), []byte("{invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, reason = InspectDownloadDirReadOnly(badDir)
	if got != "" || !strings.Contains(reason, "配置文件格式错误") {
		t.Fatalf("malformed inspect = (%q, %q)", got, reason)
	}

	// Future version config -> reports explicit version reason.
	futureDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(futureDir, ConfigFileName), []byte(`{"version":99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, reason = InspectDownloadDirReadOnly(futureDir)
	if got != "" || !strings.Contains(reason, "版本高于当前程序") {
		t.Fatalf("future inspect = (%q, %q)", got, reason)
	}
}

func TestOutsideHomeWarningOnWindowsOnly(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Users", "alice")
	inside := filepath.Join(home, ".wx-mini-video")
	outside := filepath.Join(t.TempDir(), "OtherDrive", "wx-data")

	if w := outsideHomeWarningForOS("windows", inside, home); w != "" {
		t.Fatalf("unexpected warning inside home: %q", w)
	}
	if w := outsideHomeWarningForOS("windows", outside, home); !strings.Contains(w, outside) {
		t.Fatalf("expected outside-home warning on windows, got %q", w)
	}
	if w := outsideHomeWarningForOS("darwin", outside, home); w != "" {
		t.Fatalf("unexpected windows warning on darwin: %q", w)
	}
}

func TestHardenPermissionsTightensUnixAndPreservesDownloads(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode assertions apply on Unix")
	}
	dataDir := t.TempDir()
	downloadsDir := filepath.Join(dataDir, "downloads")
	logsDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(downloadsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	downloadFile := filepath.Join(downloadsDir, "video.mp4")
	if err := os.WriteFile(downloadFile, []byte("mp4"), 0o644); err != nil {
		t.Fatal(err)
	}
	logFile := filepath.Join(logsDir, "app.log")
	if err := os.WriteFile(logFile, []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := NewInDataDir(dataDir)
	if err := cfg.LoadOrCreate(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cfg.FullPath, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.HardenPermissions(); err != nil {
		t.Fatalf("HardenPermissions() error = %v", err)
	}
	for _, check := range []struct {
		path string
		want os.FileMode
	}{
		{dataDir, 0o700},
		{logsDir, 0o700},
		{cfg.FullPath, 0o600},
		{logFile, 0o600},
		{downloadsDir, 0o755},
		{downloadFile, 0o644},
	} {
		info, err := os.Lstat(check.path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != check.want {
			t.Fatalf("mode(%s) = %o, want %o", check.path, info.Mode().Perm(), check.want)
		}
	}
}
