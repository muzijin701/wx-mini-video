package config

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/MuZiJin701/wx-mini-video/internal/certificate"
	"github.com/MuZiJin701/wx-mini-video/internal/miniprogram"
)

const (
	ConfigVersion  = 1
	ConfigFileName = "config.json"
	HomeDataDir    = ".wx-mini-video"
)

type DataSource string

const (
	DataSourcePortable DataSource = "portable"
	DataSourceHome     DataSource = "home"
)

type DataLocation struct {
	Root   string
	Source DataSource
}

type DownloadConfig struct {
	Dir                string `json:"dir"`
	FFmpeg             string `json:"ffmpeg"`
	SegmentConcurrency int    `json:"segment_concurrency"`
	SegmentRetries     int    `json:"segment_retries"`
	KeepSegments       bool   `json:"keep_segments"`
	Mode               string `json:"mode"`
}

type CaptureConfig struct {
	ShowUnattributed bool `json:"show_unattributed"`
}

type ProxyConfig struct {
	System              bool   `json:"system"`
	Hostname            string `json:"hostname"`
	Port                int    `json:"port"`
	SkipInstallRootCert bool   `json:"skip_install_root_cert"`
	UpstreamProxy       string `json:"upstream_proxy"`
}

type TargetConfig struct {
	AppID string `json:"app_id"`
}

type CertConfig struct {
	File string `json:"file"`
	Key  string `json:"key"`
}

type FileConfig struct {
	Version    int            `json:"version"`
	Appearance string         `json:"appearance"`
	Download   DownloadConfig `json:"download"`
	Capture    CaptureConfig  `json:"capture"`
	Proxy      ProxyConfig    `json:"proxy"`
	Target     TargetConfig   `json:"target"`
	Cert       CertConfig     `json:"cert"`
}

type AppSettings struct {
	DataDir            string
	DataSource         DataSource
	Appearance         string
	DownloadDir        string
	FFmpegPath         string
	SegmentConcurrency int
	SegmentRetries     int
	KeepSegments       bool
	DownloadMode       string
	ProxySystem        bool
	ProxyHostname      string
	ProxyPort          int
	ProxySkipRootCert  bool
	ProxyUpstream      string
	HideUnattributed   bool
	Target             miniprogram.Target
	CertFile           string
	CertKey            string
}

type Config struct {
	DataDir    string
	DataSource DataSource
	Filename   string
	FullPath   string
	Existing   bool
	Version    string
	Mode       string

	mu   sync.Mutex
	file FileConfig
}

func DefaultFileConfig() FileConfig {
	return FileConfig{
		Version:    ConfigVersion,
		Appearance: "system",
		Download: DownloadConfig{
			Dir:                "",
			FFmpeg:             "",
			SegmentConcurrency: 6,
			SegmentRetries:     3,
			KeepSegments:       false,
			Mode:               "auto",
		},
		Capture: CaptureConfig{
			ShowUnattributed: true,
		},
		Proxy: ProxyConfig{
			System:              true,
			Hostname:            "127.0.0.1",
			Port:                2023,
			SkipInstallRootCert: false,
			UpstreamProxy:       "",
		},
		Target: TargetConfig{
			AppID: "",
		},
		Cert: CertConfig{
			File: "",
			Key:  "",
		},
	}
}

// ProgramDir resolves the read-only program directory from executablePath.
// On macOS `<root>/wx-mini-video.app/Contents/MacOS/<bin>`, it resolves to `<root>`.
func ProgramDir(executablePath string) string {
	cleaned := executablePath
	if resolved, err := filepath.EvalSymlinks(executablePath); err == nil {
		cleaned = resolved
	} else if abs, err := filepath.Abs(executablePath); err == nil {
		cleaned = abs
	}
	dir := filepath.Dir(cleaned)
	return portableBundleRoot(dir)
}

func portableBundleRoot(exeDir string) string {
	clean := filepath.Clean(exeDir)
	contentsDir := filepath.Dir(clean)
	appDir := filepath.Dir(contentsDir)
	if filepath.Base(clean) == "MacOS" && filepath.Base(contentsDir) == "Contents" && strings.HasSuffix(filepath.Base(appDir), ".app") {
		return filepath.Dir(appDir)
	}
	return clean
}

// ResolveDataDir selects installed mode only when portable data is absent.
func ResolveDataDir(executablePath, homeDir string) (DataLocation, error) {
	if strings.TrimSpace(executablePath) != "" {
		portable := filepath.Join(ProgramDir(executablePath), "data")
		info, err := os.Lstat(portable)
		if !os.IsNotExist(err) {
			if err != nil {
				return DataLocation{}, fmt.Errorf("检查便携数据目录 %s 失败: %w", portable, err)
			}
			if isUnsafeLink(portable) || !info.IsDir() || !dirWritable(portable) {
				return DataLocation{}, fmt.Errorf("便携模式需要可写的普通目录: %s", portable)
			}
			if abs, err := filepath.Abs(portable); err == nil {
				portable = abs
			}
			return DataLocation{Root: portable, Source: DataSourcePortable}, nil
		}
	}

	if strings.TrimSpace(homeDir) != "" {
		homeCandidate := filepath.Join(homeDir, HomeDataDir)
		info, err := os.Lstat(homeCandidate)
		switch {
		case err == nil:
			if !isUnsafeLink(homeCandidate) && info.IsDir() && dirWritable(homeCandidate) {
				if abs, absErr := filepath.Abs(homeCandidate); absErr == nil {
					homeCandidate = abs
				}
				return DataLocation{Root: homeCandidate, Source: DataSourceHome}, nil
			}
		case os.IsNotExist(err):
			if homeInfo, homeErr := os.Lstat(homeDir); homeErr == nil && !isUnsafeLink(homeDir) && homeInfo.IsDir() && dirWritable(homeDir) {
				if abs, absErr := filepath.Abs(homeCandidate); absErr == nil {
					homeCandidate = abs
				}
				return DataLocation{Root: homeCandidate, Source: DataSourceHome}, nil
			}
		}
		return DataLocation{}, fmt.Errorf("安装模式需要可写的普通数据目录或可用于创建它的普通主目录: %s", homeCandidate)
	}

	return DataLocation{}, fmt.Errorf("无法定位用户主目录，无法启用安装模式")
}

// isUnsafeLink also rejects paths whose link attributes cannot be read.
func isUnsafeLink(path string) bool {
	info, err := os.Lstat(path)
	return err != nil || info.Mode()&os.ModeSymlink != 0 || isReparsePoint(info)
}

func dirWritable(dir string) bool {
	var nonce [4]byte
	_, _ = rand.Read(nonce[:])
	probe := filepath.Join(dir, fmt.Sprintf(".wx-mini-video-write-probe-%d-%s", os.Getpid(), hex.EncodeToString(nonce[:])))
	file, err := os.OpenFile(probe, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	_ = file.Close()
	_ = os.Remove(probe)
	return true
}

func New(ver, mode string) (*Config, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("定位程序路径失败: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	loc, err := ResolveDataDir(exe, home)
	if err != nil {
		return nil, err
	}
	return NewInDataDir(loc.Root, loc.Source, ver, mode), nil
}

func NewInDataDir(dataDir string, source DataSource, ver, mode string) *Config {
	clean := filepath.Clean(dataDir)
	if abs, err := filepath.Abs(clean); err == nil {
		clean = abs
	}
	fullPath := filepath.Join(clean, ConfigFileName)
	existing := false
	if _, err := os.Lstat(fullPath); err == nil {
		existing = true
	}
	return &Config{
		DataDir:    clean,
		DataSource: source,
		Filename:   ConfigFileName,
		FullPath:   fullPath,
		Existing:   existing,
		Version:    ver,
		Mode:       mode,
		file:       DefaultFileConfig(),
	}
}

func (c *Config) LoadOrCreate() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.FullPath == "" {
		if c.DataDir == "" {
			return fmt.Errorf("数据目录为空")
		}
		c.Filename = ConfigFileName
		c.FullPath = filepath.Join(c.DataDir, ConfigFileName)
	}

	info, err := os.Lstat(c.FullPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("检查配置文件失败: %w", err)
		}
		fc := DefaultFileConfig()
		if err := writeConfigAtomic(c.FullPath, fc); err != nil {
			return fmt.Errorf("生成默认配置 %s 失败: %w", c.FullPath, err)
		}
		c.file = fc
		c.Existing = true
		return nil
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return fmt.Errorf("拒绝读取非常规或符号链接配置文件: %s", c.FullPath)
	}
	raw, err := os.ReadFile(c.FullPath)
	if err != nil {
		return fmt.Errorf("读取配置文件 %s 失败: %w", c.FullPath, err)
	}
	fc, err := parseConfigJSON(raw)
	if err != nil {
		return fmt.Errorf("配置文件 %s 无效: %w", c.FullPath, err)
	}
	c.file = fc
	c.Existing = true
	return nil
}

func (c *Config) UpdateAppearance(mode string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !isValidAppearance(mode) {
		return fmt.Errorf("无效的外观模式: %q", mode)
	}
	if c.FullPath == "" {
		if c.DataDir == "" {
			return fmt.Errorf("数据目录为空")
		}
		c.Filename = ConfigFileName
		c.FullPath = filepath.Join(c.DataDir, ConfigFileName)
	}
	fc := c.effectiveFileLocked()
	fc.Appearance = mode
	if err := writeConfigAtomic(c.FullPath, fc); err != nil {
		return err
	}
	c.file = fc
	c.Existing = true
	return nil
}

func (c *Config) effectiveFileLocked() FileConfig {
	if c.file.Version == 0 {
		return DefaultFileConfig()
	}
	return c.file
}

func (c *Config) CertDir() string {
	if c == nil || c.DataDir == "" {
		return "certificates"
	}
	return filepath.Join(c.DataDir, "certificates")
}

func (c *Config) PublicCertPath() string {
	if c == nil || c.DataDir == "" {
		return "WxMiniVideoRoot.cer"
	}
	return filepath.Join(c.DataDir, "WxMiniVideoRoot.cer")
}

func (c *Config) LogsDir() string {
	if c == nil || c.DataDir == "" {
		return "logs"
	}
	return filepath.Join(c.DataDir, "logs")
}

func (c *Config) FFmpegLogsDir() string {
	return filepath.Join(c.LogsDir(), "ffmpeg")
}

func (c *Config) HistoryPath() string {
	if c == nil || c.DataDir == "" {
		return "history.jsonl"
	}
	return filepath.Join(c.DataDir, "history.jsonl")
}

func (c *Config) ToolsDir() string {
	if c == nil || c.DataDir == "" {
		return "tools"
	}
	return filepath.Join(c.DataDir, "tools")
}

func (c *Config) DefaultDownloadDir() string {
	if c == nil || c.DataDir == "" {
		return "downloads"
	}
	return filepath.Join(c.DataDir, "downloads")
}

func (c *Config) Settings() AppSettings {
	c.mu.Lock()
	defer c.mu.Unlock()
	fc := c.effectiveFileLocked()
	downloadDir := resolveDownloadDir(fc.Download.Dir, c.DataDir)
	return AppSettings{
		DataDir:            c.DataDir,
		DataSource:         c.DataSource,
		Appearance:         fc.Appearance,
		DownloadDir:        downloadDir,
		FFmpegPath:         strings.TrimSpace(fc.Download.FFmpeg),
		SegmentConcurrency: fc.Download.SegmentConcurrency,
		SegmentRetries:     fc.Download.SegmentRetries,
		KeepSegments:       fc.Download.KeepSegments,
		DownloadMode:       fc.Download.Mode,
		ProxySystem:        fc.Proxy.System,
		ProxyHostname:      strings.TrimSpace(fc.Proxy.Hostname),
		ProxyPort:          fc.Proxy.Port,
		ProxySkipRootCert:  fc.Proxy.SkipInstallRootCert,
		ProxyUpstream:      strings.TrimSpace(fc.Proxy.UpstreamProxy),
		HideUnattributed:   !fc.Capture.ShowUnattributed,
		Target: miniprogram.Target{
			AppID: strings.TrimSpace(fc.Target.AppID),
		},
		CertFile: strings.TrimSpace(fc.Cert.File),
		CertKey:  strings.TrimSpace(fc.Cert.Key),
	}
}

func (c *Config) LoadCertFiles() (*certificate.CertFileAndKeyFile, string, error) {
	settings := c.Settings()
	if settings.CertFile != "" || settings.CertKey != "" {
		if settings.CertFile == "" || settings.CertKey == "" {
			return nil, "", fmt.Errorf("cert.file 与 cert.key 必须一起配置")
		}
		certBytes, err := os.ReadFile(settings.CertFile)
		if err != nil {
			return nil, "", fmt.Errorf("读取 cert.file 失败: %w", err)
		}
		keyBytes, err := os.ReadFile(settings.CertKey)
		if err != nil {
			return nil, "", fmt.Errorf("读取 cert.key 失败: %w", err)
		}
		cert, err := certificate.Parse(certBytes, keyBytes)
		return cert, "", err
	}
	return certificate.LoadOrCreateWithWarning(c.CertDir())
}

func (c *Config) GetDebugInfo() map[string]string {
	return map[string]string{
		"data_dir":      c.DataDir,
		"data_source":   string(c.DataSource),
		"config_path":   c.FullPath,
		"config_exists": fmt.Sprintf("%v", c.Existing),
	}
}

func resolveDownloadDir(value, dataDir string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		if dataDir != "" {
			return filepath.Join(dataDir, "downloads")
		}
		return "downloads"
	}
	if trimmed == "~" || strings.HasPrefix(trimmed, "~/") || strings.HasPrefix(trimmed, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			rest := strings.TrimLeft(strings.TrimPrefix(trimmed, "~"), `/\`)
			if rest == "" {
				return home
			}
			return filepath.Join(home, rest)
		}
	}
	return trimmed
}

func parseConfigJSON(raw []byte) (FileConfig, error) {
	if err := checkJSONRootObjectAndUniqueKeys(raw); err != nil {
		return FileConfig{}, err
	}
	fc := DefaultFileConfig()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fc); err != nil {
		return FileConfig{}, err
	}
	if err := validateFileConfig(&fc); err != nil {
		return FileConfig{}, err
	}
	return fc, nil
}

func checkJSONRootObjectAndUniqueKeys(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("JSON 格式错误: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return fmt.Errorf("配置根节点必须是 JSON 对象")
	}
	if err := checkUniqueObjectKeys(dec); err != nil {
		return err
	}
	if extra, err := dec.Token(); err != io.EOF {
		if err != nil {
			return fmt.Errorf("JSON 格式错误: %w", err)
		}
		return fmt.Errorf("配置末尾存在多余内容: %v", extra)
	}
	return nil
}

func checkUniqueObjectKeys(dec *json.Decoder) error {
	seen := make(map[string]struct{})
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("JSON 键解析失败: %w", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return fmt.Errorf("JSON 对象键必须是字符串")
		}
		if _, dup := seen[key]; dup {
			return fmt.Errorf("存在重复配置键 %q", key)
		}
		seen[key] = struct{}{}
		if err := checkJSONValue(dec); err != nil {
			return err
		}
	}
	endTok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("JSON 对象未正常结束: %w", err)
	}
	if delim, ok := endTok.(json.Delim); !ok || delim != '}' {
		return fmt.Errorf("JSON 对象结束符异常")
	}
	return nil
}

func checkJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("JSON 值解析失败: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		return checkUniqueObjectKeys(dec)
	case '[':
		for dec.More() {
			if err := checkJSONValue(dec); err != nil {
				return err
			}
		}
		endTok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("JSON 数组未正常结束: %w", err)
		}
		if endDelim, ok := endTok.(json.Delim); !ok || endDelim != ']' {
			return fmt.Errorf("JSON 数组结束符异常")
		}
		return nil
	default:
		return fmt.Errorf("意外的 JSON 分隔符 %q", delim)
	}
}

func validateFileConfig(fc *FileConfig) error {
	if fc.Version != ConfigVersion {
		return fmt.Errorf("不支持的 version=%d（仅支持 %d）", fc.Version, ConfigVersion)
	}
	if !isValidAppearance(fc.Appearance) {
		return fmt.Errorf("无效的 appearance=%q（可选 system/light/dark）", fc.Appearance)
	}
	if fc.Download.SegmentConcurrency < 1 || fc.Download.SegmentConcurrency > 64 {
		return fmt.Errorf("download.segment_concurrency=%d 超出范围 [1, 64]", fc.Download.SegmentConcurrency)
	}
	if fc.Download.SegmentRetries < 0 || fc.Download.SegmentRetries > 20 {
		return fmt.Errorf("download.segment_retries=%d 超出范围 [0, 20]", fc.Download.SegmentRetries)
	}
	switch fc.Download.Mode {
	case "auto", "prefetch", "remote-ffmpeg":
	default:
		return fmt.Errorf("无效的 download.mode=%q（可选 auto/prefetch/remote-ffmpeg）", fc.Download.Mode)
	}
	if strings.TrimSpace(fc.Proxy.Hostname) == "" {
		return fmt.Errorf("proxy.hostname 不能为空")
	}
	if fc.Proxy.Port < 1 || fc.Proxy.Port > 65535 {
		return fmt.Errorf("proxy.port=%d 超出范围 [1, 65535]", fc.Proxy.Port)
	}
	hasCert := strings.TrimSpace(fc.Cert.File) != ""
	hasKey := strings.TrimSpace(fc.Cert.Key) != ""
	if hasCert != hasKey {
		return fmt.Errorf("cert.file 与 cert.key 必须一起配置")
	}
	return nil
}

func isValidAppearance(mode string) bool {
	switch mode {
	case "system", "light", "dark":
		return true
	default:
		return false
	}
}

func writeConfigAtomic(path string, fc FileConfig) error {
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("拒绝写入非常规或符号链接配置文件: %s", path)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(fc, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	temp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("拒绝替换非常规或符号链接配置文件: %s", path)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
