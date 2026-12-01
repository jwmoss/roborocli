.PHONY: build test unit-test vet fmt fmt-check tidy tidy-check check release-tool-check release-check release-snapshot

BINARY ?= roborocli
PKG := ./...
GORELEASER_VERSION := $(shell cat .goreleaser-version)
GORELEASER := goreleaser

build:
	mkdir -p bin
	go build -trimpath -o bin/$(BINARY) ./cmd/$(BINARY)

test: build
	go run ./tests/live bin/$(BINARY)

unit-test:
	go test $(PKG)

vet:
	go vet $(PKG)

fmt:
	gofmt -w $$(find cmd internal tests -name '*.go')

fmt-check:
	@test -z "$$(gofmt -l cmd internal tests)" || { gofmt -l cmd internal tests; exit 1; }

tidy:
	go mod tidy

tidy-check:
	go mod tidy -diff

check: fmt-check tidy-check vet unit-test build

release-tool-check:
	@$(GORELEASER) --version | grep -Eq "^GitVersion: +v?$(subst .,[.],$(GORELEASER_VERSION:v%=%))$$" || { echo "Install GoReleaser $(GORELEASER_VERSION)"; exit 1; }

release-check: release-tool-check
	$(GORELEASER) check || test "$$?" -eq 2

release-snapshot: release-tool-check
	$(GORELEASER) release --snapshot --clean
