# gotsx

[![CI](https://github.com/Shrinivas2708/gotsx/actions/workflows/ci.yml/badge.svg)](https://github.com/Shrinivas2708/gotsx/actions/workflows/ci.yml)
[![Security](https://github.com/Shrinivas2708/gotsx/actions/workflows/security.yml/badge.svg)](https://github.com/Shrinivas2708/gotsx/actions/workflows/security.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Write React pages and a Go backend. Ship one file, with no Node in production.

> **Status: early.** Simple apps work from a source checkout: see [examples/hello](examples/hello). There is no release and no `build` command yet.

## The idea

- `page.tsx` is a normal React page. `page.go` loads its data.
- At build time, simple TSX is compiled to Go, so the server renders it without a JavaScript engine.
- Pages the compiler cannot handle fall back to an embedded JavaScript engine.
- In the browser it is ordinary React: state, hooks and events work as usual.

See [docs/design.md](docs/design.md) for how it works and what comes next.

## Contributing

Contributions are welcome, and [CONTRIBUTING.md](CONTRIBUTING.md) explains how to start. Good first
steps are test cases for React behavior we do not cover yet.

- Found a bug or have an idea? [Open an issue](https://github.com/Shrinivas2708/gotsx/issues/new/choose).
- Found a vulnerability? Follow [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
