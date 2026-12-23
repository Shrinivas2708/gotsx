// Package server serves compiled pages. Generated code calls it, so an app only
// needs the handler that `gotsx generate` writes.
package server

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Shrinivas2708/gotsx/html"
)

// ErrNotFound makes a page respond with status 404 when Load returns it.
var ErrNotFound = errors.New("page not found")

// AssetPath is where the browser finds scripts and styles.
const AssetPath = "/_gotsx/"

// A Page is a compiled page. Load and Title may be nil.
type Page[P any] struct {
	Route  string
	Load   func(*http.Request) (P, error)
	Render func([]byte, *P) []byte
	Title  func(*P) string

	Script  string   // file that starts React in the browser
	Preload []string // files that Script imports
	Styles  []string
}

// Handle serves the page at its route.
func Handle[P any](mux *http.ServeMux, page Page[P]) {
	pattern := "GET " + page.Route
	if page.Route == "/" {
		pattern += "{$}" // only the root itself
	}
	mux.Handle(pattern, page)
}

// Assets serves scripts and styles. Their names contain a hash of their
// content, so browsers may keep them forever.
func Assets(mux *http.ServeMux, files fs.FS) {
	server := http.StripPrefix(AssetPath, http.FileServerFS(files))
	mux.HandleFunc("GET "+AssetPath+"{file}", func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(files, r.PathValue("file")); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		server.ServeHTTP(w, r)
	})
}

func (p Page[P]) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var props P
	if p.Load != nil {
		var err error
		if props, err = p.Load(r); err != nil {
			fail(w, r, err)
			return
		}
	}
	b, err := p.document(&props)
	if err != nil {
		fail(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(len(b)))
	h.Set("X-Content-Type-Options", "nosniff")
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "private, no-cache") // Props may belong to one user.
	}
	_, _ = w.Write(b) // An error means that the client went away.
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if r.Context().Err() == nil {
		slog.ErrorContext(r.Context(), "page failed", "path", r.URL.Path, "error", err)
	}
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (p Page[P]) document(props *P) ([]byte, error) {
	// The defaults of encoding/json escape <, > and &, so data cannot end the
	// script element. The compiler renders a nil slice as an empty list.
	data, err := json.Marshal(props, jsonv1.DefaultOptionsV1(), json.FormatNilSliceAsNull(false))
	if err != nil {
		return nil, err
	}
	b := make([]byte, 0, 4096)
	b = append(b, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"/>`+
		`<meta name="viewport" content="width=device-width, initial-scale=1"/>`...)
	if p.Title != nil {
		b = append(b, "<title>"...)
		b = html.AppendText(b, p.Title(props))
		b = append(b, "</title>"...)
	}
	for _, f := range p.Styles {
		b = append(b, `<link rel="stylesheet" href="`+AssetPath...)
		b = append(html.AppendText(b, f), `"/>`...)
	}
	for _, f := range p.Preload {
		b = append(b, `<link rel="modulepreload" href="`+AssetPath...)
		b = append(html.AppendText(b, f), `"/>`...)
	}
	// React compares everything in root with its own output: add no spaces.
	b = append(b, `</head><body><div id="root">`...)
	b = p.Render(b, props)
	b = append(b, `</div><script id="props" type="application/json">`...)
	b = append(b, data...)
	b = append(b, `</script><script type="module" src="`+AssetPath...)
	b = append(html.AppendText(b, p.Script), `"></script></body></html>`...)
	return b, nil
}
