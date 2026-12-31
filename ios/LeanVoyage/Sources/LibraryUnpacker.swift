import Foundation

/// Lean mmaps oleans, so they must be plain files on disk.
/// This spike ships an already-unpacked `lib/` inside the app bundle (Simulator).
/// Optional `lean-lib.tar.xz` is documented for size experiments but not unpacked
/// in-process (Foundation.Process is unavailable on iOS).
final class LibraryUnpacker {
  static let shared = LibraryUnpacker()

  private let fm = FileManager.default
  private var cachedRoot: URL?

  func ensureReady() throws -> URL {
    if let cachedRoot { return cachedRoot }

    let candidates = [
      Bundle.main.bundleURL,
      Bundle.main.resourceURL,
      Bundle.main.bundleURL.appendingPathComponent("Contents", isDirectory: true),
    ].compactMap { $0 }

    for root in candidates {
      let lean = root.appendingPathComponent("lib/lean", isDirectory: true)
      if fm.fileExists(atPath: lean.path) {
        cachedRoot = root
        return root
      }
    }

    throw NSError(domain: "LeanVoyage", code: 3, userInfo: [
      NSLocalizedDescriptionKey:
        "Bundled lib/lean missing. Build with `make sim-app` so oleans are copied into the .app.",
    ])
  }
}
