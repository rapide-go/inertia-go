# inertia-go

**Framework-agnostic, zero-dependency Inertia.js v3 server library for Go 1.27+.**

Works out of the box with Go's standard `net/http`, Chi, Echo, Gin, Fiber, or via first-class framework adapters like **`alphyx/http/inertia`**.

---

## Features

- **Zero external dependencies** — 100% Go standard library (`net/http`, `encoding/json`, `crypto/sha256`, `sync`).
- **Full Inertia v3 protocol** — Partial reloads (`only`/`except` + dot paths), deferred props & parallel groups, `.Rescue()`, optional/lazy props, always props, once props (`.OnceAs`, `.Until`, `.Fresh`), merge/prepend/deep-merge/match-on, infinite scroll (`Scroll` / `ScrollWith`), live props, history encryption, flash data, 409 version conflicts, 303 mutation redirects, fragment redirects, and `Vary: X-Inertia`.
- **Concurrent sibling prop resolution** — Independent prop callbacks run concurrently in goroutines with automatic panic recovery and sibling context cancellation.
- **Generics-powered DX (zero macros)** — `Lazy[T]`, `LazyFunc[T]`, `Defer[T]`, `DeferFunc[T]`, `Optional[T]`, `Once[T]`, `Scroll[T]`, `Live[T]`, `RenderStruct[T]`, and `DefinePage[P]`.
- **Built-in SSR & Vite helpers** — `NewHttpGateway()` (Vite dev `/__inertia_ssr` + production `/render` + `/health` + graceful CSR fallback), `VersionFromFile`, and `ViteTags`.
- **Pluggable sessions** — Implement the 2-method `SessionBridge` interface to wire any session store.

---

## Quick Start (`net/http`)

```go
cfg := inertia.NewConfig(
    inertia.WithVersionFile("public/build/manifest.json", false),
    inertia.WithSSR(inertia.NewHttpGateway().WithHotFile("public/hot")),
    inertia.WithShare(func(req *inertia.Request) inertia.Props {
        return inertia.Props{"appName": "My Go App"}
    }),
)

mux := http.NewServeMux()
mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
    _ = inertia.Render(w, r, "Home", inertia.Props{
        "greeting": "Hello from inertia-go",
        "stats":    inertia.Defer(loadStats).Group("metrics").Rescue(),
    })
})

http.ListenAndServe(":8080", inertia.Middleware(cfg)(mux))
```

### Compile-Time Typed Pages

```go
type UserShowProps struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

var UserShowPage = inertia.DefinePage[UserShowProps]("Users/Show")

mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
    _ = UserShowPage.Render(w, r, UserShowProps{Name: "Ada", Email: "ada@example.com"})
})
```

### Using with Alphyx

Alphyx ships a dedicated adapter at `github.com/alphyx/alphyx/http/inertia` that integrates `inertia-go` directly with Alphyx's `router`, `ctx.Ctx`, `session` (automatic validation error bags + flash), `orm/query.Page[T]` (`ScrollFromPage`), and `services/broadcast` (`BroadcastTo`).
