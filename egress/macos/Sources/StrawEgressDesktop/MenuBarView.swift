import AppKit
import SwiftUI

struct MenuBarView: View {
    @ObservedObject var controller: WorkerController
    @Environment(\.openWindow) private var openWindow

    var body: some View {
        VStack(spacing: 0) {
            header
            Divider()
            workerSummary
            controls
            Divider()
            navigation
        }
        .frame(width: 332)
        .background(Color(nsColor: .windowBackgroundColor))
    }

    private var header: some View {
        HStack(spacing: 12) {
            ZStack {
                RoundedRectangle(cornerRadius: 11, style: .continuous)
                    .fill(InterfaceStyle.accent.gradient)
                Image(systemName: "arrow.up.right")
                    .font(.system(size: 17, weight: .black))
                    .foregroundStyle(.white)
            }
            .frame(width: 38, height: 38)

            VStack(alignment: .leading, spacing: 3) {
                Text("STRAW EGRESS")
                    .font(.system(size: 13, weight: .black, design: .rounded))
                    .tracking(1.2)
                StatusMark(phase: controller.phase, compact: true)
            }
            Spacer()
            Text(controller.settings.workerID)
                .font(.system(size: 10, design: .monospaced))
                .foregroundStyle(.secondary)
                .lineLimit(1)
        }
        .padding(16)
    }

    private var workerSummary: some View {
        VStack(alignment: .leading, spacing: 15) {
            Text(controller.statusDetail)
                .font(.system(size: 13, weight: .medium))
                .lineLimit(2)
                .frame(maxWidth: .infinity, alignment: .leading)

            HStack(spacing: 0) {
                metric(value: "\(controller.metrics.activeRequests)", label: "ACTIVE")
                metric(
                    value: controller.metrics.concurrencyLimit > 0
                        ? "\(controller.metrics.concurrencyLimit)" : "\(controller.settings.maxConcurrency)",
                    label: "CAPACITY"
                )
                TimelineView(.periodic(from: .now, by: 1)) { _ in
                    metric(value: formattedDuration(controller.uptime), label: "UPTIME")
                }
            }
        }
        .padding(16)
    }

    private func metric(value: String, label: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(value)
                .font(.system(size: 17, weight: .bold, design: .rounded))
            Text(label)
                .font(.system(size: 9, weight: .bold, design: .rounded))
                .tracking(0.7)
                .foregroundStyle(.tertiary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var controls: some View {
        HStack(spacing: 10) {
            if controller.wantsWorkerRunning {
                Button {
                    Task { await controller.stop() }
                } label: {
                    Label("Stop & Drain", systemImage: "stop.fill")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.borderedProminent)
                .tint(.secondary)
                .disabled(controller.phase == .stopping)
            } else {
                Button(action: controller.start) {
                    Label("Start Worker", systemImage: "play.fill")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.borderedProminent)
                .tint(InterfaceStyle.accent)
            }
        }
        .controlSize(.large)
        .padding(.horizontal, 16)
        .padding(.bottom, 16)
    }

    private var navigation: some View {
        VStack(spacing: 2) {
            menuButton("Open Dashboard", systemImage: "rectangle.3.group") {
                openWindow(id: "dashboard")
                NSApp.activate(ignoringOtherApps: true)
            }
            menuButton("Settings", systemImage: "slider.horizontal.3") {
                openWindow(id: "settings")
                NSApp.activate(ignoringOtherApps: true)
            }
            menuButton("Quit Straw Egress", systemImage: "power") {
                NSApp.terminate(nil)
            }
        }
        .padding(8)
    }

    private func menuButton(_ title: String, systemImage: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Label(title, systemImage: systemImage)
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .padding(.horizontal, 9)
        .padding(.vertical, 8)
    }
}
