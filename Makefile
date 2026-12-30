MODULE  := $(shell go list -m)
PKG     := $(MODULE)/internal/version

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    := $(shell date -u +"%Y-%m-%d")

LDFLAGS := -X '$(PKG).Version=$(VERSION)' \
           -X '$(PKG).GitCommit=$(COMMIT)' \
           -X '$(PKG).Date=$(DATE)' \

.PHONY: build

build:
	go build -ldflags "$(LDFLAGS)" -o ./bin/conman ./cmd/conmanctl
	go build -ldflags "$(LDFLAGS)" -o ./bin/conmand ./cmd/conmand

clean:
	rm ./bin/conmanctl ./bin/conmand