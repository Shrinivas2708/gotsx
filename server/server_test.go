package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Shrinivas2708/gotsx/html"
)

type props struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), method, path, nil))
	return w
}

func TestPages(t *testing.T) {
	mux := http.NewServeMux()
	Handle(mux, Page[props]{
		Route: "/",
		Load: func(r *http.Request) (props, error) {
			switch q := r.URL.Query().Get("q"); q {
			case "missing":
				return props{}, fmt.Errorf("post 7: %w", ErrNotFound)
			case "broken":
				return props{}, errors.New("secret database address")
			default:
				return props{Name: q}, nil
			}
		},
		Render: func(b []byte, p *props) []byte { return html.AppendText(append(b, "<p>"...), p.Name) },
		Title:  func(p *props) string { return "Hi " + p.Name },
		Script: "a.js", Preload: []string{"b.js"}, Styles: []string{"c.css"},
	})
	Handle(mux, Page[struct{}]{Route: "/about", Render: func(b []byte, _ *struct{}) []byte { return append(b, "About"...) }})

	w := get(t, mux, "GET", "/?q=%3C/script%3E%3Cb%3E")
	body := w.Body.String()
	for _, want := range []string{
		"<title>Hi &lt;/script&gt;&lt;b&gt;</title>",
		`<div id="root"><p>&lt;/script&gt;&lt;b&gt;</div>`,
		`type="application/json">{"name":"\u003c/script\u003e\u003cb\u003e","tags":[]}</script>`,
		`<link rel="stylesheet" href="/_gotsx/c.css"/><link rel="modulepreload" href="/_gotsx/b.js"/>`,
		`<script type="module" src="/_gotsx/a.js"></script>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in\n%s", want, body)
		}
	}
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("content type %q", got)
	}
	for _, c := range []struct {
		method, path string
		code         int
		body         string
	}{
		{"GET", "/about", 200, `<div id="root">About</div>`},
		{"HEAD", "/about", 200, ""},
		{"GET", "/nope", 404, ""},
		{"POST", "/about", 405, ""},
		{"GET", "/?q=missing", 404, ""},
		{"GET", "/?q=broken", 500, "Internal Server Error"},
	} {
		w := get(t, mux, c.method, c.path)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, w.Body)
		}
		if strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s leaks the error", c.path)
		}
	}
}

func TestAssets(t *testing.T) {
	mux := http.NewServeMux()
	Assets(mux, fstest.MapFS{"a-1.js": {Data: []byte("x")}})
	w := get(t, mux, "GET", AssetPath+"a-1.js")
	if w.Code != 200 || w.Body.String() != "x" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") ||
		!strings.Contains(w.Header().Get("Content-Type"), "javascript") {
		t.Errorf("%d %q %v", w.Code, w.Body, w.Header())
	}
	for _, path := range []string{"", "nope.js"} {
		w := get(t, mux, "GET", AssetPath+path)
		if w.Code != 404 || w.Header().Get("Cache-Control") != "" {
			t.Errorf("%q: %d %v", path, w.Code, w.Header())
		}
	}
}
