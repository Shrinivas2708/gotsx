// Command gotsx compiles React pages and a Go backend into one executable.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/Shrinivas2708/gotsx/internal/app"
)

const usage = `gotsx: React pages and a Go backend in one executable

Usage:
  gotsx generate [project]   compile every app/**/page.tsx to Go
  gotsx version              print the version
  gotsx help                 print this help

The build and dev commands are not written yet. See docs/design.md.
`

func generate(args []string, stdout, stderr io.Writer) int {
	project := "."
	switch len(args) {
	case 0:
	case 1:
		project = args[0]
	default:
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	pages, err := app.Generate(project)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	for _, p := range pages {
		file := p.Generated()
		if wd, err := os.Getwd(); err == nil {
			if rel, err := filepath.Rel(wd, file); err == nil {
				file = rel
			}
		}
		_, _ = fmt.Fprintf(stdout, "%s -> %s\n", p.Route, file)
	}
	return 0
}

// release is set by scripts/release.sh.
var release string

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "generate":
		return generate(args[1:], stdout, stderr)
	case "version", "--version":
		_, _ = fmt.Fprintln(stdout, "gotsx", version())
	case "help", "--help", "-h":
		_, _ = fmt.Fprint(stdout, usage)
	default:
		_, _ = fmt.Fprintf(stderr, "gotsx: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
	return 0
}

func version() string {
	if release != "" {
		return release
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
