GO ?= go
GOLANGCI_LINT ?= golangci-lint

.PHONY: check fmt lint test vet i18n ent upgrade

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

ent:
	$(GO) run entgo.io/ent/cmd/ent generate --feature sql/upsert ./internal/storage/ent/schema

vet:
	$(GO) tool mygo vet .

upgrade:
	$(GO) run ./scripts/upgrade
