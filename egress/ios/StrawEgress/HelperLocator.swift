import Foundation

enum HelperLocator {
  /// Locates the bundled `straw-egress` helper and materializes a private,
  /// executable copy inside the app's data container. Bundle installs (and
  /// `simctl install`) do not preserve the executable bit, and the data
  /// container is the only writable location an app may exec from.
  static func locateHelper() throws -> URL {
    let resources = Bundle.main.resourceURL ?? Bundle.main.bundleURL
    let helpersDirectory = resources.appendingPathComponent("Helpers", isDirectory: true)

    #if targetEnvironment(simulator)
      let preferred = helpersDirectory.appendingPathComponent("straw-egress-simulator")
      let fallback = helpersDirectory.appendingPathComponent("straw-egress-device")
    #else
      let preferred = helpersDirectory.appendingPathComponent("straw-egress-device")
      let fallback = helpersDirectory.appendingPathComponent("straw-egress-simulator")
    #endif

    if FileManager.default.fileExists(atPath: preferred.path) {
      return try materialize(bundledHelper: preferred)
    }
    if FileManager.default.fileExists(atPath: fallback.path) {
      return try materialize(bundledHelper: fallback)
    }
    throw HelperLocatorError.notFound
  }

  private static func materialize(bundledHelper source: URL) throws -> URL {
    let directory = SettingsFileStore.applicationSupport().directory
      .appendingPathComponent("Helpers", isDirectory: true)
    try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)

    let destination = directory.appendingPathComponent(source.lastPathComponent)
    let sourceSize =
      (try? FileManager.default.attributesOfItem(atPath: source.path)[.size] as? Int) ?? -1
    let destinationSize =
      (try? FileManager.default.attributesOfItem(atPath: destination.path)[.size] as? Int) ?? -1
    if destinationSize != sourceSize {
      try? FileManager.default.removeItem(at: destination)
      try FileManager.default.copyItem(at: source, to: destination)
    }
    try FileManager.default.setAttributes(
      [.posixPermissions: 0o755], ofItemAtPath: destination.path)
    return destination
  }
}

enum HelperLocatorError: LocalizedError {
  case notFound

  var errorDescription: String? {
    "The straw-egress helper is missing. Run scripts/fetch-helpers.sh and rebuild the app."
  }
}
