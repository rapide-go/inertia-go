package inertia

// HTTP headers that define the Inertia v3 protocol.
const (
	HeaderInertia                   = "X-Inertia"
	HeaderVersion                   = "X-Inertia-Version"
	HeaderLocation                  = "X-Inertia-Location"
	HeaderRedirect                  = "X-Inertia-Redirect"
	HeaderPartialComponent          = "X-Inertia-Partial-Component"
	HeaderPartialOnly               = "X-Inertia-Partial-Data"
	HeaderPartialExcept             = "X-Inertia-Partial-Except"
	HeaderReset                     = "X-Inertia-Reset"
	HeaderErrorBag                  = "X-Inertia-Error-Bag"
	HeaderInfiniteScrollMergeIntent = "X-Inertia-Infinite-Scroll-Merge-Intent"
	HeaderExceptOnceProps           = "X-Inertia-Except-Once-Props"
	HeaderPurpose                   = "Purpose"
)
