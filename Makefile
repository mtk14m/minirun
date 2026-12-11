VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: build test lint clean

test:
	go test ./...

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o  bin/minirun ./cmd/minirun

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...

clean:
	rm -rf ./bin