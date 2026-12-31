VERSION := $(shell cat VERSION)
SUFFIX ?=
ARCH := amd64
PKG := alias-manager_$(VERSION)$(SUFFIX)_$(ARCH)
BUILD := build
DIST := dist
GO ?= go
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build test deb clean version

all: build

version:
	@echo $(VERSION)

build:
	CGO_ENABLED=0 $(GO) build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o $(BUILD)/alias-manager ./cmd/alias-manager

test:
	$(GO) vet ./...
	$(GO) test -count=1 ./...

deb: build
	rm -rf $(BUILD)/pkg
	install -Dm755 $(BUILD)/alias-manager $(BUILD)/pkg/usr/bin/alias-manager
	install -Dm644 share/hook.bash $(BUILD)/pkg/usr/share/alias-manager/hook.bash
	install -Dm644 packaging/copyright $(BUILD)/pkg/usr/share/doc/alias-manager/copyright
	install -Dm644 README.md $(BUILD)/pkg/usr/share/doc/alias-manager/README.md
	install -d $(BUILD)/pkg/DEBIAN
	sed -e 's/@VERSION@/$(VERSION)/' -e 's/@ARCH@/$(ARCH)/' \
		-e "s/@SIZE@/$$(du -sk --exclude=DEBIAN $(BUILD)/pkg | cut -f1)/" \
		packaging/control > $(BUILD)/pkg/DEBIAN/control
	mkdir -p $(DIST)
	dpkg-deb --root-owner-group --build $(BUILD)/pkg $(DIST)/$(PKG).deb
	@echo $(DIST)/$(PKG).deb

clean:
	rm -rf $(BUILD) $(DIST)
