import SwiftUI

struct LogsView: View {
  @ObservedObject var controller: WorkerController

  var body: some View {
    Group {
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
          .onChange(of: controller.logs.count) { _, _ in
            if let last = controller.logs.last {
              proxy.scrollTo(last.id, anchor: .bottom)
            }
          }
        }
        .background(Color(uiColor: .secondarySystemGroupedBackground))
      }
    }
    .navigationTitle("Activity")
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
