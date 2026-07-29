import AppKit
import SwiftUI

@main
struct StrawEgressDesktopApp: App {
    @StateObject private var controller: WorkerController
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate

    init() {
        let controller = WorkerController()
        _controller = StateObject(wrappedValue: controller)
        AppDelegate.controller = controller
    }

    var body: some Scene {
        MenuBarExtra {
            MenuBarView(controller: controller)
        } label: {
            Label("Straw Egress", systemImage: controller.phase.systemImage)
        }
        .menuBarExtraStyle(.window)

        WindowGroup("Straw Egress", id: "dashboard") {
            DashboardView(controller: controller)
                .frame(minWidth: 760, minHeight: 500)
        }
        .defaultSize(width: 840, height: 560)

        Window("Straw Egress Settings", id: "settings") {
            SettingsView(controller: controller)
                .frame(width: 620, height: 590)
        }
        .windowResizability(.contentSize)
    }
}

@MainActor
final class AppDelegate: NSObject, NSApplicationDelegate {
    static weak var controller: WorkerController?

    func applicationDidFinishLaunching(_: Notification) {
        Self.controller?.bootstrap()
        NSWorkspace.shared.notificationCenter.addObserver(
            self,
            selector: #selector(didWake),
            name: NSWorkspace.didWakeNotification,
            object: nil
        )
    }

    func applicationShouldTerminate(_ sender: NSApplication) -> NSApplication.TerminateReply {
        guard let controller = Self.controller, controller.isWorkerRunning else {
            return .terminateNow
        }
        Task {
            await controller.shutdown()
            sender.reply(toApplicationShouldTerminate: true)
        }
        return .terminateLater
    }

    func applicationWillTerminate(_: Notification) {
        NSWorkspace.shared.notificationCenter.removeObserver(self)
    }

    @objc private func didWake() {
        Self.controller?.handleWake()
    }
}
