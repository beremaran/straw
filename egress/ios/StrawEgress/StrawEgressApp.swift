import SwiftUI
import UIKit

@main
struct StrawEgressApp: App {
  @Environment(\.scenePhase) private var scenePhase
  @StateObject private var controller = WorkerController()

  var body: some Scene {
    WindowGroup {
      ContentView(controller: controller)
        .tint(InterfaceStyle.accent)
        .onAppear { controller.bootstrap() }
        .onChange(of: scenePhase) { _, newPhase in
          switch newPhase {
          case .background:
            beginBackgroundDrain()
          case .active:
            controller.handleForeground()
          default:
            break
          }
        }
    }
  }

  private func beginBackgroundDrain() {
    let coordinator = BackgroundTaskCoordinator(name: "straw-egress-drain")
    Task {
      await controller.handleBackground()
      coordinator.end()
    }
  }
}

private final class BackgroundTaskCoordinator {
  private var identifier = UIBackgroundTaskIdentifier.invalid

  init(name: String) {
    identifier = UIApplication.shared.beginBackgroundTask(withName: name) { [weak self] in
      self?.end()
    }
  }

  func end() {
    guard identifier != .invalid else { return }
    UIApplication.shared.endBackgroundTask(identifier)
    identifier = .invalid
  }
}

private struct ContentView: View {
  @ObservedObject var controller: WorkerController

  var body: some View {
    NavigationSplitView {
      List {
        Section("Straw Egress") {
          NavigationLink(value: SidebarItem.dashboard) {
            Label("Status", systemImage: "gauge.with.dots.needle.50percent")
          }
          NavigationLink(value: SidebarItem.logs) {
            Label("Activity", systemImage: "waveform.path.ecg")
          }
          NavigationLink(value: SidebarItem.settings) {
            Label("Settings", systemImage: "gearshape")
          }
        }
        Section("Node") {
          Label(controller.settings.workerID, systemImage: "ipad.landscape")
            .font(.system(.caption, design: .monospaced))
            .foregroundStyle(.secondary)
            .lineLimit(1)
            .truncationMode(.middle)
        }
      }
      .navigationDestination(for: SidebarItem.self) { item in
        switch item {
        case .dashboard: DashboardView(controller: controller)
        case .logs: LogsView(controller: controller)
        case .settings: SettingsView(controller: controller)
        }
      }
      .navigationTitle("Straw Egress")
    } detail: {
      DashboardView(controller: controller)
    }
  }
}

private enum SidebarItem: Hashable {
  case dashboard
  case logs
  case settings
}
