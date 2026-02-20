GO ?= go

.PHONY: fmt test build tidy

fmt:
	$(GO) fmt ./...

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/gowork-doctor

tidy:
	$(GO) mod tidy
