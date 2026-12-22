.PHONY: check test golden

check: ## format, vet and test
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

test:
	go test ./...

golden: ## rebuild the golden files from real React
	cd oracle && npm ci --no-audit --no-fund && npm run golden
