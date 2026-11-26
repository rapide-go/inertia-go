package inertia

import (
	"context"
	"log/slog"
	"net/http"
)

// RequestAdapter is an optional framework-agnostic request contract for non-net/http frameworks
// (such as Fiber/fasthttp, Hertz, or custom HTTP engines). Standard net/http users do not need
// to implement this; WrapRequest(*http.Request) uses the built-in net/http adapter automatically.
type RequestAdapter interface {
	Context() context.Context
	Method() string
	Path() string
	RequestURI() string
	Host() string
	IsTLS() bool
	Header(name string) string
}

// ResponseAdapter is an optional framework-agnostic response contract for non-net/http frameworks.
// Standard net/http users do not need to implement this; Send(http.ResponseWriter), Redirect,
// Location, and Back use the built-in net/http adapter automatically.
type ResponseAdapter interface {
	SetHeader(name, value string)
	AddHeader(name, value string)
	HeaderValues(name string) []string
	WriteStatus(code int)
	Write(p []byte) (int, error)
}

// SessionAdapter is the framework-agnostic counterpart to SessionBridge for frameworks that
// do not expose a *http.Request.
type SessionAdapter interface {
	PullFlash(req *Request) map[string]any
	PullErrors(req *Request) any
}

// Logger is an optional structured logging contract (defaults to slog.Default()).
type Logger interface {
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type httpRequestAdapter struct {
	r *http.Request
}

// NewHTTPRequest wraps a standard *http.Request as a RequestAdapter.
func NewHTTPRequest(r *http.Request) RequestAdapter {
	return httpRequestAdapter{r: r}
}

func (a httpRequestAdapter) Context() context.Context  { return a.r.Context() }
func (a httpRequestAdapter) Method() string            { return a.r.Method }
func (a httpRequestAdapter) Path() string              { return a.r.URL.Path }
func (a httpRequestAdapter) RequestURI() string        { return a.r.URL.RequestURI() }
func (a httpRequestAdapter) Host() string              { return a.r.Host }
func (a httpRequestAdapter) IsTLS() bool               { return a.r.TLS != nil }
func (a httpRequestAdapter) Header(name string) string { return a.r.Header.Get(name) }

type httpResponseAdapter struct {
	w http.ResponseWriter
}

// NewHTTPResponse wraps a standard http.ResponseWriter as a ResponseAdapter.
func NewHTTPResponse(w http.ResponseWriter) ResponseAdapter {
	return httpResponseAdapter{w: w}
}

func (a httpResponseAdapter) SetHeader(name, value string) { a.w.Header().Set(name, value) }
func (a httpResponseAdapter) AddHeader(name, value string) { a.w.Header().Add(name, value) }
func (a httpResponseAdapter) HeaderValues(name string) []string {
	return a.w.Header().Values(name)
}
func (a httpResponseAdapter) WriteStatus(code int)        { a.w.WriteHeader(code) }
func (a httpResponseAdapter) Write(p []byte) (int, error) { return a.w.Write(p) }

func defaultLogger() Logger { return slog.Default() }
