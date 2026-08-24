//go:build darwin && cgo && diskimagekit

package vz

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/Code-Hex/vz/v3/internal/diskimagekit"
	"github.com/Code-Hex/vz/v3/internal/objc"
)

// ErrDiskImageClosed is returned when an operation uses a closed DiskImage.
var ErrDiskImageClosed = errors.New("disk image is closed")

var (
	// ErrIncompatibleDiskImageStack is returned when an appended layer is not
	// compatible with the image or stack beneath it.
	ErrIncompatibleDiskImageStack = errors.New("incompatible disk image stack")

	// ErrInvalidDiskImageBlockCount is returned for a zero or negative block count.
	ErrInvalidDiskImageBlockCount = errors.New("invalid disk image block count")

	// ErrCorruptedDiskImage is returned when an image is corrupted or invalid.
	ErrCorruptedDiskImage = errors.New("corrupted disk image")

	// ErrUnsupportedDiskImageFormat is returned for an unsupported image format.
	ErrUnsupportedDiskImageFormat = errors.New("unsupported disk image format")

	// ErrUnsupportedDiskImageBlockSize is returned for a block size other than
	// DiskImageBlockSize512 or DiskImageBlockSize4096.
	ErrUnsupportedDiskImageBlockSize = errors.New("unsupported disk image block size")
)

// DiskImageBlockSize is the logical block size of a disk image.
type DiskImageBlockSize int32

const (
	DiskImageBlockSize512  DiskImageBlockSize = 512
	DiskImageBlockSize4096 DiskImageBlockSize = 4096
)

// DiskImageFormat identifies a format supported by DiskImageKit.
type DiskImageFormat int32

const (
	DiskImageFormatASIF DiskImageFormat = iota
	DiskImageFormatRAW
	DiskImageFormatStack
)

// DiskImageOpenMode controls how DiskImageKit opens an existing image.
type DiskImageOpenMode int32

const (
	DiskImageOpenModeAutomatic DiskImageOpenMode = iota
	DiskImageOpenModeReadOnly
	DiskImageOpenModeReadWrite
)

// DiskImageLayerType identifies the role of an image in a stack.
type DiskImageLayerType int32

const (
	DiskImageLayerTypeNone DiskImageLayerType = iota
	DiskImageLayerTypeCache
	DiskImageLayerTypeOverlay
)

// DiskImage represents an open RAW, ASIF, or stacked disk image.
//
// DiskImageKit is available on macOS 27 and newer. This experimental binding
// must also be built with the diskimagekit build tag and the macOS 27 SDK.
// Binaries built with that tag require macOS 27 or newer at launch.
type DiskImage struct {
	mu     sync.Mutex
	handle unsafe.Pointer
}

func newDiskImage(handle unsafe.Pointer) (*DiskImage, error) {
	if handle == nil {
		return nil, errors.New("DiskImageKit returned a nil disk image")
	}
	image := &DiskImage{handle: handle}
	runtime.SetFinalizer(image, func(image *DiskImage) {
		_ = image.Close()
	})
	return image, nil
}

func wrapDiskImageKitError(err error) error {
	var bridgeError *diskimagekit.Error
	if !errors.As(err, &bridgeError) {
		return err
	}

	var target error
	switch bridgeError.Kind {
	case diskimagekit.ErrorKindIncompatibleStacking:
		target = ErrIncompatibleDiskImageStack
	case diskimagekit.ErrorKindInvalidBlockCount:
		target = ErrInvalidDiskImageBlockCount
	case diskimagekit.ErrorKindCorruptedImage:
		target = ErrCorruptedDiskImage
	case diskimagekit.ErrorKindUnsupportedFormat:
		target = ErrUnsupportedDiskImageFormat
	default:
		return err
	}
	return fmt.Errorf("%w: %s", target, bridgeError.Description)
}

// CreateASIFDiskImage creates and opens an Apple Sparse Image Format image.
// blockCount is the number of logical blocks, not a size in bytes.
func CreateASIFDiskImage(path string, blockCount int64, blockSize DiskImageBlockSize) (*DiskImage, error) {
	if err := macOSAvailable(27); err != nil {
		return nil, err
	}
	if blockSize != DiskImageBlockSize512 && blockSize != DiskImageBlockSize4096 {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedDiskImageBlockSize, blockSize)
	}
	handle, err := diskimagekit.CreateASIF(path, blockCount, int32(blockSize))
	if err != nil {
		return nil, fmt.Errorf("create ASIF disk image: %w", wrapDiskImageKitError(err))
	}
	return newDiskImage(handle)
}

// CreateRAWDiskImage creates and opens a RAW disk image with 512-byte blocks.
// blockCount is the number of logical blocks, not a size in bytes.
func CreateRAWDiskImage(path string, blockCount int64) (*DiskImage, error) {
	if err := macOSAvailable(27); err != nil {
		return nil, err
	}
	handle, err := diskimagekit.CreateRAW(path, blockCount)
	if err != nil {
		return nil, fmt.Errorf("create RAW disk image: %w", wrapDiskImageKitError(err))
	}
	return newDiskImage(handle)
}

// OpenDiskImage opens an existing RAW, ASIF, or stacked disk image.
func OpenDiskImage(path string, mode DiskImageOpenMode) (*DiskImage, error) {
	if err := macOSAvailable(27); err != nil {
		return nil, err
	}
	if mode < DiskImageOpenModeAutomatic || mode > DiskImageOpenModeReadWrite {
		return nil, fmt.Errorf("unsupported disk image open mode: %d", mode)
	}
	handle, err := diskimagekit.Open(path, int32(mode))
	if err != nil {
		return nil, fmt.Errorf("open disk image: %w", wrapDiskImageKitError(err))
	}
	return newDiskImage(handle)
}

// Close releases the open disk image. It is safe to call Close more than once.
func (d *DiskImage) Close() error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handle == nil {
		return nil
	}
	diskimagekit.Release(d.handle)
	d.handle = nil
	runtime.SetFinalizer(d, nil)
	return nil
}

func (d *DiskImage) withHandle(fn func(unsafe.Pointer)) error {
	if d == nil {
		return ErrDiskImageClosed
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handle == nil {
		return ErrDiskImageClosed
	}
	fn(d.handle)
	runtime.KeepAlive(d)
	return nil
}

// BlockCount returns the number of logical blocks in the image.
func (d *DiskImage) BlockCount() (int64, error) {
	var value int64
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = diskimagekit.BlockCount(handle)
	})
	return value, err
}

// BlockSize returns the logical block size of the image.
func (d *DiskImage) BlockSize() (DiskImageBlockSize, error) {
	var value DiskImageBlockSize
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = DiskImageBlockSize(diskimagekit.BlockSize(handle))
	})
	return value, err
}

// Size returns the logical size of the image in bytes.
func (d *DiskImage) Size() (int64, error) {
	var value int64
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = diskimagekit.Size(handle)
	})
	return value, err
}

// Format returns the disk image format.
func (d *DiskImage) Format() (DiskImageFormat, error) {
	var value DiskImageFormat
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = DiskImageFormat(diskimagekit.Format(handle))
	})
	return value, err
}

// OpenMode returns the mode in which the image was opened.
func (d *DiskImage) OpenMode() (DiskImageOpenMode, error) {
	var value DiskImageOpenMode
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = DiskImageOpenMode(diskimagekit.OpenMode(handle))
	})
	return value, err
}

// Path returns the file-system path backing the image.
func (d *DiskImage) Path() (string, error) {
	var value string
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = diskimagekit.Path(handle)
	})
	return value, err
}

// LayerType returns the role of the image in a stack. Standalone images return
// DiskImageLayerTypeNone.
func (d *DiskImage) LayerType() (DiskImageLayerType, error) {
	var value DiskImageLayerType
	err := d.withHandle(func(handle unsafe.Pointer) {
		value = DiskImageLayerType(diskimagekit.LayerType(handle))
	})
	return value, err
}

// LayerUUID returns the UUID used to validate the layer above this image.
// The Boolean result is false when the image has no layer UUID.
func (d *DiskImage) LayerUUID() (string, bool, error) {
	var value string
	var ok bool
	err := d.withHandle(func(handle unsafe.Pointer) {
		value, ok = diskimagekit.LayerUUID(handle)
	})
	return value, ok, err
}

// ParentUUID returns the UUID that must match the layer beneath this image.
// The Boolean result is false when the image has no parent UUID.
func (d *DiskImage) ParentUUID() (string, bool, error) {
	var value string
	var ok bool
	err := d.withHandle(func(handle unsafe.Pointer) {
		value, ok = diskimagekit.ParentUUID(handle)
	})
	return value, ok, err
}

// Layers returns the images in a stack ordered from base to top. It returns an
// empty slice for a standalone image. The caller should close the returned
// images when they are no longer needed.
func (d *DiskImage) Layers() ([]*DiskImage, error) {
	var layers []*DiskImage
	var layerError error
	err := d.withHandle(func(handle unsafe.Pointer) {
		count := diskimagekit.LayerCount(handle)
		layers = make([]*DiskImage, 0, count)
		for index := int64(0); index < count; index++ {
			layer, err := newDiskImage(diskimagekit.LayerAt(handle, index))
			if err != nil {
				layerError = fmt.Errorf("get disk image layer %d: %w", index, err)
				return
			}
			layers = append(layers, layer)
		}
	})
	if err != nil {
		return nil, err
	}
	if layerError != nil {
		for _, layer := range layers {
			_ = layer.Close()
		}
		return nil, layerError
	}
	return layers, nil
}

func (d *DiskImage) replaceHandle(operation func(unsafe.Pointer) (unsafe.Pointer, error)) error {
	if d == nil {
		return ErrDiskImageClosed
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handle == nil {
		return ErrDiskImageClosed
	}

	handle, err := operation(d.handle)
	if err != nil {
		return wrapDiskImageKitError(err)
	}
	if handle == nil {
		return errors.New("DiskImageKit returned a nil stacked disk image")
	}
	diskimagekit.Release(d.handle)
	d.handle = handle
	runtime.KeepAlive(d)
	return nil
}

// AppendASIFLayer appends a new cache or overlay ASIF layer and updates d to
// represent the resulting stack.
func (d *DiskImage) AppendASIFLayer(path string, layerType DiskImageLayerType) error {
	if err := macOSAvailable(27); err != nil {
		return err
	}
	if layerType != DiskImageLayerTypeCache && layerType != DiskImageLayerTypeOverlay {
		return fmt.Errorf("unsupported disk image layer type: %d", layerType)
	}
	return d.replaceHandle(func(handle unsafe.Pointer) (unsafe.Pointer, error) {
		return diskimagekit.AppendASIFLayer(handle, path, int32(layerType), 0)
	})
}

// AppendASIFOverlayLayerWithBlockCount appends a new overlay whose logical
// size is blockCount blocks and updates d to represent the resulting stack.
func (d *DiskImage) AppendASIFOverlayLayerWithBlockCount(path string, blockCount int64) error {
	if err := macOSAvailable(27); err != nil {
		return err
	}
	return d.replaceHandle(func(handle unsafe.Pointer) (unsafe.Pointer, error) {
		return diskimagekit.AppendASIFLayer(handle, path, 3, blockCount)
	})
}

var appendDiskImageMu sync.Mutex

// AppendDiskImage appends an existing layer and updates d to represent the
// resulting stack. On success, layer is consumed and becomes closed.
func (d *DiskImage) AppendDiskImage(layer *DiskImage) error {
	if err := macOSAvailable(27); err != nil {
		return err
	}
	if d == nil || layer == nil {
		return ErrDiskImageClosed
	}
	if d == layer {
		return errors.New("cannot append a disk image to itself")
	}

	appendDiskImageMu.Lock()
	defer appendDiskImageMu.Unlock()
	d.mu.Lock()
	defer d.mu.Unlock()
	layer.mu.Lock()
	defer layer.mu.Unlock()
	if d.handle == nil || layer.handle == nil {
		return ErrDiskImageClosed
	}

	handle, err := diskimagekit.AppendImage(d.handle, layer.handle)
	if err != nil {
		return wrapDiskImageKitError(err)
	}
	if handle == nil {
		return errors.New("DiskImageKit returned a nil stacked disk image")
	}
	diskimagekit.Release(d.handle)
	diskimagekit.Release(layer.handle)
	d.handle = handle
	layer.handle = nil
	runtime.SetFinalizer(layer, nil)
	runtime.KeepAlive(d)
	runtime.KeepAlive(layer)
	return nil
}

// Truncate changes the logical block count of the image. For a stack, it
// changes the top layer. It does not resize a file system inside the image.
func (d *DiskImage) Truncate(blockCount int64) error {
	if err := macOSAvailable(27); err != nil {
		return err
	}
	var operationError error
	if err := d.withHandle(func(handle unsafe.Pointer) {
		operationError = diskimagekit.Truncate(handle, blockCount)
	}); err != nil {
		return err
	}
	if operationError != nil {
		return fmt.Errorf("truncate disk image: %w", wrapDiskImageKitError(operationError))
	}
	return nil
}

// NewDiskImageStorageDeviceAttachmentWithDiskImage creates a storage attachment
// backed by a standalone or stacked DiskImageKit image.
func NewDiskImageStorageDeviceAttachmentWithDiskImage(
	image *DiskImage,
	cachingMode DiskImageCachingMode,
	syncMode DiskImageSynchronizationMode,
) (*DiskImageStorageDeviceAttachment, error) {
	if err := macOSAvailable(27); err != nil {
		return nil, err
	}

	var attachmentPointer unsafe.Pointer
	var attachmentError error
	if err := image.withHandle(func(handle unsafe.Pointer) {
		attachmentPointer, attachmentError = diskimagekit.NewStorageAttachment(handle, int32(cachingMode), int32(syncMode))
	}); err != nil {
		return nil, err
	}
	if attachmentError != nil {
		return nil, fmt.Errorf("create disk image storage attachment: %w", wrapDiskImageKitError(attachmentError))
	}
	if attachmentPointer == nil {
		return nil, errors.New("Virtualization returned a nil disk image storage attachment")
	}

	attachment := &DiskImageStorageDeviceAttachment{
		pointer:                     objc.NewPointer(attachmentPointer),
		baseStorageDeviceAttachment: &baseStorageDeviceAttachment{},
	}
	objc.SetFinalizer(attachment, func(self *DiskImageStorageDeviceAttachment) {
		objc.Release(self)
		runtime.KeepAlive(image)
	})
	return attachment, nil
}
