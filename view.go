package inertia

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// View carries the page object, SSR head/body markup, and custom template data into a RootView.
type View struct {
	Page *Page
	Head []string
	Body string
	Data map[string]any
	SSR  bool
}

// RootView renders the full HTML document on the initial (non-Inertia) page load.
type RootView func(v *View) string

// DefaultRootView renders a minimal standards-compliant HTML5 shell.
func DefaultRootView(v *View) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
%s
</head>
<body>
%s
</body>
</html>
`, strings.Join(v.Head, "\n"), v.Body)
}

var scriptJSONReplacer = strings.NewReplacer(
	"</", `<\/`,
	"<!--", `\u003c!--`,
	"\u2028", `\u2028`,
	"\u2029", `\u2029`,
)

// buildClientBody renders the Inertia v3 client mount element and page JSON script tag.
func buildClientBody(pageID string, page *Page) (string, error) {
	if pageID == "" {
		pageID = "app"
	}
	raw, err := json.Marshal(page)
	if err != nil {
		return "", err
	}
	// Escape </script>, HTML comments (<!--), and JS line separators so embedded JSON
	// can never break out of the <script> element.
	safeJSON := scriptJSONReplacer.Replace(string(raw))
	escapedID := html.EscapeString(pageID)
	return fmt.Sprintf(
		`<script data-page="%s" type="application/json">%s</script><div id="%s"></div>`,
		escapedID,
		safeJSON,
		escapedID,
	), nil
}
