import Foundation

/// Lightweight harness: check every graded mission solution/template without XCTest.
@main
struct TestMain {
  static func main() {
    do {
      _ = try LeanChecker.ensureLibraryReady()
      let catalog = try MissionLoader.load()
      let graded = catalog.missions.filter(\.counts)
      print("graded missions: \(graded.count)")

      var solPass = 0, solFail = 0, tplFail = 0, tplPass = 0
      var failures: [String] = []
      var cold: TimeInterval?
      var warm: [TimeInterval] = []
      let wall0 = Date()

      for (i, mission) in graded.enumerated() {
        let sol = LeanChecker.check(mission: mission, source: mission.solution)
        if cold == nil { cold = sol.took } else { warm.append(sol.took) }
        if sol.outcome == .passed { solPass += 1 }
        else {
          solFail += 1
          failures.append("SOLUTION \(mission.key): \(sol.outcome.rawValue) \(sol.detail)")
        }

        let tpl = LeanChecker.check(mission: mission, source: mission.template)
        warm.append(tpl.took)
        if tpl.outcome == .passed {
          tplPass += 1
          failures.append("TEMPLATE passed \(mission.key)")
        } else {
          tplFail += 1
        }

        if i % 25 == 0 {
          print("progress \(i)/\(graded.count) solPass=\(solPass) solFail=\(solFail)")
        }
      }

      let warmAvg = warm.isEmpty ? 0 : warm.reduce(0, +) / Double(warm.count)
      print("""
      === harness summary ===
      solutions: pass=\(solPass) fail=\(solFail)
      templates: fail=\(tplFail) unexpectedPass=\(tplPass)
      cold: \(String(format: "%.3f", cold ?? -1))s
      warm mean: \(String(format: "%.3f", warmAvg))s
      wall: \(String(format: "%.1f", Date().timeIntervalSince(wall0)))s
      """)
      for f in failures.prefix(40) { print(f) }
      if failures.count > 40 { print("… \(failures.count - 40) more") }

      if solFail != 0 || tplPass != 0 {
        Foundation.exit(1)
      }
      Foundation.exit(0)
    } catch {
      fputs("fatal: \(error)\n", stderr)
      Foundation.exit(2)
    }
  }
}
