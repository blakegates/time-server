BINARY := timeserver-ui
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all test fmt vet build build-linux-amd64 build-linux-arm64 run-mock clean

all: test build

test:
	go test -v -race ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

build:
	go build -trimpath -ldflags="$(LDFLAGS)" -o bin/$(BINARY) ./cmd/timeserver-ui

# Target for Proxmox VM / LXC (x86_64)
build-linux-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-linux-amd64 ./cmd/timeserver-ui

# Target for Raspberry Pi Zero 2 W (64-bit Raspberry Pi OS)
build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-linux-arm64 ./cmd/timeserver-ui

# Run locally with simulated Stratum 2 + NTS telemetry (no chronyd needed)
run-mock:
	go run ./cmd/timeserver-ui --mock --listen :8080

clean:
	rm -rf bin/
