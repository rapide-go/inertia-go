package inertia

// ScrollMetadata carries pagination links for Inertia's <InfiniteScroll> component.
type ScrollMetadata struct {
	PageName     string `json:"pageName"`
	PreviousPage any    `json:"previousPage"`
	NextPage     any    `json:"nextPage"`
	CurrentPage  any    `json:"currentPage"`
}

// PagesScroll builds ScrollMetadata for page-number pagination.
func PagesScroll(pageName string, currentPage, lastPage int) ScrollMetadata {
	if pageName == "" {
		pageName = "page"
	}
	var prev, next any
	if currentPage > 1 {
		p := currentPage - 1
		if lastPage > 0 && p > lastPage {
			p = lastPage
		}
		prev = p
	}
	if currentPage < lastPage {
		next = currentPage + 1
	}
	return ScrollMetadata{
		PageName:     pageName,
		PreviousPage: prev,
		NextPage:     next,
		CurrentPage:  currentPage,
	}
}

// CursorsScroll builds ScrollMetadata for cursor-based pagination.
func CursorsScroll(cursorName string, previous, next, current *string) ScrollMetadata {
	if cursorName == "" {
		cursorName = "cursor"
	}
	var prev, nxt, cur any
	if previous != nil {
		prev = *previous
	}
	if next != nil {
		nxt = *next
	}
	if current != nil {
		cur = *current
	} else {
		cur = 1
	}
	return ScrollMetadata{
		PageName:     cursorName,
		PreviousPage: prev,
		NextPage:     nxt,
		CurrentPage:  cur,
	}
}

// ProvidesScrollMetadata can be implemented by any paginated type.
type ProvidesScrollMetadata interface {
	ScrollMetadata() ScrollMetadata
}
