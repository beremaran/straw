import SwiftUI

struct SettingsView: View {
  @ObservedObject var controller: WorkerController
  @State private var draftSettings: AppSettings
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
            .frame(minHeight: 72)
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
          Text("Both values are stored in the iPad Keychain and passed only to the worker process.")
            .font(.caption)
            .foregroundStyle(.secondary)
        } else if draftSettings.authentication == .credentialsFile {
          TextField("Credentials file path", text: $draftSettings.credentialsFile)
          Text("Path is resolved inside this app's sandbox container.")
            .font(.caption)
            .foregroundStyle(.secondary)
        }
      }

      Section("Local operation") {
        TextField(
          "Health port",
          value: $draftSettings.healthPort,
          format: .number.grouping(.never)
        )
        Toggle("Start worker when the app opens", isOn: $draftSettings.runWorkerAtLaunch)
        Toggle("Restart worker when the iPad returns to the foreground", isOn: .constant(true))
          .disabled(true)
      }

      Section {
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
        .frame(maxWidth: .infinity)
        Text("Saving restarts and gracefully drains a running worker.")
          .font(.caption)
          .foregroundStyle(.secondary)
          .frame(maxWidth: .infinity)
      }
    }
    .formStyle(.grouped)
    .navigationTitle("Settings")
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
}
