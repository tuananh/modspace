# Cue — Linux launcher.
#
#   make            build bin/cue
#   make run        run the development app
#   make test       run the test suite
#   make install    package and install system-wide (/usr/bin/cue)
#   make clean      remove build output

GO          ?= go
BIN         ?= bin/cue
BUILD_DIR   ?= build
PACKAGE_DIR ?= $(BUILD_DIR)/linux-amd64
GOFLAGS     ?= -trimpath

PREFIX      ?= /usr
BINDIR      ?= $(PREFIX)/bin
DATADIR     ?= $(PREFIX)/share
DESTDIR     ?=
SUDO        ?= sudo

.DEFAULT_GOAL := build
.PHONY: all build run test vet fmt check package install uninstall clean help

all: build

## build: compile the app to bin/cue
build:
	@mkdir -p $(dir $(BIN))
	$(GO) build $(GOFLAGS) -o $(BIN) .

## run: run the development app, which opens the palette once
run:
	$(GO) run .

## test: run the test suite
test:
	$(GO) test ./...

## vet: run go vet
vet:
	$(GO) vet ./...

## fmt: format the Go sources
fmt:
	gofmt -w *.go

## check: vet and test
check: vet test

## package: build the .deb, .rpm, PKGBUILD and archive in build/
package:
	$(GO) tool mygo build

## install: package, then install to /usr/bin (asks for sudo)
install: package
	$(SUDO) install -Dm755 $(PACKAGE_DIR)/cue $(DESTDIR)$(BINDIR)/cue
	$(SUDO) install -Dm644 $(PACKAGE_DIR)/cue.desktop $(DESTDIR)$(DATADIR)/applications/cue.desktop
	$(SUDO) install -Dm644 $(PACKAGE_DIR)/cue-256x256.png $(DESTDIR)$(DATADIR)/icons/hicolor/256x256/apps/cue.png
	$(SUDO) install -Dm644 $(PACKAGE_DIR)/cue-512x512.png $(DESTDIR)$(DATADIR)/icons/hicolor/512x512/apps/cue.png
	-$(SUDO) gtk-update-icon-cache -q -t -f $(DESTDIR)$(DATADIR)/icons/hicolor 2>/dev/null
	-$(SUDO) update-desktop-database $(DESTDIR)$(DATADIR)/applications 2>/dev/null
	@echo "Installed Cue: $(DESTDIR)$(BINDIR)/cue"

## uninstall: remove the system install, leaving its settings
uninstall:
	$(SUDO) rm -f $(DESTDIR)$(BINDIR)/cue
	$(SUDO) rm -f $(DESTDIR)$(DATADIR)/applications/cue.desktop
	$(SUDO) rm -f $(DESTDIR)$(DATADIR)/icons/hicolor/256x256/apps/cue.png
	$(SUDO) rm -f $(DESTDIR)$(DATADIR)/icons/hicolor/512x512/apps/cue.png
	-$(SUDO) gtk-update-icon-cache -q -t -f $(DESTDIR)$(DATADIR)/icons/hicolor 2>/dev/null
	-$(SUDO) update-desktop-database $(DESTDIR)$(DATADIR)/applications 2>/dev/null
	@echo "Removed Cue from $(DESTDIR)$(BINDIR)"

## clean: remove build output
clean:
	rm -rf $(BIN) $(BUILD_DIR) .mygo
	@rmdir bin 2>/dev/null || true

## help: list the targets
help:
	@awk 'BEGIN {FS = ":.*## "} /^## / {sub(/^## /, ""); split($$0, a, ": "); printf "  %-10s %s\n", a[1], a[2]}' $(MAKEFILE_LIST)
