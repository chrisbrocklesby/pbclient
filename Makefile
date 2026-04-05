SHELL := /bin/bash
MODULE ?= github.com/chrisbrocklesby/pbclient
VERSION ?= v1.0.9
PKG_PAGE ?= https://pkg.go.dev/$(MODULE)
PROXY_INFO_URL ?= https://proxy.golang.org/$(MODULE)/@v/$(VERSION).info

.PHONY: help setup tidy fmt vet test check example release tag push-tag request-index clean

help:
	@echo "Targets:"
	@echo "  make setup                - run go mod tidy"
	@echo "  make fmt                  - run go fmt"
	@echo "  make vet                  - run go vet"
	@echo "  make test                 - run go test ./..."
	@echo "  make check                - tidy + fmt + vet + test"
	@echo "  make example              - run example app"
	@echo "  make tag VERSION=v0.1.0   - create git tag"
	@echo "  make push-tag VERSION=v0.1.0 - push git tag"
	@echo "  make release VERSION=v0.1.0 - check + tag + push tag"
	@echo "  make request-index VERSION=v0.1.0 - ask Go proxy/pkg.go.dev to fetch module"
	@echo "  make clean                - remove common temp files"

setup: tidy

tidy:
	go mod tidy

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./...

check: tidy fmt vet test

example:
	go run ./example

tag:
	@git rev-parse --is-inside-work-tree >/dev/null 2>&1 || (echo "Not a git repository" && exit 1)
	@git diff --quiet || (echo "Working tree has uncommitted changes" && exit 1)
	@git diff --cached --quiet || (echo "Index has staged but uncommitted changes" && exit 1)
	@git rev-parse "$(VERSION)" >/dev/null 2>&1 && (echo "Tag $(VERSION) already exists" && exit 1) || true
	git tag $(VERSION)
	@echo "Created tag $(VERSION)"

push-tag:
	@git rev-parse --is-inside-work-tree >/dev/null 2>&1 || (echo "Not a git repository" && exit 1)
	git push origin $(VERSION)

release: check tag push-tag
	@echo "Released $(VERSION)"
	@echo "Then run: make request-index VERSION=$(VERSION)"
	@echo "Docs page: $(PKG_PAGE)"

request-index:
	@echo "Requesting module index for $(MODULE) $(VERSION)"
	@echo "Proxy URL: $(PROXY_INFO_URL)"
	@curl -fsS "$(PROXY_INFO_URL)" >/dev/null && echo "Proxy fetch requested" || echo "Proxy fetch failed; try again after pushing the tag and waiting a minute"
	@echo "pkg.go.dev page: $(PKG_PAGE)"

clean:
	rm -f coverage.out coverage.html
