package inertia

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const maxSSRResponseBytes int64 = 10 << 20 // 10 MiB cap to protect against runaway SSR output

// defaultSSRClient reuses connections and blocks HTTP redirects to prevent SSRF redirect chains.
var defaultSSRClient = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// Rendered holds server-side rendered `<head>` tags and `<body>` markup returned by an SSR Gateway.
type Rendered struct {
	Head []string `json:"head"`
	Body string   `json:"body"`
}

// Gateway renders an Inertia Page on the server. Returning nil falls back cleanly to CSR.
type Gateway interface {
	Dispatch(ctx context.Context, page *Page, req *Request) *Rendered
}

// HttpGateway renders pages through a Vite dev server (`/__inertia_ssr`) when HotFile exists,
// or through a production Node/Bun SSR server (`/render`), matching Inertia SSR.
type HttpGateway struct {
	URL     string
	HotFile string
	Bundle  string
	Watch   bool
	Except  []string
	Enabled bool
	Client  *http.Client

	warned       atomic.Bool
	hotOnce      sync.Once
	cachedHot    string
	bundleOnce   sync.Once
	cachedBundle bool
}

// NewHttpGateway creates an HttpGateway targeting the default Inertia SSR port (127.0.0.1:13714).
func NewHttpGateway() *HttpGateway {
	return &HttpGateway{
		URL:     "http://127.0.0.1:13714",
		Watch:   true,
		Enabled: true,
		Client:  defaultSSRClient,
	}
}

func (g *HttpGateway) WithURL(u string) *HttpGateway {
	g.URL = strings.TrimRight(u, "/")
	return g
}

func (g *HttpGateway) WithHotFile(path string) *HttpGateway {
	g.HotFile = path
	return g
}

func (g *HttpGateway) WithBundle(path string) *HttpGateway {
	g.Bundle = path
	return g
}

// WithWatch controls whether HotFile and Bundle are re-checked on every request (true for dev, false for prod).
func (g *HttpGateway) WithWatch(watch bool) *HttpGateway {
	g.Watch = watch
	return g
}

func (g *HttpGateway) WithExcept(patterns ...string) *HttpGateway {
	g.Except = append(g.Except, patterns...)
	return g
}

// IsHealthy checks the production SSR server's `/health` endpoint.
func (g *HttpGateway) IsHealthy(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(g.URL, "/")+"/health", nil)
	if err != nil {
		return false
	}
	resp, err := g.httpClient().Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// Dispatch posts the Page JSON to the SSR endpoint, falling back to nil (CSR) on any error.
func (g *HttpGateway) Dispatch(ctx context.Context, page *Page, req *Request) *Rendered {
	endpoint := g.endpoint(req.Path())
	if endpoint == "" {
		return nil
	}

	payload, err := json.Marshal(page)
	if err != nil {
		return nil
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient().Do(httpReq)
	if err != nil {
		if !g.warned.Swap(true) {
			slog.Warn("inertia: SSR server unreachable; falling back to client-side rendering", "url", endpoint, "error", err)
		}
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Error("inertia: SSR render failed; falling back to CSR", "url", endpoint, "status", resp.StatusCode)
		return nil
	}

	var out *Rendered
	limited := io.LimitReader(resp.Body, maxSSRResponseBytes)
	if err := json.NewDecoder(limited).Decode(&out); err != nil {
		slog.Error("inertia: invalid SSR JSON response; falling back to CSR", "url", endpoint, "error", err)
		return nil
	}
	return out
}

func (g *HttpGateway) httpClient() *http.Client {
	if g.Client != nil {
		return g.Client
	}
	return defaultSSRClient
}

func (g *HttpGateway) endpoint(path string) string {
	if !g.Enabled || g.isExcluded(path) {
		return ""
	}
	if hot := g.readHot(); hot != "" {
		return hot + "/__inertia_ssr"
	}
	if g.Bundle != "" && !g.bundleExists() {
		return ""
	}
	return strings.TrimRight(g.URL, "/") + "/render"
}

func (g *HttpGateway) readHot() string {
	if g.HotFile == "" {
		return ""
	}
	read := func() string {
		raw, err := os.ReadFile(g.HotFile)
		if err != nil {
			return ""
		}
		u := strings.TrimRight(strings.TrimSpace(string(raw)), "/")
		if !isHTTPURL(u) {
			return ""
		}
		return u
	}
	if g.Watch {
		return read()
	}
	g.hotOnce.Do(func() { g.cachedHot = read() })
	return g.cachedHot
}

func (g *HttpGateway) bundleExists() bool {
	check := func() bool {
		_, err := os.Stat(g.Bundle)
		return err == nil
	}
	if g.Watch {
		return check()
	}
	g.bundleOnce.Do(func() { g.cachedBundle = check() })
	return g.cachedBundle
}

func (g *HttpGateway) isExcluded(path string) bool {
	p := strings.TrimLeft(path, "/")
	for _, pat := range g.Except {
		pat = strings.TrimLeft(pat, "/")
		if prefix, ok := strings.CutSuffix(pat, "*"); ok {
			if strings.HasPrefix(p, prefix) {
				return true
			}
		} else if p == pat {
			return true
		}
	}
	return false
}
