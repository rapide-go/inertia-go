package inertia

import (
	"context"
	"fmt"
	"maps"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

const maxPropDepth = 16

type resolvedEntry struct {
	path   string
	value  any
	meta   *ScrollMetadata
	prop   *Prop
	err    error
	rescue bool
}

// resolveProps resolves shared and page props concurrently, applying Inertia v3 partial reload,
// deferred, optional, always, once, merge, scroll, and live prop rules.
func resolveProps(ctx context.Context, req *Request, log Logger, page *Page, shared Props, local Props) error {
	isPartial := req.IsPartial(page.Component)
	only := req.PartialOnly()
	except := req.PartialExcept()

	merged := make(Props, len(shared)+len(local))
	for k, v := range shared {
		merged[k] = v
		page.SharedProps = append(page.SharedProps, k)
	}
	maps.Copy(merged, local)

	expanded := expandDotKeys(merged)
	resolved, err := resolveMap(ctx, req, log, page, "", expanded, isPartial, only, except)
	if err != nil {
		return err
	}
	page.Props = resolved
	return nil
}

func resolveMap(
	ctx context.Context,
	req *Request,
	log Logger,
	page *Page,
	prefix string,
	props Props,
	isPartial bool,
	only []string,
	except []string,
) (map[string]any, error) {
	result := make(map[string]any, len(props))

	// Cancel sibling callbacks early if a non-rescued callback fails.
	groupCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		pending []*resolvedEntry
	)

	for key, raw := range props {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}

		p := normalizeProp(raw)

		if p.live != nil {
			if p.merge != nil {
				return nil, fmt.Errorf("inertia: live prop %q cannot also be mergeable", path)
			}
			if len(p.live.Listeners) == 0 {
				return nil, fmt.Errorf("inertia: live prop %q must specify at least one listener", path)
			}
			recordLive(page, path, p.live)
		}

		if p.nested != nil {
			if isPartial && !p.always && !matchesPartial(path, only, except) {
				continue
			}
			child, err := resolveMap(groupCtx, req, log, page, path, p.nested, isPartial, only, except)
			if err != nil {
				return nil, err
			}
			result[key] = child
			continue
		}

		if p.once != nil {
			onceKey := p.once.key
			if onceKey == "" {
				onceKey = path
			}
			recordOnce(page, onceKey, path, p.once.ttl)
			if !p.once.fresh && req.ClientHasOnce(onceKey) && !(isPartial && explicitlyRequested(path, only)) {
				continue
			}
		}

		if !isPartial {
			if p.loading == loadingOptional {
				continue
			}
			if p.loading == loadingDeferred {
				recordDeferred(page, p.deferredGroup, path)
				continue
			}
		} else {
			if !p.always && !matchesPartial(path, only, except) {
				continue
			}
			if (p.loading == loadingOptional || p.loading == loadingDeferred) && !explicitlyRequested(path, only) {
				continue
			}
		}

		if p.merge != nil && !req.HasReset(path) {
			recordMerge(page, path, p, req.MergeIntent())
		}

		if p.callback == nil {
			result[key] = p.value
			if p.scroll != nil && p.scroll.metadata != nil {
				recordScroll(page, path, *p.scroll.metadata, req.HasReset(path))
			}
			continue
		}

		entry := &resolvedEntry{path: path, prop: p, rescue: p.rescue}
		pending = append(pending, entry)
		wg.Add(1)
		go func(k string, e *resolvedEntry) {
			defer wg.Done()
			val, meta, err := runPropSafe(groupCtx, log, e.path, e.prop.callback)
			if err != nil && !e.rescue {
				cancel()
			}
			mu.Lock()
			e.value = val
			e.meta = meta
			e.err = err
			if err == nil {
				result[k] = val
			}
			mu.Unlock()
		}(key, entry)
	}

	wg.Wait()

	for _, e := range pending {
		if e.err != nil {
			if e.rescue {
				page.RescuedProps = append(page.RescuedProps, e.path)
				continue
			}
			return nil, fmt.Errorf("inertia: resolving prop %q: %w", e.path, e.err)
		}
		if e.prop.scroll != nil {
			if e.meta != nil {
				recordScroll(page, e.path, *e.meta, req.HasReset(e.path))
			} else if e.prop.scroll.metadata != nil {
				recordScroll(page, e.path, *e.prop.scroll.metadata, req.HasReset(e.path))
			}
		}
	}

	return result, nil
}

// runPropSafe guards callback goroutines against panics so a single prop cannot crash the server.
func runPropSafe(ctx context.Context, log Logger, path string, cb propCallback) (val any, meta *ScrollMetadata, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("inertia: prop callback panicked", "prop", path, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
			err = fmt.Errorf("prop %q panicked: %v", path, r)
		}
	}()
	return cb(ctx)
}

func normalizeProp(raw any) *Prop {
	switch v := raw.(type) {
	case *Prop:
		return v
	case Props:
		return Nested(v)
	case map[string]any:
		return Nested(Props(v))
	default:
		return &Prop{value: v, hasValue: true}
	}
}

func expandDotKeys(in Props) Props {
	out := make(Props, len(in))
	for k, v := range in {
		if !strings.Contains(k, ".") {
			out[k] = v
			continue
		}
		parts := strings.Split(k, ".")
		if len(parts) > maxPropDepth {
			out[k] = v
			continue
		}
		cur := out
		for i := 0; i < len(parts)-1; i++ {
			seg := parts[i]
			next, ok := cur[seg].(Props)
			if !ok {
				next = Props{}
				cur[seg] = next
			}
			cur = next
		}
		cur[parts[len(parts)-1]] = v
	}
	return out
}

func explicitlyRequested(path string, only []string) bool {
	for _, o := range only {
		if o == path || strings.HasPrefix(o, path+".") || strings.HasPrefix(path, o+".") {
			return true
		}
	}
	return false
}

func matchesPartial(path string, only, except []string) bool {
	if len(only) > 0 && !explicitlyRequested(path, only) {
		return false
	}
	for _, ex := range except {
		if ex == path || strings.HasPrefix(path, ex+".") {
			return false
		}
	}
	return true
}

func recordDeferred(page *Page, group, path string) {
	if group == "" {
		group = "default"
	}
	if page.DeferredProps == nil {
		page.DeferredProps = make(map[string][]string)
	}
	page.DeferredProps[group] = append(page.DeferredProps[group], path)
}

func recordOnce(page *Page, key, propPath string, ttl time.Duration) {
	if page.OnceProps == nil {
		page.OnceProps = make(map[string]OnceState)
	}
	var exp *int64
	if ttl > 0 {
		ms := time.Now().Add(ttl).UnixMilli()
		exp = &ms
	}
	page.OnceProps[key] = OnceState{Prop: propPath, ExpiresAt: exp}
}

func recordLive(page *Page, path string, state *LiveState) {
	if page.LiveProps == nil {
		page.LiveProps = make(map[string]LiveState)
	}
	page.LiveProps[path] = *state
}

func recordScroll(page *Page, path string, meta ScrollMetadata, reset bool) {
	if page.ScrollProps == nil {
		page.ScrollProps = make(map[string]ScrollState)
	}
	page.ScrollProps[path] = ScrollState{
		PageName:     meta.PageName,
		PreviousPage: meta.PreviousPage,
		NextPage:     meta.NextPage,
		CurrentPage:  meta.CurrentPage,
		Reset:        reset,
	}
}

func recordMerge(page *Page, path string, p *Prop, intent string) {
	m := p.merge
	if p.scroll != nil && p.scroll.wrapper != "" {
		target := path + "." + p.scroll.wrapper
		if strings.EqualFold(intent, "prepend") {
			page.PrependProps = append(page.PrependProps, target)
		} else {
			page.MergeProps = append(page.MergeProps, target)
		}
	} else if m.deep {
		page.DeepMergeProps = append(page.DeepMergeProps, path)
	} else if m.mergesAtRoot() {
		if m.append {
			page.MergeProps = append(page.MergeProps, path)
		} else {
			page.PrependProps = append(page.PrependProps, path)
		}
	} else {
		for _, sub := range m.appendsAt {
			page.MergeProps = append(page.MergeProps, path+"."+sub)
		}
		for _, sub := range m.prependsAt {
			page.PrependProps = append(page.PrependProps, path+"."+sub)
		}
	}
	for _, key := range m.matchOn {
		page.MatchPropsOn = append(page.MatchPropsOn, path+"."+key)
	}
}
