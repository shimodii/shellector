BINARY := shellector
BIN_DIR := bin
PREFIX ?= $(if $(filter Darwin,$(shell uname -s)),/usr/local/bin,/bin)

.PHONY: all build test install clean

all: build

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/shellector

test:
	go test ./...

install: build
	install -d "$(DESTDIR)$(PREFIX)"
	install -m755 $(BIN_DIR)/$(BINARY) "$(DESTDIR)$(PREFIX)/$(BINARY)"

clean:
	rm -rf $(BIN_DIR)
