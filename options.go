package inertia

// Option configures a *Config using the idiomatic Go functional options pattern.
type Option func(*Config)

// WithVersion sets a static asset version string.
func WithVersion(v string) Option {
	return func(c *Config) { c.Version(v) }
}

// WithVersionFile hashes a build manifest file (e.g. "public/build/manifest.json") as the asset version.
func WithVersionFile(path string, watch bool) Option {
	return func(c *Config) { c.VersionFunc(VersionFromFile(path, watch)) }
}

// WithRootView configures the HTML root view renderer.
func WithRootView(fn RootView) Option {
	return func(c *Config) { c.RootView(fn) }
}

// WithShare registers a global shared-props callback.
func WithShare(fn func(req *Request) Props) Option {
	return func(c *Config) { c.Share(fn) }
}

// WithSSR enables server-side rendering via the provided Gateway.
func WithSSR(gw Gateway) Option {
	return func(c *Config) { c.SSR(gw) }
}

// WithSession attaches a SessionBridge for flash data & validation error bags.
func WithSession(bridge SessionBridge) Option {
	return func(c *Config) { c.Session(bridge) }
}

// WithSessionAdapter attaches a framework-agnostic SessionAdapter for flash data & validation error bags.
func WithSessionAdapter(adapter SessionAdapter) Option {
	return func(c *Config) { c.SessionAdapter(adapter) }
}

// WithLogger attaches a custom Logger (defaults to slog.Default()).
func WithLogger(l Logger) Option {
	return func(c *Config) { c.Logger(l) }
}

// WithEncryptHistory enables history encryption globally.
func WithEncryptHistory(enabled bool) Option {
	return func(c *Config) { c.EncryptHistory(enabled) }
}

// WithPageID overrides the root mount element ID (defaults to "app").
func WithPageID(id string) Option {
	return func(c *Config) { c.PageID(id) }
}
