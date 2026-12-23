package compiler

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/grafana/sobek/ast"
	"github.com/grafana/sobek/file"
	"github.com/grafana/sobek/parser"
)

// A module is a page and everything it imports, as one script without types.
type module struct {
	file  *file.File
	decls map[string]ast.Expression // top-level functions and constants
	react map[string]string         // local name to the name React exports
	page  string                    // local name of the default export
}

func parse(path string) (*module, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	built := api.Build(api.BuildOptions{
		EntryPoints: []string{abs},
		Bundle:      true,
		Outdir:      filepath.Dir(abs),
		Format:      api.FormatESModule,
		Platform:    api.PlatformBrowser,
		JSX:         api.JSXAutomatic,
		External:    []string{"react", "react/jsx-runtime"},
		Define:      map[string]string{"process.env.NODE_ENV": `"production"`},
		Sourcemap:   api.SourceMapInline,
		LogLevel:    api.LogLevelSilent,
	})
	if len(built.Errors) > 0 {
		m := built.Errors[0]
		if m.Location != nil {
			return nil, fmt.Errorf("%s:%d:%d: %s", path, m.Location.Line, m.Location.Column+1, m.Text)
		}
		return nil, fmt.Errorf("%s: %s", path, m.Text)
	}
	var source string
	for _, f := range built.OutputFiles {
		if strings.HasSuffix(f.Path, ".js") {
			source = string(f.Contents)
		}
	}
	program, err := parser.ParseFile(nil, path, source, 0, parser.IsModule)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	m := &module{file: program.File, decls: map[string]ast.Expression{}, react: map[string]string{}}
	for _, s := range program.Body {
		if err := m.add(s); err != nil {
			return nil, err
		}
	}
	if m.page == "" {
		return nil, fmt.Errorf("%s: the page has no default export", path)
	}
	return m, nil
}

func (m *module) add(s ast.Statement) error {
	switch s := s.(type) {
	case *ast.ImportDeclaration:
		if s.ImportClause == nil || s.ImportClause.NamedImports == nil ||
			s.ImportClause.ImportedDefaultBinding != nil {
			return m.unsupported(s, "only named imports from React are supported")
		}
		for _, i := range s.ImportClause.NamedImports.ImportsList {
			local := i.Alias
			if local == "" {
				local = i.IdentifierName
			}
			m.react[local.String()] = i.IdentifierName.String()
		}
	case *ast.ExportDeclaration:
		if s.NamedExports == nil {
			return m.unsupported(s, "this kind of export is not supported")
		}
		for _, e := range s.NamedExports.ExportsList {
			if e.Alias == "default" {
				m.page = e.IdentifierName.String()
			}
		}
	case *ast.FunctionDeclaration:
		m.decls[s.Function.Name.Name.String()] = s.Function
	case *ast.LexicalDeclaration:
		return m.bindings(s, s.List)
	case *ast.VariableStatement:
		return m.bindings(s, s.List)
	case *ast.EmptyStatement:
	default:
		return m.unsupported(s, "top-level code with side effects is not supported")
	}
	return nil
}

func (m *module) bindings(at ast.Node, list []*ast.Binding) error {
	for _, b := range list {
		id, ok := b.Target.(*ast.Identifier)
		if !ok || b.Initializer == nil {
			return m.unsupported(at, "this top-level declaration is not supported")
		}
		m.decls[id.Name.String()] = b.Initializer
	}
	return nil
}

// Unsupported reports code that the compiler does not handle. The page is still
// valid React, so callers should render it with a JavaScript engine instead.
type Unsupported struct {
	Pos    string // file:line:column
	Reason string
}

func (e *Unsupported) Error() string { return e.Pos + ": " + e.Reason }

func (m *module) unsupported(at ast.Node, format string, args ...any) error {
	p := m.file.Position(int(at.Idx0()) - m.file.Base())
	return &Unsupported{
		Pos:    fmt.Sprintf("%s:%d:%d", filepath.Base(p.Filename), p.Line, p.Column),
		Reason: fmt.Sprintf(format, args...),
	}
}
