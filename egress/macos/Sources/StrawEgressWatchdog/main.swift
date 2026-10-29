import Darwin
import Foundation

private let forceStopDelay: TimeInterval = 75

private func writeError(_ message: String) {
    FileHandle.standardError.write(Data("watchdog: \(message)\n".utf8))
}

private func exitWatchdog(_ status: Int32, lockDescriptor: Int32 = -1, configPath: String? = nil) -> Never {
    if lockDescriptor >= 0 {
        _ = flock(lockDescriptor, LOCK_UN)
        Darwin.close(lockDescriptor)
    }
    if let configPath {
        unlink(configPath)
    }
    Darwin.exit(status)
}

private final class ShutdownCoordinator: @unchecked Sendable {
    private let child: Process
    private let lock = NSLock()
    private var requested = false
    private var forceStopScheduled = false

    init(child: Process) {
        self.child = child
    }

    func request() {
        lock.lock()
        requested = true
        stopChildIfNeeded()
        lock.unlock()
    }

    func childDidLaunch() {
        lock.lock()
        if requested {
            stopChildIfNeeded()
        }
        lock.unlock()
    }

    private func stopChildIfNeeded() {
        if child.isRunning {
            child.terminate()
        }
        guard !forceStopScheduled else { return }
        forceStopScheduled = true
        DispatchQueue.global().asyncAfter(deadline: .now() + forceStopDelay) { [child] in
            if child.isRunning {
                kill(child.processIdentifier, SIGKILL)
            }
        }
    }
}

guard CommandLine.arguments.count == 4 else {
    writeError("usage: StrawEgressWatchdog <lock-path> <helper-path> <config-path>")
    exitWatchdog(64)
}

let lockPath = CommandLine.arguments[1]
let helperPath = CommandLine.arguments[2]
let configPath = CommandLine.arguments[3]
let lockDescriptor = Darwin.open(lockPath, O_CREAT | O_RDWR, S_IRUSR | S_IWUSR)
guard lockDescriptor >= 0 else {
    writeError("cannot open worker lock at \(lockPath)")
    exitWatchdog(73, configPath: configPath)
}
_ = fchmod(lockDescriptor, S_IRUSR | S_IWUSR)
guard flock(lockDescriptor, LOCK_EX | LOCK_NB) == 0 else {
    writeError("another Straw Egress worker is still active")
    exitWatchdog(75, lockDescriptor: lockDescriptor, configPath: configPath)
}

let child = Process()
child.executableURL = URL(fileURLWithPath: helperPath)
child.arguments = ["-config", configPath]
child.standardOutput = FileHandle.standardOutput
child.standardError = FileHandle.standardError

private let shutdown = ShutdownCoordinator(child: child)
Darwin.signal(SIGTERM, SIG_IGN)
Darwin.signal(SIGINT, SIG_IGN)
let signalQueue = DispatchQueue(label: "com.beremaran.straw-egress-watchdog.signals")
let terminationSignal = DispatchSource.makeSignalSource(signal: SIGTERM, queue: signalQueue)
let interruptSignal = DispatchSource.makeSignalSource(signal: SIGINT, queue: signalQueue)
terminationSignal.setEventHandler(handler: shutdown.request)
interruptSignal.setEventHandler(handler: shutdown.request)
terminationSignal.resume()
interruptSignal.resume()

DispatchQueue.global().async {
    while true {
        let data = FileHandle.standardInput.readData(ofLength: 1)
        if data.isEmpty {
            shutdown.request()
            return
        }
    }
}

do {
    try child.run()
} catch {
    terminationSignal.cancel()
    interruptSignal.cancel()
    writeError("could not start helper: \(error.localizedDescription)")
    exitWatchdog(70, lockDescriptor: lockDescriptor, configPath: configPath)
}
shutdown.childDidLaunch()

child.waitUntilExit()
terminationSignal.cancel()
interruptSignal.cancel()
exitWatchdog(child.terminationStatus, lockDescriptor: lockDescriptor, configPath: configPath)
