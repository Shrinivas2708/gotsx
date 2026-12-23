package app

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
)

// siteDir holds the generated package that serves all pages.
const siteDir = "gotsx_site"

// site returns the source of the package that serves all pages.
func site(pages []Page, info []pageInfo, bundles []bundle) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(header + ` DO NOT EDIT.

// Package site serves the pages in the app folder.
package site

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/Shrinivas2708/gotsx/server"

`)
	for i, p := range info {
		fmt.Fprintf(&b, "p%d %q\n", i, p.importPath)
	}
	b.WriteString(`)

//go:embed static
var static embed.FS

// Handler serves every page and its browser files.
func Handler() http.Handler {
	mux := http.NewServeMux()
	files, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	server.Assets(mux, files)
`)
	for i, p := range pages {
		fmt.Fprintf(&b, "server.Handle(mux, server.Page[p%d.Props]{\nRoute: %q,\nRender: p%d.Render,\n", i, p.Route, i)
		if info[i].load {
			fmt.Fprintf(&b, "Load: p%d.Load,\n", i)
		}
		if info[i].title {
			fmt.Fprintf(&b, "Title: p%d.Title,\n", i)
		}
		fmt.Fprintf(&b, "Script: %q,\nPreload: %#v,\nStyles: %#v,\n})\n", bundles[i].script, bundles[i].preload, bundles[i].styles)
	}
	b.WriteString("return mux\n}\n")
	return format.Source(b.Bytes())
}

// writeSite writes the site package and removes browser files of older builds.
func writeSite(project string, code []byte, files map[string][]byte) error {
	dir := filepath.Join(project, siteDir)
	static := filepath.Join(dir, "static")
	old, err := os.ReadDir(static)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(static, 0o755); err != nil {
		return err
	}
	// This fails if the folder is not ours, before anything is removed.
	if err := write(filepath.Join(dir, "site.go"), code); err != nil {
		return err
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(static, name), content, 0o644); err != nil {
			return err
		}
	}
	for _, f := range old {
		if _, keep := files[f.Name()]; !keep && !f.IsDir() {
			if err := os.Remove(filepath.Join(static, f.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
