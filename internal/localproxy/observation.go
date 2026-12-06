package localproxy

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

const MaxCaptureBytes = 4 << 20

// Observation contains detached HTTP metadata. Context ends when the proxy closes.
type Observation struct {
	Context  context.Context
	Request  Request
	Response Response
}

type Request struct {
	Method string
	URL    string
	Header http.Header
}

type Response struct {
	StatusCode    int
	Header        http.Header
	ContentLength int64
}

// Observer runs on response headers. It can return a callback to receive one
// bounded copy of the forwarded body. Both callbacks should return promptly.
type Observer func(Observation) func(Body)

// Body contains only observation bytes. A known oversized body has no Data;
// an oversized stream of unknown length has a prefix and Truncated set.
type Body struct {
	Data      []byte
	Truncated bool
	Err       error
}

type observationRequestKey struct{}

func (p *Proxy) serveForward(w http.ResponseWriter, r *http.Request, destination url.URL) {
	_ = http.NewResponseController(w).EnableFullDuplex()
	// Suppress net/http defaults when the origin omitted these headers.
	w.Header()["Content-Type"] = nil
	w.Header()["Date"] = nil
	ctx := r.Context()
	if p.observer != nil {
		ctx = context.WithValue(ctx, observationRequestKey{}, r)
	}
	out := r.WithContext(ctx)
	out.URL = &destination
	if r.Header.Get("Upgrade") != "" && connectionNamesHeader(r.Header, "upgrade") {
		w = upgradeWriter{ResponseWriter: w}
	}
	p.forward.ServeHTTP(w, out)
}

func (p *Proxy) observe(response *http.Response) error {
	if p.observer == nil || response.StatusCode == http.StatusSwitchingProtocols {
		return nil
	}
	out := response.Request
	in := out.Context().Value(observationRequestKey{}).(*http.Request)
	observedURL := *out.URL
	if in.Host != "" {
		observedURL.Host = in.Host
	}
	finish := p.observer(Observation{
		Context: p.lifetime,
		Request: Request{Method: in.Method, URL: observedURL.String(), Header: in.Header.Clone()},
		Response: Response{
			StatusCode: response.StatusCode, ContentLength: response.ContentLength,
			Header: response.Header.Clone(),
		},
	})
	if finish == nil {
		return nil
	}
	switch {
	case response.ContentLength > MaxCaptureBytes:
		finish(Body{Truncated: true})
	case response.Body == http.NoBody:
		finish(Body{})
	default:
		response.Body = &bodyCapture{ReadCloser: response.Body, finish: finish}
	}
	return nil
}

type bodyCapture struct {
	io.ReadCloser
	finish func(Body)
	data   []byte
	result *Body
}

func (c *bodyCapture) Read(p []byte) (int, error) {
	// The proxy has written and flushed the bytes from the previous read by now.
	c.report()
	n, err := c.ReadCloser.Read(p)
	if c.finish == nil {
		return n, err
	}
	keep := min(n, MaxCaptureBytes-len(c.data))
	if needed := len(c.data) + keep; needed > cap(c.data) {
		data := make([]byte, len(c.data), min(MaxCaptureBytes, max(needed, 2*cap(c.data))))
		copy(data, c.data)
		c.data = data
	}
	c.data = append(c.data, p[:keep]...)
	switch {
	case keep < n:
		c.result = &Body{Data: c.data, Truncated: true}
	case err == io.EOF:
		c.result = &Body{Data: c.data}
	case err != nil:
		c.result = &Body{Err: err}
	}
	return n, err
}

func (c *bodyCapture) report() {
	if c.result != nil {
		finish, result := c.finish, *c.result
		c.finish, c.result, c.data = nil, nil, nil
		finish(result)
	}
}

func (c *bodyCapture) Close() error {
	err := c.ReadCloser.Close()
	if c.finish != nil && c.result == nil {
		c.result = &Body{Err: io.ErrUnexpectedEOF}
	}
	c.report()
	return err
}
