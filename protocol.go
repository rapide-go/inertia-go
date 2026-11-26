package inertia

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// ApplyBefore checks asset version mismatches on Inertia GET visits.
// Returns true if it wrote a 409 Conflict response and the handler should be skipped.
func ApplyBefore(w http.ResponseWriter, req *Request, cfg *Config) bool {
	return ApplyBeforeTo(NewHTTPResponse(w), req, cfg)
}

// ApplyBeforeTo is the framework-agnostic counterpart to ApplyBefore operating on ResponseAdapter.
func ApplyBeforeTo(res ResponseAdapter, req *Request, cfg *Config) bool {
	if !req.IsInertia() || req.Method() != http.MethodGet {
		return false
	}
	current := cfg.CurrentVersion()
	if req.Version() == current {
		return false
	}
	EnsureVaryOn(res)
	if safe := sanitizeHeaderURL(req.FullURL()); safe != "" {
		res.SetHeader(HeaderLocation, safe)
	}
	if current != "" {
		res.SetHeader(HeaderVersion, current)
	}
	res.WriteStatus(http.StatusConflict)
	return true
}

// EnsureVary appends `Vary: X-Inertia` unless already present.
func EnsureVary(h http.Header) {
	for _, v := range h.Values("Vary") {
		for part := range strings.SplitSeq(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), HeaderInertia) {
				return
			}
		}
	}
	h.Add("Vary", HeaderInertia)
}

// EnsureVaryOn appends `Vary: X-Inertia` on a ResponseAdapter unless already present.
func EnsureVaryOn(res ResponseAdapter) {
	for _, v := range res.HeaderValues("Vary") {
		for part := range strings.SplitSeq(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), HeaderInertia) {
				return
			}
		}
	}
	res.AddHeader("Vary", HeaderInertia)
}

// AdjustRedirectStatus converts 302 Found into 303 See Other after PUT, PATCH, DELETE, or QUERY
// Inertia visits so browsers follow the redirect with GET.
func AdjustRedirectStatus(req *Request, status int) int {
	if !req.IsInertia() || status != http.StatusFound {
		return status
	}
	switch req.Method() {
	case http.MethodPut, http.MethodPatch, http.MethodDelete, "QUERY":
		return http.StatusSeeOther
	default:
		return status
	}
}

// WriteLocation sends a full-page external/hard redirect:
// 409 Conflict + X-Inertia-Location for Inertia visits, or standard 302 Found otherwise.
func WriteLocation(w http.ResponseWriter, req *Request, target string) {
	WriteLocationTo(NewHTTPResponse(w), req, target)
}

// WriteLocationTo is the framework-agnostic counterpart to WriteLocation operating on ResponseAdapter.
func WriteLocationTo(res ResponseAdapter, req *Request, target string) {
	safe := sanitizeHeaderURL(target)
	if safe == "" {
		slog.Error("inertia: refused invalid redirect URL", "url", target)
		res.WriteStatus(http.StatusInternalServerError)
		return
	}
	EnsureVaryOn(res)
	if req.IsInertia() {
		res.SetHeader(HeaderLocation, safe)
		res.WriteStatus(http.StatusConflict)
		return
	}
	res.SetHeader("Location", safe)
	res.WriteStatus(http.StatusFound)
}

// WriteRedirect sends an Inertia-aware redirect:
//   - Converts 302 -> 303 on PUT/PATCH/DELETE/QUERY
//   - Converts fragment redirects (#section) into 409 + X-Inertia-Redirect (since fetch drops fragments)
func WriteRedirect(w http.ResponseWriter, req *Request, target string) {
	WriteRedirectTo(NewHTTPResponse(w), req, target)
}

// WriteRedirectTo is the framework-agnostic counterpart to WriteRedirect operating on ResponseAdapter.
func WriteRedirectTo(res ResponseAdapter, req *Request, target string) {
	safe := sanitizeHeaderURL(target)
	if safe == "" {
		slog.Error("inertia: refused invalid redirect target", "target", target)
		res.WriteStatus(http.StatusInternalServerError)
		return
	}
	EnsureVaryOn(res)
	if req.IsInertia() && !req.IsPrefetch() && strings.Contains(safe, "#") {
		res.SetHeader(HeaderRedirect, safe)
		res.WriteStatus(http.StatusConflict)
		return
	}
	status := AdjustRedirectStatus(req, http.StatusFound)
	res.SetHeader("Location", safe)
	res.WriteStatus(status)
}

// sanitizeHeaderURL rejects control characters and non-HTTP(S) schemes (such as javascript: or data:)
// to prevent HTTP header injection and XSS via redirect targets.
func sanitizeHeaderURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" || hasControlChar(u) {
		return ""
	}
	// Relative paths must start with a single '/' (reject protocol-relative '//evil.com' or '/\evil.com').
	if strings.HasPrefix(u, "/") {
		if strings.HasPrefix(u, "//") || strings.HasPrefix(u, "/\\") {
			return ""
		}
		return u
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return ""
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
		if parsed.Host == "" {
			return ""
		}
		return u
	default:
		return ""
	}
}

// safeBackURL validates that the request's Referer header is same-origin (or a safe relative path),
// returning "/" when missing, malformed, or cross-origin to prevent open redirects.
func safeBackURL(req *Request) string {
	ref := sanitizeHeaderURL(req.Referer())
	if ref == "" {
		return "/"
	}
	if strings.HasPrefix(ref, "/") {
		return ref
	}
	parsed, err := url.Parse(ref)
	if err != nil || parsed.Host == "" {
		return "/"
	}
	reqHost := req.Host()
	if reqHost == "" || !strings.EqualFold(parsed.Host, reqHost) {
		return "/"
	}
	return ref
}

func isHTTPURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" || hasControlChar(u) {
		return false
	}
	parsed, err := url.Parse(u)
	if err != nil || parsed.Host == "" {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	return scheme == "http" || scheme == "https"
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}
