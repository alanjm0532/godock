GO ?= go
GOLANGCI_LINT ?= golangci-lint

.PHONY: check fmt lint test vet i18n upgrade

check: lint test i18n

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './.git/*')

lint:
	$(GOLANGCI_LINT) run ./...
	$(GO) tool mygo vet .

test:
	CGO_ENABLED=0 $(GO) test ./...

i18n:
	$(GO) tool mygo i18n check -generated .

vet:
	$(GO) tool mygo vet .

upgrade:
	$(GO) run ./scripts/upgrade
