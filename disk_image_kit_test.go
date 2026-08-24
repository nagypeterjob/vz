//go:build darwin && cgo && diskimagekit

package vz_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Code-Hex/vz/v3"
)

func TestDiskImageKitCreateASIFDiskImageBlockSize(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	// A valid block count, so every case turns on the block size alone.
	// CreateASIFDiskImage validates the count first.
	const blockCount int64 = 2048

	tcs := map[string]struct {
		blockSize vz.DiskImageBlockSize
		want      error
	}{
		"reject ASIF image creation with invalid block size": {
			blockSize: 1024,
			want:      vz.ErrUnsupportedDiskImageBlockSize,
		},
		"accept ASIF image creation with valid block size (512)": {
			blockSize: vz.DiskImageBlockSize512,
			want:      nil,
		},
		"accept ASIF image creation with valid block size (4096)": {
			blockSize: vz.DiskImageBlockSize4096,
			want:      nil,
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			imagePath := filepath.Join(t.TempDir(), "disk.asif")
			image, err := vz.CreateASIFDiskImage(imagePath, blockCount, tc.blockSize)
			t.Cleanup(func() { _ = image.Close() })
			if !errors.Is(err, tc.want) {
				t.Fatalf("CreateASIFDiskImage() error = %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				return
			}

			gotBlockSize, err := image.BlockSize()
			if err != nil {
				t.Fatalf("BlockSize() error = %v", err)
			}
			if gotBlockSize != tc.blockSize {
				t.Errorf("BlockSize() = %d, want %d", gotBlockSize, tc.blockSize)
			}
		})
	}
}

func TestDiskImageKitCreateASIFDiskImageBlockCount(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	tcs := map[string]struct {
		blockCount int64
		want       error
	}{
		"reject ASIF image creation with 0 block count": {
			blockCount: 0,
			want:       vz.ErrInvalidDiskImageBlockCount,
		},
		"reject ASIF image creation with negative block count": {
			blockCount: -100,
			want:       vz.ErrInvalidDiskImageBlockCount,
		},
		"accept ASIF image creation with positive block count": {
			blockCount: 100,
			want:       nil,
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			imagePath := filepath.Join(t.TempDir(), "disk.asif")
			image, err := vz.CreateASIFDiskImage(
				imagePath,
				tc.blockCount,
				vz.DiskImageBlockSize512,
			)
			defer t.Cleanup(func() {
				_ = image.Close()
				_ = os.Remove(imagePath)
			})
			if !errors.Is(err, tc.want) {
				t.Fatalf("CreateASIFDiskImage() error = %v, want ErrInvalidDiskImageBlockCount", err)
			}
		})
	}
}

func TestDiskImageKitUnsupportedFormat(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	path := filepath.Join(t.TempDir(), "unsupported.img")
	if err := os.WriteFile(path, []byte("dummy disk image"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	_, err := vz.OpenDiskImage(path, vz.DiskImageOpenModeReadOnly)
	if !errors.Is(err, vz.ErrUnsupportedDiskImageFormat) {
		t.Fatalf("OpenDiskImage() error = %v, want ErrUnsupportedDiskImageFormat", err)
	}
}

func TestDiskImageKitASIFSuite(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	path := filepath.Join(t.TempDir(), "disk.asif")
	const blockCount int64 = 2048

	image, err := vz.CreateASIFDiskImage(path, blockCount, vz.DiskImageBlockSize512)
	if err != nil {
		t.Fatalf("CreateASIFDiskImage() error = %v", err)
	}

	gotPath, err := image.Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}
	if gotPath != path {
		t.Errorf("Path() = %q, want %q", gotPath, path)
	}

	gotBlockCount, err := image.BlockCount()
	if err != nil {
		t.Fatalf("BlockCount() error = %v", err)
	}
	if gotBlockCount != blockCount {
		t.Errorf("BlockCount() = %d, want %d", gotBlockCount, blockCount)
	}

	gotBlockSize, err := image.BlockSize()
	if err != nil {
		t.Fatalf("BlockSize() error = %v", err)
	}
	if gotBlockSize != vz.DiskImageBlockSize512 {
		t.Errorf("BlockSize() = %d, want %d", gotBlockSize, vz.DiskImageBlockSize512)
	}

	gotSize, err := image.Size()
	if err != nil {
		t.Fatalf("Size() error = %v", err)
	}
	if want := blockCount * int64(vz.DiskImageBlockSize512); gotSize != want {
		t.Errorf("Size() = %d, want %d", gotSize, want)
	}

	gotFormat, err := image.Format()
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if gotFormat != vz.DiskImageFormatASIF {
		t.Errorf("Format() = %d, want %d", gotFormat, vz.DiskImageFormatASIF)
	}

	if _, err := vz.NewDiskImageStorageDeviceAttachmentWithDiskImage(
		image,
		vz.DiskImageCachingModeAutomatic,
		vz.DiskImageSynchronizationModeFull,
	); err != nil {
		t.Fatalf("NewDiskImageStorageDeviceAttachmentWithDiskImage() error = %v", err)
	}

	if err := image.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if _, err := image.Size(); !errors.Is(err, vz.ErrDiskImageClosed) {
		t.Errorf("Size() after Close error = %v, want ErrDiskImageClosed", err)
	}

	image, err = vz.OpenDiskImage(path, vz.DiskImageOpenModeReadOnly)
	if err != nil {
		t.Fatalf("OpenDiskImage() error = %v", err)
	}
	t.Cleanup(func() { _ = image.Close() })

	gotOpenMode, err := image.OpenMode()
	if err != nil {
		t.Fatalf("OpenMode() error = %v", err)
	}
	if gotOpenMode != vz.DiskImageOpenModeReadOnly {
		t.Errorf("OpenMode() = %d, want %d", gotOpenMode, vz.DiskImageOpenModeReadOnly)
	}
}

func TestDiskImageKitRAWSuite(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	path := filepath.Join(t.TempDir(), "disk.raw")
	const blockCount int64 = 2048
	image, err := vz.CreateRAWDiskImage(path, blockCount)
	if err != nil {
		t.Fatalf("CreateRAWDiskImage() error = %v", err)
	}
	t.Cleanup(func() { _ = image.Close() })

	format, err := image.Format()
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if format != vz.DiskImageFormatRAW {
		t.Errorf("Format() = %d, want %d", format, vz.DiskImageFormatRAW)
	}

	blockSize, err := image.BlockSize()
	if err != nil {
		t.Fatalf("BlockSize() error = %v", err)
	}
	if blockSize != vz.DiskImageBlockSize512 {
		t.Errorf("BlockSize() = %d, want %d", blockSize, vz.DiskImageBlockSize512)
	}

	if err := image.Truncate(blockCount * 2); err != nil {
		t.Fatalf("Truncate() error = %v", err)
	}
	gotBlockCount, err := image.BlockCount()
	if err != nil {
		t.Fatalf("BlockCount() error = %v", err)
	}
	if gotBlockCount != blockCount*2 {
		t.Errorf("BlockCount() = %d, want %d", gotBlockCount, blockCount*2)
	}

	layerType, err := image.LayerType()
	if err != nil {
		t.Fatalf("LayerType() error = %v", err)
	}
	if layerType != vz.DiskImageLayerTypeNone {
		t.Errorf("LayerType() = %d, want %d", layerType, vz.DiskImageLayerTypeNone)
	}
	layers, err := image.Layers()
	if err != nil {
		t.Fatalf("Layers() error = %v", err)
	}
	if len(layers) != 0 {
		closeDiskImages(layers)
		t.Errorf("len(Layers()) = %d, want 0", len(layers))
	}
}

func TestDiskImageKit_Stack_Suite(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.asif")
	cachePath := filepath.Join(dir, "cache.asif")
	overlayPath := filepath.Join(dir, "overlay.asif")

	image, err := vz.CreateASIFDiskImage(basePath, 4096, vz.DiskImageBlockSize512)
	if err != nil {
		t.Fatalf("CreateASIFDiskImage() error = %v", err)
	}
	t.Cleanup(func() { _ = image.Close() })

	if err := image.AppendASIFLayer(cachePath, vz.DiskImageLayerTypeCache); err != nil {
		t.Fatalf("AppendASIFLayer(cache) error = %v", err)
	}
	format, err := image.Format()
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}
	if format != vz.DiskImageFormatStack {
		t.Errorf("Format() = %d, want %d", format, vz.DiskImageFormatStack)
	}

	layers, err := image.Layers()
	if err != nil {
		t.Fatalf("Layers() error = %v", err)
	}
	defer closeDiskImages(layers)
	if len(layers) != 2 {
		t.Fatalf("len(Layers()) = %d, want 2", len(layers))
	}
	cacheType, err := layers[1].LayerType()
	if err != nil {
		t.Fatalf("cache LayerType() error = %v", err)
	}
	if cacheType != vz.DiskImageLayerTypeCache {
		t.Errorf("cache LayerType() = %d, want %d", cacheType, vz.DiskImageLayerTypeCache)
	}
	baseUUID, baseHasUUID, err := layers[0].LayerUUID()
	if err != nil {
		t.Fatalf("base LayerUUID() error = %v", err)
	}
	cacheParentUUID, cacheHasParentUUID, err := layers[1].ParentUUID()
	if err != nil {
		t.Fatalf("cache ParentUUID() error = %v", err)
	}
	if !baseHasUUID || !cacheHasParentUUID || baseUUID != cacheParentUUID {
		t.Errorf("base layer UUID %q and cache parent UUID %q do not match", baseUUID, cacheParentUUID)
	}

	err = image.AppendASIFLayer(filepath.Join(dir, "second-cache.asif"), vz.DiskImageLayerTypeCache)
	if !errors.Is(err, vz.ErrIncompatibleDiskImageStack) {
		t.Fatalf("second AppendASIFLayer(cache) error = %v, want ErrIncompatibleDiskImageStack", err)
	}

	const overlayBlockCount int64 = 8192
	if err := image.AppendASIFOverlayLayerWithBlockCount(overlayPath, overlayBlockCount); err != nil {
		t.Fatalf("AppendASIFOverlayLayerWithBlockCount() error = %v", err)
	}
	gotBlockCount, err := image.BlockCount()
	if err != nil {
		t.Fatalf("BlockCount() error = %v", err)
	}
	if gotBlockCount != overlayBlockCount {
		t.Errorf("BlockCount() = %d, want %d", gotBlockCount, overlayBlockCount)
	}

	if err := image.Truncate(12288); err != nil {
		t.Fatalf("Truncate() error = %v", err)
	}
	gotBlockCount, err = image.BlockCount()
	if err != nil {
		t.Fatalf("BlockCount() after Truncate error = %v", err)
	}
	if gotBlockCount != 12288 {
		t.Errorf("BlockCount() after Truncate = %d, want 12288", gotBlockCount)
	}

	stackLayers, err := image.Layers()
	if err != nil {
		t.Fatalf("Layers() after overlay error = %v", err)
	}
	defer closeDiskImages(stackLayers)
	if len(stackLayers) != 3 {
		t.Fatalf("len(Layers()) after overlay = %d, want 3", len(stackLayers))
	}
	overlayType, err := stackLayers[2].LayerType()
	if err != nil {
		t.Fatalf("overlay LayerType() error = %v", err)
	}
	if overlayType != vz.DiskImageLayerTypeOverlay {
		t.Errorf("overlay LayerType() = %d, want %d", overlayType, vz.DiskImageLayerTypeOverlay)
	}
}

func TestDiskImageKitAppendExistingLayer(t *testing.T) {
	if vz.Available(27) {
		t.Skip("DiskImageKit is supported from macOS 27")
	}

	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.asif")
	overlayPath := filepath.Join(dir, "overlay.asif")

	stack, err := vz.CreateASIFDiskImage(basePath, 4096, vz.DiskImageBlockSize512)
	if err != nil {
		t.Fatalf("CreateASIFDiskImage() error = %v", err)
	}
	if err := stack.AppendASIFLayer(overlayPath, vz.DiskImageLayerTypeOverlay); err != nil {
		t.Fatalf("AppendASIFLayer(overlay) error = %v", err)
	}
	if err := stack.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	base, err := vz.OpenDiskImage(basePath, vz.DiskImageOpenModeReadOnly)
	if err != nil {
		t.Fatalf("OpenDiskImage(base) error = %v", err)
	}
	t.Cleanup(func() { _ = base.Close() })
	layer, err := vz.OpenDiskImage(overlayPath, vz.DiskImageOpenModeAutomatic)
	if err != nil {
		t.Fatalf("OpenDiskImage(overlay) error = %v", err)
	}
	t.Cleanup(func() { _ = layer.Close() })

	if err := base.AppendDiskImage(layer); err != nil {
		t.Fatalf("AppendDiskImage() error = %v", err)
	}
	if _, err := layer.Size(); !errors.Is(err, vz.ErrDiskImageClosed) {
		t.Errorf("consumed layer Size() error = %v, want ErrDiskImageClosed", err)
	}
	layers, err := base.Layers()
	if err != nil {
		t.Fatalf("Layers() error = %v", err)
	}
	defer closeDiskImages(layers)
	if len(layers) != 2 {
		t.Errorf("len(Layers()) = %d, want 2", len(layers))
	}
}

func closeDiskImages(images []*vz.DiskImage) {
	for _, image := range images {
		_ = image.Close()
	}
}
