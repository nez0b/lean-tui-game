import SwiftUI

struct RootView: View {
  @State private var catalog: MissionCatalog?
  @State private var errorText: String?
  @State private var ready = false

  var body: some View {
    Group {
      if let catalog {
        NavigationStack {
          MissionListView(missions: catalog.missions)
            .navigationTitle("Lean Voyage")
        }
      } else if let errorText {
        Text(errorText).padding()
      } else {
        ProgressView("Preparing Lean library…")
      }
    }
    .task {
      do {
        _ = try LeanChecker.ensureLibraryReady()
        catalog = try MissionLoader.load()
        ready = true
      } catch {
        errorText = error.localizedDescription
      }
    }
  }
}

struct MissionListView: View {
  let missions: [Mission]
  @State private var query = ""

  var filtered: [Mission] {
    let q = query.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
    guard !q.isEmpty else { return missions }
    return missions.filter {
      $0.key.lowercased().contains(q) || $0.title.lowercased().contains(q)
    }
  }

  var body: some View {
    List(filtered) { mission in
      NavigationLink(value: mission) {
        VStack(alignment: .leading, spacing: 4) {
          Text(mission.title.isEmpty ? mission.name : mission.title)
            .font(.headline)
          Text(mission.key)
            .font(.caption.monospaced())
            .foregroundStyle(.secondary)
        }
      }
    }
    .searchable(text: $query)
    .navigationDestination(for: Mission.self) { mission in
      MissionDetailView(mission: mission)
    }
  }
}

struct MissionDetailView: View {
  let mission: Mission
  @State private var source: String
  @State private var resultText = "Not checked yet."
  @State private var busy = false

  init(mission: Mission) {
    self.mission = mission
    _source = State(initialValue: mission.template)
  }

  var body: some View {
    VStack(alignment: .leading, spacing: 12) {
      ScrollView {
        Text(mission.lesson.isEmpty ? "(no lesson text)" : mission.lesson)
          .frame(maxWidth: .infinity, alignment: .leading)
          .padding(.bottom, 8)
      }
      .frame(maxHeight: 160)

      TextEditor(text: $source)
        .font(.system(.body, design: .monospaced))
        .border(Color.secondary.opacity(0.4))

      HStack {
        Button("Check") { runCheck(source) }
          .disabled(busy)
        Button("Load solution") { source = mission.solution }
          .disabled(busy)
        Button("Reset") { source = mission.template }
          .disabled(busy)
      }

      ScrollView {
        Text(resultText)
          .font(.system(.footnote, design: .monospaced))
          .frame(maxWidth: .infinity, alignment: .leading)
      }
      .frame(minHeight: 120)
    }
    .padding()
    .navigationTitle(mission.name)
    .navigationBarTitleDisplayMode(.inline)
  }

  private func runCheck(_ text: String) {
    busy = true
    resultText = "Checking…"
    DispatchQueue.global(qos: .userInitiated).async {
      let r = LeanChecker.check(mission: mission, source: text)
      let summary = format(r)
      DispatchQueue.main.async {
        resultText = summary
        busy = false
      }
    }
  }

  private func format(_ r: CheckResult) -> String {
    var lines = ["outcome: \(r.outcome.rawValue)", String(format: "took: %.3fs", r.took)]
    if !r.axioms.isEmpty { lines.append("axioms: \(r.axioms.joined(separator: ", "))") }
    if !r.detail.isEmpty { lines.append(r.detail) }
    if r.outcome == .wrongOutput {
      lines.append("expected:\n\(r.expected)")
      lines.append("actual:\n\(r.actual)")
    }
    let diags = r.diagnostics + r.checkDiagnostics
    if !diags.isEmpty {
      lines.append("messages:")
      for d in diags.prefix(12) {
        let loc = d.pos.map { "\($0.line):\($0.column)" } ?? "?"
        lines.append("  [\(d.severity) @ \(loc)] \(d.data)")
      }
    }
    return lines.joined(separator: "\n")
  }
}
