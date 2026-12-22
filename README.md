# gotsx

Write React pages and a Go backend. Ship one file, with no Node in production.

> **Status: early.** The page compiler is being built. There is nothing to use yet.

## The idea

- `page.tsx` is a normal React page. `page.go` loads its data.
- At build time, simple TSX is compiled to Go, so the server renders it without a JavaScript engine.
- Pages the compiler cannot handle fall back to an embedded JavaScript engine.
- In the browser it is ordinary React: state, hooks and events work as usual.

See [docs/design.md](docs/design.md) for how it works and what comes next.

## Develop

You need Go 1.27. Node 22 is only needed to rebuild the test files.

```sh
make check    # format, vet, test
make golden   # rebuild expected HTML from real React
```

Each folder in `testdata/cases` holds a page, its props and the HTML that React renders for it.

## License

MIT
