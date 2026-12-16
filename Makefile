# modspace — Linux launcher.
#
#   make            build bin/modspace
#   make run        run the development app
#   make test       run the test suite
#   make lint       run revive with revive.toml
#   make install    package and install system-wide (/usr/bin/modspace)
#   make clean      remove build output

GO          ?= go
REVIVE      ?= revive
BIN         ?= bin/modspace
BUILD_DIR   ?= build
PACKAGE_DIR ?= $(BUILD_DIR)/linux-amd64
GOFLAGS     ?= -trimpath
GIT_TAG         := $(shell git describe --tags --exact-match 2>/dev/null)
VERSION         ?= $(patsubst v%,%,$(GIT_TAG))
PACKAGE_VERSION ?= $(if $(VERSION),$(VERSION),0.1.0)
LDFLAGS         ?= $(if $(VERSION),-X main.appVersion=$(VERSION),)
PACKAGE_LDFLAGS ?= -X main.appVersion=$(PACKAGE_VERSION)

PREFIX      ?= /usr
BINDIR      ?= $(PREFIX)/bin
DATADIR     ?= $(PREFIX)/share
DESTDIR     ?=
SUDO        ?= sudo

.DEFAULT_GOAL := build
.PHONY: all build run test lint vet fmt check package install uninstall clean help

all: build

## build: compile the app to bin/modspace
build:
	@mkdir -p $(dir $(BIN))
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) .

## run: run the development app, which opens the palette once
run:
	$(GO) run -ldflags "$(LDFLAGS)" .

## test: run the test suite
test:
	$(GO) test ./...

## lint: run revive with the project configuration
lint:
	$(REVIVE) -config revive.toml -formatter friendly -set_exit_status ./...

## vet: run go vet
vet:
	$(GO) vet ./...

## fmt: format the Go sources
fmt:
	gofmt -w *.go

## check: lint, vet and test
check: lint vet test

## package: build the .deb, .rpm, PKGBUILD and archive in build/
## (requires a CGO-capable mygo build; currently QuickJS means this target is not used by install)
package:
	CGO_ENABLED=1 MYGO_LDFLAGS="$(PACKAGE_LDFLAGS)" $(GO) tool mygo build -version "$(PACKAGE_VERSION)"

## install: build with CGO, then install to /usr/bin (asks for sudo)
install: build
	@mkdir -p $(BUILD_DIR)
	@printf '%s\n' \
		'[Desktop Entry]' \
		'Type=Application' \
		'Name=modspace' \
		'Comment=A dead simple app launcher for Linux' \
		'Exec=modspace' \
		'Icon=modspace' \
		'Categories=Utility;' \
		'Terminal=false' \
		'StartupWMClass=modspace' > $(BUILD_DIR)/modspace.desktop
	$(SUDO) install -Dm755 $(BIN) $(DESTDIR)$(BINDIR)/modspace
	$(SUDO) install -Dm644 $(BUILD_DIR)/modspace.desktop $(DESTDIR)$(DATADIR)/applications/modspace.desktop
	$(SUDO) install -Dm644 resources/icon.png $(DESTDIR)$(DATADIR)/icons/hicolor/256x256/apps/modspace.png
	$(SUDO) install -Dm644 resources/icon.png $(DESTDIR)$(DATADIR)/icons/hicolor/512x512/apps/modspace.png
	-$(SUDO) gtk-update-icon-cache -q -t -f $(DESTDIR)$(DATADIR)/icons/hicolor 2>/dev/null
	-$(SUDO) update-desktop-database $(DESTDIR)$(DATADIR)/applications 2>/dev/null
	@echo "Installed modspace: $(DESTDIR)$(BINDIR)/modspace"

## uninstall: remove the system install, leaving its settings
uninstall:
	$(SUDO) rm -f $(DESTDIR)$(BINDIR)/modspace
	$(SUDO) rm -f $(DESTDIR)$(DATADIR)/applications/modspace.desktop
	$(SUDO) rm -f $(DESTDIR)$(DATADIR)/icons/hicolor/256x256/apps/modspace.png
	$(SUDO) rm -f $(DESTDIR)$(DATADIR)/icons/hicolor/512x512/apps/modspace.png
	-$(SUDO) gtk-update-icon-cache -q -t -f $(DESTDIR)$(DATADIR)/icons/hicolor 2>/dev/null
	-$(SUDO) update-desktop-database $(DESTDIR)$(DATADIR)/applications 2>/dev/null
	@echo "Removed modspace from $(DESTDIR)$(BINDIR)"

## clean: remove build output
clean:
	rm -rf $(BIN) $(BUILD_DIR) .mygo
	@rmdir bin 2>/dev/null || true

## help: list the targets
help:
	@awk 'BEGIN {FS = ":.*## "} /^## / {sub(/^## /, ""); split($$0, a, ": "); printf "  %-10s %s\n", a[1], a[2]}' $(MAKEFILE_LIST)
