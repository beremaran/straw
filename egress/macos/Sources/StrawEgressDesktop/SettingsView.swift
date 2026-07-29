import AppKit
import StrawEgressDesktopCore
import SwiftUI

struct SettingsView: View {
    @ObservedObject var controller: WorkerController
    @State private var draftSettings: DesktopSettings
    @State private var draftServers: String
    @State private var draftUsername: String
    @State private var draftPassword: String

    init(controller: WorkerController) {
        self.controller = controller
        _draftSettings = State(initialValue: controller.settings)
        _draftServers = State(initialValue: controller.natsServersText)
        _draftUsername = State(initialValue: controller.natsUsername)
        _draftPassword = State(initialValue: controller.natsPassword)
    }

    var body: some View {
        VStack(spacing: 0) {
            Form {
                Section("Identity") {
                    TextField("Worker ID", text: $draftSettings.workerID)
                    TextField("Pool", text: $draftSettings.poolID)
                    Stepper(
                        "Maximum concurrency: \(draftSettings.maxConcurrency)",
                        value: $draftSettings.maxConcurrency,
                        in: 1...10_000
                    )
                    Text("Worker IDs must be unique within a Straw deployment.")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }

                Section("NATS") {
                    VStack(alignment: .leading, spacing: 6) {
                        Text("Servers")
                        TextEditor(text: $draftServers)
                            .font(.system(.body, design: .monospaced))
                            .frame(height: 54)
                            .overlay {
                                RoundedRectangle(cornerRadius: 5)
                                    .stroke(Color.secondary.opacity(0.25))
                            }
                        Text("One server per line, or comma-separated.")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }

                    Picker("Authentication", selection: $draftSettings.authentication) {
                        Text("None").tag(NATSAuthentication.none)
                        Text("Username and password").tag(NATSAuthentication.userPassword)
                        Text("NATS credentials file").tag(NATSAuthentication.credentialsFile)
                    }

                    if draftSettings.authentication == .userPassword {
                        TextField("Username", text: $draftUsername)
                        SecureField("Password", text: $draftPassword)
                        Text("Both values are stored in macOS Keychain and passed only to the worker process.")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    } else if draftSettings.authentication == .credentialsFile {
                        HStack {
                            TextField("Credentials file", text: $draftSettings.credentialsFile)
                            Button("Choose…", action: chooseCredentialsFile)
                        }
                    }
                }

                Section("Local operation") {
                    TextField(
                        "Health port",
                        value: $draftSettings.healthPort,
                        format: .number.grouping(.never)
                    )
                    Toggle("Start worker when the app opens", isOn: $draftSettings.runWorkerAtLaunch)
                    Toggle("Open app at login", isOn: $draftSettings.launchAppAtLogin)
                }
            }
            .formStyle(.grouped)

            Divider()

            HStack {
                Text("Changes restart and gracefully drain a running worker.")
                    .font(.caption)
                    .foregroundStyle(.secondary)
                Spacer()
                Button("Save and Apply") {
                    Task {
                        await controller.saveAndRestart(
                            proposedSettings: draftSettings,
                            serversText: draftServers,
                            username: draftUsername,
                            password: draftPassword
                        )
                    }
                }
                .buttonStyle(.borderedProminent)
                .tint(InterfaceStyle.accent)
                .keyboardShortcut(.defaultAction)
            }
            .padding(16)
        }
        .alert(
            "Could not apply settings",
            isPresented: Binding(
                get: { controller.presentedError != nil },
                set: { if !$0 { controller.presentedError = nil } }
            )
        ) {
            Button("OK", role: .cancel) {
                controller.presentedError = nil
            }
        } message: {
            Text(controller.presentedError ?? "Unknown error")
        }
    }

    private func chooseCredentialsFile() {
        let panel = NSOpenPanel()
        panel.canChooseFiles = true
        panel.canChooseDirectories = false
        panel.allowsMultipleSelection = false
        panel.prompt = "Choose Credentials"
        if panel.runModal() == .OK, let url = panel.url {
            draftSettings.credentialsFile = url.path
        }
    }
}
