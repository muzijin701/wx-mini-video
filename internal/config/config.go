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
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/muzijin701/wx-mini-video/internal/certificate"
	"github.com/muzijin701/wx-mini-video/internal/miniprogram"
)

const (
	ConfigVersion  = 2
	ConfigFileName = "config.json"
	HomeDataDir    = ".wx-mini-video"
)

type UIConfig struct {
	Appearance string `json:"appearance"`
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
	Version  int            `json:"version"`
	UI       UIConfig       `json:"ui"`
	Download DownloadConfig `json:"download"`
	Capture  CaptureConfig  `json:"capture"`
	Proxy    ProxyConfig    `json:"proxy"`
	Target   TargetConfig   `json:"target"`
	Cert     CertConfig     `json:"cert"`
}

type legacyFileConfigV1 struct {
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
	DataDir  string
	FullPath string
	Existing bool

	mu   sync.Mutex
	file FileConfig
}

func DefaultFileConfig() FileConfig {
	return FileConfig{
		Version: ConfigVersion,
		UI: UIConfig{
			Appearance: "system",
		},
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

func defaultLegacyFileConfigV1() legacyFileConfigV1 {
	def := DefaultFileConfig()
	return legacyFileConfigV1{
		Version:    1,
		Appearance: def.UI.Appearance,
		Download:   def.Download,
		Capture:    def.Capture,
		Proxy:      def.Proxy,
		Target:     def.Target,
		Cert:       def.Cert,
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
	return macAppBundleRoot(dir)
}

func macAppBundleRoot(exeDir string) string {
	clean := filepath.Clean(exeDir)
	contentsDir := filepath.Dir(clean)
	appDir := filepath.Dir(contentsDir)
	if filepath.Base(clean) == "MacOS" && filepath.Base(contentsDir) == "Contents" && strings.HasSuffix(filepath.Base(appDir), ".app") {
		return filepath.Dir(appDir)
	}
	return clean
}

// ResolveDataDirPath computes the target data directory without touching the filesystem.
// Default is `~/.wx-mini-video`; `--data-dir` overrides it, resolving relative paths from cwd.
func ResolveDataDirPath(overrideDir, cwd, homeDir string) (string, error) {
	trimmedOverride := strings.TrimSpace(overrideDir)
	if trimmedOverride != "" {
		if strings.ContainsRune(trimmedOverride, '\x00') {
			return "", fmt.Errorf("无效的数据目录路径: %q", overrideDir)
		}
		candidate := trimmedOverride
		if !filepath.IsAbs(candidate) {
			if strings.TrimSpace(cwd) == "" {
				return "", fmt.Errorf("无法解析相对数据目录 %q: 当前工作目录为空", overrideDir)
			}
			candidate = filepath.Join(cwd, candidate)
		}
		if abs, err := filepath.Abs(candidate); err == nil {
			candidate = abs
		}
		return filepath.Clean(candidate), nil
	}

	trimmedHome := strings.TrimSpace(homeDir)
	if trimmedHome == "" {
		return "", fmt.Errorf("无法定位用户主目录，无法确定默认数据目录；可使用 --data-dir <路径> 显式指定")
	}
	if strings.ContainsRune(trimmedHome, '\x00') {
		return "", fmt.Errorf("用户主目录路径无效: %q", homeDir)
	}
	candidate := filepath.Join(trimmedHome, HomeDataDir)
	if abs, err := filepath.Abs(candidate); err == nil {
		candidate = abs
	}
	return filepath.Clean(candidate), nil
}

// ResolveDataDir resolves and validates the writable single-user data directory for normal startup.
// It rejects symlinks and Windows reparse points, and fails closed without falling back to `~/.wx-mini-video`.
func ResolveDataDir(overrideDir, cwd, homeDir string) (string, error) {
	candidate, err := ResolveDataDirPath(overrideDir, cwd, homeDir)
	if err != nil {
		return "", err
	}
	if err := validateWritableDataDir(candidate); err != nil {
		return "", err
	}
	return candidate, nil
}

func validateWritableDataDir(candidate string) error {
	info, err := os.Lstat(candidate)
	if err == nil {
		if isUnsafeLinkInfo(info) {
			return fmt.Errorf("拒绝使用符号链接或重解析点作为数据目录: %s", candidate)
		}
		if !info.IsDir() {
			return fmt.Errorf("数据目录路径不是目录: %s", candidate)
		}
		if !dirWritable(candidate) {
			return fmt.Errorf("数据目录不可写: %s", candidate)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("检查数据目录 %s 失败: %w", candidate, err)
	}

	// Walk up to the nearest existing ancestor and verify it is a writable regular directory.
	cur := filepath.Dir(candidate)
	for {
		parentInfo, parentErr := os.Lstat(cur)
		if parentErr == nil {
			if isUnsafeLinkInfo(parentInfo) {
				return fmt.Errorf("拒绝在符号链接或重解析点父目录下创建数据目录: %s（父目录: %s）", candidate, cur)
			}
			if !parentInfo.IsDir() {
				return fmt.Errorf("数据目录的父路径不是目录: %s（父路径: %s）", candidate, cur)
			}
			if !dirWritable(cur) {
				return fmt.Errorf("数据目录的父目录不可写，无法创建 %s（父目录: %s）", candidate, cur)
			}
			return nil
		}
		if !os.IsNotExist(parentErr) {
			return fmt.Errorf("检查数据目录父路径 %s 失败: %w", cur, parentErr)
		}
		next := filepath.Dir(cur)
		if next == cur {
			return fmt.Errorf("无法找到可用于创建数据目录 %s 的已存在父目录", candidate)
		}
		cur = next
	}
}

// IsOutsideHomeDir reports whether dataDir lies outside homeDir.
func IsOutsideHomeDir(dataDir, homeDir string) bool {
	return isOutsideHomeDirForOS(runtime.GOOS, dataDir, homeDir)
}

func isOutsideHomeDirForOS(goos, dataDir, homeDir string) bool {
	if strings.TrimSpace(dataDir) == "" || strings.TrimSpace(homeDir) == "" {
		return false
	}
	cleanData := filepath.Clean(dataDir)
	if abs, err := filepath.Abs(cleanData); err == nil {
		cleanData = abs
	}
	cleanHome := filepath.Clean(homeDir)
	if abs, err := filepath.Abs(cleanHome); err == nil {
		cleanHome = abs
	}
	if goos == "windows" {
		cleanData = strings.ToLower(cleanData)
		cleanHome = strings.ToLower(cleanHome)
	}
	rel, err := filepath.Rel(cleanHome, cleanData)
	if err != nil {
		return true
	}
	if rel == "." {
		return false
	}
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// OutsideHomeWarning returns a Windows security reminder if dataDir is outside homeDir.
func OutsideHomeWarning(dataDir, homeDir string) string {
	return outsideHomeWarningForOS(runtime.GOOS, dataDir, homeDir)
}

func outsideHomeWarningForOS(goos, dataDir, homeDir string) string {
	if goos != "windows" {
		return ""
	}
	if !isOutsideHomeDirForOS(goos, dataDir, homeDir) {
		return ""
	}
	return fmt.Sprintf("安全提醒: 当前数据目录位于用户主目录之外（%s），请自行检查该目录的 Windows 访问权限，避免本机其他账号读取配置、日志或证书。", dataDir)
}

// isUnsafeLink also rejects paths whose link attributes cannot be read.
func isUnsafeLink(path string) bool {
	info, err := os.Lstat(path)
	return err != nil || isUnsafeLinkInfo(info)
}

func isUnsafeLinkInfo(info os.FileInfo) bool {
	return info == nil || info.Mode()&os.ModeSymlink != 0 || isReparsePoint(info)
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

func New(overrideDir string) (*Config, error) {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	dataDir, err := ResolveDataDir(overrideDir, cwd, home)
	if err != nil {
		return nil, err
	}
	return NewInDataDir(dataDir), nil
}

func NewInDataDir(dataDir string) *Config {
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
		DataDir:  clean,
		FullPath: fullPath,
		Existing: existing,
		file:     DefaultFileConfig(),
	}
}

// InspectDownloadDirReadOnly determines the effective download directory for `--paths`
// without creating directories, writing/upgrading config.json, or modifying permissions.
func InspectDownloadDirReadOnly(dataDir string) (downloadDir string, reason string) {
	if strings.TrimSpace(dataDir) == "" {
		return "", "无法确定（数据目录为空）"
	}
	if dirInfo, err := os.Lstat(dataDir); err == nil {
		if isUnsafeLinkInfo(dirInfo) {
			return "", "无法确定（数据目录为符号链接或重解析点）"
		}
		if !dirInfo.IsDir() {
			return "", "无法确定（数据目录路径不是目录）"
		}
	} else if !os.IsNotExist(err) {
		return "", "无法确定（无法访问数据目录）"
	}

	configPath := filepath.Join(dataDir, ConfigFileName)
	info, err := os.Lstat(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return filepath.Join(dataDir, "downloads"), ""
		}
		return "", "无法确定（无法访问配置文件）"
	}
	if isUnsafeLinkInfo(info) || !info.Mode().IsRegular() {
		return "", "无法确定（配置文件不是普通文件或为符号链接）"
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return "", "无法确定（无法读取配置文件）"
	}
	fc, _, err := parseConfigJSON(raw)
	if err != nil {
		if errors.Is(err, errFutureConfigVersion) {
			return "", "无法确定（配置文件版本高于当前程序）"
		}
		return "", "无法确定（配置文件格式错误）"
	}
	return resolveDownloadDir(fc.Download.Dir, dataDir), ""
}

func (c *Config) LoadOrCreate() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.FullPath == "" {
		if c.DataDir == "" {
			return fmt.Errorf("数据目录为空")
		}
		c.FullPath = filepath.Join(c.DataDir, ConfigFileName)
	}

	info, err := os.Lstat(c.FullPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("检查配置文件 %s 失败: %w", c.FullPath, err)
		}
		fc := DefaultFileConfig()
		if err := writeConfigAtomic(c.FullPath, fc); err != nil {
			return fmt.Errorf("生成默认配置 %s 失败: %w", c.FullPath, err)
		}
		c.file = fc
		c.Existing = true
		return nil
	}
	if isUnsafeLinkInfo(info) || !info.Mode().IsRegular() {
		return fmt.Errorf("拒绝读取非常规、符号链接或重解析点配置文件: %s", c.FullPath)
	}
	raw, err := os.ReadFile(c.FullPath)
	if err != nil {
		return fmt.Errorf("读取配置文件 %s 失败: %w；请检查文件权限后重试", c.FullPath, err)
	}
	fc, upgraded, err := parseConfigJSON(raw)
	if err != nil {
		if errors.Is(err, errFutureConfigVersion) {
			return fmt.Errorf("配置文件 %s 无法加载: %w", c.FullPath, err)
		}
		return fmt.Errorf("配置文件 %s 无效: %w；请修复该文件后重试，或将其改名备份后重启以生成默认配置（无需删除整个数据目录）", c.FullPath, err)
	}
	if upgraded {
		if err := writeConfigAtomic(c.FullPath, fc); err != nil {
			return fmt.Errorf("将旧版配置文件 %s 原地升级为 version=%d 失败（原文件已保留）: %w", c.FullPath, ConfigVersion, err)
		}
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
		c.FullPath = filepath.Join(c.DataDir, ConfigFileName)
	}
	fc := c.effectiveFileLocked()
	fc.UI.Appearance = mode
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
		Appearance:         fc.UI.Appearance,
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
	if !filepath.IsAbs(trimmed) && dataDir != "" {
		return filepath.Clean(filepath.Join(dataDir, trimmed))
	}
	return filepath.Clean(trimmed)
}

var errFutureConfigVersion = errors.New("config schema version newer than supported")

func parseConfigJSON(raw []byte) (FileConfig, bool, error) {
	if err := checkJSONRootObjectAndUniqueKeys(raw); err != nil {
		return FileConfig{}, false, formatJSONError(raw, err)
	}
	version, err := extractSchemaVersion(raw)
	if err != nil {
		return FileConfig{}, false, formatJSONError(raw, err)
	}

	switch version {
	case 1:
		v1 := defaultLegacyFileConfigV1()
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&v1); err != nil {
			return FileConfig{}, false, formatJSONError(raw, err)
		}
		if err := validateLegacyFileConfigV1(&v1); err != nil {
			return FileConfig{}, false, err
		}
		converted := convertV1ToV2(v1)
		if err := validateFileConfig(&converted); err != nil {
			return FileConfig{}, false, err
		}
		return converted, true, nil

	case ConfigVersion:
		fc := DefaultFileConfig()
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&fc); err != nil {
			return FileConfig{}, false, formatJSONError(raw, err)
		}
		if err := validateFileConfig(&fc); err != nil {
			return FileConfig{}, false, err
		}
		return fc, false, nil

	default:
		if version > ConfigVersion {
			return FileConfig{}, false, fmt.Errorf("%w: 配置格式版本 version=%d 高于当前程序支持的版本 %d，请使用更新版本的 wx-mini-video（原文件已保留未改动）", errFutureConfigVersion, version, ConfigVersion)
		}
		return FileConfig{}, false, fmt.Errorf("不支持的配置格式版本 version=%d（仅支持自动升级 version=1 或读取 version=%d）", version, ConfigVersion)
	}
}

func extractSchemaVersion(raw []byte) (int, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return 0, err
	}
	versionRaw, ok := top["version"]
	if !ok {
		return 0, fmt.Errorf("缺少必填字段 \"version\"（当前支持 version=1 自动升级或 version=%d）", ConfigVersion)
	}
	trimmed := strings.TrimSpace(string(versionRaw))
	if trimmed == "" || strings.HasPrefix(trimmed, `"`) || strings.ContainsAny(trimmed, ".eE") {
		return 0, fmt.Errorf("字段 \"version\" 必须是整数，当前值为 %s", trimmed)
	}
	v, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("字段 \"version\" 必须是整数，当前值为 %s", trimmed)
	}
	return v, nil
}

func convertV1ToV2(v1 legacyFileConfigV1) FileConfig {
	return FileConfig{
		Version: ConfigVersion,
		UI: UIConfig{
			Appearance: v1.Appearance,
		},
		Download: v1.Download,
		Capture:  v1.Capture,
		Proxy:    v1.Proxy,
		Target:   v1.Target,
		Cert:     v1.Cert,
	}
}

func formatJSONError(raw []byte, err error) error {
	var synErr *json.SyntaxError
	if errors.As(err, &synErr) {
		line, col := byteOffsetToLineCol(raw, synErr.Offset)
		return fmt.Errorf("JSON 语法错误（第 %d 行第 %d 列）: %w", line, col, synErr)
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		line, col := byteOffsetToLineCol(raw, typeErr.Offset)
		if typeErr.Field != "" {
			return fmt.Errorf("字段 %q 类型错误（第 %d 行第 %d 列）: %w", typeErr.Field, line, col, typeErr)
		}
		return fmt.Errorf("JSON 值类型错误（第 %d 行第 %d 列）: %w", line, col, typeErr)
	}
	return err
}

func byteOffsetToLineCol(raw []byte, offset int64) (int, int) {
	if offset < 0 {
		return 1, 1
	}
	if offset > int64(len(raw)) {
		offset = int64(len(raw))
	}
	line, col := 1, 1
	for _, b := range raw[:offset] {
		if b == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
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

func validateLegacyFileConfigV1(fc *legacyFileConfigV1) error {
	if fc.Version != 1 {
		return fmt.Errorf("不支持的旧版 version=%d", fc.Version)
	}
	if !isValidAppearance(fc.Appearance) {
		return fmt.Errorf("无效的 appearance=%q（可选 system/light/dark）", fc.Appearance)
	}
	return validateCommonSections(&fc.Download, &fc.Proxy, &fc.Cert)
}

func validateFileConfig(fc *FileConfig) error {
	if fc.Version != ConfigVersion {
		return fmt.Errorf("不支持的 version=%d（仅支持 %d）", fc.Version, ConfigVersion)
	}
	if !isValidAppearance(fc.UI.Appearance) {
		return fmt.Errorf("无效的 ui.appearance=%q（可选 system/light/dark）", fc.UI.Appearance)
	}
	return validateCommonSections(&fc.Download, &fc.Proxy, &fc.Cert)
}

func validateCommonSections(dl *DownloadConfig, proxy *ProxyConfig, cert *CertConfig) error {
	if dl.SegmentConcurrency < 1 || dl.SegmentConcurrency > 64 {
		return fmt.Errorf("download.segment_concurrency=%d 超出范围 [1, 64]", dl.SegmentConcurrency)
	}
	if dl.SegmentRetries < 0 || dl.SegmentRetries > 20 {
		return fmt.Errorf("download.segment_retries=%d 超出范围 [0, 20]", dl.SegmentRetries)
	}
	switch dl.Mode {
	case "auto", "prefetch", "remote-ffmpeg":
	default:
		return fmt.Errorf("无效的 download.mode=%q（可选 auto/prefetch/remote-ffmpeg）", dl.Mode)
	}
	if strings.TrimSpace(proxy.Hostname) == "" {
		return fmt.Errorf("proxy.hostname 不能为空")
	}
	if proxy.Port < 1 || proxy.Port > 65535 {
		return fmt.Errorf("proxy.port=%d 超出范围 [1, 65535]", proxy.Port)
	}
	hasCert := strings.TrimSpace(cert.File) != ""
	hasKey := strings.TrimSpace(cert.Key) != ""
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
		if isUnsafeLinkInfo(info) || !info.Mode().IsRegular() {
			return fmt.Errorf("拒绝写入非常规、符号链接或重解析点配置文件: %s", path)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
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
	if runtime.GOOS != "windows" {
		_ = temp.Chmod(0o600)
	}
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
		if isUnsafeLinkInfo(info) || !info.Mode().IsRegular() {
			return fmt.Errorf("拒绝替换非常规、符号链接或重解析点配置文件: %s", path)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := replaceWithRetry(tempPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
