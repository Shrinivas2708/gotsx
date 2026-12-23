package compiler

import (
	"encoding/json"
	"errors"
	"flag"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Shrinivas2708/gotsx/testdata/cases/compose"
	"github.com/Shrinivas2708/gotsx/testdata/cases/features"
	"github.com/Shrinivas2708/gotsx/testdata/cases/shop"
	"github.com/Shrinivas2708/gotsx/testdata/cases/text"
)

var update = flag.Bool("update", false, "rewrite the generated page_gen.go files")

func compileCase(t *testing.T, dir string) ([]byte, error) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, "props.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check(f.Name.Name, fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	props := pkg.Scope().Lookup("Props").Type().(*types.Named)
	return Compile(filepath.Join(dir, "page.tsx"), pkg.Name(), props)
}

// TestMatchesReact renders every set of props with the compiled page and
// compares the HTML with what React produced.
func TestMatchesReact(t *testing.T) {
	t.Run("shop", matches(shop.Render))
	t.Run("text", matches(text.Render))
	t.Run("compose", matches(compose.Render))
	t.Run("features", matches(features.Render))
}

func matches[P any](render func([]byte, *P) []byte) func(*testing.T) {
	return func(t *testing.T) {
		dir := filepath.Join("../testdata/cases", filepath.Base(t.Name()))
		code, err := compileCase(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "page_gen.go")
		if *update {
			if err := os.WriteFile(file, code, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Skip("updated: run the tests again")
		}
		if old, _ := os.ReadFile(file); string(old) != string(code) {
			t.Fatal("page_gen.go is out of date: run `make generate`")
		}
		var props []P
		var want []string
		load(t, filepath.Join(dir, "props.json"), &props)
		load(t, filepath.Join(dir, "want.json"), &want)
		if len(props) == 0 || len(props) != len(want) {
			t.Fatalf("%d props, %d results", len(props), len(want))
		}
		for i := range props {
			if got := string(render(nil, &props[i])); got != want[i] {
				t.Fatalf("props %d\n got %s\nwant %s", i, got, want[i])
			}
		}
	}
}

func load(t *testing.T, file string, v any) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

// Pages outside the subset must be refused, never compiled to something wrong.
func TestUnsupported(t *testing.T) {
	if _, err := compileCase(t, "../testdata/cases/attrs"); !errors.As(err, new(*Unsupported)) {
		t.Errorf("attrs: got %v", err)
	}
	const props = "package page\n\ntype Props struct {\n\tName string `json:\"name\"`\n\tPlus string `json:\"plus,omitempty\"`\n" +
		"\tNext *Props `json:\"next\"`\n\tAny map[string]int `json:\"any\"`\n\tN int `json:\"n\"`\n}\n"
	for _, c := range []struct{ page, reason string }{
		{`export default (p: any) => <img src={p.name} />`, "<img> is not supported"},
		{`export default (p: any) => <p dangerouslySetInnerHTML={{ __html: p.name }} />`, "dangerouslySetInnerHTML"},
		{`export default (p: any) => <p {...p} />`, "spreading"},
		{`export default (p: any) => <p>{p.missing}</p>`, `no JSON field "missing"`},
		{`export default (p: any) => <p>{p.Name}</p>`, `no JSON field "Name"`},
		{`export default (p: any) => <p>{p.plus}</p>`, `"omitempty"`},
		{`export default (p: any) => <p>{p.next.name}</p>`, "may be null"},
		{`export default (p: any) => <p>{p.any}</p>`, "map[string]int"},
		{`export default (p: any) => <p>{Date.now()}</p>`, "not supported"},
		{`export default (p: any) => <p>{window.x}</p>`, "window is not available"},
		{`export default (p: any) => <p>{p.name < "b"}</p>`, "< is not supported"},
		{`export default (p: any) => <p>{p.n || "none"}</p>`, "|| is only supported"},
		{`import { useId } from "react"; export default () => <p>{useId()}</p>`, "not supported"},
		{`import { useState } from "react"; export default (p: any) => { const [n] = useState(() => 1); return <p>{n}</p> }`, "initial state"},
		{`const A = () => <A />; export default () => <A />`, "recursive"},
		{`let n = 0; export default () => { n++; return <p>{n}</p> }`, "statement"},
		{`globalThis.x = 1; export default () => <p />`, "side effects"},
		{`export default (p: any) => { for (;;) {} }`, "statement"},
		{`class A { render() { return <p /> } } export default (p: any) => <A />`, "not"},
		{`export default async () => <p />`, "async"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "props.go"), props)
		write(t, filepath.Join(dir, "page.tsx"), c.page)
		code, err := compileCase(t, dir)
		var u *Unsupported
		if !errors.As(err, &u) {
			t.Errorf("%s: got %v\n%s", c.page, err, code)
			continue
		}
		if !strings.Contains(u.Reason, c.reason) || !strings.HasPrefix(u.Pos, "page.tsx:") {
			t.Errorf("%s: got %v", c.page, err)
		}
	}
}

func TestSyntaxError(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "props.go"), "package page\n\ntype Props struct{}\n")
	write(t, filepath.Join(dir, "page.tsx"), "export default () => <p>")
	_, err := compileCase(t, dir)
	if err == nil || errors.As(err, new(*Unsupported)) || !strings.Contains(err.Error(), "page.tsx:1:") {
		t.Errorf("got %v", err)
	}
}

func write(t *testing.T, file, content string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkRender(b *testing.B) {
	p := shop.Props{Title: "Shop"}
	for i := range 100 {
		p.Items = append(p.Items, shop.Item{ID: i, Name: "Product <1> & co", Price: float64(i) * 1.37, Stock: i % 4})
	}
	var buf []byte
	b.ReportAllocs()
	for b.Loop() {
		buf = shop.Render(buf[:0], &p)
	}
}
