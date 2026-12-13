package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/muzijin701/wx-mini-video/internal/config"
	"github.com/muzijin701/wx-mini-video/internal/system"
)

func TestParseCLIArgs(t *testing.T) {
	opts, err := parseCLIArgs([]string{"--data-dir", "./custom", "--paths", "--debug", system.TerminalChildArg})
	if err != nil {
		t.Fatalf("parseCLIArgs() error = %v", err)
	}
	if !opts.Paths || !opts.Debug || opts.DataDir != "./custom" {
		t.Fatalf("opts = %+v", opts)
	}

	opts, err = parseCLIArgs([]string{"--data-dir=/tmp/wx", "-v"})
	if err != nil || !opts.Version || opts.DataDir != "/tmp/wx" {
		t.Fatalf("opts = %+v, err = %v", opts, err)
	}

	for _, bad := range [][]string{
		{"--unknown"},
		{"-z"},
		{"positional"},
		{"--data-dir"},
		{"--data-dir="},
		{"--data-dir", "   "},
	} {
		if _, err := parseCLIArgs(bad); err == nil {
			t.Fatalf("parseCLIArgs(%v) should reject invalid args", bad)
		}
	}
}

func TestVersionAndHelpQueries(t *testing.T) {
	var out bytes.Buffer
	handled, err := runReadOnlyQuery(cliOptions{Version: true}, &out, "/bin/wx-mini-video", "/work", "/home/u")
	if err != nil || !handled {
		t.Fatalf("version query = (%v, %v)", handled, err)
	}
	if got, want := strings.TrimSpace(out.String()), "wx-mini-video "+appVersionDisplay(); got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
	if strings.Contains(out.String(), " v") {
		t.Fatalf("version output must not have leading v: %q", out.String())
	}

	out.Reset()
	handled, err = runReadOnlyQuery(cliOptions{Help: true}, &out, "/bin/wx-mini-video", "/work", "/home/u")
	if err != nil || !handled {
		t.Fatalf("help query = (%v, %v)", handled, err)
	}
	for _, flag := range []string{"--help", "--version", "--paths", "--data-dir", "--debug"} {
		if !strings.Contains(out.String(), flag) {
			t.Fatalf("help output missing %q:\n%s", flag, out.String())
		}
	}
}

func TestPathsQueryReadOnlyBeforeFirstRunAndWithMalformedConfig(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	cwd := filepath.Join(root, "work")
	exe := filepath.Join(root, "prog", "wx-mini-video.exe")

	// Before first run: nothing exists under home -> creates NOTHING and prints default paths.
	var out bytes.Buffer
	handled, err := runReadOnlyQuery(cliOptions{Paths: true}, &out, exe, cwd, home)
	if err != nil || !handled {
		t.Fatalf("--paths before first run = (%v, %v)", handled, err)
	}
	wantDataDir := filepath.Join(home, config.HomeDataDir)
	for _, want := range []string{
		filepath.Join(root, "prog"),
		wantDataDir,
		filepath.Join(wantDataDir, "config.json"),
		filepath.Join(wantDataDir, "logs", "app.log"),
		filepath.Join(wantDataDir, "logs", "sniffer.jsonl"),
		filepath.Join(wantDataDir, "logs", "ffmpeg"),
		filepath.Join(wantDataDir, "downloads"),
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("--paths output missing %q:\n%s", want, out.String())
		}
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("--paths must not create home or data directory")
	}

	// Relative --data-dir with malformed config.json -> prints all known paths & marks download dir reason.
	relData := filepath.Join(cwd, "broken")
	if err := os.MkdirAll(relData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(relData, config.ConfigFileName), []byte("{bad json"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	handled, err = runReadOnlyQuery(cliOptions{Paths: true, DataDir: "./broken"}, &out, exe, cwd, home)
	if err != nil || !handled {
		t.Fatalf("--paths with malformed config = (%v, %v)", handled, err)
	}
	text := out.String()
	if !strings.Contains(text, relData) || !strings.Contains(text, filepath.Join(relData, "config.json")) {
		t.Fatalf("--paths missing known paths:\n%s", text)
	}
	if !strings.Contains(text, "无法确定（配置文件格式错误）") {
		t.Fatalf("--paths must mark malformed download dir reason:\n%s", text)
	}
	if strings.Contains(text, filepath.Join(relData, "downloads")) {
		t.Fatalf("--paths must not misreport default download dir when config is malformed:\n%s", text)
	}
}
