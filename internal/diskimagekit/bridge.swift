import Darwin
import DiskImageKit
import Foundation
import Virtualization

private enum BridgeErrorKind: Int32 {
    case unknown = 0
    case incompatibleStacking = 1
    case invalidBlockCount = 2
    case corruptedImage = 3
    case unsupportedFormat = 4
}

// describe classifies a DiskImageKit error and picks the most specific message it
// carries. The Go side already prefixes the message with the category that matches
// the kind, so the message only needs to say what went wrong within that category:
// the stacking reason, or the underlying disk-image error. Note that
// (error as NSError).description would instead dump the raw Swift struct.
@available(macOS 27.0, *)
private func describe(_ error: Error) -> (BridgeErrorKind, String) {
    func detail(_ candidate: String, fallback: Error) -> String {
        candidate.isEmpty ? fallback.localizedDescription : candidate
    }

    switch error {
    case let error as IncompatibleStackingError:
        return (.incompatibleStacking, detail(error.reason, fallback: error))
    case is InvalidBlockCountError:
        return (.invalidBlockCount, error.localizedDescription)
    case let error as CorruptedImageError:
        return (.corruptedImage, detail(error.underlyingError.localizedDescription, fallback: error))
    case let error as UnsupportedFormatError:
        return (.unsupportedFormat, detail(error.underlyingError.localizedDescription, fallback: error))
    default:
        return (.unknown, error.localizedDescription)
    }
}

@available(macOS 27.0, *)
private func setError(
    _ description: String,
    kind: BridgeErrorKind = .unknown,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) {
    errorOut?.pointee = strdup(description)
    errorKindOut?.pointee = kind.rawValue
}

@available(macOS 27.0, *)
private func setError(
    _ error: Error,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) {
    let (kind, description) = describe(error)
    setError(description, kind: kind, errorOut, errorKindOut)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_create_asif")
public func createASIF(
    _ path: UnsafePointer<CChar>,
    _ blockCount: Int64,
    _ blockSize: Int32,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> UnsafeMutableRawPointer? {
    let size: DiskImage.BlockSize
    switch blockSize {
    case 512:
        size = .bytes512
    case 4096:
        size = .bytes4096
    default:
        setError("unsupported disk image block size: \(blockSize)", errorOut, errorKindOut)
        return nil
    }

    do {
        let image = try DiskImage(creating: .asif(
            url: URL(fileURLWithPath: String(cString: path)),
            blockCount: Int(blockCount),
            blockSize: size
        ))
        return Unmanaged.passRetained(image).toOpaque()
    } catch {
        setError(error, errorOut, errorKindOut)
        return nil
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_create_raw")
public func createRAW(
    _ path: UnsafePointer<CChar>,
    _ blockCount: Int64,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> UnsafeMutableRawPointer? {
    do {
        let image = try DiskImage(creating: .raw(
            url: URL(fileURLWithPath: String(cString: path)),
            blockCount: Int(blockCount)
        ))
        return Unmanaged.passRetained(image).toOpaque()
    } catch {
        setError(error, errorOut, errorKindOut)
        return nil
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_open")
public func openDiskImage(
    _ path: UnsafePointer<CChar>,
    _ rawMode: Int32,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> UnsafeMutableRawPointer? {
    let mode: OpenConfiguration.Mode
    switch rawMode {
    case 0:
        mode = .automatic
    case 1:
        mode = .readOnly
    case 2:
        mode = .readWrite
    default:
        setError("unsupported disk image open mode: \(rawMode)", errorOut, errorKindOut)
        return nil
    }

    do {
        let image = try DiskImage(opening: .open(
            url: URL(fileURLWithPath: String(cString: path)),
            mode: mode
        ))
        return Unmanaged.passRetained(image).toOpaque()
    } catch {
        setError(error, errorOut, errorKindOut)
        return nil
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_release")
public func releaseDiskImage(_ rawImage: UnsafeMutableRawPointer) {
    Unmanaged<DiskImage>.fromOpaque(rawImage).release()
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_block_count")
public func diskImageBlockCount(_ rawImage: UnsafeMutableRawPointer) -> Int64 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    return Int64(image.blockCount)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_block_size")
public func diskImageBlockSize(_ rawImage: UnsafeMutableRawPointer) -> Int32 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    return Int32(image.blockSize.rawValue)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_logical_size")
public func diskImageSize(_ rawImage: UnsafeMutableRawPointer) -> Int64 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    return Int64(image.size)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_format")
public func diskImageFormat(_ rawImage: UnsafeMutableRawPointer) -> Int32 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    switch image.format {
    case .asif:
        return 0
    case .raw:
        return 1
    case .stack:
        return 2
    @unknown default:
        return -1
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_open_mode")
public func diskImageOpenMode(_ rawImage: UnsafeMutableRawPointer) -> Int32 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    switch image.openMode {
    case .automatic:
        return 0
    case .readOnly:
        return 1
    case .readWrite:
        return 2
    @unknown default:
        return -1
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_path")
public func diskImagePath(_ rawImage: UnsafeMutableRawPointer) -> UnsafeMutablePointer<CChar>? {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    return strdup(image.url.path)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_layer_type")
public func diskImageLayerType(_ rawImage: UnsafeMutableRawPointer) -> Int32 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    guard let layerType = image.layerType else {
        return 0
    }
    return layerType == .cache ? 1 : 2
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_layer_uuid")
public func diskImageLayerUUID(_ rawImage: UnsafeMutableRawPointer) -> UnsafeMutablePointer<CChar>? {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    guard let uuid = image.layerUUID else {
        return nil
    }
    return strdup(uuid.uuidString)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_parent_uuid")
public func diskImageParentUUID(_ rawImage: UnsafeMutableRawPointer) -> UnsafeMutablePointer<CChar>? {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    guard let uuid = image.parentUUID else {
        return nil
    }
    return strdup(uuid.uuidString)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_layer_count")
public func diskImageLayerCount(_ rawImage: UnsafeMutableRawPointer) -> Int64 {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    guard let stackedImage = image as? any StackedImage else {
        return 0
    }
    return Int64(stackedImage.layers.count)
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_layer_at")
public func diskImageLayerAt(_ rawImage: UnsafeMutableRawPointer, _ rawIndex: Int64) -> UnsafeMutableRawPointer? {
    let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
    guard let stackedImage = image as? any StackedImage else {
        return nil
    }
    let index = Int(rawIndex)
    guard stackedImage.layers.indices.contains(index) else {
        return nil
    }
    return Unmanaged.passRetained(stackedImage.layers[index]).toOpaque()
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_append_asif_layer")
public func appendASIFLayer(
    _ rawImage: UnsafeMutableRawPointer,
    _ path: UnsafePointer<CChar>,
    _ rawLayerType: Int32,
    _ blockCount: Int64,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> UnsafeMutableRawPointer? {
    let layerType: DiskImage.LayerType
    switch rawLayerType {
    case 1:
        layerType = .cache
    case 2:
        layerType = .overlay
    case 3:
        layerType = .overlay(blockCount: Int(blockCount))
    default:
        setError("unsupported disk image layer type: \(rawLayerType)", errorOut, errorKindOut)
        return nil
    }

    do {
        let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
        let stackedImage = try image.appending(.asifLayer(
            url: URL(fileURLWithPath: String(cString: path)),
            type: layerType
        ))
        return Unmanaged.passRetained(stackedImage as AnyObject).toOpaque()
    } catch {
        setError(error, errorOut, errorKindOut)
        return nil
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_append_image")
public func appendDiskImage(
    _ rawImage: UnsafeMutableRawPointer,
    _ rawLayer: UnsafeMutableRawPointer,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> UnsafeMutableRawPointer? {
    do {
        let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
        let layer = Unmanaged<DiskImage>.fromOpaque(rawLayer).takeUnretainedValue()
        let stackedImage = try image.appending(layer)
        return Unmanaged.passRetained(stackedImage as AnyObject).toOpaque()
    } catch {
        setError(error, errorOut, errorKindOut)
        return nil
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_truncate")
public func truncateDiskImage(
    _ rawImage: UnsafeMutableRawPointer,
    _ blockCount: Int64,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> Int32 {
    do {
        let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
        try image.truncate(blockCount: Int(blockCount))
        return 1
    } catch {
        setError(error, errorOut, errorKindOut)
        return 0
    }
}

@available(macOS 27.0, *)
@_cdecl("vz_dik_new_storage_attachment")
public func newStorageAttachment(
    _ rawImage: UnsafeMutableRawPointer,
    _ rawCachingMode: Int32,
    _ rawSynchronizationMode: Int32,
    _ errorOut: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ errorKindOut: UnsafeMutablePointer<Int32>?
) -> UnsafeMutableRawPointer? {
    guard let cachingMode = VZDiskImageCachingMode(rawValue: Int(rawCachingMode)) else {
        setError("unsupported disk image caching mode: \(rawCachingMode)", errorOut, errorKindOut)
        return nil
    }
    guard let synchronizationMode = VZDiskImageSynchronizationMode(rawValue: Int(rawSynchronizationMode)) else {
        setError("unsupported disk image synchronization mode: \(rawSynchronizationMode)", errorOut, errorKindOut)
        return nil
    }

    do {
        let image = Unmanaged<DiskImage>.fromOpaque(rawImage).takeUnretainedValue()
        let attachment = try VZDiskImageStorageDeviceAttachment(
            diskImage: image,
            cachingMode: cachingMode,
            synchronizationMode: synchronizationMode
        )
        return Unmanaged.passRetained(attachment).toOpaque()
    } catch {
        setError(error, errorOut, errorKindOut)
        return nil
    }
}
