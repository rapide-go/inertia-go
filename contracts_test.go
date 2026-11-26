package inertia

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

type fakeReqAdapter struct {
	method  string
	path    string
	uri     string
	host    string
	headers map[string]string
}

func (f *fakeReqAdapter) Context() context.Context  { return context.Background() }
func (f *fakeReqAdapter) Method() string            { return f.method }
func (f *fakeReqAdapter) Path() string              { return f.path }
func (f *fakeReqAdapter) RequestURI() string        { return f.uri }
func (f *fakeReqAdapter) Host() string              { return f.host }
func (f *fakeReqAdapter) IsTLS() bool               { return true }
func (f *fakeReqAdapter) Header(name string) string { return f.headers[name] }

type fakeResAdapter struct {
	status  int
	headers map[string][]string
	body    bytes.Buffer
}

func newFakeResAdapter() *fakeResAdapter {
	return &fakeResAdapter{headers: map[string][]string{}}
}

func (f *fakeResAdapter) SetHeader(name, value string) { f.headers[name] = []string{value} }
func (f *fakeResAdapter) AddHeader(name, value string) {
	f.headers[name] = append(f.headers[name], value)
}
func (f *fakeResAdapter) HeaderValues(name string) []string { return f.headers[name] }
func (f *fakeResAdapter) WriteStatus(code int)              { f.status = code }
func (f *fakeResAdapter) Write(p []byte) (int, error)       { return f.body.Write(p) }

type fakeSessionAdapter struct{}

func (fakeSessionAdapter) PullFlash(_ *Request) map[string]any {
	return map[string]any{"status": "saved"}
}
func (fakeSessionAdapter) PullErrors(_ *Request) any { return nil }

func TestFrameworkAgnosticAdapters(t *testing.T) {
	cfg := NewConfig(
		WithVersion("v2"),
		WithSessionAdapter(fakeSessionAdapter{}),
	)

	// 1. Version mismatch -> 409 Conflict via ApplyBeforeTo
	reqOld := WrapAdapter(&fakeReqAdapter{
		method: http.MethodGet,
		path:   "/dashboard",
		uri:    "/dashboard",
		host:   "example.com",
		headers: map[string]string{
			HeaderInertia: "true",
			HeaderVersion: "v1",
		},
	})
	resOld := newFakeResAdapter()
	if !ApplyBeforeTo(resOld, reqOld, cfg) {
		t.Fatal("expected ApplyBeforeTo to short-circuit on version mismatch")
	}
	if resOld.status != http.StatusConflict {
		t.Fatalf("status = %d, want 409", resOld.status)
	}

	// 2. Full Inertia JSON render via SendTo with zero net/http Request/ResponseWriter
	req := WrapAdapter(&fakeReqAdapter{
		method: http.MethodGet,
		path:   "/dashboard",
		uri:    "/dashboard",
		host:   "example.com",
		headers: map[string]string{
			HeaderInertia: "true",
			HeaderVersion: "v2",
		},
	})
	res := newFakeResAdapter()
	in := New(cfg, req)
	if err := in.Render("Dashboard", Props{"count": 7}).SendTo(res); err != nil {
		t.Fatalf("SendTo failed: %v", err)
	}
	if res.status != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.status)
	}
	var page Page
	if err := json.Unmarshal(res.body.Bytes(), &page); err != nil {
		t.Fatalf("unmarshal page: %v", err)
	}
	if page.Component != "Dashboard" || page.Version != "v2" {
		t.Fatalf("unexpected page: %+v", page)
	}
	if page.Flash["status"] != "saved" {
		t.Fatalf("expected flash from SessionAdapter, got %+v", page.Flash)
	}
}
