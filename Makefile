CONFIG ?= config.yml
GOOS ?= linux
GOARCH ?= amd64
LDFLAGS ?=

.PHONY: run build build-css fmt tidy clean migrate-up

run:
	go run ./cmd/server

build:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="$(LDFLAGS)" -o bin/server ./cmd/server

build-css:
	tailwindcss -i internal/view/assets/css/input.css -o internal/view/assets/css/index.css --minify

fmt:
	gofmt -w .

tidy:
	go mod tidy

clean:
	rm -rf bin

migrate-up:
	go run ./cmd/migrate -d up -c $(CONFIG)
