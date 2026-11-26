package inertia

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"sync"
)

// Inertia is the thread-safe, framework-agnostic per-request handle used to share props,
// flash data, configure history encryption, and render Inertia v3 pages.
type Inertia struct {
	mu             sync.RWMutex
	cfg            *Config
	req            *Request
	shared         Props
	flash          map[string]any
	clearHistory   bool
	encryptHistory *bool
}

// New creates a per-request Inertia handle bound to cfg and req.
func New(cfg *Config, req *Request) *Inertia {
	if cfg == nil {
		cfg = NewConfig()
	}
	return &Inertia{
		cfg:    cfg,
		req:    req,
		shared: Props{},
		flash:  map[string]any{},
	}
}

// Request returns the wrapped Inertia *Request.
func (in *Inertia) Request() *Request { return in.req }

// Share adds a prop shared across the current request.
func (in *Inertia) Share(key string, value any) *Inertia {
	in.mu.Lock()
	in.shared[key] = value
	in.mu.Unlock()
	return in
}

// ShareProps merges multiple shared props into the current request.
func (in *Inertia) ShareProps(props Props) *Inertia {
	in.mu.Lock()
	maps.Copy(in.shared, props)
	in.mu.Unlock()
	return in
}

// Flash attaches one-time flash data to the current Inertia response.
func (in *Inertia) Flash(key string, value any) *Inertia {
	in.mu.Lock()
	in.flash[key] = value
	in.mu.Unlock()
	return in
}

// ClearHistory clears the client's encrypted browser history on the next render.
func (in *Inertia) ClearHistory() *Inertia {
	in.mu.Lock()
	in.clearHistory = true
	in.mu.Unlock()
	return in
}

// EncryptHistory toggles history encryption for the current request.
func (in *Inertia) EncryptHistory(enabled bool) *Inertia {
	in.mu.Lock()
	in.encryptHistory = &enabled
	in.mu.Unlock()
	return in
}

// Render prepares an Inertia page Response for component with the given Props.
func (in *Inertia) Render(component string, props Props) *Response {
	return &Response{
		inertia:   in,
		component: component,
		props:     props,
		status:    http.StatusOK,
	}
}

// Location triggers a full-page external/hard visit (409 + X-Inertia-Location on Inertia visits).
func (in *Inertia) Location(w http.ResponseWriter, target string) {
	WriteLocation(w, in.req, target)
}

// LocationTo is the framework-agnostic counterpart to Location operating on ResponseAdapter.
func (in *Inertia) LocationTo(out ResponseAdapter, target string) {
	WriteLocationTo(out, in.req, target)
}

// Redirect performs an Inertia-aware redirect (303 after mutations, 409 for hash fragments).
func (in *Inertia) Redirect(w http.ResponseWriter, target string) {
	WriteRedirect(w, in.req, target)
}

// RedirectTo is the framework-agnostic counterpart to Redirect operating on ResponseAdapter.
func (in *Inertia) RedirectTo(out ResponseAdapter, target string) {
	WriteRedirectTo(out, in.req, target)
}

// Back redirects to the Referer header if it is same-origin (or "/" fallback to prevent open redirects).
func (in *Inertia) Back(w http.ResponseWriter) {
	in.Redirect(w, safeBackURL(in.req))
}

// BackTo is the framework-agnostic counterpart to Back operating on ResponseAdapter.
func (in *Inertia) BackTo(out ResponseAdapter) {
	in.RedirectTo(out, safeBackURL(in.req))
}

func (in *Inertia) sendTo(out ResponseAdapter, res *Response) error {
	shared := Props{}
	if in.cfg.share != nil {
		maps.Copy(shared, in.cfg.share(in.req))
	}

	in.mu.RLock()
	maps.Copy(shared, in.shared)
	reqFlash := make(map[string]any, len(in.flash))
	maps.Copy(reqFlash, in.flash)
	clearHist := in.clearHistory
	reqEncrypt := in.encryptHistory
	in.mu.RUnlock()

	flash := map[string]any{}
	if in.cfg.sessionAdapter != nil {
		maps.Copy(flash, in.cfg.sessionAdapter.PullFlash(in.req))
		if errs := in.cfg.sessionAdapter.PullErrors(in.req); errs != nil {
			shared["errors"] = Always(errs)
		}
	} else if in.cfg.session != nil && in.req.Raw() != nil {
		maps.Copy(flash, in.cfg.session.PullFlash(in.req.Raw()))
		if errs := in.cfg.session.PullErrors(in.req.Raw()); errs != nil {
			shared["errors"] = Always(errs)
		}
	}
	if _, hasErrors := shared["errors"]; !hasErrors {
		shared["errors"] = Always(map[string]any{})
	}
	maps.Copy(flash, reqFlash)
	maps.Copy(flash, res.flash)

	encrypt := in.cfg.encryptHistory
	if reqEncrypt != nil {
		encrypt = *reqEncrypt
	}
	if res.encryptHistory != nil {
		encrypt = *res.encryptHistory
	}

	page := &Page{
		Component:        res.component,
		Props:            map[string]any{},
		URL:              in.req.URL(),
		Version:          in.cfg.CurrentVersion(),
		ClearHistory:     clearHist || res.clearHistory,
		EncryptHistory:   encrypt,
		PreserveFragment: res.preserveFragment,
	}
	if len(flash) > 0 {
		page.Flash = flash
	}

	if err := resolveProps(in.req.Context(), in.req, in.cfg.log(), page, shared, res.props); err != nil {
		return err
	}

	EnsureVaryOn(out)
	for k, vals := range res.headers {
		for _, v := range vals {
			out.AddHeader(k, v)
		}
	}

	status := res.status
	if status == 0 {
		status = http.StatusOK
	}

	if in.req.IsInertia() {
		out.SetHeader(HeaderInertia, "true")
		out.SetHeader("Content-Type", "application/json; charset=utf-8")
		out.WriteStatus(status)
		return json.NewEncoder(out).Encode(page)
	}

	var (
		head []string
		body string
		ssr  bool
	)
	if in.cfg.ssr != nil {
		if rendered := in.cfg.ssr.Dispatch(in.req.Context(), page, in.req); rendered != nil {
			head = rendered.Head
			body = rendered.Body
			ssr = true
		}
	}
	if !ssr {
		clientBody, err := buildClientBody(in.cfg.pageID, page)
		if err != nil {
			return err
		}
		body = clientBody
	}

	viewData := res.viewData
	if viewData == nil {
		viewData = map[string]any{}
	}
	htmlDoc := in.cfg.rootView(&View{
		Page: page,
		Head: head,
		Body: body,
		Data: viewData,
		SSR:  ssr,
	})
	out.SetHeader("Content-Type", "text/html; charset=utf-8")
	out.WriteStatus(status)
	_, err := io.WriteString(out, htmlDoc)
	return err
}
