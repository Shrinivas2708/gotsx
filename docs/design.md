# Design

## Rule one: match React exactly

React hydrates server HTML by comparing it with what it would render itself. Compiled pages must
therefore produce the same bytes as `react-dom/server`. Every compiler feature gets a case in
`testdata/cases`, and `want.html` always comes from real React, never from hand editing.

## Pipeline

1. esbuild removes the types from `page.tsx` and turns JSX into plain function calls.
2. A JavaScript parser written in Go reads the result into a syntax tree.
3. The compiler matches the tree against the Go types from `page.go` and writes Go code.
4. If it meets something it does not support, the whole page uses the JavaScript engine instead.
   It never guesses: a slower page is fine, a wrong page is not.
5. `go build` embeds the browser bundle and produces one executable.

Steps 1 to 5 are the plan. Only the `html` runtime package and the test cases exist today.

## Packages

| Path | Purpose |
| --- | --- |
| `cmd/gotsx` | The command line tool |
| `html` | Runtime called by compiled pages: escaping and number formatting |
| `oracle` | Node script that renders the test cases with React. Tests only |
| `testdata` | Pages, props and expected output |

## Roadmap

- [x] Repository, runtime basics, React test cases
- [ ] Compile the `shop` and `text` cases
- [ ] Compile `attrs` and `compose`, including the first render of `useState`
- [ ] JavaScript engine fallback
- [ ] `page.tsx` and `page.go` routing, hydration
- [ ] `gotsx dev` and `gotsx build`, with a demo app
- [ ] Later: streaming, static pages, TypeScript routes
