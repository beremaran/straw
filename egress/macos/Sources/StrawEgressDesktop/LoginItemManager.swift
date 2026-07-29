import Foundation
import ServiceManagement

enum LoginItemManager {
    static func setEnabled(_ enabled: Bool) throws -> String? {
        guard Bundle.main.bundleURL.pathExtension == "app" else {
            if enabled {
                throw LoginItemError.requiresApplicationBundle
            }
            return nil
        }

        let service = SMAppService.mainApp
        if enabled {
            switch service.status {
            case .notRegistered:
                try service.register()
                if service.status == .requiresApproval {
                    return "Launch at login requires approval in System Settings > General > Login Items."
                }
                return nil
            case .enabled:
                return nil
            case .requiresApproval:
                return "Launch at login requires approval in System Settings > General > Login Items."
            case .notFound:
                throw LoginItemError.serviceNotFound
            @unknown default:
                throw LoginItemError.unknownStatus
            }
        } else {
            switch service.status {
            case .enabled, .requiresApproval:
                try service.unregister()
            case .notRegistered, .notFound:
                return nil
            @unknown default:
                throw LoginItemError.unknownStatus
            }
            return nil
        }
    }
}

enum LoginItemError: LocalizedError {
    case requiresApplicationBundle
    case serviceNotFound
    case unknownStatus

    var errorDescription: String? {
        switch self {
        case .requiresApplicationBundle:
            return "Launch at login is available from the packaged app. Build and open it with `make app`."
        case .serviceNotFound:
            return "macOS could not find this app's login item registration. Move the app to /Applications and try again."
        case .unknownStatus:
            return "macOS returned an unknown login item status."
        }
    }
}
