package sniffer

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"io"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"

	"github.com/muzijin701/wx-mini-video/internal/localproxy"
)

// Decode only the observer's copy. Requests and responses keep their encodings on the wire.
func decodeBody(body localproxy.Body, encoding string) localproxy.Body {
	if body.Truncated || len(body.Data) > localproxy.MaxCaptureBytes {
		return localproxy.Body{Truncated: true}
	}
	if body.Err != nil {
		return localproxy.Body{Err: body.Err}
	}
	if len(body.Data) == 0 {
		return body
	}
	source := bytes.NewReader(body.Data)
	var reader io.Reader
	var err error
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "gzip":
		var gzipReader *gzip.Reader
		gzipReader, err = gzip.NewReader(source)
		if err == nil {
			defer gzipReader.Close()
			reader = gzipReader
		}
	case "deflate":
		deflateReader, zlibErr := zlib.NewReader(source)
		if zlibErr != nil {
			source.Reset(body.Data)
			deflateReader = flate.NewReader(source)
		}
		defer deflateReader.Close()
		reader = deflateReader
	case "br":
		reader = brotli.NewReader(source)
	case "zstd", "zstandard", "x-zstd":
		var decoder *zstd.Decoder
		decoder, err = zstd.NewReader(source, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(8<<20))
		if err == nil {
			defer decoder.Close()
			reader = decoder
		}
	default:
		return body
	}
	if err != nil {
		return localproxy.Body{Err: err}
	}
	data, err := io.ReadAll(io.LimitReader(reader, localproxy.MaxCaptureBytes+1))
	if len(data) > localproxy.MaxCaptureBytes {
		return localproxy.Body{Truncated: true}
	}
	if err != nil {
		return localproxy.Body{Err: err}
	}
	return localproxy.Body{Data: data}
}
