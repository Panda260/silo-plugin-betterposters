.PHONY: build build-all test lint clean

BINARY    = plugin
PLATFORMS = linux/amd64 linux/arm64 darwin/arm64 freebsd/amd64 freebsd/arm64
VERSION  ?= $(shell git describe --tags --always 2>/dev/null | sed 's/^v//')
VERSION  := $(or $(VERSION),0.1.0)
LDFLAGS   = -s -w -X main.version=$(VERSION)

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) .

build-all:
	@mkdir -p dist
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%%/*} GOARCH=$${platform##*/} CGO_ENABLED=0 \
		go build -trimpath -ldflags="$(LDFLAGS)" -o dist/$(BINARY)-$${platform%%/*}-$${platform##*/} . || exit 1; \
	done
	@cd dist && sha256sum $(BINARY)-* > checksums.txt

test:
	go test ./...

lint:
	go vet ./...

clean:
	rm -rf $(BINARY) dist
