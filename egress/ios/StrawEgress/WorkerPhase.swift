import Foundation

enum WorkerPhase: Equatable {
  case stopped
  case starting
  case ready
  case unavailable
  case stopping
  case failed

  var title: String {
    switch self {
    case .stopped: return "Stopped"
    case .starting: return "Connecting"
    case .ready: return "Ready"
    case .unavailable: return "Reconnecting"
    case .stopping: return "Draining"
    case .failed: return "Needs attention"
    }
  }

  var systemImage: String {
    switch self {
    case .ready: return "arrow.up.arrow.down.circle.fill"
    case .starting, .unavailable: return "arrow.triangle.2.circlepath.circle.fill"
    case .stopping: return "hourglass.circle.fill"
    case .failed: return "exclamationmark.triangle.fill"
    case .stopped: return "circle"
    }
  }
}
