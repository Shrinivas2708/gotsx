# Contributing

Thanks for helping. For anything larger than a small fix, please open an issue first so we can agree
on the approach.

## Set up

You need Go 1.27. Node 22 is only needed for `make golden`.

```sh
git clone https://github.com/Shrinivas2708/gotsx
cd gotsx
make check
```

## The one big rule

Compiled pages must produce exactly the same HTML as React. To add or fix rendering:

1. Extend a case in `testdata/cases`, or add one with `page.tsx`, `props.go` and `props.json`, which
   holds a list of props to try. List new cases in `compiler/compiler_test.go`.
2. Run `make golden`. Real React writes `want.json`. Never edit that file by hand.
3. Change the compiler, run `make generate`, and repeat until `make check` passes.

If the compiler cannot handle something safely, it must fall back, not guess.
[docs/design.md](docs/design.md) explains the design.

## Pull requests

- Work on a branch. `main` only accepts pull requests that pass CI.
- Keep each pull request to one change, and add tests for new behavior.
- Pull requests are squashed, so the title becomes the commit message. Write it like
  "Escape quotes in attributes".
- Add a line to `CHANGELOG.md` if users will notice the change.
- New dependencies need a good reason. Please raise them in an issue first.

By contributing, you agree that your work is released under the [MIT license](LICENSE).

## Releasing (maintainers)

1. In a pull request, move the "Unreleased" notes in `CHANGELOG.md` under the new version.
2. After it is merged, tag `main` and push the tag:

   ```sh
   git switch main && git pull
   git tag -a v0.1.0 -m v0.1.0
   git push origin v0.1.0
   ```

The release workflow tests the code, builds for Linux, macOS and Windows, signs a record of where the
files were built, and publishes them. Published tags cannot be moved or deleted, so fix a bad release
with a new version.
