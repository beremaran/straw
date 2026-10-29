import Combine
import Darwin
import Foundation
import os

private let controllerLogger = Logger(
  subsystem: "com.beremaran.straw-egress-ios", category: "worker-controller")

@MainActor
final class WorkerController: ObservableObject {
  @Published var settings: AppSettings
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
  private var process: ChildProcess?
  private var waitTask: Task<Int32, Never>?
  private var outputHandle: FileHandle?
  private var activeRuntimeConfigurationURL: URL?
  private var outputBuffer = Data()
  private var healthTask: Task<Void, Never>?
  private var restartTask: Task<Void, Never>?
  private var restartAttempt = 0
  private var healthFailures = 0
  private var generation = UUID()
  private var didBootstrap = false
  private var settingsLoadFailed = false
  private var appIsBackgrounded = false

  private static let usernameAccount = "nats.username"
  private static let passwordAccount = "nats.password"
  private static let drainDeadline: TimeInterval = 80

  init(fileStore: SettingsFileStore = .applicationSupport()) {
    self.fileStore = fileStore
    let loaded: AppSettings?
    let loadFailure: Error?
    do {
      loaded = try fileStore.loadSettings()
      loadFailure = nil
    } catch {
      loaded = nil
      loadFailure = error
    }
    let initial = loaded ?? AppSettings.newInstallation()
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
      presentedError =
        "Saved settings could not be read and were not overwritten: \(loadFailure.localizedDescription)"
    }
  }

  var isWorkerRunning: Bool {
    process?.isRunning == true
  }

  var uptime: TimeInterval? {
    startedAt.map { Date().timeIntervalSince($0) }
  }

  var generatedConfigurationText: String? {
    try? String(decoding: settings.workerConfigurationData(), as: UTF8.self)
  }

  func bootstrap() {
    guard !didBootstrap else { return }
    didBootstrap = true
    if settings.runWorkerAtLaunch, !settingsLoadFailed {
      start()
    }
  }

  func start() {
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

      let launched = try ChildProcess.launch(
        executable: helper,
        arguments: ["-config", runtimeConfigurationURL.path],
        environment: try workerEnvironment()
      )
      let handle = launched.outputFileHandle
      handle.readabilityHandler = { [weak self] handle in
        let data = handle.availableData
        guard !data.isEmpty else { return }
        Task { @MainActor in
          self?.consumeOutput(data, generation: currentGeneration)
        }
      }
      let waitTask = Task { await launched.wait() }

      phase = .starting
      statusDetail = "Registering with Straw Control"
      metrics = WorkerMetrics()
      healthFailures = 0
      outputBuffer.removeAll(keepingCapacity: true)
      generation = currentGeneration
      outputHandle = handle
      activeRuntimeConfigurationURL = runtimeConfigurationURL
      process = launched
      self.waitTask = waitTask
      startedAt = Date()
      appendLocalLog(level: "INFO", message: "Worker supervisor started")
      beginHealthMonitoring()
      let notifiedGeneration = currentGeneration
      Task { @MainActor [weak self] in
        let status = await waitTask.value
        self?.processDidTerminate(status: status, generation: notifiedGeneration)
      }
    } catch {
      controllerLogger.error("Worker failed to start: \(error.localizedDescription)")
      outputHandle?.readabilityHandler = nil
      outputHandle = nil
      waitTask = nil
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
    wantsWorkerRunning = true
    restartAttempt = 0
    start()
  }

  func saveAndRestart(
    proposedSettings: AppSettings,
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

      do {
        try fileStore.saveSettings(validated)
      } catch {
        try? restoreSecrets(username: previousUsername, password: previousPassword)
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
    } catch {
      presentedError = error.localizedDescription
    }
  }

  func handleBackground() async {
    guard !appIsBackgrounded else { return }
    appIsBackgrounded = true
    appendLocalLog(level: "INFO", message: "iPad left the foreground; draining worker")
    restartTask?.cancel()
    restartTask = nil
    await stopCurrentProcess()
  }

  func handleForeground() {
    guard appIsBackgrounded else { return }
    appIsBackgrounded = false
    appendLocalLog(level: "INFO", message: "iPad is active again; checking worker")
    if wantsWorkerRunning, process == nil {
      start()
    }
  }

  private func parseServers(_ text: String) -> [String] {
    text
      .components(separatedBy: CharacterSet(charactersIn: ",\n"))
      .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
      .filter { !$0.isEmpty }
  }

  private func validateConfiguration(_ settings: AppSettings, natsUsername: String) throws {
    try settings.validate(natsUsername: natsUsername)
    if settings.authentication == .credentialsFile {
      let expanded = (settings.credentialsFile as NSString).expandingTildeInPath
      var isDirectory: ObjCBool = false
      guard FileManager.default.fileExists(atPath: expanded, isDirectory: &isDirectory),
        !isDirectory.boolValue
      else {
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
    environment.removeValue(forKey: AppSettings.natsUsernameEnvironment)
    environment.removeValue(forKey: AppSettings.natsPasswordEnvironment)
    if settings.authentication == .userPassword {
      guard !natsUsername.isEmpty else {
        throw AppSettingsError.natsUsernameRequired
      }
      environment[AppSettings.natsUsernameEnvironment] = natsUsername
      environment[AppSettings.natsPasswordEnvironment] = natsPassword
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
    guard let current = process, let currentWaitTask = waitTask else {
      phase = .stopped
      statusDetail = "Worker is not running"
      return
    }

    phase = .stopping
    statusDetail = "Draining active requests"
    appendLocalLog(level: "INFO", message: "Stopping worker gracefully")
    if current.isRunning {
      current.terminate()
    }

    let deadline = Date().addingTimeInterval(Self.drainDeadline)
    while current.isRunning, Date() < deadline {
      try? await Task.sleep(for: .milliseconds(200))
    }
    if current.isRunning {
      current.killNow()
      appendLocalLog(
        level: "WARN", message: "Worker exceeded its drain deadline and was terminated")
    }
    _ = await currentWaitTask.value
    if process === current {
      cleanUpCurrentProcessResources()
      finishStoppedState()
    }
  }

  private func processDidTerminate(status: Int32, generation terminatedGeneration: UUID) {
    guard terminatedGeneration == generation else { return }
    cleanUpCurrentProcessResources()
    healthTask?.cancel()
    healthTask = nil
    process = nil
    waitTask = nil
    startedAt = nil

    if !wantsWorkerRunning || phase == .stopping {
      finishStoppedState()
      return
    }

    phase = .failed
    statusDetail = "Worker exited with status \(status)"
    appendLocalLog(level: "ERROR", message: statusDetail)
    scheduleRestart()
  }

  private func cleanUpCurrentProcessResources() {
    outputHandle?.readabilityHandler = nil
    outputHandle = nil
    if let activeRuntimeConfigurationURL {
      try? FileManager.default.removeItem(at: activeRuntimeConfigurationURL)
      self.activeRuntimeConfigurationURL = nil
    }
  }

  private func finishStoppedState() {
    process = nil
    waitTask = nil
    startedAt = nil
    metrics = WorkerMetrics()
    phase = .stopped
    statusDetail = "Worker is not running"
  }

  private func scheduleRestart() {
    guard wantsWorkerRunning, !appIsBackgrounded else { return }
    restartAttempt += 1
    let delay = min(pow(2.0, Double(restartAttempt - 1)), 30)
    statusDetail = "Restarting in \(Int(delay)) seconds"
    restartTask?.cancel()
    restartTask = Task { [weak self] in
      try? await Task.sleep(for: .seconds(delay))
      guard !Task.isCancelled, let self, self.wantsWorkerRunning, !self.appIsBackgrounded else {
        return
      }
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
