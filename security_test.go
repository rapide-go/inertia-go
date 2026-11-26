package inertia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackPreventsOpenRedirects(t *testing.T) {
	cases := []struct {
		name    string
		host    string
		referer string
		want    string
	}{
		{"cross-origin", "app.example.com", "https://evil.com/phish", "/"},
		{"protocol-relative", "app.example.com", "//evil.com/phish", "/"},
		{"javascript scheme", "app.example.com", "javascript:alert(1)", "/"},
		{"same-origin", "app.example.com", "https://app.example.com/posts/1", "https://app.example.com/posts/1"},
		{"relative path", "app.example.com", "/dashboard?tab=1", "/dashboard?tab=1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "https://"+tc.host+"/logout", nil)
			req.Host = tc.host
			req.Header.Set("Referer", tc.referer)
			w := httptest.NewRecorder()
			New(NewConfig(), WrapRequest(req)).Back(w)
			if got := w.Header().Get("Location"); got != tc.want {
				t.Fatalf("Location = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSanitizeHeaderURLRejectsDangerousTargets(t *testing.T) {
	bad := []string{
		"javascript:alert(1)",
		"DATA:text/html,<script>alert(1)</script>",
		"vbscript:msgbox(1)",
		"//evil.com/steal",
		"/\\evil.com",
		"/ok\r\nX-Injected: yes",
		"/ok\x00null",
	}
	for _, u := range bad {
		if got := sanitizeHeaderURL(u); got != "" {
			t.Errorf("sanitizeHeaderURL(%q) = %q, want empty", u, got)
		}
	}
	good := []string{"/", "/posts/1#comments", "https://example.com/login"}
	for _, u := range good {
		if got := sanitizeHeaderURL(u); got != u {
			t.Errorf("sanitizeHeaderURL(%q) = %q, want %q", u, got, u)
		}
	}
}

func TestBuildClientBodyEscapesScriptBreakout(t *testing.T) {
	page := &Page{
		Component: "Blog/Show",
		Props: map[string]any{
			"payload": "</script><!--\u2028\u2029",
		},
		URL:     "/posts/1",
		Version: "1",
	}
	body, err := buildClientBody("app", page)
	if err != nil {
		t.Fatalf("buildClientBody error: %v", err)
	}
	if strings.Contains(body, "</script><!--") || strings.Contains(body, "<!--") {
		t.Fatalf("unescaped breakout sequence in body: %s", body)
	}
	if strings.ContainsRune(body, '\u2028') || strings.ContainsRune(body, '\u2029') {
		t.Fatalf("unescaped JS line separator in body: %s", body)
	}
}

func TestFullURLRejectsMalformedHostAndSplitHeaderCaps(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/posts?a=1", nil)
	req.Host = "evil.com@app.local"
	if got := WrapRequest(req).FullURL(); got != "/posts?a=1" {
		t.Fatalf("expected fallback relative URI for malformed host, got %q", got)
	}

	many := strings.Repeat("a,", 500) + "z"
	if got := splitHeader(many); len(got) != maxHeaderItems {
		t.Fatalf("splitHeader len = %d, want cap %d", len(got), maxHeaderItems)
	}
}

func TestExpandDotKeysCapsDepth(t *testing.T) {
	deepKey := strings.Repeat("a.", maxPropDepth+5) + "leaf"
	out := expandDotKeys(Props{deepKey: 42})
	if out[deepKey] != 42 {
		t.Fatalf("expected over-depth key to remain unexpanded, got %#v", out)
	}
}

func TestViteTagsBlocksUnsafeURLsAndTraversal(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot")
	_ = os.WriteFile(hot, []byte("javascript:alert(1)"), 0o600)

	manifest := filepath.Join(dir, "manifest.json")
	_ = os.WriteFile(manifest, []byte(`{
		"app.js": {"file": "../evil.js", "css": ["../../bad.css", "assets/ok.css"]}
	}`), 0o600)

	tags := ViteTags(manifest, hot, "app.js")
	if strings.Contains(tags, "javascript:") || strings.Contains(tags, "..") {
		t.Fatalf("unsafe asset tags emitted: %s", tags)
	}
	if !strings.Contains(tags, "/build/assets/ok.css") {
		t.Fatalf("expected safe CSS tag to be emitted, got: %s", tags)
	}
}

func TestSSRGatewayBlocksRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer srv.Close()

	gw := NewHttpGateway().WithURL(srv.URL)
	req := WrapRequest(httptest.NewRequest(http.MethodGet, "/", nil))
	rendered := gw.Dispatch(context.Background(), &Page{Component: "Home"}, req)
	if rendered != nil {
		t.Fatalf("expected nil (CSR fallback) when SSR server redirects, got %+v", rendered)
	}
}
