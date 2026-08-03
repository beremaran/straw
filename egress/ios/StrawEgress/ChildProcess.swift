import Darwin
import Foundation

/// Minimal child-process supervisor for iOS, where `Process` (NSTask) is
/// unavailable. Spawns a bundled Mach-O helper with `posix_spawn`, routes its
/// combined stdout/stderr through a pipe, and reaps it with `waitpid`.
final class ChildProcess {
  private(set) var pid: pid_t
  private(set) var didExit = false
  private var exitStatusValue: Int32 = -1
  private let stateLock = NSLock()

  let outputFileHandle: FileHandle

  var isRunning: Bool {
    stateLock.lock()
    defer { stateLock.unlock() }
    return !didExit
  }

  var terminationStatus: Int32 {
    stateLock.lock()
    defer { stateLock.unlock() }
    return exitStatusValue
  }

  private init(pid: pid_t, outputFileHandle: FileHandle) {
    self.pid = pid
    self.outputFileHandle = outputFileHandle
  }

  /// Spawns `executable` with the given arguments and environment, wiring
  /// the child's stdin to a closed pipe (kept only to reserve fd 0) and its
  /// stdout/stderr to a shared pipe read through `outputFileHandle`.
  static func launch(
    executable: URL,
    arguments: [String],
    environment: [String: String]
  ) throws -> ChildProcess {
    var stdinDescriptors = [Int32](repeating: 0, count: 2)
    var outputDescriptors = [Int32](repeating: 0, count: 2)
    guard pipe(&stdinDescriptors) == 0, pipe(&outputDescriptors) == 0 else {
      throw ChildProcessError.pipeCreationFailed
    }
    let stdinRead = stdinDescriptors[0]
    let stdinWrite = stdinDescriptors[1]
    let outputRead = outputDescriptors[0]
    let outputWrite = outputDescriptors[1]

    var fileActions: posix_spawn_file_actions_t?
    var attributes: posix_spawnattr_t?
    guard posix_spawn_file_actions_init(&fileActions) == 0,
      posix_spawnattr_init(&attributes) == 0
    else {
      close(stdinRead)
      close(stdinWrite)
      close(outputRead)
      close(outputWrite)
      throw ChildProcessError.spawnSetupFailed
    }
    defer {
      posix_spawn_file_actions_destroy(&fileActions)
      posix_spawnattr_destroy(&attributes)
    }

    posix_spawn_file_actions_adddup2(&fileActions, stdinRead, STDIN_FILENO)
    posix_spawn_file_actions_adddup2(&fileActions, outputWrite, STDOUT_FILENO)
    posix_spawn_file_actions_adddup2(&fileActions, outputWrite, STDERR_FILENO)
    posix_spawnattr_setflags(&attributes, Int16(POSIX_SPAWN_CLOEXEC_DEFAULT))

    let argv: [UnsafeMutablePointer<CChar>?] =
      ([executable.path] + arguments).map { $0.withCString { strdup($0) } } + [nil]
    let envp: [UnsafeMutablePointer<CChar>?] =
      environment.map { "\($0.key)=\($0.value)" }.map { $0.withCString { strdup($0) } } + [nil]
    defer {
      for pointer in argv {
        free(pointer)
      }
      for pointer in envp {
        free(pointer)
      }
    }

    var pid: pid_t = 0
    let spawnResult = posix_spawn(&pid, executable.path, &fileActions, &attributes, argv, envp)
    if spawnResult != 0 {
      close(stdinRead)
      close(stdinWrite)
      close(outputRead)
      close(outputWrite)
      throw ChildProcessError.spawnFailed(errno)
    }

    close(stdinRead)
    close(stdinWrite)
    close(outputWrite)

    let child = ChildProcess(
      pid: pid, outputFileHandle: FileHandle(fileDescriptor: outputRead, closeOnDealloc: true))
    return child
  }

  func terminate() {
    if isRunning {
      _ = kill(pid, SIGTERM)
    }
  }

  func killNow() {
    if isRunning {
      _ = kill(pid, SIGKILL)
    }
  }

  /// Blocks until the child exits, reaps it with `waitpid`, and returns its
  /// exit status. Safe to call multiple times; reaping happens once.
  func wait() async -> Int32 {
    let alreadyExited = stateLock.withLock { didExit }
    if alreadyExited {
      return stateLock.withLock { exitStatusValue }
    }

    let waitStatus = await Task.detached(priority: .utility) { () -> Int32 in
      var status: Int32 = 0
      var result: pid_t
      repeat {
        result = waitpid(self.pid, &status, 0)
      } while result == -1 && errno == EINTR
      return status
    }.value

    return stateLock.withLock {
      didExit = true
      exitStatusValue = (waitStatus >> 8) & 0xFF
      return exitStatusValue
    }
  }
}

enum ChildProcessError: LocalizedError {
  case pipeCreationFailed
  case spawnSetupFailed
  case spawnFailed(Int32)

  var errorDescription: String? {
    switch self {
    case .pipeCreationFailed:
      return "Could not create helper process pipes."
    case .spawnSetupFailed:
      return "Could not set up helper process spawn."
    case .spawnFailed(let errnoValue):
      let message = String(cString: strerror(errnoValue))
      return "Could not start the straw-egress helper: \(message)."
    }
  }
}
