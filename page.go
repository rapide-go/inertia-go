package inertia

import "maps"

// Page is the JSON document that drives the Inertia v3 client.
// Embedded in HTML on the first visit and returned as JSON on subsequent Inertia visits.
type Page struct {
	Component           string                 `json:"component"`
	Props               map[string]any         `json:"props"`
	URL                 string                 `json:"url"`
	Version             string                 `json:"version"`
	SharedProps         []string               `json:"sharedProps,omitempty"`
	MergeProps          []string               `json:"mergeProps,omitempty"`
	PrependProps        []string               `json:"prependProps,omitempty"`
	DeepMergeProps      []string               `json:"deepMergeProps,omitempty"`
	MatchPropsOn        []string               `json:"matchPropsOn,omitempty"`
	DeferredProps       map[string][]string    `json:"deferredProps,omitempty"`
	RescuedProps        []string               `json:"rescuedProps,omitempty"`
	ScrollProps         map[string]ScrollState `json:"scrollProps,omitempty"`
	OnceProps           map[string]OnceState   `json:"onceProps,omitempty"`
	LiveProps           map[string]LiveState   `json:"liveProps,omitempty"`
	PreserveBigIntegers bool                   `json:"preserveBigIntegers,omitempty"`
	ClearHistory        bool                   `json:"clearHistory,omitempty"`
	EncryptHistory      bool                   `json:"encryptHistory,omitempty"`
	Flash               map[string]any         `json:"flash,omitempty"`
	PreserveFragment    bool                   `json:"preserveFragment,omitempty"`
}

// ScrollState describes the pagination state of an infinite scroll prop.
type ScrollState struct {
	PageName     string `json:"pageName"`
	PreviousPage any    `json:"previousPage"`
	NextPage     any    `json:"nextPage"`
	CurrentPage  any    `json:"currentPage"`
	Reset        bool   `json:"reset"`
}

// OnceState marks a prop the client remembers across visits.
type OnceState struct {
	Prop      string `json:"prop"`
	ExpiresAt *int64 `json:"expiresAt"` // unix milliseconds, or nil
}

// LiveState lists broadcast listeners that trigger live prop reloads.
type LiveState struct {
	Listeners []LiveListener `json:"listeners"`
	Throttle  *int64         `json:"throttle,omitempty"` // milliseconds
}

// LiveListener names a broadcast channel and the event names that refresh a live prop.
type LiveListener struct {
	Channel LiveChannel `json:"channel"`
	Events  []string    `json:"events"`
}

// NewLiveListener builds a LiveListener for a channel and one or more event names.
func NewLiveListener(ch LiveChannel, events ...string) LiveListener {
	return LiveListener{Channel: ch, Events: events}
}

// ChannelType identifies who may subscribe to a LiveChannel.
type ChannelType string

const (
	ChannelPublic           ChannelType = "public"
	ChannelPrivate          ChannelType = "private"
	ChannelPresence         ChannelType = "presence"
	ChannelEncryptedPrivate ChannelType = "encrypted-private"
)

// LiveChannel describes a broadcast channel without transport-specific prefixes.
type LiveChannel struct {
	Name string      `json:"name"`
	Type ChannelType `json:"type"`
}

func PublicChannel(name string) LiveChannel   { return LiveChannel{Name: name, Type: ChannelPublic} }
func PrivateChannel(name string) LiveChannel  { return LiveChannel{Name: name, Type: ChannelPrivate} }
func PresenceChannel(name string) LiveChannel { return LiveChannel{Name: name, Type: ChannelPresence} }
func EncryptedPrivateChannel(name string) LiveChannel {
	return LiveChannel{Name: name, Type: ChannelEncryptedPrivate}
}

// BroadcastProps merges live prop payloads into an outbound broadcast event map
// so the Inertia v3 client can apply them in-place without a round-trip reload.
func BroadcastProps(eventPayload map[string]any, props map[string]any) map[string]any {
	out := make(map[string]any, len(eventPayload)+1)
	maps.Copy(out, eventPayload)
	out["_inertia"] = map[string]any{"props": props}
	return out
}
