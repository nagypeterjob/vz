# Set TAGS=diskimagekit to build the DiskImageKit paths (-asif, -stack).
# Requires macOS 27, the macOS 27 SDK, and `go generate ./cmd/build-disk-image-kit`
# in the repository root.
TAGS ?=

.PHONY: all
all: build codesign

.PHONY: codesign
codesign:
	codesign --entitlements vz.entitlements -s - ./virtualization

.PHONY: build
build:
	go build -tags=$(TAGS) -o virtualization .
