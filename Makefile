MODULE  := $(shell go list -m)
PKG     := $(MODULE)/internal/version

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    := $(shell date -u +"%Y-%m-%d")
RUNVER  := $(shell runc --version | awk 'NR==1 {print $$3}' 2>/dev/null || echo "unknown")

LDFLAGS := -X '$(PKG).version=$(VERSION)' \
           -X '$(PKG).gitCommit=$(COMMIT)' \
           -X '$(PKG).date=$(DATE)' \
           -X '$(PKG).runTimeVer=$(RUNVER)'

.PHONY: build clean
.SILENT: build

build:
	protoc --go_out=. \
	--go_opt=paths=source_relative \
	--go-grpc_out=. \
	--go-grpc_opt=paths=source_relative \
	./internal/api/conman.proto
	
	go build -ldflags "$(LDFLAGS)" -o ./bin/conman ./cmd/conmanctl
	go build -ldflags "$(LDFLAGS)" -o ./bin/conmand ./cmd/conmand

clean:
	rm -f ./bin/conman ./bin/conmand