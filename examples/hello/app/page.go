// Package app is the page at /.
package app

import (
	"cmp"
	"net/http"
)

// Props is what the page receives.
type Props struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
	Todos []Todo `json:"todos"`
}

// Todo is one line of the list.
type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// Load runs on the server for every request.
func Load(r *http.Request) (Props, error) {
	return Props{
		Name:  cmp.Or(r.URL.Query().Get("name"), "world"),
		Start: 3,
		Todos: []Todo{{1, "Write pages in React", true}, {2, "Load data in Go", true}, {3, "Ship one file", false}},
	}, nil
}

// Title is the title of the browser tab.
func Title(p *Props) string { return "Hello " + p.Name }
