Example
=======

You can get knowledge build and codesign process in Makefile.

## Build

```sh
make all
```

To build the DiskImageKit paths (`-asif` and `-stack`), generate the Swift bridge
in the repository root first and then build with the tag. This needs macOS 27 and
the macOS 27 SDK:

```sh
(cd ../.. && go generate ./cmd/build-disk-image-kit)
make all TAGS=diskimagekit
```

## Run

- `./virtualization -install` install macOS to your VM.
- `./virtualization` run macOS VM.
- `./virtualization -asif` create the disk image in ASIF format instead of raw, falling
  back to `diskutil` when DiskImageKit is unavailable.
- `./virtualization -stack` run the VM on a DiskImageKit stack. `Disk.img` is
  opened read-only as the base layer, a `Cache.asif` cache layer and an
  `Overlay.asif` overlay layer is on top, and every guest write goes to
  the overlay. The overlay layer is recreated on each run, so the VM boots from
  the same base image every time and the previous run's writes are discarded.
  Cannot be combined with `-install`.

## Resources

Some resources will be created in `VM.bundle` directory on your home directory.