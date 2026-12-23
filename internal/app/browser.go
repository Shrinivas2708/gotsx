package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// A bundle lists the browser files of one page.
type bundle struct {
	script  string
	preload []string
	styles  []string
}

// entry starts React on a page that the server rendered.
const entry = `import { createElement } from "react";
import { hydrateRoot } from "react-dom/client";
import Page from "./page.tsx";
const props = JSON.parse(document.getElementById("props").textContent);
hydrateRoot(document.getElementById("root"), createElement(Page, props));
`

const entryPrefix = "gotsx-page:"

// bundlePages builds the browser code of every page. Pages share common files.
func bundlePages(project string, pages []Page) ([]bundle, map[string][]byte, error) {
	out := filepath.Join(project, siteDir, "static")
	var entries []api.EntryPoint
	for i, p := range pages {
		name := strings.ReplaceAll(strings.Trim(p.Route, "/"), "/", "-")
		if name == "" {
			name = "index"
		}
		// The number keeps names such as /a-b and /a/b apart.
		entries = append(entries, api.EntryPoint{
			InputPath:  entryPrefix + strconv.Itoa(i),
			OutputPath: fmt.Sprintf("%s-%d", name, i),
		})
	}
	built := api.Build(api.BuildOptions{
		EntryPointsAdvanced: entries,
		AbsWorkingDir:       project,
		Outdir:              out,
		Bundle:              true,
		Splitting:           true,
		Metafile:            true,
		Format:              api.FormatESModule,
		Platform:            api.PlatformBrowser,
		Target:              api.ES2020,
		JSX:                 api.JSXAutomatic,
		MinifySyntax:        true,
		MinifyWhitespace:    true,
		MinifyIdentifiers:   true,
		EntryNames:          "[name]-[hash]",
		ChunkNames:          "shared-[hash]",
		AssetNames:          "[name]-[hash]",
		PublicPath:          "/_gotsx/",
		Define:              map[string]string{"process.env.NODE_ENV": `"production"`},
		LogLevel:            api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "gotsx", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: "^" + entryPrefix}, func(a api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{Path: strings.TrimPrefix(a.Path, entryPrefix), Namespace: "gotsx"}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "gotsx"}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
				i, err := strconv.Atoi(a.Path)
				if err != nil {
					return api.OnLoadResult{}, err
				}
				code := entry
				return api.OnLoadResult{Contents: &code, ResolveDir: pages[i].Dir, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	if len(built.Errors) > 0 {
		return nil, nil, bundleError(built.Errors)
	}

	files := map[string][]byte{}
	for _, f := range built.OutputFiles {
		files[filepath.Base(f.Path)] = f.Contents
	}
	bundles := make([]bundle, len(pages))
	var meta struct {
		Outputs map[string]struct {
			EntryPoint string
			CSSBundle  string `json:"cssBundle"`
			Imports    []struct{ Path, Kind string }
		}
	}
	if err := json.Unmarshal([]byte(built.Metafile), &meta); err != nil {
		return nil, nil, err
	}
	for name, o := range meta.Outputs {
		number, ok := strings.CutPrefix(o.EntryPoint, "gotsx:")
		if !ok {
			continue
		}
		i, err := strconv.Atoi(number)
		if err != nil {
			return nil, nil, err
		}
		b := bundle{script: path.Base(name)}
		if o.CSSBundle != "" {
			b.styles = []string{path.Base(o.CSSBundle)}
		}
		// Follow static imports, so that the browser fetches them all at once.
		queue := []string{name}
		for len(queue) > 0 {
			next := meta.Outputs[queue[0]]
			queue = queue[1:]
			for _, m := range next.Imports {
				if file := path.Base(m.Path); m.Kind == "import-statement" && !slices.Contains(b.preload, file) {
					b.preload = append(b.preload, file)
					queue = append(queue, m.Path)
				}
			}
		}
		slices.Sort(b.preload)
		bundles[i] = b
	}
	return bundles, files, nil
}

func bundleError(messages []api.Message) error {
	var all []error
	for _, m := range messages {
		if strings.HasPrefix(m.Text, `Could not resolve "react`) {
			return errors.New("React is not installed: run `npm install react react-dom` in the project")
		}
		if m.Location != nil {
			all = append(all, fmt.Errorf("%s:%d:%d: %s", m.Location.File, m.Location.Line, m.Location.Column+1, m.Text))
		} else {
			all = append(all, errors.New(m.Text))
		}
	}
	return errors.Join(all...)
}
