//go:build darwin && cgo && diskimagekit

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Code-Hex/vz/v3"
)

// createASIFDiskImage creates an ASIF disk image holding size bytes.
//
// vz.CreateASIFDiskImage counts logical blocks rather than bytes, so the size
// has to be converted, rounding up to a whole block.
func createASIFDiskImage(diskpath string, size int64) error {
	const blockSize = vz.DiskImageBlockSize4096

	image, err := vz.CreateASIFDiskImage(diskpath, (size+int64(blockSize)-1)/int64(blockSize), blockSize)
	if err != nil {
		return err
	}
	// The image only needs to exist on disk here. It is attached separately.
	return image.Close()
}

// createStackedDiskAttachment builds the layered disk image that DiskImageKit
// documents at https://developer.apple.com/documentation/diskimagekit:
//
//	base image (read-only)  ->  cache layer  ->  overlay layer
//
// The base is opened read-only and is never written to. Reads that miss the
// upper layers fall through to it, and every guest write lands in the overlay.
//
// Overlay layers are recreated on every run, so the VM always boots from the
// base image and whatever the guest wrote last time is discarded.
func createStackedDiskAttachment(basePath, cachePath, overlayPath string) (vz.StorageDeviceAttachment, error) {
	// AppendASIFLayer overwrites an existing file, but remove the old layers
	// explicitly so a stale one can never be mistaken for a reusable layer.
	for _, path := range []string{overlayPath} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to remove stale disk image layer %q: %w", path, err)
		}
	}

	image, err := vz.OpenDiskImage(basePath, vz.DiskImageOpenModeReadOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to open base disk image: %w", err)
	}

	// Each append replaces image with the stack it produced, so image is the
	// whole stack once both layers are on.
	if err := image.AppendASIFLayer(cachePath, vz.DiskImageLayerTypeCache); err != nil {
		_ = image.Close()
		return nil, fmt.Errorf("failed to append cache layer: %w", err)
	}
	if err := image.AppendASIFLayer(overlayPath, vz.DiskImageLayerTypeOverlay); err != nil {
		_ = image.Close()
		return nil, fmt.Errorf("failed to append overlay layer: %w", err)
	}

	if err := logDiskImageStack(image); err != nil {
		_ = image.Close()
		return nil, err
	}

	attachment, err := vz.NewDiskImageStorageDeviceAttachmentWithDiskImage(
		image,
		vz.DiskImageCachingModeAutomatic,
		vz.DiskImageSynchronizationModeFull,
	)
	if err != nil {
		_ = image.Close()
		return nil, fmt.Errorf("failed to create stacked disk image attachment: %w", err)
	}
	// The attachment holds on to image, so it must not be closed here.
	return attachment, nil
}

// logDiskImageStack prints what the stack ended up looking like.
func logDiskImageStack(image *vz.DiskImage) error {
	size, err := image.Size()
	if err != nil {
		return fmt.Errorf("failed to read stacked disk image size: %w", err)
	}
	layers, err := image.Layers()
	if err != nil {
		return fmt.Errorf("failed to read stacked disk image layers: %w", err)
	}
	defer func() {
		for _, layer := range layers {
			_ = layer.Close()
		}
	}()

	sizeInGigabytes := size / 1024 / 1024 / 1024
	log.Printf("stacked disk image: %d layers, %d GB", len(layers), sizeInGigabytes)
	for i, layer := range layers {
		path, err := layer.Path()
		if err != nil {
			return fmt.Errorf("failed to read layer %d path: %w", i, err)
		}
		layerType, err := layer.LayerType()
		if err != nil {
			return fmt.Errorf("failed to read layer %d type: %w", i, err)
		}
		log.Printf("  layer %d: %-8s %s", i, diskImageLayerTypeName(layerType), filepath.Base(path))
	}
	return nil
}

func diskImageLayerTypeName(layerType vz.DiskImageLayerType) string {
	switch layerType {
	case vz.DiskImageLayerTypeCache:
		return "cache"
	case vz.DiskImageLayerTypeOverlay:
		return "overlay"
	default:
		return "base"
	}
}
