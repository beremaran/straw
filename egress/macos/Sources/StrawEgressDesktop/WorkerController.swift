import AppKit
import Combine
import Darwin
import Foundation
import StrawEgressDesktopCore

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

@MainActor
final class WorkerController: ObservableObject {
    @Published var settings: DesktopSettings
    @Published var natsServersText: String
    @Published var natsUsername: String
    @Published var natsPassword: String
    @Published private(set) var phase: WorkerPhase = .stopped
    @Published private(set) var statusDetail = "Worker is not running"
    @Published private(set) var metrics = WorkerMetrics()
    @Published private(set) var logs: [WorkerLogEntry] = []
    @Published private(set) var startedAt: Date?
    @Published private(set) var wantsWorkerRunning = false
    @Published var presentedError: String?

    private let fileStore: SettingsFileStore
    private let keychain = KeychainStore()
    private var process: Process?
    private var outputPipe: Pipe?
    private var livenessPipe: Pipe?
    private var activeRuntimeConfigurationURL: URL?
    private var outputBuffer = Data()
    private var healthTask: Task<Void, Never>?
    private var restartTask: Task<Void, Never>?
    private var restartAttempt = 0
    private var healthFailures = 0
    private var generation = UUID()
    private var didBootstrap = false
    private var settingsLoadFailed = false
    private var applicationIsTerminating = false

    private static let usernameAccount = "nats.username"
    private static let passwordAccount = "nats.password"

    init(fileStore: SettingsFileStore = .applicationSupport()) {
        self.fileStore = fileStore
        let loaded: DesktopSettings?
        let loadFailure: Error?
        do {
            loaded = try fileStore.loadSettings()
            loadFailure = nil
        } catch {
            loaded = nil
            loadFailure = error
        }
        let initial = loaded ?? DesktopSettings.newInstallation()
        settings = initial
        natsServersText = initial.natsServers.joined(separator: "\n")
        natsUsername = (try? keychain.read(account: Self.usernameAccount)) ?? ""
        natsPassword = (try? keychain.read(account: Self.passwordAccount)) ?? ""
        if loaded == nil, loadFailure == nil {
            try? fileStore.saveSettings(initial)
        }
        if let loadFailure {
            settingsLoadFailed = true
            phase = .failed
            statusDetail = "Saved settings could not be read"
            presentedError = "Saved settings could not be read and were not overwritten: \(loadFailure.localizedDescription)"
        }
    }

    var isWorkerRunning: Bool {
        process?.isRunning == true
    }

    var uptime: TimeInterval? {
        startedAt.map { Date().timeIntervalSince($0) }
    }

    func bootstrap() {
        guard !didBootstrap else { return }
        didBootstrap = true
        if settings.runWorkerAtLaunch, !settingsLoadFailed {
            start()
        }
    }

    func start() {
        guard !applicationIsTerminating else { return }
        wantsWorkerRunning = true
        guard process == nil else { return }

        var preparedRuntimeConfigurationURL: URL?
        do {
            guard !settingsLoadFailed else {
                throw WorkerControllerError.unreadableSettings
            }
            try validateConfiguration(settings, natsUsername: natsUsername)
            let currentGeneration = UUID()
            let configurationData = try settings.workerConfigurationData()
            let runtimeConfigurationURL = fileStore.runtimeConfigurationURL(identifier: currentGeneration)
            preparedRuntimeConfigurationURL = runtimeConfigurationURL
            try fileStore.saveSettings(settings)
            try fileStore.saveWorkerConfiguration(configurationData)
            try fileStore.saveRuntimeConfiguration(configurationData, to: runtimeConfigurationURL)
            try ensureHealthPortAvailable(settings.healthPort)
            let helper = try HelperLocator.locateHelper()
            let watchdog = try HelperLocator.locateWatchdog()
            let launched = Process()
            let pipe = Pipe()
            let liveness = Pipe()

            launched.executableURL = watchdog
            launched.arguments = [fileStore.workerLockURL.path, helper.path, runtimeConfigurationURL.path]
            launched.environment = try workerEnvironment()
            launched.standardInput = liveness
            launched.standardOutput = pipe
            launched.standardError = pipe
            launched.terminationHandler = { [weak self] terminated in
                Task { @MainActor in
                    self?.processDidTerminate(terminated, generation: currentGeneration)
                }
            }
            pipe.fileHandleForReading.readabilityHandler = { [weak self] handle in
                let data = handle.availableData
                guard !data.isEmpty else { return }
                Task { @MainActor in
                    self?.consumeOutput(data, generation: currentGeneration)
                }
            }

            phase = .starting
            statusDetail = "Registering with Straw Control"
            metrics = WorkerMetrics()
            healthFailures = 0
            outputBuffer.removeAll(keepingCapacity: true)
            generation = currentGeneration
            outputPipe = pipe
            livenessPipe = liveness
            activeRuntimeConfigurationURL = runtimeConfigurationURL
            try launched.run()
            liveness.fileHandleForReading.closeFile()
            process = launched
            startedAt = Date()
            appendLocalLog(level: "INFO", message: "Worker supervisor started")
            beginHealthMonitoring()
        } catch {
            outputPipe?.fileHandleForReading.readabilityHandler = nil
            outputPipe = nil
            livenessPipe?.fileHandleForWriting.closeFile()
            livenessPipe = nil
            if let preparedRuntimeConfigurationURL {
                try? FileManager.default.removeItem(at: preparedRuntimeConfigurationURL)
            }
            activeRuntimeConfigurationURL = nil
            process = nil
            phase = .failed
            statusDetail = error.localizedDescription
            presentedError = error.localizedDescription
            wantsWorkerRunning = false
            appendLocalLog(level: "ERROR", message: error.localizedDescription)
        }
    }

    func stop() async {
        wantsWorkerRunning = false
        restartTask?.cancel()
        restartTask = nil
        await stopCurrentProcess()
    }

    func restart() async {
        await stopCurrentProcess()
        guard !applicationIsTerminating else { return }
        wantsWorkerRunning = true
        restartAttempt = 0
        start()
    }

    func saveAndRestart(
        proposedSettings: DesktopSettings,
        serversText: String,
        username: String,
        password: String
    ) async {
        do {
            var validated = proposedSettings
            validated.natsServers = parseServers(serversText)
            try validateConfiguration(validated, natsUsername: username)
            let previousUsername = try keychain.read(account: Self.usernameAccount)
            let previousPassword = try keychain.read(account: Self.passwordAccount)
            try saveSecrets(
                for: validated.authentication,
                username: username,
                password: password,
                previousUsername: previousUsername,
                previousPassword: previousPassword
            )

            var loginItemMessage: String?
            do {
                loginItemMessage = try LoginItemManager.setEnabled(validated.launchAppAtLogin)
            } catch {
                loginItemMessage = error.localizedDescription
                validated.launchAppAtLogin = settings.launchAppAtLogin
            }

            do {
                try fileStore.saveSettings(validated)
            } catch {
                try? restoreSecrets(username: previousUsername, password: previousPassword)
                _ = try? LoginItemManager.setEnabled(settings.launchAppAtLogin)
                throw error
            }
            settings = validated
            natsServersText = validated.natsServers.joined(separator: "\n")
            natsUsername = username
            natsPassword = password
            settingsLoadFailed = false

            if process != nil || wantsWorkerRunning {
                await restart()
            } else if validated.runWorkerAtLaunch {
                start()
            }
            if let loginItemMessage {
                presentedError = loginItemMessage
            }
        } catch {
            presentedError = error.localizedDescription
        }
    }

    func shutdown() async {
        applicationIsTerminating = true
        wantsWorkerRunning = false
        restartTask?.cancel()
        restartTask = nil
        await stopCurrentProcess()
    }

    func handleWake() {
        appendLocalLog(level: "INFO", message: "Mac woke from sleep; checking worker")
        if wantsWorkerRunning, process == nil {
            start()
        } else if process != nil {
            Task { await probeHealth() }
        }
    }

    func revealGeneratedConfiguration() {
        NSWorkspace.shared.activateFileViewerSelecting([fileStore.workerConfigurationURL])
    }

    func openSettingsWindow() {
        NSApp.activate(ignoringOtherApps: true)
        NSApp.sendAction(Selector(("showSettingsWindow:")), to: nil, from: nil)
    }

    private func parseServers(_ text: String) -> [String] {
        text
            .components(separatedBy: CharacterSet(charactersIn: ",\n"))
            .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty }
    }

    private func validateConfiguration(_ settings: DesktopSettings, natsUsername: String) throws {
        try settings.validate(natsUsername: natsUsername)
        if settings.authentication == .credentialsFile {
            let expanded = (settings.credentialsFile as NSString).expandingTildeInPath
            var isDirectory: ObjCBool = false
            guard FileManager.default.fileExists(atPath: expanded, isDirectory: &isDirectory), !isDirectory.boolValue else {
                throw WorkerControllerError.credentialsFileNotFound(expanded)
            }
        }
    }

    private func ensureHealthPortAvailable(_ port: Int) throws {
        let descriptor = Darwin.socket(AF_INET, SOCK_STREAM, 0)
        guard descriptor >= 0 else {
            throw WorkerControllerError.healthPortUnavailable(port)
        }
        defer { Darwin.close(descriptor) }

        var address = sockaddr_in()
        address.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
        address.sin_family = sa_family_t(AF_INET)
        address.sin_port = in_port_t(port).bigEndian
        address.sin_addr = in_addr(s_addr: INADDR_ANY)
        let result = withUnsafePointer(to: &address) { pointer in
            pointer.withMemoryRebound(to: sockaddr.self, capacity: 1) { socketAddress in
                Darwin.bind(descriptor, socketAddress, socklen_t(MemoryLayout<sockaddr_in>.size))
            }
        }
        guard result == 0 else {
            throw WorkerControllerError.healthPortUnavailable(port)
        }
    }

    private func saveSecrets(
        for authentication: NATSAuthentication,
        username: String,
        password: String,
        previousUsername: String?,
        previousPassword: String?
    ) throws {
        do {
            if authentication == .userPassword {
                try keychain.write(username, account: Self.usernameAccount)
                try keychain.write(password, account: Self.passwordAccount)
            } else {
                try keychain.delete(account: Self.usernameAccount)
                try keychain.delete(account: Self.passwordAccount)
            }
        } catch {
            try? restoreSecrets(username: previousUsername, password: previousPassword)
            throw error
        }
    }

    private func restoreSecrets(username: String?, password: String?) throws {
        if let username {
            try keychain.write(username, account: Self.usernameAccount)
        } else {
            try keychain.delete(account: Self.usernameAccount)
        }
        if let password {
            try keychain.write(password, account: Self.passwordAccount)
        } else {
            try keychain.delete(account: Self.passwordAccount)
        }
    }

    private func workerEnvironment() throws -> [String: String] {
        var environment = ProcessInfo.processInfo.environment
        environment.removeValue(forKey: DesktopSettings.natsUsernameEnvironment)
        environment.removeValue(forKey: DesktopSettings.natsPasswordEnvironment)
        if settings.authentication == .userPassword {
            guard !natsUsername.isEmpty else {
                throw DesktopSettingsError.natsUsernameRequired
            }
            environment[DesktopSettings.natsUsernameEnvironment] = natsUsername
            environment[DesktopSettings.natsPasswordEnvironment] = natsPassword
        }
        return environment
    }

    private func beginHealthMonitoring() {
        healthTask?.cancel()
        healthTask = Task { [weak self] in
            while !Task.isCancelled {
                guard let self else { return }
                await self.probeHealth()
                try? await Task.sleep(for: .seconds(2))
            }
        }
    }

    private func probeHealth() async {
        guard process?.isRunning == true, phase != .stopping else { return }
        let base = "http://127.0.0.1:\(settings.healthPort)"
        guard let readinessURL = URL(string: "\(base)/readyz"),
            let metricsURL = URL(string: "\(base)/metrics")
        else { return }

        do {
            var request = URLRequest(url: readinessURL)
            request.timeoutInterval = 1.5
            let (_, response) = try await URLSession.shared.data(for: request)
            guard let http = response as? HTTPURLResponse, (200..<300).contains(http.statusCode) else {
                throw WorkerControllerError.notReady
            }
            phase = .ready
            statusDetail = "Serving \(settings.poolID) via \(settings.natsServers.first ?? "NATS")"
            healthFailures = 0
            restartAttempt = 0

            var metricsRequest = URLRequest(url: metricsURL)
            metricsRequest.timeoutInterval = 1.5
            if let (data, response) = try? await URLSession.shared.data(for: metricsRequest),
                (response as? HTTPURLResponse).map({ (200..<300).contains($0.statusCode) }) == true,
                let text = String(data: data, encoding: .utf8)
            {
                metrics = WorkerMetrics.parse(text)
            }
        } catch {
            healthFailures += 1
            if healthFailures >= 2 {
                phase = .unavailable
                statusDetail = "Waiting for NATS or Control"
            }
        }
    }

    private func stopCurrentProcess() async {
        healthTask?.cancel()
        healthTask = nil
        guard let current = process else {
            phase = .stopped
            statusDetail = "Worker is not running"
            return
        }

        phase = .stopping
        statusDetail = "Draining active requests"
        appendLocalLog(level: "INFO", message: "Stopping worker gracefully")
        livenessPipe?.fileHandleForWriting.closeFile()
        livenessPipe = nil
        if current.isRunning {
            current.terminate()
        }

        let deadline = Date().addingTimeInterval(80)
        while current.isRunning, Date() < deadline {
            try? await Task.sleep(for: .milliseconds(200))
        }
        if current.isRunning {
            kill(current.processIdentifier, SIGKILL)
            appendLocalLog(level: "WARN", message: "Worker exceeded its drain deadline and was terminated")
        }
        while current.isRunning {
            try? await Task.sleep(for: .milliseconds(50))
        }
        if process === current {
            cleanUpCurrentProcessResources()
            finishStoppedState()
        }
    }

    private func processDidTerminate(_ terminated: Process, generation terminatedGeneration: UUID) {
        guard terminatedGeneration == generation else { return }
        cleanUpCurrentProcessResources()
        healthTask?.cancel()
        healthTask = nil
        process = nil
        startedAt = nil

        if !wantsWorkerRunning || phase == .stopping {
            finishStoppedState()
            return
        }

        let status = terminated.terminationStatus
        phase = .failed
        statusDetail = "Worker exited with status \(status)"
        appendLocalLog(level: "ERROR", message: statusDetail)
        scheduleRestart()
    }

    private func cleanUpCurrentProcessResources() {
        outputPipe?.fileHandleForReading.readabilityHandler = nil
        outputPipe = nil
        livenessPipe?.fileHandleForWriting.closeFile()
        livenessPipe = nil
        if let activeRuntimeConfigurationURL {
            try? FileManager.default.removeItem(at: activeRuntimeConfigurationURL)
            self.activeRuntimeConfigurationURL = nil
        }
    }

    private func finishStoppedState() {
        process = nil
        startedAt = nil
        metrics = WorkerMetrics()
        phase = .stopped
        statusDetail = "Worker is not running"
    }

    private func scheduleRestart() {
        guard wantsWorkerRunning, !applicationIsTerminating else { return }
        restartAttempt += 1
        let delay = min(pow(2.0, Double(restartAttempt - 1)), 30)
        statusDetail = "Restarting in \(Int(delay)) seconds"
        restartTask?.cancel()
        restartTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(delay))
            guard !Task.isCancelled, let self, self.wantsWorkerRunning, !self.applicationIsTerminating else { return }
            self.start()
        }
    }

    private func consumeOutput(_ data: Data, generation outputGeneration: UUID) {
        guard outputGeneration == generation else { return }
        outputBuffer.append(data)
        while let newline = outputBuffer.firstIndex(of: 0x0A) {
            let lineData = outputBuffer.prefix(upTo: newline)
            outputBuffer.removeSubrange(outputBuffer.startIndex...newline)
            guard let line = String(data: lineData, encoding: .utf8),
                let entry = WorkerLogEntry.parse(line: line, redacting: [natsUsername, natsPassword])
            else { continue }
            append(entry)
            if entry.message == "health server failed" {
                Task { await failForHealthListener() }
            }
        }
    }

    private func failForHealthListener() async {
        guard process != nil else { return }
        wantsWorkerRunning = false
        await stopCurrentProcess()
        let message = "Worker could not own health port \(settings.healthPort)"
        phase = .failed
        statusDetail = message
        presentedError = message
        appendLocalLog(level: "ERROR", message: message)
    }

    private func appendLocalLog(level: String, message: String) {
        append(WorkerLogEntry(level: level, message: message))
    }

    private func append(_ entry: WorkerLogEntry) {
        logs.append(entry)
        if logs.count > 250 {
            logs.removeFirst(logs.count - 250)
        }
    }
}

enum WorkerControllerError: LocalizedError {
    case credentialsFileNotFound(String)
    case healthPortUnavailable(Int)
    case notReady
    case unreadableSettings

    var errorDescription: String? {
        switch self {
        case .credentialsFileNotFound(let path):
            return "NATS credentials file not found: \(path)"
        case .healthPortUnavailable(let port):
            return "Health port \(port) is already in use or unavailable."
        case .notReady:
            return "Worker is not ready"
        case .unreadableSettings:
            return "Saved settings are unreadable. Review and save settings before starting the worker."
        }
    }
}
