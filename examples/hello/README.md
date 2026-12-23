# Example app

Two pages: one loads data in Go and has a counter, the other is static.

From the repository root, `make example` builds it and tests it in Chrome. To run it yourself:

```sh
go build -o bin/gotsx ./cmd/gotsx
cd examples/hello
npm install
../../bin/gotsx generate
go run .
```

Then open http://localhost:8080. The finished program needs neither Node nor these files.
