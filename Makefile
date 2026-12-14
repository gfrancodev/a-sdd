# A-SDD build entry points. Every target runs the same command the pipeline runs.

BINARY := bin/asdd
PACKAGES := ./...
VERSION := $(shell cat VERSION)
LDFLAGS := -s -w

.PHONY: all build format format-check vet test coverage validate evals vulnerabilities shell-check package check clean

all: check build

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./runtime/cmd/asdd

format:
	gofmt -w runtime assets.go

format-check:
	@test -z "$$(gofmt -l runtime assets.go)" || (gofmt -l runtime assets.go && exit 1)

vet:
	go vet $(PACKAGES)

test:
	go test $(PACKAGES) -race -count=1

coverage:
	go test $(PACKAGES) -race -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -1

validate: build
	$(BINARY) --plugin-root . validate

evals: build
	$(BINARY) --plugin-root . eval run --baseline evals/baselines/runtime.xml

vulnerabilities:
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 $(PACKAGES)

shell-check:
	for script in hooks/scripts/*.sh installers/*.sh; do bash -n "$$script" || exit 1; done

package: build
	$(BINARY) --plugin-root . package --target all --output dist

check: format-check vet test validate evals

clean:
	rm -rf bin dist coverage.out
