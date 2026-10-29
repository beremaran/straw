import SwiftUI

struct DashboardView: View {
  @ObservedObject var controller: WorkerController

  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: 20) {
        header
        metricsGrid
        configurationCard
      }
      .padding(24)
      .frame(maxWidth: 900, alignment: .leading)
    }
    .frame(maxWidth: .infinity)
    .background(Color(uiColor: .systemGroupedBackground))
    .navigationTitle("Status")
  }

  private var header: some View {
    VStack(alignment: .leading, spacing: 12) {
      Text("EGRESS NODE")
        .font(.system(size: 11, weight: .black, design: .rounded))
        .tracking(1.6)
        .foregroundStyle(InterfaceStyle.accent)
      Text(controller.settings.workerID)
        .font(.system(size: 30, weight: .bold, design: .rounded))
        .lineLimit(1)
        .minimumScaleFactor(0.6)
      StatusMark(phase: controller.phase)
      Text(controller.statusDetail)
        .font(.callout)
        .foregroundStyle(.secondary)
        .fixedSize(horizontal: false, vertical: true)
      controlButtons
    }
    .padding(24)
    .frame(maxWidth: .infinity, alignment: .leading)
    .background(Color(uiColor: .secondarySystemGroupedBackground))
    .clipShape(RoundedRectangle(cornerRadius: 18))
  }

  private var controlButtons: some View {
    HStack(spacing: 12) {
      if controller.wantsWorkerRunning {
        Button {
          Task { await controller.stop() }
        } label: {
          Label("Stop and drain", systemImage: "stop.fill")
            .frame(minWidth: 140)
        }
        .buttonStyle(.borderedProminent)
        .tint(.secondary)
        .disabled(controller.phase == .stopping)
      } else {
        Button(action: controller.start) {
          Label("Start worker", systemImage: "play.fill")
            .frame(minWidth: 140)
        }
        .buttonStyle(.borderedProminent)
        .tint(InterfaceStyle.accent)
      }
      Button {
        UIPasteboard.general.string = controller.generatedConfigurationText ?? ""
      } label: {
        Label("Copy config", systemImage: "doc.on.doc")
      }
      .buttonStyle(.bordered)
      .disabled(controller.generatedConfigurationText == nil)
    }
    .controlSize(.large)
    .padding(.top, 6)
  }

  private var metricsGrid: some View {
    LazyVGrid(columns: [GridItem(.adaptive(minimum: 170), spacing: 16)], spacing: 16) {
      metricCard("Active requests", value: "\(controller.metrics.activeRequests)") {
        Image(systemName: "arrow.up.arrow.down")
      }
      metricCard(
        "Capacity",
        value:
          "\(controller.metrics.activeRequests) / \(max(controller.metrics.concurrencyLimit, controller.settings.maxConcurrency))"
      ) {
        Image(systemName: "server.rack")
      }
      metricCard("Completed", value: "\(controller.metrics.completedAssignments)") {
        Image(systemName: "checkmark.seal")
      }
      TimelineView(.periodic(from: .now, by: 1)) { _ in
        metricCard("Uptime", value: formattedDuration(controller.uptime)) {
          Image(systemName: "clock")
        }
      }
    }
  }

  private func metricCard(_ title: String, value: String, icon: () -> some View) -> some View {
    VStack(alignment: .leading, spacing: 10) {
      HStack {
        icon()
          .foregroundStyle(InterfaceStyle.accent)
        Text(title)
          .font(.caption)
          .foregroundStyle(.secondary)
      }
      Text(value)
        .font(.system(.title2, design: .rounded, weight: .bold))
        .lineLimit(1)
        .minimumScaleFactor(0.7)
    }
    .frame(maxWidth: .infinity, alignment: .leading)
    .padding(18)
    .background(Color(uiColor: .secondarySystemGroupedBackground))
    .clipShape(RoundedRectangle(cornerRadius: 14))
  }

  private var configurationCard: some View {
    VStack(alignment: .leading, spacing: 0) {
      Text("CONFIGURATION")
        .font(.system(size: 11, weight: .black, design: .rounded))
        .tracking(1.6)
        .foregroundStyle(.secondary)
        .padding(.bottom, 8)
      detailRow("Pool", value: controller.settings.poolID)
      Divider()
      detailRow("NATS", value: controller.settings.natsServers.first ?? "Not set")
      Divider()
      detailRow(
        "Auth",
        value: {
          switch controller.settings.authentication {
          case .none: return "None"
          case .userPassword: return "Username and password (Keychain)"
          case .credentialsFile: return "Credentials file"
          }
        }()
      )
      Divider()
      detailRow("Health port", value: "\(controller.settings.healthPort)")
    }
    .padding(24)
    .frame(maxWidth: .infinity, alignment: .leading)
    .background(Color(uiColor: .secondarySystemGroupedBackground))
    .clipShape(RoundedRectangle(cornerRadius: 18))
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
    .padding(.vertical, 12)
  }
}
