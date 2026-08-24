//go:build darwin && cgo && diskimagekit

package diskimagekit

/*
#cgo darwin CFLAGS: -mmacosx-version-min=27
#cgo darwin LDFLAGS: -framework Foundation -framework Virtualization -framework DiskImageKit
#cgo arm64 LDFLAGS: ${SRCDIR}/prebuilt/bridge_arm64.o
#cgo amd64 LDFLAGS: ${SRCDIR}/prebuilt/bridge_amd64.o
#include <stdlib.h>
#include "bridge.h"
*/
import "C"

import (
	"unsafe"
)

type ErrorKind int32

const (
	ErrorKindUnknown ErrorKind = iota
	ErrorKindIncompatibleStacking
	ErrorKindInvalidBlockCount
	ErrorKindCorruptedImage
	ErrorKindUnsupportedFormat
)

type Error struct {
	Kind        ErrorKind
	Description string
}

func (e *Error) Error() string {
	return e.Description
}

func takeError(message *C.char, kind C.int32_t) error {
	if message == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(message))
	return &Error{Kind: ErrorKind(kind), Description: C.GoString(message)}
}

func CreateASIF(path string, blockCount int64, blockSize int32) (unsafe.Pointer, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var message *C.char
	var kind C.int32_t
	image := C.vz_dik_create_asif(cPath, C.int64_t(blockCount), C.int32_t(blockSize), &message, &kind)
	if err := takeError(message, kind); err != nil {
		return nil, err
	}
	return image, nil
}

func CreateRAW(path string, blockCount int64) (unsafe.Pointer, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var message *C.char
	var kind C.int32_t
	image := C.vz_dik_create_raw(cPath, C.int64_t(blockCount), &message, &kind)
	if err := takeError(message, kind); err != nil {
		return nil, err
	}
	return image, nil
}

func Open(path string, mode int32) (unsafe.Pointer, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var message *C.char
	var kind C.int32_t
	image := C.vz_dik_open(cPath, C.int32_t(mode), &message, &kind)
	if err := takeError(message, kind); err != nil {
		return nil, err
	}
	return image, nil
}

func Release(image unsafe.Pointer) {
	C.vz_dik_release(image)
}

func BlockCount(image unsafe.Pointer) int64 {
	return int64(C.vz_dik_block_count(image))
}

func BlockSize(image unsafe.Pointer) int32 {
	return int32(C.vz_dik_block_size(image))
}

func Size(image unsafe.Pointer) int64 {
	return int64(C.vz_dik_logical_size(image))
}

func Format(image unsafe.Pointer) int32 {
	return int32(C.vz_dik_format(image))
}

func OpenMode(image unsafe.Pointer) int32 {
	return int32(C.vz_dik_open_mode(image))
}

func Path(image unsafe.Pointer) string {
	path := C.vz_dik_path(image)
	if path == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(path))
	return C.GoString(path)
}

func LayerType(image unsafe.Pointer) int32 {
	return int32(C.vz_dik_layer_type(image))
}

func takeString(value *C.char) (string, bool) {
	if value == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(value))
	return C.GoString(value), true
}

func LayerUUID(image unsafe.Pointer) (string, bool) {
	return takeString(C.vz_dik_layer_uuid(image))
}

func ParentUUID(image unsafe.Pointer) (string, bool) {
	return takeString(C.vz_dik_parent_uuid(image))
}

func LayerCount(image unsafe.Pointer) int64 {
	return int64(C.vz_dik_layer_count(image))
}

func LayerAt(image unsafe.Pointer, index int64) unsafe.Pointer {
	return C.vz_dik_layer_at(image, C.int64_t(index))
}

func AppendASIFLayer(image unsafe.Pointer, path string, layerType int32, blockCount int64) (unsafe.Pointer, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var message *C.char
	var kind C.int32_t
	stackedImage := C.vz_dik_append_asif_layer(
		image,
		cPath,
		C.int32_t(layerType),
		C.int64_t(blockCount),
		&message,
		&kind,
	)
	if err := takeError(message, kind); err != nil {
		return nil, err
	}
	return stackedImage, nil
}

func AppendImage(image, layer unsafe.Pointer) (unsafe.Pointer, error) {
	var message *C.char
	var kind C.int32_t
	stackedImage := C.vz_dik_append_image(image, layer, &message, &kind)
	if err := takeError(message, kind); err != nil {
		return nil, err
	}
	return stackedImage, nil
}

func Truncate(image unsafe.Pointer, blockCount int64) error {
	var message *C.char
	var kind C.int32_t
	if C.vz_dik_truncate(image, C.int64_t(blockCount), &message, &kind) == 0 {
		if err := takeError(message, kind); err != nil {
			return err
		}
		return &Error{Description: "DiskImageKit failed to truncate the disk image"}
	}
	return nil
}

func NewStorageAttachment(image unsafe.Pointer, cachingMode, synchronizationMode int32) (unsafe.Pointer, error) {
	var message *C.char
	var kind C.int32_t
	attachment := C.vz_dik_new_storage_attachment(
		image,
		C.int32_t(cachingMode),
		C.int32_t(synchronizationMode),
		&message,
		&kind,
	)
	if err := takeError(message, kind); err != nil {
		return nil, err
	}
	return attachment, nil
}
