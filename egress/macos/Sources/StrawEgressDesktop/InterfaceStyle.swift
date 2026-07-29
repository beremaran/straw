import SwiftUI

enum InterfaceStyle {
    static let accent = Color(red: 0.93, green: 0.43, blue: 0.16)
    static let ready = Color(red: 0.19, green: 0.68, blue: 0.44)
    static let warning = Color(red: 0.95, green: 0.65, blue: 0.18)
    static let danger = Color(red: 0.90, green: 0.28, blue: 0.25)
    static let panel = Color(nsColor: .controlBackgroundColor)
}

extension WorkerPhase {
    var color: Color {
        switch self {
        case .ready: return InterfaceStyle.ready
        case .starting, .unavailable, .stopping: return InterfaceStyle.warning
        case .failed: return InterfaceStyle.danger
        case .stopped: return .secondary
        }
    }
}

struct StatusMark: View {
    let phase: WorkerPhase
    var compact = false

    var body: some View {
        HStack(spacing: 7) {
            Circle()
                .fill(phase.color)
                .frame(width: compact ? 7 : 9, height: compact ? 7 : 9)
                .shadow(color: phase.color.opacity(0.35), radius: 4)
            Text(phase.title.uppercased())
                .font(.system(size: compact ? 10 : 11, weight: .bold, design: .rounded))
                .tracking(0.8)
                .foregroundStyle(.secondary)
        }
    }
}

func formattedDuration(_ interval: TimeInterval?) -> String {
    guard let interval else { return "--" }
    let total = max(0, Int(interval))
    let hours = total / 3_600
    let minutes = (total % 3_600) / 60
    let seconds = total % 60
    if hours > 0 {
        return String(format: "%dh %02dm", hours, minutes)
    }
    return String(format: "%dm %02ds", minutes, seconds)
}
