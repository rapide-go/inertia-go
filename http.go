package inertia

import (
	"context"
	"net/http"
)

type ctxKeyType struct{}

// Middleware is a standard net/http middleware usable with http.ServeMux, Chi, Echo, etc.
// It checks asset version mismatches (409), injects *Inertia into r.Context(),
// adds Vary: X-Inertia, and redirects empty 200 Inertia visits back.
func Middleware(cfg *Config) func(http.Handler) http.Handler {
	if cfg == nil {
		cfg = NewConfig()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			req := WrapRequest(r)
			if ApplyBefore(w, req, cfg) {
				return
			}

			in := New(cfg, req)
			rec := &statusTracker{ResponseWriter: w}
			r = r.WithContext(context.WithValue(r.Context(), ctxKeyType{}, in))

			next.ServeHTTP(rec, r)
			EnsureVary(w.Header())

			if req.IsInertia() && !rec.written {
				in.Back(w)
			}
		})
	}
}

type statusTracker struct {
	http.ResponseWriter
	written bool
}

func (s *statusTracker) WriteHeader(code int) {
	s.written = true
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusTracker) Write(p []byte) (int, error) {
	s.written = true
	return s.ResponseWriter.Write(p)
}

func (s *statusTracker) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

// FromContext retrieves the *Inertia handle injected by Middleware, or returns nil.
func FromContext(ctx context.Context) *Inertia {
	if v, ok := ctx.Value(ctxKeyType{}).(*Inertia); ok {
		return v
	}
	return nil
}

// From retrieves the *Inertia handle for r, creating a fallback handle if Middleware wasn't used.
func From(r *http.Request, fallback ...*Config) *Inertia {
	if in := FromContext(r.Context()); in != nil {
		return in
	}
	var cfg *Config
	if len(fallback) > 0 {
		cfg = fallback[0]
	}
	return New(cfg, WrapRequest(r))
}

// Render renders an Inertia page directly to a standard net/http ResponseWriter.
func Render(w http.ResponseWriter, r *http.Request, component string, props Props) error {
	return From(r).Render(component, props).Send(w)
}

// RenderStruct renders a strongly-typed Go struct T as an Inertia page's props.
func RenderStruct[T any](w http.ResponseWriter, r *http.Request, component string, props T) error {
	m, err := StructToProps(props)
	if err != nil {
		return err
	}
	return From(r).Render(component, m).Send(w)
}

// TypedPage binds an Inertia component name to a strongly-typed Go props struct P.
type TypedPage[P any] struct {
	Component string
}

// DefinePage declares a compile-time typed Inertia page for component.
func DefinePage[P any](component string) TypedPage[P] {
	return TypedPage[P]{Component: component}
}

// Render writes the TypedPage to a standard http.ResponseWriter.
func (tp TypedPage[P]) Render(w http.ResponseWriter, r *http.Request, props P) error {
	return RenderStruct(w, r, tp.Component, props)
}
