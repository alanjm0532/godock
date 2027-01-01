GO ?= go
GOLANGCI_LINT ?= golangci-lint

.PHONY: check fmt lint test vet i18n i18n-unused ent upgrade package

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
	$(GO) run ./scripts/i18ncheck

i18n-unused:
	$(GO) run ./scripts/i18ncheck

ent:
	$(GO) tool ent generate --feature sql/upsert ./internal/storage/ent/schema

vet:
	$(GO) tool mygo vet .

package:
	$(GO) tool mygo build

upgrade:
	$(GO) run ./scripts/upgrade
