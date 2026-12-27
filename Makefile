.PHONY: build build-one

GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

build-one:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
	go build -trimpath -o bin/$(NAME) ./cmd/$(CMD)

build-audio:
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
	go build -trimpath -o bin/audioinfo ./cmd/parse-audio

build:
	$(MAKE) build-one NAME=parse-itunes-library CMD=parse-itunes-library
	$(MAKE) build-one NAME=export-music-library CMD=export-music-library
	$(MAKE) build-one NAME=audioinfo CMD=parse-audio
