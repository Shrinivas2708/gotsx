# Design

## Rule one: match React exactly

React hydrates server HTML by comparing it with what it would render itself. Compiled pages must
therefore produce the same bytes as `react-dom/server`. Every compiler feature gets a case in
`testdata/cases`, and `want.json` always comes from real React, never from hand editing.

## Pipeline

1. esbuild removes the types from `page.tsx` and turns JSX into plain function calls.
2. A JavaScript parser written in Go reads the result into a syntax tree.
3. The compiler matches the tree against the Go types from `page.go` and writes Go code.
4. If it meets something it does not support, the whole page uses the JavaScript engine instead.
   It never guesses: a slower page is fine, a wrong page is not.
5. `go build` embeds the browser bundle and produces one executable.

Steps 1 to 3 work for a subset of TSX. The fallback in step 4 and the build in step 5 do not exist yet:
for now the compiler reports what it does not support, with the file and line.

## Packages

| Path | Purpose |
| --- | --- |
| `cmd/gotsx` | The command line tool |
| `compiler` | Turns a page into Go code |
| `internal/app` | Finds the pages of a project and compiles them |
| `server` | Serves compiled pages. Generated code calls it |
| `examples/hello` | An example app, tested in Chrome |
| `html` | Runtime called by compiled pages: escaping and number formatting |
| `oracle` | Node script that renders the test cases with React. Tests only |
| `testdata` | Pages, props and expected output |

## Project layout

```
app/
  page.tsx        the page at /
  page.go         its Go package, which declares `type Props struct`
  page_gen.go     written by gotsx generate
  blog/page.tsx   the page at /blog
gotsx_site/       written by gotsx generate: serves all pages and their browser files
```

`page.go` may also declare these functions:

```go
func Load(r *http.Request) (Props, error) // runs for every request
func Title(p *Props) string               // title of the browser tab
```

If `Load` returns `server.ErrNotFound`, the visitor gets a 404. Other errors are logged and give a
500 without details. **Everything in Props is sent to the browser**, so keep secrets out of it.

`site.Handler()` returns an ordinary `http.Handler`, which can be mounted in any Go server.

Each folder is an ordinary Go package. If one page fails, nothing is written and every problem is
listed. Folders that the go command ignores, such as `_drafts`, are skipped.

## What the compiler supports

- Function components, also from other files, with destructured props, defaults and children
- Text, numbers, `? :`, `&&`, `list.map`, early `return`, template strings, arithmetic, `toFixed`
- `useState` (its initial value), `useEffect` and event handlers, which do nothing on the server
- Common HTML elements and attributes. Those with special rules in React, such as `img`, are refused

Components are inlined where they are used, so recursive ones are refused. Props come from a Go
struct through its JSON names. A nil slice counts as an empty list, and the JSON sent to the browser
encodes it as `[]`.

## Roadmap

- [x] Repository, runtime basics, React test cases
- [x] Compile the `shop`, `text`, `compose` and `features` cases
- [ ] Compile form elements and images (`attrs`), dynamic style strings, `filter`, optional chaining
- [ ] JavaScript engine fallback
- [x] `gotsx generate` for every page of a project
- [x] Server: routing, loading data, hydration
- [ ] Routes with parameters, such as `/blog/{slug}`
- [ ] `gotsx dev` and `gotsx build`, with a demo app
- [ ] Later: streaming, static pages, TypeScript routes
