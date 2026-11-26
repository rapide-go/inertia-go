package inertia

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"
	"sync"
)

// VersionFromFile returns a version resolver that SHA-256 hashes a manifest file (such as Vite's
// `public/build/manifest.json`). When watch is false (production), the hash is computed once.
func VersionFromFile(path string, watch bool) func() string {
	var (
		once   sync.Once
		cached string
	)
	compute := func() string {
		raw, err := os.ReadFile(path)
		if err != nil {
			return "1"
		}
		sum := sha256.Sum256(raw)
		return hex.EncodeToString(sum[:8])
	}
	return func() string {
		if watch {
			return compute()
		}
		once.Do(func() { cached = compute() })
		return cached
	}
}

type viteManifestEntry struct {
	File string   `json:"file"`
	CSS  []string `json:"css"`
}

// ViteTags emits `<script>` and `<link>` tags for either the running Vite dev server (when hotFile exists)
// or the compiled production Vite manifest (manifestPath).
func ViteTags(manifestPath, hotFile string, entries ...string) string {
	if hotFile != "" {
		if raw, err := os.ReadFile(hotFile); err == nil {
			if devURL := strings.TrimRight(strings.TrimSpace(string(raw)), "/"); isHTTPURL(devURL) {
				var sb strings.Builder
				fmt.Fprintf(&sb, `<script type="module" src="%s/@vite/client"></script>`+"\n", html.EscapeString(devURL))
				for _, entry := range entries {
					e := strings.TrimLeft(entry, "/")
					if !isSafeAssetPath(e) {
						continue
					}
					fmt.Fprintf(&sb, `<script type="module" src="%s/%s"></script>`+"\n", html.EscapeString(devURL), html.EscapeString(e))
				}
				return sb.String()
			}
		}
	}

	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return ""
	}
	var manifest map[string]viteManifestEntry
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return ""
	}

	var sb strings.Builder
	for _, entry := range entries {
		item, ok := manifest[entry]
		if !ok {
			continue
		}
		for _, css := range item.CSS {
			if isSafeAssetPath(css) {
				fmt.Fprintf(&sb, `<link rel="stylesheet" href="/build/%s">`+"\n", html.EscapeString(css))
			}
		}
		if item.File != "" && isSafeAssetPath(item.File) {
			fmt.Fprintf(&sb, `<script type="module" src="/build/%s"></script>`+"\n", html.EscapeString(item.File))
		}
	}
	return sb.String()
}

func isSafeAssetPath(p string) bool {
	if p == "" || hasControlChar(p) || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == ".." {
			return false
		}
	}
	return true
}
