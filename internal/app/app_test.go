package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Shrinivas2708/gotsx/compiler"
)

const (
	home   = `export default ({ user }: { user: { name: string } }) => <h1>Hi {user.name}</h1>`
	homeGo = "package app\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/site/store\"\n)\n\ntype Props struct {\n\tUser store.User `json:\"user\"`\n}\n\n" +
		"func use(p *Props) []byte { return Render(nil, p) }\n\n" +
		"func Load(r *http.Request) (Props, error) { return Props{}, nil }\n\nfunc Title(p *Props) string { return p.User.Name }\n"
	store = "package store\n\ntype User struct {\n\tName string `json:\"name\"`\n}\n"
	empty = "package x\n\ntype Props struct{}\n"
)

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/site\n\ngo 1.27.0\n"
	// A stand-in for React, so that the tests need no download.
	files["node_modules/react/index.js"] = `export const createElement = () => "react"`
	files["node_modules/react/jsx-runtime.js"] = `export const jsx = () => "jsx", jsxs = jsx, Fragment = "f"`
	files["node_modules/react-dom/client.js"] = `export const hydrateRoot = () => "dom"`
	for name, content := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestGenerate(t *testing.T) {
	dir := project(t, map[string]string{
		"store/store.go":                 store,
		"app/page.tsx":                   home,
		"app/page.go":                    homeGo,
		"app/docs/start/style.css":       "p { color: red }",
		"gotsx_site/static/old-1.js":     "from an older build",
		"gotsx_site/site.go":             header + " DO NOT EDIT.\n\npackage site\n",
		"app/docs/start/page.tsx":        `import "./style.css"; export default () => <p>Start</p>`,
		"app/docs/start/page.go":         empty,
		"app/docs/start/page_gen.go":     header + " DO NOT EDIT.\n\npackage x\n\nvar broken = missing\n",
		"app/_drafts/page.tsx":           "not even code",
		"app/docs/node_modules/page.tsx": "not even code",
	})
	pages, err := Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	var routes []string
	for _, p := range pages {
		routes = append(routes, p.Route)
	}
	if got := strings.Join(routes, " "); got != "/ /docs/start" {
		t.Errorf("routes: %s", got)
	}
	for file, want := range map[string]string{
		"app/page_gen.go":            "html.AppendText(b, p.User.Name)",
		"app/docs/start/page_gen.go": `"<p>Start</p>"`,
	} {
		code, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(code), want) {
			t.Errorf("%s: no %s in\n%s", file, want, code)
		}
	}
	code, err := os.ReadFile(filepath.Join(dir, "gotsx_site/site.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`p1 "example.com/site/app/docs/start"`, "Load:   p0.Load", "Title:  p0.Title",
		`Route:   "/docs/start"`, `Styles:  []string{"docs-start-1-`,
	} {
		if !strings.Contains(strings.Join(strings.Fields(string(code)), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("site.go: no %s in\n%s", want, code)
		}
	}
	if strings.Contains(string(code), "p1.Load") {
		t.Error("the page without Load has one")
	}
	files, err := filepath.Glob(filepath.Join(dir, "gotsx_site/static/*"))
	if err != nil || len(files) != 4 { // two pages, one shared file, one style
		t.Errorf("browser files: %v %v", files, err)
	}
}

func TestGenerateErrors(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"no app folder": {map[string]string{}, []string{"does not exist"}},
		"no pages":      {map[string]string{"app/x.txt": ""}, []string{"no page.tsx"}},
		"no page.go":    {map[string]string{"app/a/page.tsx": home}, []string{"page /a: ", "page.go is missing"}},
		"no Props":      {map[string]string{"app/page.tsx": home, "app/page.go": "package x\n"}, []string{"has no Props type"}},
		"Props is not a struct": {
			map[string]string{"app/page.tsx": home, "app/page.go": "package x\n\ntype Props int\n"},
			[]string{"plain struct"},
		},
		"Go error": {
			map[string]string{"app/page.tsx": home, "app/page.go": empty + "\nvar n int = \"a\"\n"},
			[]string{"page.go:5:13"},
		},
		"every failing page is reported": {
			map[string]string{
				"app/a/page.tsx": `export default () => <img src="/x.png" />`, "app/a/page.go": empty,
				"app/b/page.tsx": home, "app/b/page.go": empty,
				"app/c/page.tsx": `export default () => <p />`, "app/c/page.go": empty,
			},
			[]string{"page /a: page.tsx:1:", "page /b: page.tsx:1:"},
		},
		"wrong Load": {
			map[string]string{"app/page.tsx": home, "app/page.go": empty + "\nfunc Load() Props { return Props{} }\n"},
			[]string{"page /: Load must be a func(*net/http.Request) (Props, error)"},
		},
		"package main": {
			map[string]string{"app/page.tsx": home, "app/page.go": "package main\n\ntype Props struct{}\n\nfunc main() {}\n"},
			[]string{"package main cannot be a page"},
		},
		"a missing npm package": {
			map[string]string{"app/page.tsx": `import x from "nope"; export default () => <p>{x}</p>`, "app/page.go": empty},
			[]string{`Could not resolve "nope"`},
		},
		"a site folder that is not ours": {
			map[string]string{"app/page.tsx": `export default () => <p />`, "app/page.go": empty, "gotsx_site/site.go": "package site\n"},
			[]string{"was not made by gotsx"},
		},
		"a file that is not ours": {
			map[string]string{"app/page.tsx": `export default () => <p />`, "app/page.go": empty, "app/page_gen.go": "package x\n"},
			[]string{"was not made by gotsx"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := project(t, c.files)
			_, err := Generate(dir)
			if err == nil {
				t.Fatal("no error")
			}
			if name == "Go error" && strings.Count(err.Error(), "page.go:5:13") != 1 {
				t.Errorf("reported more than once: %v", err)
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("no %q in: %v", w, err)
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "app/c/page_gen.go")); err == nil {
				t.Error("wrote a page although others failed")
			}
		})
	}
}

func TestUnsupportedStaysVisible(t *testing.T) {
	dir := project(t, map[string]string{"app/page.tsx": `export default () => <img />`, "app/page.go": empty})
	if _, err := Generate(dir); !errors.As(err, new(*compiler.Unsupported)) {
		t.Errorf("got %v", err)
	}
}
