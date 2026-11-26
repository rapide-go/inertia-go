package inertia

import "net/http"

// Response builds an Inertia page response fluently before writing it to an http.ResponseWriter.
type Response struct {
	inertia          *Inertia
	component        string
	props            Props
	viewData         map[string]any
	headers          http.Header
	status           int
	clearHistory     bool
	encryptHistory   *bool
	preserveFragment bool
	flash            map[string]any
}

// With appends a single prop key/value (or *Prop) to this page response.
func (r *Response) With(key string, value any) *Response {
	if r.props == nil {
		r.props = Props{}
	}
	r.props[key] = value
	return r
}

// WithViewData passes template-only data to the RootView (not exposed in Inertia JSON props).
func (r *Response) WithViewData(key string, value any) *Response {
	if r.viewData == nil {
		r.viewData = make(map[string]any)
	}
	r.viewData[key] = value
	return r
}

// WithHeader attaches a custom HTTP header sent on both HTML and JSON Inertia responses.
// Rejects header names or values containing ASCII control characters (CRLF injection protection).
func (r *Response) WithHeader(name, value string) *Response {
	if name == "" || hasControlChar(name) || hasControlChar(value) {
		return r
	}
	if r.headers == nil {
		r.headers = make(http.Header)
	}
	r.headers.Add(name, value)
	return r
}

// Status overrides the HTTP status code (e.g. 404 or 403 for Inertia error pages).
func (r *Response) Status(code int) *Response {
	r.status = code
	return r
}

// ClearHistory instructs the Inertia client to clear its encrypted history state.
func (r *Response) ClearHistory() *Response {
	r.clearHistory = true
	return r
}

// EncryptHistory enables or disables history encryption for this specific response.
func (r *Response) EncryptHistory(enabled bool) *Response {
	r.encryptHistory = &enabled
	return r
}

// PreserveFragment tells the client to keep the URL hash fragment across a redirect.
func (r *Response) PreserveFragment() *Response {
	r.preserveFragment = true
	return r
}

// Flash attaches one-time flash data (not persisted in browser history).
func (r *Response) Flash(key string, value any) *Response {
	if r.flash == nil {
		r.flash = make(map[string]any)
	}
	r.flash[key] = value
	return r
}

// Send resolves all props concurrently and writes either an Inertia JSON response
// or a server/client-rendered HTML document to w.
func (r *Response) Send(w http.ResponseWriter) error {
	return r.SendTo(NewHTTPResponse(w))
}

// SendTo is the framework-agnostic counterpart to Send writing to any ResponseAdapter.
func (r *Response) SendTo(out ResponseAdapter) error {
	return r.inertia.sendTo(out, r)
}
