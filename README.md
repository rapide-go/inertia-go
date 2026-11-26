# github.com/rapide-go/inertia-go

**Framework-agnostic, zero-dependency Inertia.js v3 server adapter for Go 1.27+.**

Works out of the box with Go's standard `net/http` (`http.ServeMux`, Chi, Echo, Gin, [Rapide](https://github.com/rapide-go/rapide)) — and provides optional framework-agnostic contracts (`RequestAdapter`, `ResponseAdapter`, `SessionAdapter`, `Logger`) for non-`net/http` engines like Fiber/fasthttp.

---

## Features

- **Zero external dependencies** — 100% Go standard library.
- **Full Inertia.js v3 protocol** — Partial reloads (`only`/`except` + dot paths), deferred props & parallel groups, `.Rescue()`, optional/lazy props, always props, once props (`.OnceAs`, `.Until`, `.Fresh`), merge/prepend/deep-merge/match-on, infinite scroll (`Scroll` / `ScrollWith`), live props (`Live` / `BroadcastProps`), history encryption, flash data, `409` asset version conflicts, `303` mutation redirects, fragment redirects, and `Vary: X-Inertia`.
- **Concurrent sibling prop resolution** — Independent prop callbacks run concurrently with automatic panic recovery and sibling context cancellation.
- **Generics-powered DX** — `Lazy[T]`, `Defer[T]`, `Optional[T]`, `Once[T]`, `Scroll[T]`, `Live[T]`, `RenderStruct[T]`, and compile-time `DefinePage[P]`.
- **Optional framework contracts** — Zero-config `net/http` by default; implement `RequestAdapter` / `ResponseAdapter` / `SessionAdapter` / `Logger` only when integrating non-`net/http` frameworks.
- **Built-in SSR & Vite helpers** — `NewHttpGateway()` (Vite dev `/__inertia_ssr` + production `/render` + `/health` + graceful CSR fallback), `VersionFromFile`, and `ViteTags`.

---

## Installation

```bash
go get github.com/rapide-go/inertia-go@v0.1.2
```

---

## Quick Start (`net/http`)

```go
package main

import (
    "context"
    "net/http"

    "github.com/rapide-go/inertia-go"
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
            "greeting": "Hello from inertia-go!",
            "stats": inertia.Defer(func(ctx context.Context) (map[string]int, error) {
                return map[string]int{"users": 42}, nil
            }).Group("metrics").Rescue(),
        })
    })

    _ = http.ListenAndServe(":8080", inertia.Middleware(cfg)(mux))
}
```

---

## Compile-Time Typed Pages (`DefinePage[P]`)

Define pages with strongly-typed Go structs instead of untyped maps:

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

You can also render any struct on the fly with `inertia.RenderStruct(w, r, "Users/Show", userProps)`.

---

## Custom RootView & Vite Assets

Pass a `RootView` to render your HTML5 shell with `inertia.ViteTags`:

```go
cfg := inertia.NewConfig(
    inertia.WithVersionFile("public/build/manifest.json", false),
    inertia.WithRootView(func(v *inertia.View) string {
        title, _ := v.Data["title"].(string)
        if title == "" {
            title = "My App"
        }
        return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
  %s
  %s
</head>
<body>
  %s
</body>
</html>`,
            html.EscapeString(title),
            strings.Join(v.Head, "\n"),
            inertia.ViteTags("public/build/manifest.json", "public/hot", "resources/js/app.js"),
            v.Body,
        )
    }),
)
```

---

## Working with Props

### Lazy, Deferred, Optional & Once Props

```go
_ = inertia.Render(w, r, "Dashboard", inertia.Props{
    // Always sent, even on partial reloads
    "app": inertia.Always(map[string]string{"env": "production"}),

    // Evaluated concurrently in goroutines
    "recentPosts": inertia.Lazy(func(ctx context.Context) ([]Post, error) {
        return fetchRecentPosts(ctx)
    }),

    // Loaded after initial render in parallel group "analytics";
    // .Rescue() prevents a failure here from aborting the page
    "revenue": inertia.Defer(fetchRevenue).Group("analytics").Rescue(),

    // Omitted on initial load; only evaluated when explicitly requested via partial reload
    "auditLog": inertia.Optional(fetchAuditLog),

    // Remembered by the client across visits for 10 minutes
    "plans": inertia.Once(fetchPlans).OnceAs("billing.plans").Until(10 * time.Minute),

    // Nested prop group supporting dot-path partial reloads (e.g. "filters.status")
    "filters": inertia.Nested(inertia.Props{
        "status": "published",
        "search": r.URL.Query().Get("q"),
    }),
})
```

### Merge & Infinite Scroll (`<InfiniteScroll>`)

Implement `ProvidesScrollMetadata` on your paginator struct and wrap it with `inertia.Scroll` or `inertia.ScrollWith`:

```go
type PostPage struct {
    Items       []Post `json:"data"`
    CurrentPage int    `json:"current_page"`
    LastPage    int    `json:"last_page"`
}

func (p PostPage) ScrollMetadata() inertia.ScrollMetadata {
    return inertia.PagesScroll("page", p.CurrentPage, p.LastPage)
}

mux.HandleFunc("GET /posts", func(w http.ResponseWriter, r *http.Request) {
    _ = inertia.Render(w, r, "Posts/Index", inertia.Props{
        "posts": inertia.ScrollWith(func(ctx context.Context) (PostPage, error) {
            return paginatePosts(ctx, r.URL.Query().Get("page"))
        }),
    })
})
```

For manual merging, use `inertia.Merge(items).MatchOn("id")`, `inertia.Prepend(items)`, or `inertia.DeepMerge(obj)`.

### Live Props & Broadcasting

```go
_ = inertia.Render(w, r, "Orders/Index", inertia.Props{
    "orders": inertia.Live(
        orders,
        inertia.NewLiveListener(inertia.PublicChannel("orders"), "order.created", "order.updated"),
    ),
})

// Attach in-place prop updates to an outbound broadcast payload:
payload := inertia.BroadcastProps(
    map[string]any{"orderId": order.ID},
    map[string]any{"orders": updatedOrders},
)
```

---

## Fluent Responses, Flash & Redirects

```go
in := inertia.From(r)

// Fluent response builder
_ = in.Render("Posts/Show", inertia.Props{"post": post}).
    With("comments", inertia.Defer(loadComments)).
    WithViewData("title", post.Title).
    WithHeader("X-Custom", "1").
    Flash("status", "Saved!").
    EncryptHistory(true).
    Status(http.StatusOK).
    Send(w)

// Inertia-aware redirects:
in.Redirect(w, "/posts/1")           // 303 on PUT/PATCH/DELETE/QUERY; 409 + X-Inertia-Redirect for #fragments
in.Location(w, "https://stripe.com") // 409 + X-Inertia-Location for hard/external redirects
in.Back(w)                           // Redirects back to Referer (or "/")
```

---

## Sessions (Flash & Validation Errors)

Implement the 2-method `SessionBridge` interface to connect any Go session library (SCS, Gorilla, Rapide Session):

```go
type MySessionBridge struct{ store *scs.SessionManager }

func (b MySessionBridge) PullFlash(r *http.Request) map[string]any {
    v, _ := b.store.Pop(r.Context(), "inertia.flash").(map[string]any)
    return v
}

func (b MySessionBridge) PullErrors(r *http.Request) any {
    return b.store.Pop(r.Context(), "inertia.errors")
}

cfg := inertia.NewConfig(inertia.WithSession(MySessionBridge{store: sessionManager}))
```

---

## Server-Side Rendering (SSR)

```go
gw := inertia.NewHttpGateway().
    WithURL("http://127.0.0.1:13714").
    WithHotFile("public/hot").
    WithBundle("bootstrap/ssr/ssr.js").
    WithWatch(false).
    WithExcept("/admin/*", "/_watch")

cfg := inertia.NewConfig(inertia.WithSSR(gw))

// Optional health check:
if gw.IsHealthy(ctx) {
    fmt.Println("SSR server is up")
}
```

---

## Using with Different Go Frameworks

### Chi / Standard `net/http`

```go
r := chi.NewRouter()
r.Use(inertia.Middleware(cfg))
r.Get("/", func(w http.ResponseWriter, r *http.Request) {
    _ = inertia.Render(w, r, "Home", inertia.Props{"title": "Home"})
})
```

### Gin

```go
r.Use(func(c *gin.Context) {
    req := inertia.WrapRequest(c.Request)
    if inertia.ApplyBefore(c.Writer, req, cfg) {
        c.Abort()
        return
    }
    in := inertia.New(cfg, req)
    c.Set("inertia", in)
    c.Next()
    inertia.EnsureVary(c.Writer.Header())
})
```

### Non-`net/http` Frameworks (Optional Contracts)

For engines without native `net/http` (e.g. Fiber/fasthttp), implement the optional `RequestAdapter` and `ResponseAdapter` contracts:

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

Then use `WrapAdapter`, `ApplyBeforeTo`, `SendTo`, `RedirectTo`, `LocationTo`, `BackTo`, `WithSessionAdapter`, and `WithLogger`:

```go
req := inertia.WrapAdapter(myReqAdapter)
if inertia.ApplyBeforeTo(myResAdapter, req, cfg) {
    return nil
}
return inertia.New(cfg, req).Render("Dashboard", props).SendTo(myResAdapter)
```

---

## Configuration Reference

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

## Using with Rapide

The [Rapide](https://github.com/rapide-go/rapide) framework includes a first-class integration at `github.com/rapide-go/rapide/http/inertia` providing `inertia.Provider`, `inertia.ShareAuth[U]`, `inertia.Live` + `inertia.LiveOnEvent[E]` (real-time SSE partial reloads via `/_inertia/live`), `ScrollFromPage`, and automatic validation error flashing.

---

## License

MIT — see [LICENSE](LICENSE).
