//go:build !darwin || !cgo || !diskimagekit

package main

import (
	"errors"

	"github.com/Code-Hex/vz/v3"
)

// errNoDiskImageKit reports that DiskImageKit was not built in. Build with
// -tags=diskimagekit on macOS 27 or newer to use the DiskImageKit paths.
var errNoDiskImageKit = errors.New("built without the diskimagekit build tag")

// createASIFDiskImage is unavailable. The caller falls back to diskutil.
func createASIFDiskImage(_ string, _ int64) error {
	return errNoDiskImageKit
}

// createStackedDiskAttachment is unavailable. There is no fallback: stacked
// disk images exist only in DiskImageKit.
func createStackedDiskAttachment(_, _, _ string) (vz.StorageDeviceAttachment, error) {
	return nil, errNoDiskImageKit
}
