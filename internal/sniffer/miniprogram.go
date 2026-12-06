package sniffer

import (
	"context"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/muzijin701/wx-mini-video/internal/localproxy"
	"github.com/muzijin701/wx-mini-video/internal/logging"
	"github.com/muzijin701/wx-mini-video/internal/miniprogram"
)

const (
	debugEnvVar          = "WX_MINI_VIDEO_DEBUG"
	snifferLogFileName   = logging.SnifferLogFileName
	unknownBinaryMinSize = 256 * 1024
)

var m3u8Client = &http.Client{Timeout: 15 * time.Second}

// CreateMiniProgramSniffer 构建小程序媒体嗅探器。
// showUnattributed 缺省为 true；显式传 false 时不收集来源未确认的媒体。
func CreateMiniProgramSniffer(target miniprogram.Target, store *miniprogram.Store, downloadDir string, showUnattributed ...bool) localproxy.Observer {
	observe, _ := CreateMiniProgramSnifferWithLogDir(target, store, downloadDir, downloadDir, showUnattributed...)
	return observe
}

// CreateMiniProgramSnifferWithLogDir 构建小程序媒体嗅探器，
// 并把诊断日志写入指定日志目录（未开启调试时返回 nil Closer）。
func CreateMiniProgramSnifferWithLogDir(target miniprogram.Target, store *miniprogram.Store, downloadDir, logDir string, showUnattributed ...bool) (localproxy.Observer, io.Closer) {
	captureUnattributed := true
	if len(showUnattributed) > 0 {
		captureUnattributed = showUnattributed[0]
	}
	if store != nil {
		store.SetTarget(target)
	}
	dir := downloadDir
	if dir == "" {
		dir = "."
	}
	if strings.TrimSpace(logDir) == "" {
		logDir = dir
	}
	debugLog, logCloser := newDebugLog(logDir)
	observe := func(obs localproxy.Observation) func(localproxy.Body) {
		if store == nil {
			return nil
		}
		req, response := obs.Request, obs.Response
		rawURL := req.URL
		appID := requestAppID(req.Header)
		unattributedGeneration := store.UnattributedGeneration()
		target, generation := store.ObserveRequest(appID, rawURL)
		contentType := response.Header.Get("Content-Type")
		contentLength := responseContentLength(response)
		contentDisposition := response.Header.Get("Content-Disposition")
		responseTitle := miniprogram.ExtractDispositionTitle(contentDisposition)
		status := response.StatusCode
		domKind, domSuffix := miniprogram.Classify(contentType, rawURL)
		live := miniprogram.LooksLikeLiveFLV(contentType, contentLength, rawURL)
		headers := miniprogram.CleanHeaders(req.Header)
		decision := ""
		jsonCandidates := 0
		scanCandidates := 0
		confirmed := appID != "" && appID == target.AppID

		var withBody func(localproxy.Body)
		switch {
		case rawURL == "":
			decision = "drop:no-url"
		case domKind == "segment":
			decision = "drop:segment"
		case domKind != "":
			if confirmed {
				admit := func(body localproxy.Body) {
					addTargetResponseCandidate(store, dir, generation, target, appID, rawURL, responseTitle, contentType, contentLength, headers, domKind, domSuffix, live, obs.Context, body)
				}
				if domKind == "m3u8" {
					withBody = admit
				} else {
					admit(localproxy.Body{})
				}
				decision = "admit-target"
			} else if captureUnattributed {
				// 未归属列表与目标无关：发现阶段（尚未确认目标）也收集，
				// 避免打开小程序时自动加载的第一个页面因目标为空而被丢弃。
				store.AddUnattributedForGeneration(unattributedGeneration, miniprogram.Candidate{
					SourceAppID:   appID,
					Attribution:   miniprogram.AttributionUnattributed,
					Title:         responseTitle,
					URL:           rawURL,
					SourceURL:     rawURL,
					Source:        "response",
					ContentType:   contentType,
					ContentLength: contentLength,
					Kind:          domKind,
					Suffix:        domSuffix,
					Live:          live,
					Headers:       headers,
				})
				decision = "admit-unattributed"
			} else {
				decision = "drop:disabled"
			}
		case isJSONContentType(contentType):
			decision = "drop:not-media"
			if confirmed {
				withBody = func(body localproxy.Body) {
					jsonCandidates = addJSONCandidates(store, generation, target, appID, rawURL, headers, body.Data)
					if jsonCandidates > 0 {
						decision = "admit-target"
					}
				}
			}
		case isScannablePage(contentType):
			// H5/web-view 页面的播放器常把媒体地址内联在 HTML/JS 里，
			// 播放前或命中缓存时不会产生媒体请求；扫描页面可稳定拿到候选。
			// 发现阶段（目标为空）也扫描，目标确认后可在未归属列表查看。
			if !captureUnattributed {
				decision = "drop:disabled"
				break
			}
			decision = "drop:not-media"
			if contentLength <= localproxy.MaxCaptureBytes {
				withBody = func(body localproxy.Body) {
					scanCandidates = scanPageMedia(store, unattributedGeneration, rawURL, headers, body.Data)
					if scanCandidates > 0 {
						decision = "admit-unattributed"
					}
				}
			}
		case confirmed:
			// 未知二进制兜底：只有目标 AppID 匹配时才收未知文件，避免全量流量噪音。
			fileDecision := tryUnknownBinaryCandidate(store, generation, target, appID, rawURL, responseTitle, status, contentType, contentLength, headers, contentDisposition)
			decision = fileDecision
		case target.AppID == "":
			decision = "drop:no-target"
		default:
			decision = "drop:not-media"
		}

		logDecision := func() {
			debugLog.logResponse(debugResponse{
				Method:         req.Method,
				URL:            sanitizeURLForLog(rawURL),
				Status:         status,
				ContentType:    contentType,
				ContentLength:  contentLength,
				Referer:        refererForLog(req.Header),
				AppID:          appID,
				TargetAppID:    target.AppID,
				Kind:           domKind,
				Decision:       decision,
				Live:           live,
				JSONCandidates: jsonCandidates,
				ScanCandidates: scanCandidates,
			})
		}
		if withBody == nil {
			logDecision()
			return nil
		}
		encoding := response.Header.Get("Content-Encoding")
		return func(body localproxy.Body) {
			withBody(decodeBody(body, encoding))
			logDecision()
		}
	}
	return observe, logCloser
}

func addTargetResponseCandidate(store *miniprogram.Store, dir string, generation uint64, target miniprogram.Target, sourceAppID, rawURL, title, contentType string, contentLength int64, headers map[string]string, kind, suffix string, live bool, ctx context.Context, body localproxy.Body) {
	candidate := miniprogram.Candidate{
		AppID:         target.AppID,
		SourceAppID:   sourceAppID,
		Attribution:   miniprogram.AttributionConfirmed,
		Title:         title,
		URL:           rawURL,
		SourceURL:     rawURL,
		Source:        "response",
		ContentType:   contentType,
		ContentLength: contentLength,
		Kind:          kind,
		Suffix:        suffix,
		Live:          live,
		Headers:       headers,
	}
	candidate.ID = miniprogram.CandidateID(target.AppID, candidate.URL)
	if kind != "m3u8" {
		_, _ = store.AddForTarget(generation, candidate, nil)
		return
	}
	// 只有归属候选才读取、缓存或重新请求播放列表。
	admit := func(playlist []byte) {
		_, _ = store.AddForTarget(generation, candidate, func() string {
			return cacheM3U8(playlist, filepath.Join(dir, miniprogram.MediaSubdir(candidate, target.AppID)), candidate)
		})
	}
	if len(body.Data) == 0 && !body.Truncated && store.IsCurrentTarget(generation) {
		if ctx == nil {
			ctx = context.Background()
		}
		go func() {
			playlist := fetchM3U8HTTP(ctx, candidate)
			if ctx.Err() == nil {
				admit(playlist)
			}
		}()
		return
	}
	admit(body.Data)
}

func addJSONCandidates(store *miniprogram.Store, generation uint64, target miniprogram.Target, sourceAppID, sourceURL string, headers map[string]string, body []byte) int {
	if len(body) == 0 {
		return 0
	}
	added := 0
	for _, candidate := range miniprogram.ExtractMediaURLsFromJSON(body) {
		if candidate.Kind == "m3u8" || candidate.Kind == "segment" {
			continue
		}
		candidate.SourceURL = sourceURL
		candidate.Headers = miniprogram.HeadersForURL(headers, sourceURL, candidate.URL)
		candidate.AppID = target.AppID
		candidate.SourceAppID = sourceAppID
		candidate.Attribution = miniprogram.AttributionConfirmed
		_, _ = store.AddForTarget(generation, candidate, nil)
		added++
	}
	return added
}

// tryUnknownBinaryCandidate 在目标归属成立时把满足大小阈值的未知二进制收为 "file" 候选。
// 返回写入 debug 日志的决定；不缓存、不自动下载。
func tryUnknownBinaryCandidate(store *miniprogram.Store, generation uint64, target miniprogram.Target, sourceAppID, rawURL, title string, status int, contentType string, contentLength int64, headers map[string]string, contentDisposition string) string {
	if status != http.StatusOK && status != http.StatusPartialContent {
		return "drop:status"
	}
	if !unknownBinaryContentType(contentType) {
		return "drop:not-media"
	}
	if contentLength < unknownBinaryMinSize {
		return "drop:small-file"
	}
	suffix := unknownBinarySuffix(contentDisposition, rawURL)
	candidate := miniprogram.Candidate{
		AppID:         target.AppID,
		SourceAppID:   sourceAppID,
		Attribution:   miniprogram.AttributionConfirmed,
		Title:         title,
		URL:           rawURL,
		SourceURL:     rawURL,
		Source:        "response",
		ContentType:   contentType,
		ContentLength: contentLength,
		Kind:          "file",
		Suffix:        suffix,
		Headers:       headers,
	}
	candidate.ID = miniprogram.CandidateID(target.AppID, candidate.URL)
	_, _ = store.AddForTarget(generation, candidate, nil)
	return "admit-target"
}

func isJSONContentType(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "json")
}

// unknownBinaryContentType 判断 Content-Type 是否属于未知二进制兜底范围。
// text/*、JSON、JavaScript、WASM、字体与 SVG 一律排除；无法识别的类型按未知二进制处理。
func unknownBinaryContentType(contentType string) bool {
	mediaType := strings.ToLower(strings.TrimSpace(contentType))
	if parsed, _, err := mime.ParseMediaType(mediaType); err == nil {
		mediaType = parsed
	}
	if mediaType == "" {
		return true
	}
	switch mediaType {
	case "application/octet-stream", "binary/octet-stream", "application/binary", "application/download", "application/force-download", "application/x-download":
		return true
	}
	for _, excluded := range []string{"text/", "json", "javascript", "wasm", "font", "svg", "xml", "html", "css"} {
		if strings.Contains(mediaType, excluded) {
			return false
		}
	}
	return true
}

// unknownBinarySuffix 依次从 Content-Disposition 文件名和 URL 推断后缀，兜底 .bin。
func unknownBinarySuffix(contentDisposition, rawURL string) string {
	if contentDisposition != "" {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			if name := strings.TrimSpace(params["filename"]); name != "" {
				if suffix := sanitizeSuffix(filepath.Ext(name)); suffix != "" {
					return suffix
				}
			}
		}
	}
	if u, err := url.Parse(rawURL); err == nil {
		if suffix := sanitizeSuffix(path.Ext(u.Path)); suffix != "" {
			return suffix
		}
	}
	return ".bin"
}

func sanitizeSuffix(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if len(ext) < 2 || len(ext) > 12 || ext[0] != '.' {
		return ""
	}
	for _, r := range ext[1:] {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return ""
		}
	}
	return ext
}

// responseContentLength 返回实体总大小：Content-Range 优先，分段响应没有总长时返回 0。
func responseContentLength(response localproxy.Response) int64 {
	if rawRange := response.Header.Get("Content-Range"); rawRange != "" {
		_, _, total, ok := miniprogram.ParseContentRange(rawRange)
		if !ok {
			return 0
		}
		return total
	}
	if response.StatusCode == http.StatusPartialContent {
		return 0
	}
	if length := response.Header.Get("Content-Length"); length != "" {
		return parseContentLength(length)
	}
	return max(0, response.ContentLength)
}

func requestAppID(header http.Header) string {
	values := header.Values("Referer")
	if len(values) != 1 {
		return ""
	}
	u, err := url.Parse(values[0])
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "servicewechat.com") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" {
		return ""
	}
	parts := strings.Split(u.Path, "/")
	if len(parts) != 4 || parts[0] != "" || parts[1] == "" || parts[2] == "" || parts[3] != "page-frame.html" || strings.ContainsAny(parts[1]+parts[2], " \t\r\n\\") {
		return ""
	}
	return parts[1]
}

func cacheM3U8(body []byte, dir string, candidate miniprogram.Candidate) string {
	if len(body) == 0 {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	localPath := filepath.Join(dir, candidate.ID+".m3u8")
	if err := os.WriteFile(localPath, body, 0o644); err != nil {
		return ""
	}
	return localPath
}

func fetchM3U8HTTP(ctx context.Context, candidate miniprogram.Candidate) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, candidate.URL, nil)
	if err != nil {
		return nil
	}
	for key, value := range candidate.Headers {
		req.Header.Set(key, value)
	}
	resp, err := m3u8Client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, localproxy.MaxCaptureBytes+1))
	if err != nil || len(body) > localproxy.MaxCaptureBytes {
		return nil
	}
	return body
}

func parseContentLength(value string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

type debugLog struct {
	logger *slog.Logger
}

type debugResponse struct {
	Method         string
	URL            string
	Status         int
	ContentType    string
	ContentLength  int64
	Referer        string
	AppID          string
	TargetAppID    string
	Kind           string
	Live           bool
	Decision       string
	JSONCandidates int
	ScanCandidates int
}

// newDebugLog 仅在 WX_MINI_VIDEO_DEBUG=1 时启用，日志写入指定日志目录的 sniffer.jsonl。
func newDebugLog(dir string) (*debugLog, io.Closer) {
	if strings.TrimSpace(os.Getenv(debugEnvVar)) != "1" {
		return nil, nil
	}
	if dir == "" {
		return nil, nil
	}
	logger, writer := logging.NewSnifferLogger(dir)
	return &debugLog{logger: logger}, writer
}

func (l *debugLog) logResponse(entry debugResponse) {
	if l == nil || l.logger == nil {
		return
	}
	attrs := []slog.Attr{
		slog.String("method", logValue(entry.Method)),
		slog.String("url", logValue(entry.URL)),
		slog.Int("status", entry.Status),
		slog.String("content_type", logValue(entry.ContentType)),
		slog.Int64("content_length", entry.ContentLength),
		slog.String("referer", logValue(entry.Referer)),
		slog.String("app_id", logValue(entry.AppID)),
		slog.String("target_app_id", logValue(entry.TargetAppID)),
		slog.String("kind", logValue(entry.Kind)),
		slog.String("decision", logValue(entry.Decision)),
	}
	if entry.JSONCandidates > 0 {
		attrs = append(attrs, slog.Int("json_candidates", entry.JSONCandidates))
	}
	if entry.Live {
		attrs = append(attrs, slog.Bool("live", true))
	}
	if entry.ScanCandidates > 0 {
		attrs = append(attrs, slog.Int("scan_candidates", entry.ScanCandidates))
	}
	l.logger.LogAttrs(nil, slog.LevelInfo, "sniffer_response", attrs...)
}

func logValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}

// sanitizeURLForLog 只保留 scheme+host+path，去掉 query/fragment/userinfo。
func sanitizeURLForLog(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.User = nil
	return u.String()
}

// refererForLog 同样去掉 Referer 的 query/fragment/userinfo。
func refererForLog(header http.Header) string {
	for _, value := range header.Values("Referer") {
		if u, err := url.Parse(value); err == nil && u.Host != "" {
			u.RawQuery = ""
			u.ForceQuery = false
			u.Fragment = ""
			u.User = nil
			return u.String()
		}
	}
	return ""
}

// isScannablePage 判断响应是否为可扫描的页面或脚本。
func isScannablePage(contentType string) bool {
	lower := strings.ToLower(contentType)
	return strings.Contains(lower, "html") || strings.Contains(lower, "javascript")
}

// looksLikeMiniProgramPage 只扫描明显来自小程序 web-view 页面或常见 H5 播放器的文档，
// 避免把本机其他网页里的媒体地址也收进未归属列表。
func looksLikeMiniProgramPage(body []byte) bool {
	lower := strings.ToLower(string(body))
	for _, marker := range []string{"miniprogram", "jweixin", "ckplayer", "<video"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// scanPageMedia 从 H5 页面/脚本中提取内联媒体地址并收入未归属列表。
// 播放器常常在播放时才请求媒体，命中缓存时甚至不产生请求；扫描页面可稳定得到候选。
func scanPageMedia(store *miniprogram.Store, generation uint64, pageURL string, headers map[string]string, body []byte) int {
	if !looksLikeMiniProgramPage(body) {
		return 0
	}
	pageHeaders := make(map[string]string, len(headers)+1)
	for key, value := range headers {
		pageHeaders[key] = value
	}
	// 媒体是页面内播放器发起的，Referer 应为该页面本身，而不是页面的上游 Referer。
	pageHeaders["Referer"] = pageURL
	pageTitle := miniprogram.ExtractHTMLTitle(body)
	candidates := miniprogram.MediaURLsInText(string(body))
	for _, candidate := range candidates {
		candidate.Attribution = miniprogram.AttributionUnattributed
		if candidate.Title == "" && pageTitle != "" {
			candidate.Title = pageTitle
		}
		candidate.SourceURL = pageURL
		candidate.Headers = miniprogram.HeadersForURL(pageHeaders, pageURL, candidate.URL)
		_, _ = store.AddUnattributedForGeneration(generation, candidate)
	}
	return len(candidates)
}
