import AppKit
import StrawEgressDesktopCore
import SwiftUI

struct DashboardView: View {
    @ObservedObject var controller: WorkerController
    @Environment(\.openWindow) private var openWindow

    var body: some View {
        HStack(spacing: 0) {
            overview
                .frame(width: 310)
            Divider()
            activity
        }
        .background(Color(nsColor: .windowBackgroundColor))
    }

    private var overview: some View {
        VStack(alignment: .leading, spacing: 0) {
            VStack(alignment: .leading, spacing: 12) {
                Text("EGRESS NODE")
                    .font(.system(size: 11, weight: .black, design: .rounded))
                    .tracking(1.6)
                    .foregroundStyle(InterfaceStyle.accent)
                Text(controller.settings.workerID)
                    .font(.system(size: 24, weight: .bold, design: .rounded))
                    .lineLimit(1)
                StatusMark(phase: controller.phase)
                Text(controller.statusDetail)
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(24)

            VStack(spacing: 0) {
                detailRow("Pool", value: controller.settings.poolID)
                Divider()
                detailRow("NATS", value: controller.settings.natsServers.first ?? "Not set")
                Divider()
                detailRow(
                    "Capacity",
                    value:
                        "\(controller.metrics.activeRequests) / \(max(controller.metrics.concurrencyLimit, controller.settings.maxConcurrency))"
                )
                Divider()
                TimelineView(.periodic(from: .now, by: 1)) { _ in
                    detailRow("Uptime", value: formattedDuration(controller.uptime))
                }
                Divider()
                detailRow("Completed", value: "\(controller.metrics.completedAssignments)")
            }
            .background(InterfaceStyle.panel)

            Spacer()

            VStack(spacing: 10) {
                if controller.wantsWorkerRunning {
                    Button {
                        Task { await controller.stop() }
                    } label: {
                        Label("Stop and drain", systemImage: "stop.fill")
                            .frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(.secondary)
                    .disabled(controller.phase == .stopping)
                } else {
                    Button(action: controller.start) {
                        Label("Start worker", systemImage: "play.fill")
                            .frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(InterfaceStyle.accent)
                }
                Button("Worker settings") {
                    openWindow(id: "settings")
                    NSApp.activate(ignoringOtherApps: true)
                }
                .buttonStyle(.borderless)
            }
            .controlSize(.large)
            .padding(20)
        }
    }

    private func detailRow(_ label: String, value: String) -> some View {
        HStack(alignment: .firstTextBaseline) {
            Text(label)
                .foregroundStyle(.secondary)
            Spacer(minLength: 12)
            Text(value)
                .font(.system(.body, design: .monospaced, weight: .medium))
                .lineLimit(1)
                .truncationMode(.middle)
        }
        .font(.callout)
        .padding(.horizontal, 20)
        .padding(.vertical, 13)
    }

    private var activity: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Worker activity")
                        .font(.title2.bold())
                    Text("Local, bounded diagnostic log")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Button {
                    controller.revealGeneratedConfiguration()
                } label: {
                    Label("Show config", systemImage: "doc.text")
                }
                .buttonStyle(.bordered)
            }
            .padding(22)

            Divider()

            if controller.logs.isEmpty {
                VStack(spacing: 10) {
                    Image(systemName: "waveform.path.ecg")
                        .font(.system(size: 28, weight: .light))
                        .foregroundStyle(.tertiary)
                    Text("No activity yet")
                        .font(.headline)
                    Text("Start the worker to see connection and lifecycle events.")
                        .font(.callout)
                        .foregroundStyle(.secondary)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollViewReader { proxy in
                    ScrollView {
                        LazyVStack(alignment: .leading, spacing: 0) {
                            ForEach(controller.logs) { entry in
                                LogEntryView(entry: entry)
                                    .id(entry.id)
                                Divider()
                            }
                        }
                    }
                    .onChange(of: controller.logs.count) { _ in
                        if let last = controller.logs.last {
                            proxy.scrollTo(last.id, anchor: .bottom)
                        }
                    }
                }
                .background(Color(nsColor: .textBackgroundColor).opacity(0.45))
            }
        }
    }
}

private struct LogEntryView: View {
    let entry: WorkerLogEntry

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Text(entry.timestamp, style: .time)
                .foregroundStyle(.tertiary)
                .frame(width: 65, alignment: .leading)
            Text(entry.level)
                .foregroundStyle(levelColor)
                .frame(width: 45, alignment: .leading)
            Text(entry.message)
                .foregroundStyle(.primary)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .font(.system(size: 11, design: .monospaced))
        .padding(.horizontal, 16)
        .padding(.vertical, 9)
    }

    private var levelColor: Color {
        switch entry.level {
        case "ERROR": return InterfaceStyle.danger
        case "WARN": return InterfaceStyle.warning
        default: return .secondary
        }
    }
}
