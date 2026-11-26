package inertia

import (
	"context"
	"net/http"
	"slices"
	"strings"
)

// Request inspects Inertia v3 protocol headers on an incoming request (backed by net/http
// by default, or any custom RequestAdapter via WrapAdapter).
type Request struct {
	raw     *http.Request
	adapter RequestAdapter
}

// WrapRequest wraps a standard *http.Request for Inertia protocol inspection.
func WrapRequest(r *http.Request) *Request {
	return &Request{raw: r, adapter: NewHTTPRequest(r)}
}

// WrapAdapter wraps a framework-agnostic RequestAdapter (e.g. Fiber/fasthttp) for Inertia protocol inspection.
func WrapAdapter(adapter RequestAdapter) *Request {
	return &Request{adapter: adapter}
}

// Raw returns the underlying *http.Request, or nil when constructed via WrapAdapter.
func (r *Request) Raw() *http.Request { return r.raw }

// Context returns the request context.Context.
func (r *Request) Context() context.Context {
	if r.adapter != nil {
		if ctx := r.adapter.Context(); ctx != nil {
			return ctx
		}
	}
	return context.Background()
}

func (r *Request) Method() string         { return r.adapter.Method() }
func (r *Request) Path() string           { return r.adapter.Path() }
func (r *Request) URL() string            { return r.adapter.RequestURI() }
func (r *Request) Host() string           { return r.adapter.Host() }
func (r *Request) Header(k string) string { return r.adapter.Header(k) }
func (r *Request) Referer() string        { return r.adapter.Header("Referer") }
func (r *Request) Version() string        { return r.adapter.Header(HeaderVersion) }
func (r *Request) ErrorBag() string       { return r.adapter.Header(HeaderErrorBag) }
func (r *Request) MergeIntent() string    { return r.adapter.Header(HeaderInfiniteScrollMergeIntent) }

// IsInertia reports whether this request is an Inertia XHR/fetch visit.
func (r *Request) IsInertia() bool {
	return strings.EqualFold(r.adapter.Header(HeaderInertia), "true")
}

// IsPrefetch reports whether the client is prefetching this page.
func (r *Request) IsPrefetch() bool {
	return strings.EqualFold(r.adapter.Header(HeaderPurpose), "prefetch")
}

// IsPartial reports whether this request is a partial reload for the given component.
func (r *Request) IsPartial(component string) bool {
	return r.IsInertia() && r.adapter.Header(HeaderPartialComponent) == component
}

// PartialOnly returns the requested prop paths from X-Inertia-Partial-Data.
func (r *Request) PartialOnly() []string {
	return splitHeader(r.adapter.Header(HeaderPartialOnly))
}

// PartialExcept returns the excluded prop paths from X-Inertia-Partial-Except.
func (r *Request) PartialExcept() []string {
	return splitHeader(r.adapter.Header(HeaderPartialExcept))
}

// ResetProps returns prop paths whose client-side merge state should be reset.
func (r *Request) ResetProps() []string {
	return splitHeader(r.adapter.Header(HeaderReset))
}

// ExceptOnceProps returns once-prop keys the client already has cached.
func (r *Request) ExceptOnceProps() []string {
	return splitHeader(r.adapter.Header(HeaderExceptOnceProps))
}

// HasReset reports whether path is listed in X-Inertia-Reset.
func (r *Request) HasReset(path string) bool {
	return slices.Contains(r.ResetProps(), path)
}

// ClientHasOnce reports whether the client already cached the given once key.
func (r *Request) ClientHasOnce(key string) bool {
	return slices.Contains(r.ExceptOnceProps(), key)
}

// FullURL reconstructs the full URL (scheme + host + request URI) for 409 Location headers,
// falling back to the relative RequestURI if Host is empty or malformed.
func (r *Request) FullURL() string {
	scheme := "http"
	if r.adapter.IsTLS() || strings.EqualFold(r.adapter.Header("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := strings.TrimSpace(r.adapter.Host())
	if host == "" || hasControlChar(host) || strings.ContainsAny(host, " \t@/\\") {
		return r.URL()
	}
	return scheme + "://" + host + r.URL()
}

const maxHeaderItems = 256

func splitHeader(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
			if len(out) >= maxHeaderItems {
				break
			}
		}
	}
	return out
}
