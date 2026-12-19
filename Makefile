GO ?= go
GOLANGCI_LINT ?= golangci-lint

.PHONY: check fmt lint test vet upgrade

check: lint test

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './.git/*')

lint:
	$(GOLANGCI_LINT) run ./...
	$(GO) tool mygo vet .

test:
	CGO_ENABLED=0 $(GO) test ./...

vet:
	$(GO) tool mygo vet .

upgrade:
	$(GO) run ./cmd/upgrade
