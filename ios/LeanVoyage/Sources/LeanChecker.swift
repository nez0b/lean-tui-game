import Foundation

struct LeanMessage: Codable {
  let severity: String
  let caption: String?
  let data: String
  let kind: String?
  let pos: Pos?
  let endPos: Pos?

  struct Pos: Codable {
    let line: Int
    let column: Int
  }
}

struct LeanElabResult: Codable {
  let ok: Bool
  let hasSorry: Bool
  let axioms: [String]
  let messages: [LeanMessage]
  let evalOutput: String?
}

enum CheckOutcome: String {
  case passed
  case unfinished
  case broken
  case offTask = "off task"
  case wrongOutput = "wrong output"
  case smuggled = "smuggled axiom"
  case stopped
}

struct CheckResult {
  var outcome: CheckOutcome
  var diagnostics: [LeanMessage]
  var checkDiagnostics: [LeanMessage]
  var axioms: [String]
  var expected: String
  var actual: String
  var detail: String
  var took: TimeInterval
}

enum LeanChecker {
  private static let standardAxioms: Set<String> = ["propext", "Classical.choice", "Quot.sound"]

  static func ensureLibraryReady() throws -> URL {
    try LibraryUnpacker.shared.ensureReady()
  }

  static func elaborate(source: String, runMain: Bool = false) throws -> LeanElabResult {
    let root = try ensureLibraryReady()
    let json: String = root.path.withCString { rootC in
      source.withCString { srcC in
        let raw = runMain ? lean_voyage_run(rootC, srcC) : lean_voyage_check(rootC, srcC)
        guard let raw else { return #"{"ok":false,"hasSorry":false,"axioms":[],"messages":[]}"# }
        return String(cString: raw)
      }
    }
    guard let data = json.data(using: .utf8) else {
      throw NSError(domain: "LeanVoyage", code: 2, userInfo: [NSLocalizedDescriptionKey: "invalid UTF-8 from bridge"])
    }
    return try JSONDecoder().decode(LeanElabResult.self, from: data)
  }

  /// Mirrors `internal/lean/check.go` as closely as practical.
  static func check(mission: Mission, source: String) -> CheckResult {
    let began = Date()
    func finish(_ r: CheckResult) -> CheckResult {
      var out = r
      out.took = Date().timeIntervalSince(began)
      return out
    }

    if mission.ungraded {
      return finish(CheckResult(outcome: .passed, diagnostics: [], checkDiagnostics: [], axioms: [], expected: "", actual: "", detail: "ungraded", took: 0))
    }

    let first: LeanElabResult
    do {
      first = try elaborate(source: source, runMain: false)
    } catch {
      return finish(CheckResult(outcome: .stopped, diagnostics: [], checkDiagnostics: [], axioms: [], expected: "", actual: "", detail: error.localizedDescription, took: 0))
    }

    if !first.ok {
      return finish(CheckResult(outcome: .broken, diagnostics: first.messages, checkDiagnostics: [], axioms: [], expected: "", actual: "", detail: "", took: 0))
    }
    if first.hasSorry {
      return finish(CheckResult(outcome: .unfinished, diagnostics: first.messages, checkDiagnostics: [], axioms: [], expected: "", actual: "", detail: "", took: 0))
    }

    var result = CheckResult(outcome: .passed, diagnostics: first.messages, checkDiagnostics: [], axioms: [], expected: "", actual: "", detail: "", took: 0)

    let checks = [mission.tests, mission.contracts].filter { !$0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }.joined(separator: "\n")
    if !checks.isEmpty {
      let combined = source + "\n\n" + checks
      let second: LeanElabResult
      do {
        second = try elaborate(source: combined, runMain: false)
      } catch {
        result.outcome = .stopped
        result.detail = error.localizedDescription
        return finish(result)
      }
      let added = source.split(separator: "\n", omittingEmptySubsequences: false).count + 2
      result.checkDiagnostics = second.messages.compactMap { msg in
        guard msg.severity == "error", let line = msg.pos?.line, line >= added else { return nil }
        // Keep raw messages; line remap is best-effort for display.
        return msg
      }
      if !second.ok {
        result.outcome = .offTask
        return finish(result)
      }
      if second.hasSorry {
        result.outcome = .unfinished
        return finish(result)
      }
      let allowed = standardAxioms.union(mission.axioms)
      let bad = second.axioms.filter { !allowed.contains($0) }
      if !bad.isEmpty {
        result.outcome = .smuggled
        result.axioms = bad
        return finish(result)
      }
    }

    if let expected = mission.expectedOutput {
      let run: LeanElabResult
      do {
        run = try elaborate(source: source, runMain: true)
      } catch {
        result.outcome = .stopped
        result.detail = error.localizedDescription
        return finish(result)
      }
      if !run.ok {
        result.outcome = .wrongOutput
        result.detail = "program failed while running"
        result.actual = run.evalOutput ?? ""
        return finish(result)
      }
      let want = expected.replacingOccurrences(of: "\r\n", with: "\n")
      let got = (run.evalOutput ?? "").replacingOccurrences(of: "\r\n", with: "\n")
      if got != want {
        result.outcome = .wrongOutput
        result.expected = want
        result.actual = got
      }
    }

    return finish(result)
  }
}
