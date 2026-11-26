# github.com/rapide-go/inertia-go-go

**Framework-agnostic, zero-dependency, security-hardened Inertia.js v3 server adapter for Go 1.27+.**

Works out of the box with Go's standard `net/http` (`http.ServeMux`, Chi, Echo, Gin, [Rapide](https://github.com/rapide-go/rapide)) — and provides optional framework-agnostic contracts (`RequestAdapter`, `ResponseAdapter`, `SessionAdapter`, `Logger`) for non-`net/http` engines like Fiber/fasthttp.

---

## Features

- **Zero external dependencies** — 100% Go standard library.
- **Full Inertia.js v3 protocol** — Partial reloads (`only`/`except` + dot paths), deferred props & parallel groups, `.Rescue()`, optional/lazy props, always props, once props (`.OnceAs`, `.Until`, `.Fresh`), merge/prepend/deep-merge/match-on, infinite scroll (`Scroll` / `ScrollWith`), live props (`Live` / `BroadcastProps`), history encryption, flash data, `409` asset version conflicts, `303` mutation redirects, fragment redirects, and `Vary: X-Inertia`.
- **Concurrent sibling prop resolution** — Independent prop callbacks execute concurrently with automatic panic recovery and sibling context cancellation.
- **Generics-powered DX** — `Lazy[T]`, `Defer[T]`, `Optional[T]`, `Once[T]`, `Scroll[T]`, `Live[T]`, `RenderStruct[T]`, and compile-time `DefinePage[P]`.
- **Optional framework contracts** — Zero-config `net/http` by default; implement `RequestAdapter` / `ResponseAdapter` / `SessionAdapter` / `Logger` only when integrating non-`net/http` frameworks.
- **Built-in SSR & Vite helpers** — `NewHttpGateway()` (Vite dev `/__inertia_ssr` + production `/render` + `/health` + graceful CSR fallback), `VersionFromFile`, and `ViteTags`.
- **Hardened by default** — Open-redirect protection on `Back`, `javascript:`/`data:`/CRLF redirect blocking, HTML5 `<script>` breakout escaping, SSRF redirect blocking, Vite path-traversal filtering, and header/depth DoS caps.

---

## Installation

```bash
go get github.com/rapide-go/inertia-go-go@v0.1.0
```

---

## Quick Start (`net/http`)

```go
package main

import (
    "context"
    "net/http"

    "github.com/rapide-go/inertia-go-go"
)

func main() {
    cfg := inertia.NewConfig(
        inertia.WithVersionFile("public/build/manifest.json", false),
        inertia.WithSSR(inertia.NewHttpGateway().WithHotFile("public/hot")),
        inertia.WithShare(func(req *inertia.Request) inertia.Props {
            return inertia.Props{
                "appName": "My Go App",
            }
        }),
    )

    mux := http.NewServeMux()
    mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
        _ = inertia.Render(w, r, "Home", inertia.Props{
            "greeting": "Hello from Rapide Inertia!",
            "stats": inertia.Defer(func(ctx context.Context) (map[string]int, error) {
                return map[string]int{"users": 42}, nil
            }).Group("metrics").Rescue(),
        })
    })

    _ = http.ListenAndServe(":8080", inertia.Middleware(cfg)(mux))
}
```

### Compile-Time Typed Pages (`DefinePage[P]`)

```go
type UserShowProps struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

var UserShowPage = inertia.DefinePage[UserShowProps]("Users/Show")

mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
    _ = UserShowPage.Render(w, r, UserShowProps{
        Name:  "Ada Lovelace",
        Email: "ada@example.com",
    })
})
```

---

## Configuration Options

Configure `*inertia.Config` via functional options or fluent builder methods:

| Option | Builder Method | Description |
| :--- | :--- | :--- |
| `WithVersion(v)` | `.Version(v)` | Static asset version string |
| `WithVersionFile(path, watch)` | `.VersionFunc(fn)` | SHA-256 hash of a Vite manifest file (`watch=false` caches once) |
| `WithRootView(fn)` | `.RootView(fn)` | Custom HTML5 document shell for initial page visits |
| `WithShare(fn)` | `.Share(fn)` | Global shared props callback executed on every render |
| `WithSSR(gw)` | `.SSR(gw)` | Server-side rendering `Gateway` (e.g. `NewHttpGateway()`) |
| `WithSession(bridge)` | `.Session(bridge)` | `net/http` `SessionBridge` for flash & validation errors |
| `WithSessionAdapter(adapter)` | `.SessionAdapter(adapter)` | Framework-agnostic `SessionAdapter` for non-`net/http` frameworks |
| `WithLogger(l)` | `.Logger(l)` | Custom `Logger` (defaults to `slog.Default()`) |
| `WithEncryptHistory(bool)` | `.EncryptHistory(bool)` | Enable client-side history encryption globally |
| `WithPageID(id)` | `.PageID(id)` | Root mount element ID (defaults to `"app"`) |

---

## Inertia v3 Props

| Constructor | Behavior |
| :--- | :--- |
| `Value(v)` | Eager prop included on full visits and matching partial reloads |
| `Always(v)` | Always included — even on partial reloads that omit it |
| `Lazy(fn)` / `LazyFunc(fn)` | Evaluated lazily (concurrently with sibling callbacks) |
| `Optional(fn)` | Excluded on initial load; evaluated only when explicitly requested in a partial reload |
| `Defer(fn)` / `DeferFunc(fn)` | Deferred until after initial page render; chain `.Group("name")` and `.Rescue()` |
| `Once(fn)` / `OnceValue(v)` | Cached client-side across visits; chain `.OnceAs(key)`, `.Until(ttl)`, `.Fresh()` |
| `Merge(v)` / `Prepend(v)` / `DeepMerge(v)` | Client-side array/object merging; chain `.MatchOn("id")` |
| `Scroll(page)` / `ScrollWith(fn)` | Infinite scroll metadata for `<InfiniteScroll>` (`ProvidesScrollMetadata`) |
| `Live(v, listeners...)` | Auto-reloads when matching broadcast events fire (`NewLiveListener`, `PublicChannel`, `PrivateChannel`) |
| `Nested(props)` | Nested prop group supporting dot-notation partial reloads (e.g. `user.profile`) |

---

## Fluent Responses & Redirects

```go
in := inertia.From(r)

// Fluent response customization
_ = in.Render("Posts/Show", inertia.Props{"post": post}).
    With("comments", inertia.Defer(loadComments)).
    WithViewData("title", post.Title).
    WithHeader("X-Custom", "1").
    Flash("status", "Saved!").
    EncryptHistory(true).
    Status(http.StatusOK).
    Send(w)

// Inertia-aware redirects:
in.Redirect(w, "/posts/1")          // 303 on PUT/PATCH/DELETE/QUERY; 409 + X-Inertia-Redirect for #fragments
in.Location(w, "https://stripe.com") // 409 + X-Inertia-Location for hard/external redirects
in.Back(w)                           // Safe same-origin Referer redirect (falls back to "/" on cross-origin)
```

---

## Server-Side Rendering (SSR) & Vite

```go
gw := inertia.NewHttpGateway().
    WithURL("http://127.0.0.1:13714").
    WithHotFile("public/hot").
    WithBundle("bootstrap/ssr/ssr.js").
    WithWatch(false).
    WithExcept("/admin/*", "/_watch")

// Check SSR server health:
ok := gw.IsHealthy(ctx)
```

Emit Vite dev/production asset tags in your `RootView`:

```go
tags := inertia.ViteTags("public/build/manifest.json", "public/hot", "resources/js/app.js")
```

---

## Optional Framework-Agnostic Contracts

`net/http` is the zero-config default — you never need adapters unless integrating a non-`net/http` engine (like Fiber/fasthttp):

```go
type RequestAdapter interface {
    Context() context.Context
    Method() string
    Path() string
    RequestURI() string
    Host() string
    IsTLS() bool
    Header(name string) string
}

type ResponseAdapter interface {
    SetHeader(name, value string)
    AddHeader(name, value string)
    HeaderValues(name string) []string
    WriteStatus(code int)
    Write(p []byte) (int, error)
}
```

Use `WrapAdapter`, `ApplyBeforeTo`, `SendTo`, `RedirectTo`, `LocationTo`, and `BackTo`:

```go
req := inertia.WrapAdapter(myReqAdapter)
if inertia.ApplyBeforeTo(myResAdapter, req, cfg) {
    return nil
}
return inertia.New(cfg, req).Render("Dashboard", props).SendTo(myResAdapter)
```

---

## Security Hardening

- **Open-redirect protection:** `Back` / `BackTo` validate `Referer` is same-origin or a safe relative path, falling back to `"/"`.
- **Redirect & header injection protection:** Rejects ASCII control characters, `//` / `/\`, and non-HTTP(S) schemes (`javascript:`, `data:`, `vbscript:`); validates `Host` in `FullURL()`; rejects control chars in `WithHeader`.
- **HTML5 script breakout protection:** Escapes `</`, `<!--`, `\u2028`, and `\u2029` inside embedded `<script type="application/json">` page payloads.
- **SSRF & asset hardening:** Default SSR HTTP client disables HTTP redirects (`http.ErrUseLastResponse`); `HotFile` URLs must be `http`/`https`; `ViteTags` rejects `..` path traversal in manifest entries.
- **DoS caps:** Caps comma-separated protocol header lists (`256` items) and dot-key nesting depth (`16` levels).

---

## Using with Rapide

The [Rapide](https://github.com/rapide-go/rapide) framework includes a first-class integration at `github.com/rapide-go/rapide/http/inertia` providing `inertia.Provider`, `inertia.ShareAuth[U]`, `inertia.Live` + `inertia.LiveOnEvent[E]` (real-time SSE partial reloads via `/_inertia/live`), `ScrollFromPage`, and automatic validation error flashing.

---

## License

MIT — see [LICENSE](LICENSE).
