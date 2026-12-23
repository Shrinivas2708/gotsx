// Package about is the page at /about.
package about

// Props is empty: the page needs no data.
type Props struct{}

// Title is the title of the browser tab.
func Title(*Props) string { return "About" }
