BINARY := springenv
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || echo unknown)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: build test lint demo clean

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/springenv

test:
	go test -race -cover ./...

lint:
	go vet ./...

demo: build
	./$(BINARY) generate --update-readme examples/spring-boot-demo
	./$(BINARY) check --update-readme examples/spring-boot-demo

clean:
	rm -f $(BINARY) $(BINARY).exe coverage.out
