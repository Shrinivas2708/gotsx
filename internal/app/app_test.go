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
	homeGo = "package app\n\nimport \"example.com/site/store\"\n\ntype Props struct {\n\tUser store.User `json:\"user\"`\n}\n\n" +
		"func use(p *Props) []byte { return Render(nil, p) }\n"
	store = "package store\n\ntype User struct {\n\tName string `json:\"name\"`\n}\n"
	empty = "package x\n\ntype Props struct{}\n"
)

func site(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/site\n\ngo 1.27.0\n"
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
	dir := site(t, map[string]string{
		"store/store.go":                 store,
		"app/page.tsx":                   home,
		"app/page.go":                    homeGo,
		"app/docs/start/page.tsx":        `export default () => <p>Start</p>`,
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
		"a file that is not ours": {
			map[string]string{"app/page.tsx": `export default () => <p />`, "app/page.go": empty, "app/page_gen.go": "package x\n"},
			[]string{"was not made by gotsx"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := site(t, c.files)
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
	dir := site(t, map[string]string{"app/page.tsx": `export default () => <img />`, "app/page.go": empty})
	if _, err := Generate(dir); !errors.As(err, new(*compiler.Unsupported)) {
		t.Errorf("got %v", err)
	}
}
