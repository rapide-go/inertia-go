package inertia

import (
	"context"
	"time"
)

type loadingMode int

const (
	loadingEager loadingMode = iota
	loadingOptional
	loadingDeferred
)

type mergeOptions struct {
	deep       bool
	append     bool
	appendsAt  []string
	prependsAt []string
	matchOn    []string
}

func defaultMerge() *mergeOptions {
	return &mergeOptions{append: true}
}

func (m *mergeOptions) mergesAtRoot() bool {
	return len(m.appendsAt) == 0 && len(m.prependsAt) == 0
}

type onceOptions struct {
	key   string
	ttl   time.Duration
	fresh bool
}

type scrollOptions struct {
	wrapper  string
	metadata *ScrollMetadata
}

type propCallback func(ctx context.Context) (any, *ScrollMetadata, error)

// Prop represents a single Inertia page prop with composable Inertia v3 behaviors.
// Use constructors like Lazy[T], Defer[T], Optional[T], Once[T], Merge[T], Scroll[T], or Live[T].
type Prop struct {
	value    any
	nested   Props
	callback propCallback
	hasValue bool

	loading       loadingMode
	deferredGroup string
	always        bool
	rescue        bool
	merge         *mergeOptions
	once          *onceOptions
	scroll        *scrollOptions
	live          *LiveState
}

// Optional sends the prop only when explicitly requested by a partial reload.
func (p *Prop) Optional() *Prop {
	p.loading = loadingOptional
	return p
}

// Deferred leaves the prop out of the initial render; the client fetches it in the "default" group.
func (p *Prop) Deferred() *Prop {
	return p.Group("default")
}

// Group defers the prop and loads it alongside other props in the named parallel group.
func (p *Prop) Group(name string) *Prop {
	if name == "" {
		name = "default"
	}
	p.loading = loadingDeferred
	p.deferredGroup = name
	return p
}

// Rescue reports callback errors in `rescuedProps` instead of failing the whole response.
func (p *Prop) Rescue() *Prop {
	p.rescue = true
	return p
}

// Always includes the prop in every response, even partial reloads that didn't request it.
func (p *Prop) Always() *Prop {
	p.always = true
	return p
}

func (p *Prop) ensureMerge() *mergeOptions {
	if p.merge == nil {
		p.merge = defaultMerge()
	}
	return p.merge
}

// Merge appends the prop to its client-side value rather than replacing it.
func (p *Prop) Merge() *Prop {
	p.ensureMerge()
	return p
}

// DeepMerge deep-merges the prop with its client-side value.
func (p *Prop) DeepMerge() *Prop {
	p.ensureMerge().deep = true
	return p
}

// Append appends the prop when merging (default).
func (p *Prop) Append() *Prop {
	p.ensureMerge().append = true
	return p
}

// Prepend prepends the prop when merging.
func (p *Prop) Prepend() *Prop {
	p.ensureMerge().append = false
	return p
}

// AppendAt appends at a nested path such as "data".
func (p *Prop) AppendAt(path string) *Prop {
	p.ensureMerge().appendsAt = append(p.merge.appendsAt, path)
	return p
}

// PrependAt prepends at a nested path such as "data".
func (p *Prop) PrependAt(path string) *Prop {
	p.ensureMerge().prependsAt = append(p.merge.prependsAt, path)
	return p
}

// MatchOn matches items by key (e.g. "id" or "data.id") when merging to update in place.
func (p *Prop) MatchOn(key string) *Prop {
	p.ensureMerge().matchOn = append(p.merge.matchOn, key)
	return p
}

func (p *Prop) ensureOnce() *onceOptions {
	if p.once == nil {
		p.once = &onceOptions{}
	}
	return p.once
}

// Once resolves the prop once and instructs the client to remember it across visits.
func (p *Prop) Once() *Prop {
	p.ensureOnce()
	return p
}

// OnceAs remembers the once prop under a shared key across different pages.
func (p *Prop) OnceAs(key string) *Prop {
	p.ensureOnce().key = key
	return p
}

// Until sets how long the client should cache this once prop before expiring it.
func (p *Prop) Until(ttl time.Duration) *Prop {
	p.ensureOnce().ttl = ttl
	return p
}

// Fresh forces the once prop to be re-sent even if the client already cached it.
func (p *Prop) Fresh() *Prop {
	p.ensureOnce().fresh = true
	return p
}

// Wrapper sets the data wrapper key for infinite scroll props (defaults to "data").
func (p *Prop) Wrapper(key string) *Prop {
	if p.scroll == nil {
		p.scroll = &scrollOptions{wrapper: "data"}
	}
	p.scroll.wrapper = key
	return p
}

// Live attaches broadcast listeners that refresh this prop in real time.
func (p *Prop) Live(listeners ...LiveListener) *Prop {
	if p.live == nil {
		p.live = &LiveState{}
	}
	p.live.Listeners = append(p.live.Listeners, listeners...)
	return p
}

// Throttle sets the minimum interval between live prop refreshes.
func (p *Prop) Throttle(d time.Duration) *Prop {
	if p.live == nil {
		p.live = &LiveState{}
	}
	ms := d.Milliseconds()
	p.live.Throttle = &ms
	return p
}
