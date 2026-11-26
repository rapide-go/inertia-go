package inertia

import (
	"context"
	"encoding/json"
)

// Props is a map of prop keys (supporting dot-notation like "auth.user") to values or *Prop.
// Values may be any JSON-serializable Go value, a nested Props map, or a *Prop builder.
type Props map[string]any

// StructToProps converts any JSON-serializable Go struct into a Props map without macros.
func StructToProps[T any](v T) (Props, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out Props
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = Props{}
	}
	return out, nil
}

// Value wraps any typed Go value into a *Prop so builder methods can be chained on it.
func Value[T any](v T) *Prop {
	return &Prop{value: v, hasValue: true}
}

// Nested wraps a child Props map into a *Prop so nested props can carry their own behaviors.
func Nested(p Props) *Prop {
	return &Prop{nested: p}
}

// Lazy creates a prop computed concurrently only when included in the response.
func Lazy[T any](fn func(ctx context.Context) (T, error)) *Prop {
	return &Prop{
		callback: func(ctx context.Context) (any, *ScrollMetadata, error) {
			v, err := fn(ctx)
			return v, nil, err
		},
	}
}

// LazyFunc wraps an infallible closure `func() T` as a lazy *Prop (no error boilerplate).
func LazyFunc[T any](fn func() T) *Prop {
	return Lazy(func(context.Context) (T, error) {
		return fn(), nil
	})
}

// DeferFunc wraps an infallible closure `func() T` as a deferred *Prop.
func DeferFunc[T any](fn func() T) *Prop {
	return LazyFunc(fn).Deferred()
}

// Optional creates a lazy prop sent only when explicitly requested by a partial reload.
func Optional[T any](fn func(ctx context.Context) (T, error)) *Prop {
	return Lazy(fn).Optional()
}

// Defer creates a deferred prop omitted from the initial render and fetched immediately after.
func Defer[T any](fn func(ctx context.Context) (T, error)) *Prop {
	return Lazy(fn).Deferred()
}

// Always creates a prop sent with every response, including partial reloads.
func Always[T any](v T) *Prop {
	return Value(v).Always()
}

// Merge creates a prop appended to its client-side value rather than replaced.
func Merge[T any](v T) *Prop {
	return Value(v).Merge()
}

// DeepMerge creates a prop deep-merged into its client-side value.
func DeepMerge[T any](v T) *Prop {
	return Value(v).DeepMerge()
}

// Once creates a prop resolved once and cached on the client across visits.
func Once[T any](fn func(ctx context.Context) (T, error)) *Prop {
	return Lazy(fn).Once()
}

// OnceValue creates an eager once prop remembered by the client across visits.
func OnceValue[T any](v T) *Prop {
	return Value(v).Once()
}

// Live creates a prop that reloads automatically when broadcast events fire on listeners.
func Live[T any](v T, listeners ...LiveListener) *Prop {
	return Value(v).Live(listeners...)
}

// Scroll wraps a value implementing ProvidesScrollMetadata for <InfiniteScroll>.
func Scroll[T ProvidesScrollMetadata](page T) *Prop {
	meta := page.ScrollMetadata()
	return &Prop{
		value:    page,
		hasValue: true,
		merge:    defaultMerge(),
		scroll: &scrollOptions{
			wrapper:  "data",
			metadata: &meta,
		},
	}
}

// ScrollWith lazily loads a ProvidesScrollMetadata page for <InfiniteScroll>.
func ScrollWith[T ProvidesScrollMetadata](fn func(ctx context.Context) (T, error)) *Prop {
	return &Prop{
		merge:  defaultMerge(),
		scroll: &scrollOptions{wrapper: "data"},
		callback: func(ctx context.Context) (any, *ScrollMetadata, error) {
			v, err := fn(ctx)
			if err != nil {
				return nil, nil, err
			}
			meta := v.ScrollMetadata()
			return v, &meta, nil
		},
	}
}
