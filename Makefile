.PHONY: build build-one

GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

build-one:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
	go build -trimpath -o bin/$(NAME) ./cmd/$(CMD)

build:
	$(MAKE) build-one NAME=mp3info CMD=parse-mp3
	$(MAKE) build-one NAME=parse-itunes CMD=parse-itunes
	$(MAKE) build-one NAME=export-music-library CMD=export-music-library
	$(MAKE) build-one NAME=m4ainfo CMD=parse-m4a
