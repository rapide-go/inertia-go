package inertia

import "net/http"

// SessionBridge lets any session library (Rapide, SCS, Gorilla, etc.) supply one-time
// flash data and validation errors to Inertia without coupling inertia-go to any framework.
type SessionBridge interface {
	PullFlash(r *http.Request) map[string]any
	PullErrors(r *http.Request) any
}

// Config holds application-wide Inertia settings (version, root view, shared props, SSR, history).
type Config struct {
	version        func() string
	rootView       RootView
	share          func(req *Request) Props
	ssr            Gateway
	session        SessionBridge
	sessionAdapter SessionAdapter
	logger         Logger
	encryptHistory bool
	pageID         string
}

// NewConfig creates a Config with sensible defaults and applies any functional Options.
func NewConfig(opts ...Option) *Config {
	cfg := &Config{
		version:  func() string { return "1" },
		rootView: DefaultRootView,
		pageID:   "app",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cfg)
		}
	}
	return cfg
}

// Version sets a static asset version string.
func (c *Config) Version(v string) *Config {
	c.version = func() string { return v }
	return c
}

// VersionFunc sets a dynamic asset version resolver (e.g. hashing Vite manifest.json).
func (c *Config) VersionFunc(fn func() string) *Config {
	if fn != nil {
		c.version = fn
	}
	return c
}

// RootView configures the HTML template renderer for initial page loads.
func (c *Config) RootView(fn RootView) *Config {
	if fn != nil {
		c.rootView = fn
	}
	return c
}

// Share registers a callback that supplies shared props on every render.
func (c *Config) Share(fn func(req *Request) Props) *Config {
	c.share = fn
	return c
}

// SSR attaches a server-side rendering Gateway (such as NewHttpGateway()).
func (c *Config) SSR(gw Gateway) *Config {
	c.ssr = gw
	return c
}

// Session attaches a SessionBridge for pulling flashed data and validation errors.
func (c *Config) Session(bridge SessionBridge) *Config {
	c.session = bridge
	return c
}

// SessionAdapter attaches a framework-agnostic SessionAdapter for non-net/http frameworks.
func (c *Config) SessionAdapter(adapter SessionAdapter) *Config {
	c.sessionAdapter = adapter
	return c
}

// Logger overrides the logger used for SSR/protocol/prop warnings and errors (defaults to slog.Default()).
func (c *Config) Logger(l Logger) *Config {
	c.logger = l
	return c
}

func (c *Config) log() Logger {
	if c != nil && c.logger != nil {
		return c.logger
	}
	return defaultLogger()
}

// EncryptHistory enables Inertia history encryption globally by default.
func (c *Config) EncryptHistory(enabled bool) *Config {
	c.encryptHistory = enabled
	return c
}

// PageID overrides the root mount element ID (defaults to "app").
func (c *Config) PageID(id string) *Config {
	if id != "" {
		c.pageID = id
	}
	return c
}

// CurrentVersion evaluates and returns the active asset version string.
func (c *Config) CurrentVersion() string {
	if c.version == nil {
		return ""
	}
	return c.version()
}
