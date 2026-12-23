.PHONY: example generate check test fuzz lint golden release-build

FUZZTIME ?= 15s

check: ## format, vet and test: run this before a pull request
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

test:
	go test ./...

fuzz: ## a short run of every fuzz test
	go test ./html -run '^$$' -fuzz '^FuzzAppendText$$' -fuzztime $(FUZZTIME)
	go test ./html -run '^$$' -fuzz '^FuzzAppendNumber$$' -fuzztime $(FUZZTIME)

lint: ## needs golangci-lint v2
	golangci-lint run

golden: ## rebuild the golden files from real React
	cd oracle && npm ci --ignore-scripts --no-audit --no-fund && npm run golden

generate: ## recompile the test pages after a compiler change
	go test ./compiler -run TestMatchesReact -update

example: ## build the example app and test it in Chrome (set CHROME to use another browser)
	go build -o bin/gotsx ./cmd/gotsx
	cd examples/hello && npm ci --ignore-scripts --no-audit --no-fund && ../../bin/gotsx generate && \
		go mod tidy -diff && go vet ./... && go build -o hello . && ./test.sh

release-build: ## build release archives locally without publishing
	scripts/release.sh v0.0.0-local
